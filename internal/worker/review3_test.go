package worker

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

// B-M5 of the third and fourth reviews: a state directory spelled with a
// symbolic link followed by ".." is the directory filepath.Join cleans it
// to, for the lock as for worker.json (dirlock.Dir), wherever the link
// points. trust-server given such a spelling of the Worker's directory
// waits for the Worker's lock and writes after it; where the link points
// is not touched.
func TestAStateDirectorySpelledAnotherWay(t *testing.T) {
	operator := "sha256:" + strings.Repeat("c", 64)
	for name, tt := range map[string]struct {
		// Where the link points: under another directory, or under the
		// state directory itself.
		elsewhere bool
	}{
		"a link to another directory":    {elsewhere: true},
		"a link into the same directory": {elsewhere: false},
	} {
		t.Run(name, func(t *testing.T) {
			p := startPlane(t)
			dir := p.enroll()
			target := filepath.Join(dir, "sub")
			if tt.elsewhere {
				target = filepath.Join(t.TempDir(), "other", "sub")
			}
			if err := os.MkdirAll(target, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, filepath.Join(dir, "alias")); err != nil {
				t.Fatal(err)
			}
			// Not filepath.Join, which would clean it.
			spelled := dir + string(filepath.Separator) + "alias" + string(filepath.Separator) + ".."
			s := &session{log: slog.New(slog.DiscardHandler), stateDir: dir, state: loadedState(t, dir), now: time.Now}
			var trustErr error
			done := meanwhile(t, 1, func() { _, trustErr = TrustServer(spelled, operator) })
			if err := s.change(func(next *State) error { next.ControlSeq = 5; return nil }); err != nil {
				t.Fatal(err)
			}
			<-done
			if got := loadedState(t, dir); trustErr != nil || got.ServerPin != operator || got.ControlSeq != 5 {
				t.Fatalf("trust-server by %q: %v; worker.json %+v", spelled, trustErr, got)
			}
			if entries, err := os.ReadDir(target); err != nil || len(entries) != 0 {
				t.Fatalf("where the link points: %v, %v", entries, err)
			}
		})
	}
}

// B-M11 of the third review: a Worker waiting for the lock of its state
// directory, held by a command that stalls, stops waiting when it is
// stopped; a command waits commandLockWait at most and says why.
func TestWaitingForTheLockEnds(t *testing.T) {
	p := startPlane(t)
	p.set(func(p *plane) { p.lifetime = 30 * time.Minute })
	dir := p.enroll()
	r := start(t, dir, nil)
	waitFor(t, "a renewal request", func() bool { return loadedState(t, dir).PendingKeyID != "" })
	// A command that holds the directory and does not let go: the next
	// renewal request, or the next stream, waits for it.
	unlock, err := dirlock.Lock(context.Background(), dir, lockFile)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	waitForStateLock(t)
	r.cancel()
	select {
	case err := <-r.done:
		if err != nil {
			t.Fatalf("Run stopped while it waited for the lock: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not stop while it waited for the lock")
	}

	// Exercise the full command budget without changing a package
	// variable or waiting a minute. The lock remains held throughout.
	synctest.Test(t, func(t *testing.T) {
		for name, run := range map[string]func() error{
			"trust-server":   func() error { _, err := TrustServer(dir, "sha256:"+strings.Repeat("c", 64)); return err },
			"config history": func() error { _, err := ReadConfigHistory(context.Background(), dir, false, 1); return err },
		} {
			started := time.Now()
			result := make(chan error, 1)
			go func() { result <- run() }()
			synctest.Wait()
			select {
			case err := <-result:
				t.Fatalf("%s did not block: %v", name, err)
			default:
			}
			select {
			case err := <-result:
				if !errors.Is(err, ErrStateBusy) || time.Since(started) != commandLockWait {
					t.Errorf("%s: %v after %s", name, err, time.Since(started))
				}
			case <-time.After(commandLockWait + time.Second):
				t.Fatalf("%s did not respect the command deadline", name)
			}
		}
	})
}

// Stopped while it waits for the state directory to start again from
// zero after OutOfRange, the Worker returns as stopped, not as failed.
func TestStoppedWhileItStartsAgainFromZero(t *testing.T) {
	p, script := startUpdateScript(t, nil)
	var once atomic.Bool
	held := make(chan func(), 1)
	dir := p.enroll()
	script.serve = func(int, serverStream, *workerv1.Hello) error {
		if !once.Swap(true) {
			unlock, err := dirlock.Lock(context.Background(), dir, lockFile)
			if err != nil {
				return err
			}
			held <- unlock
		}
		return status.Error(codes.OutOfRange, "unknown seq")
	}
	r := start(t, dir, beforeHeartbeats)
	var unlock func()
	select {
	case unlock = <-held:
	case <-time.After(10 * time.Second):
		t.Fatalf("gateway never took the lock before OutOfRange: %s", r.logs)
	}
	defer unlock()
	waitForStateLock(t)
	r.cancel()
	select {
	case err := <-r.done:
		if err != nil {
			t.Fatalf("Run stopped while it waited to start again from zero: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not stop")
	}
}

// B-M10 of the third review: an enroll --replace that runs while a Worker
// reads its enrollment does not make it read half of one and half of the
// other. The Worker reads one, and then the other, and opens a session
// with the certificate of the other (the fourth review's B-L14).
func TestReplacedWhileTheWorkerReads(t *testing.T) {
	p := startPlane(t)
	dir := p.enroll()
	var fired atomic.Bool
	replaced := make(chan State, 1)
	// The first reading of worker.json after the Worker starts is that of
	// its enrollment: the replacement starts there. It waits for the
	// lock the Worker holds before the reading returns.
	readStateFile = func(path string) ([]byte, error) {
		raw, err := keyfile.Read(path)
		if !fired.Swap(true) {
			go func() {
				st, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile, Replace: true})
				if err != nil {
					t.Errorf("enroll --replace: %v", err)
				}
				replaced <- st
			}()
			waitForStateLock(t)
		}
		return raw, err
	}
	t.Cleanup(func() { readStateFile = keyfile.Read })
	r := start(t, dir, nil)
	var st State
	select {
	case st = <-replaced:
	case <-time.After(30 * time.Second):
		t.Fatalf("the replacement did not end; the Worker's log:\n%s", r.logs)
	}
	cert, err := loadCertificate(dir, st.KeyID)
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, "a session with the certificate of the enrollment that replaced the first", func() bool {
		select {
		case err := <-r.done:
			t.Fatalf("Run returned %v while an enrollment replaced the one it read; its log:\n%s", err, r.logs)
		default:
		}
		return p.reg.openedWith(cert.Raw)
	})
	r.stillRunning()
	r.stop()
}

// B-M12 of the third review: a gateway that announces one next
// certificate and then none, stream after stream, does not make the Worker
// connect again at once without end. After a few streams in a row that
// ended so before a heartbeat was answered, it waits, and says why.
func TestAnnouncementsThatComeAndGo(t *testing.T) {
	alternating(t, nil, 4, time.Minute)
}

// alternating has a gateway announce a next certificate on every other
// stream and withdraw it on the others, each after extra; Run waits a
// minute after a stream that ends at once. With quick > 0 the Worker must
// say it waits once quick streams were opened, and open no other: what is
// seen is the event itself, not a count in a window of time (the fourth
// review's B timing table). With quick == 0 it must open streams without
// waiting, eight of them, and say no wait.
//
// A Worker ends a stream on which nothing was answered for two beats, from
// before it dials, and waits then: that minute. Nothing here is about that,
// so beat is a minute where no stream needs a heartbeat, and else long enough
// for a busy host. (With the 100 ms of the other tests one stream of more than
// 200 ms was a Worker that waits, and the test red: run 53060511062.) The
// third stream is answered as late as on such a host.
func alternating(t *testing.T, extra func(attempt int, stream serverStream) error, quick int, beat time.Duration) {
	t.Helper()
	p, script := startUpdateScript(t, nil)
	other := "sha256:" + strings.Repeat("d", 64)
	script.serve = func(attempt int, stream serverStream, _ *workerv1.Hello) error {
		if attempt == 3 {
			time.Sleep(3 * testInterval)
		}
		if err := stream.Send(ctlAck(helloSeq)); err != nil {
			return err
		}
		if extra != nil {
			if err := extra(attempt, stream); err != nil {
				return err
			}
		}
		pins := &workerv1.GatewayPins{Current: p.pin}
		if attempt%2 == 1 {
			pins.Next = other
		}
		if err := stream.Send(&workerv1.ControlEnvelope{Seq: 9, Payload: &workerv1.ControlEnvelope_GatewayPins{GatewayPins: pins}}); err != nil {
			return err
		}
		return script.answer(stream, nil)
	}
	dir := p.enroll()
	r := start(t, dir, func(o *RunOptions) {
		o.HeartbeatInterval, o.MinBackoff, o.MaxBackoff = beat, time.Minute, time.Minute
	})
	const said = "keeps changing before the gateway answers a heartbeat"
	if quick == 0 {
		waitLong(t, r, 30*time.Second, "eight streams", func() bool { hellos, _, _ := script.snapshot(); return len(hellos) >= 8 })
		r.stillRunning()
		r.stop()
		if strings.Contains(r.logs.String(), said) {
			t.Fatalf("a wait was said though the streams made progress:\n%s", r.logs)
		}
		return
	}
	waitLong(t, r, 30*time.Second, "the wait to be said", func() bool { return strings.Contains(r.logs.String(), said) })
	r.stillRunning()
	r.stop()
	if hellos, _, _ := script.snapshot(); len(hellos) != quick {
		t.Fatalf("%d streams before the wait, want %d", len(hellos), quick)
	}
}

// A stream on which the gateway answered a heartbeat made progress: the
// count of quick reconnects starts again. Two streams that end at once,
// then one that made progress, and again: the Worker never waits.
func TestAnnouncementsAfterProgress(t *testing.T) {
	alternating(t, func(attempt int, stream serverStream) error {
		if attempt%3 != 0 {
			return nil
		}
		msg, err := stream.Recv()
		if err != nil {
			return err
		}
		return stream.Send(ctlAck(msg.GetSeq()))
	}, 0, time.Second)
}

// B-M8 of the third review: a key store that cannot decode what it holds
// for the pending key — the macOS keychain library keeps it in base64 or
// hex of its own — has lost that key. The Worker drops it, as it drops a
// damaged one, and asks with another.
func TestAKeychainThatCannotDecodeTheKey(t *testing.T) {
	for name, broken := range map[string]error{
		"base64": fmt.Errorf("keychain: %w", base64.CorruptInputError(7)),
		"hex":    fmt.Errorf("keychain: %w", hex.InvalidByteError('z')),
		// Claude's L1 of the fourth review: hex of an odd length.
		"hex of an odd length": fmt.Errorf("keychain: %w", hex.ErrLength),
	} {
		t.Run(name, func(t *testing.T) {
			chain := useKeychain(t)
			p, script := startUpdateScript(t, nil)
			p.set(func(p *plane) { p.lifetime = 30 * time.Minute })
			dir := enrollOS(t, p)
			_, id := pendingKey(t, dir)
			key, err := loadKey(StorageOS, dir, id)
			if err != nil {
				t.Fatal(err)
			}
			oldCert, err := loadCertificate(dir, loadedState(t, dir).KeyID)
			if err != nil {
				t.Fatal(err)
			}
			der, err := signForKey(p, key, oldCert, 2*time.Hour)
			if err != nil {
				t.Fatal(err)
			}
			chain.set(func(k *memKeychain) {
				k.getErr = func(got string) error {
					if got == id {
						return broken
					}
					return nil
				}
			})
			script.serve = func(_ int, stream serverStream, _ *workerv1.Hello) error {
				if err := stream.Send(ctlAck(helloSeq)); err != nil {
					return err
				}
				if err := stream.Send(renewal(1, der)); err != nil {
					return err
				}
				return script.answer(stream, nil)
			}
			r := start(t, dir, nil)
			waitFor(t, "the update kept", func() bool { return loadedState(t, dir).ControlSeq == 1 })
			waitFor(t, "a request for another key", func() bool {
				_, _, got := script.snapshot()
				all := csrs(got)
				return len(all) > 0 && keyIDOf(csrKey(t, all[len(all)-1])) != id
			})
			r.stillRunning()
			r.stop()
			if st := loadedState(t, dir); st.PendingKeyID == id {
				t.Fatalf("the key the keychain cannot decode is still waited for: %+v", st)
			}
		})
	}
}

// Claude L2 of the third review: a renewed certificate the Worker does not
// use spends its key, which is dropped; when the key cannot be removed, it
// stays named in worker.json.
func TestAnUnusedRenewalWhoseKeyCannotBeRemoved(t *testing.T) {
	chain := useKeychain(t)
	p, script := startUpdateScript(t, nil)
	p.set(func(p *plane) { p.lifetime = 30 * time.Minute })
	dir := enrollOS(t, p)
	_, id := pendingKey(t, dir)
	key, err := loadKey(StorageOS, dir, id)
	if err != nil {
		t.Fatal(err)
	}
	oldCert, err := loadCertificate(dir, loadedState(t, dir).KeyID)
	if err != nil {
		t.Fatal(err)
	}
	// It ends before the certificate in use: not used.
	der, err := signForKey(p, key, oldCert, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	chain.set(func(k *memKeychain) { k.deleteErr = func(string) error { return errLocked } })
	script.serve = func(_ int, stream serverStream, _ *workerv1.Hello) error {
		if err := stream.Send(ctlAck(helloSeq)); err != nil {
			return err
		}
		if err := stream.Send(renewal(1, der)); err != nil {
			return err
		}
		return script.answer(stream, nil)
	}
	r := start(t, dir, nil)
	waitFor(t, "the update kept", func() bool { return loadedState(t, dir).ControlSeq == 1 })
	r.stop()
	if st := loadedState(t, dir); st.PendingKeyID == id || !slices.Contains(st.StaleKeyIDs, id) || !chain.has(id) {
		t.Fatalf("an unused renewal whose key could not be removed: %+v, kept %v", st, chain.has(id))
	}
}
