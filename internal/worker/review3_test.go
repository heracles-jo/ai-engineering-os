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
	"runtime/debug"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

// B-M5 of the third review: a state directory spelled with a symbolic link
// followed by ".." is the directory the system finds, for the lock and for
// worker.json alike. trust-server given a spelling that the system takes
// to another directory does not write the Worker's worker.json without
// the Worker's lock; given a spelling of the same directory it waits for
// the Worker.
func TestAStateDirectorySpelledAnotherWay(t *testing.T) {
	operator := "sha256:" + strings.Repeat("c", 64)
	for name, tt := range map[string]struct {
		// Where the link points: under another directory, or under the
		// state directory itself.
		elsewhere bool
	}{
		"a spelling of another directory":  {elsewhere: true},
		"a spelling of the same directory": {elsewhere: false},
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
			// Not filepath.Join, which would clean it to dir.
			spelled := dir + string(filepath.Separator) + "alias" + string(filepath.Separator) + ".."
			s := &session{log: slog.New(slog.DiscardHandler), stateDir: mustResolve(t, dir), state: loadedState(t, dir), now: time.Now}
			var trustErr error
			done := meanwhile(t, 1, func() { _, trustErr = TrustServer(spelled, operator) })
			if err := s.change(func(next *State) error { next.ControlSeq = 5; return nil }); err != nil {
				t.Fatal(err)
			}
			<-done
			got := loadedState(t, dir)
			if tt.elsewhere {
				if !errors.Is(trustErr, ErrNotEnrolled) || got.ServerPin == operator || got.ControlSeq != 5 {
					t.Fatalf("trust-server by a spelling of another directory: %v; worker.json %+v", trustErr, got)
				}
				return
			}
			if trustErr != nil || got.ServerPin != operator || got.ControlSeq != 5 {
				t.Fatalf("trust-server by a spelling of the same directory: %v; worker.json %+v", trustErr, got)
			}
		})
	}
}

func mustResolve(t *testing.T, dir string) string {
	t.Helper()
	resolved, err := resolveDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	return resolved
}

// resolveDir finds what does not exist yet below what does, relative
// paths from the working directory, and a link followed by "..".
func TestResolveDir(t *testing.T) {
	base := mustResolve(t, t.TempDir())
	other := filepath.Join(base, "other")
	if err := os.MkdirAll(filepath.Join(other, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(other, "sub"), filepath.Join(base, "link")); err != nil {
		t.Fatal(err)
	}
	sep := string(filepath.Separator)
	for spelled, want := range map[string]string{
		base + sep + "link" + sep + "..":                           other,
		base + sep + "link" + sep + ".." + sep + "new" + sep:       filepath.Join(other, "new"),
		base + sep + "link":                                        filepath.Join(other, "sub"),
		base + sep + "new" + sep + "deeper":                        filepath.Join(base, "new", "deeper"),
		base + sep + "link" + sep + "new" + sep + ".." + sep + "x": filepath.Join(other, "sub", "x"),
	} {
		if got := mustResolve(t, spelled); got != want {
			t.Errorf("resolveDir(%q) = %q, want %q", spelled, got, want)
		}
	}
	t.Chdir(base)
	if got := mustResolve(t, "link"+sep+".."); got != other {
		t.Errorf("a relative spelling: %q", got)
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
	// Long enough for the Worker to want it: its next renewal request
	// comes with the next heartbeat answered.
	time.Sleep(5 * testInterval)
	r.cancel()
	select {
	case err := <-r.done:
		if err != nil {
			t.Fatalf("Run stopped while it waited for the lock: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not stop while it waited for the lock")
	}

	wait := commandLockWait
	commandLockWait = 200 * time.Millisecond
	t.Cleanup(func() { commandLockWait = wait })
	trusted := make(chan error, 1)
	go func() {
		_, err := TrustServer(dir, "sha256:"+strings.Repeat("c", 64))
		trusted <- err
	}()
	select {
	case err := <-trusted:
		if !errors.Is(err, ErrStateBusy) {
			t.Fatalf("trust-server while the directory is held: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("trust-server waited for the held directory without end")
	}
	// A configuration command reads the enrollment under the lock too,
	// and waits as long.
	asked := make(chan error, 1)
	go func() {
		asked <- askConfig(ctx, dir, func(context.Context, workerv1.WorkerConfigClient, *workerv1.Scope) error { return nil })
	}()
	select {
	case err := <-asked:
		if !errors.Is(err, ErrStateBusy) {
			t.Fatalf("a configuration command while the directory is held: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("a configuration command waited for the held directory without end")
	}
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
	r := start(t, dir, nil)
	unlock := <-held
	defer unlock()
	time.Sleep(3 * testInterval)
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
// other. The Worker reads one, and then the other, and runs on.
func TestReplacedWhileTheWorkerReads(t *testing.T) {
	p := startPlane(t)
	dir := p.enroll()
	var fired atomic.Bool
	replaced := make(chan State, 1)
	readStateFile = func(path string) ([]byte, error) {
		raw, err := keyfile.Read(path)
		if strings.Contains(string(debug.Stack()), "worker.enrolled(") && !fired.Swap(true) {
			done := make(chan struct{})
			go func() {
				defer close(done)
				st, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile, Replace: true})
				if err != nil {
					t.Errorf("enroll --replace: %v", err)
				}
				replaced <- st
			}()
			select {
			case <-done:
			case <-time.After(300 * time.Millisecond):
			}
		}
		return raw, err
	}
	t.Cleanup(func() { readStateFile = keyfile.Read })
	r := start(t, dir, nil)
	st := <-replaced
	waitFor(t, "a stream with the enrollment that replaced the first", func() bool {
		select {
		case err := <-r.done:
			t.Fatalf("Run returned %v while an enrollment replaced the one it read; its log:\n%s", err, r.logs)
		default:
		}
		return strings.Count(r.logs.String(), `"msg":"connected"`) >= 1 && loadedState(t, dir).KeyID == st.KeyID
	})
	time.Sleep(3 * testInterval)
	r.stillRunning()
	r.stop()
}

// B-M12 of the third review: a gateway that announces one next
// certificate and then none, stream after stream, does not make the Worker
// connect again at once without end. After a few streams in a row that
// ended so before a heartbeat was answered, it waits, and says why.
func TestAnnouncementsThatComeAndGo(t *testing.T) {
	p, script := startUpdateScript(t, nil)
	other := "sha256:" + strings.Repeat("d", 64)
	script.serve = func(attempt int, stream serverStream, _ *workerv1.Hello) error {
		if err := stream.Send(ctlAck(helloSeq)); err != nil {
			return err
		}
		pins := &workerv1.GatewayPins{Current: p.pin}
		if attempt%2 == 1 {
			pins.Next = other
		}
		if err := stream.Send(&workerv1.ControlEnvelope{Seq: 2, Payload: &workerv1.ControlEnvelope_GatewayPins{GatewayPins: pins}}); err != nil {
			return err
		}
		return script.answer(stream, nil)
	}
	dir := p.enroll()
	r := start(t, dir, func(o *RunOptions) { o.MinBackoff, o.MaxBackoff = 400*time.Millisecond, 400*time.Millisecond })
	time.Sleep(2 * time.Second)
	r.stillRunning()
	r.stop()
	hellos, _, _ := script.snapshot()
	// At once four times, then every 400ms (320ms at the least): twelve
	// at the most in two seconds.
	if len(hellos) > 12 || len(hellos) < 5 {
		t.Fatalf("%d streams in two seconds", len(hellos))
	}
	if !strings.Contains(r.logs.String(), "keeps changing before the gateway answers a heartbeat") {
		t.Fatalf("the wait was not said:\n%s", r.logs)
	}
}

// A stream on which the gateway answered a heartbeat made progress: the
// count of quick reconnects starts again. Two streams that end at once,
// then one that made progress, and again: the Worker never waits.
func TestAnnouncementsAfterProgress(t *testing.T) {
	p, script := startUpdateScript(t, nil)
	other := "sha256:" + strings.Repeat("d", 64)
	script.serve = func(attempt int, stream serverStream, _ *workerv1.Hello) error {
		if err := stream.Send(ctlAck(helloSeq)); err != nil {
			return err
		}
		if attempt%3 == 0 {
			msg, err := stream.Recv()
			if err != nil {
				return nil
			}
			script.record(msg)
			if err := stream.Send(ctlAck(msg.GetSeq())); err != nil {
				return err
			}
		}
		pins := &workerv1.GatewayPins{Current: p.pin}
		if attempt%2 == 1 {
			pins.Next = other
		}
		if err := stream.Send(&workerv1.ControlEnvelope{Seq: 2, Payload: &workerv1.ControlEnvelope_GatewayPins{GatewayPins: pins}}); err != nil {
			return err
		}
		return script.answer(stream, nil)
	}
	dir := p.enroll()
	r := start(t, dir, func(o *RunOptions) { o.MinBackoff, o.MaxBackoff = time.Second, time.Second })
	time.Sleep(2 * time.Second)
	r.stillRunning()
	r.stop()
	hellos, _, _ := script.snapshot()
	// No wait of a second between them.
	if len(hellos) < 8 {
		t.Fatalf("%d streams in two seconds: the Worker waited though every third made progress\n%s", len(hellos), r.logs)
	}
	if strings.Contains(r.logs.String(), "keeps changing before the gateway answers a heartbeat") {
		t.Fatalf("a wait was said though every third stream made progress:\n%s", r.logs)
	}
}

// B-M8 of the third review: a key store that cannot decode what it holds
// for the pending key — the macOS keychain library keeps it in base64 or
// hex of its own — has lost that key. The Worker drops it, as it drops a
// damaged one, and asks with another.
func TestAKeychainThatCannotDecodeTheKey(t *testing.T) {
	for name, broken := range map[string]error{
		"base64": fmt.Errorf("keychain: %w", base64.CorruptInputError(7)),
		"hex":    fmt.Errorf("keychain: %w", hex.InvalidByteError('z')),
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
