package configrepo

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
)

// atStep has do run once, when a layout comes to the step.
func atStep(t *testing.T, step string, do func(dir string)) {
	t.Helper()
	var once sync.Once
	scanStep = func(at, dir string) {
		if at == step {
			once.Do(func() { do(dir) })
		}
	}
	t.Cleanup(func() { scanStep = func(string, string) {} })
}

// TestHelperSweeper is a second server on the store, as far as it sweeps:
// once for each line it reads, or without end.
func TestHelperSweeper(t *testing.T) {
	records := os.Getenv("AEOS_TEST_SWEEP_RECORDS")
	if records == "" {
		t.Skip("run by the tests of a sweep beside a check")
	}
	p := scanPlace{dir: os.TempDir(), records: records}
	_, _ = os.Stdout.WriteString("ready\n")
	in := bufio.NewReader(os.Stdin)
	if os.Getenv("AEOS_TEST_SWEEP_FOREVER") != "" {
		go func() {
			for {
				p.sweep(context.Background())
			}
		}()
		_, _ = in.ReadString('\n')
		return
	}
	for {
		if _, err := in.ReadString('\n'); err != nil {
			return
		}
		p.sweep(context.Background())
		_, _ = os.Stdout.WriteString("swept\n")
	}
}

// secondSweeper starts that process. sweep has it sweep once and returns
// what is closed when it has.
func secondSweeper(t *testing.T, s *Store, env ...string) (sweep func() <-chan bool) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperSweeper$")
	cmd.Env = append(append(os.Environ(), "AEOS_TEST_SWEEP_RECORDS="+s.scans.records), env...)
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = in.Close(); _ = cmd.Wait() })
	out := bufio.NewReader(stdout)
	if line, err := out.ReadString('\n'); line != "ready\n" {
		t.Fatalf("the second process said %q, %v", line, err)
	}
	return func() <-chan bool {
		done := make(chan bool)
		_, _ = io.WriteString(in, "\n")
		go func() {
			if line, _ := out.ReadString('\n'); line == "swept\n" {
				close(done)
			}
		}()
		return done
	}
}

// A sweep that comes while a check makes its layout waits until the layout
// is locked, and then leaves it: the sweep of the same server and that of
// another process, at every point between the record and the lock, and at
// the later ones, where it need not wait. Before, the sweep took a layout
// that was made and not locked yet for one that was left.
func TestASweepNeverComesBetweenTheRecordAndTheLock(t *testing.T) {
	for _, who := range []string{"the same server", "another process"} {
		for _, step := range []string{"recorded", "made", "locked", "laid out", "scanned"} {
			t.Run(who+", "+step, func(t *testing.T) {
				temp := tempPlace(t)
				s, c := newStore(t), newClient(t)
				sweep := func() <-chan bool {
					done := make(chan bool)
					go func() { s.scans.sweep(context.Background()); close(done) }()
					return done
				}
				if who != "the same server" {
					sweep = secondSweeper(t, s)
				}
				c.revision(basic)
				raw := c.bundle("")
				waits := step == "recorded" || step == "made" || step == "locked"
				var swept <-chan bool
				atStep(t, step, func(dir string) {
					swept = sweep()
					if waits {
						select {
						case <-swept:
							t.Error("the sweep did not wait")
						case <-time.After(300 * time.Millisecond):
						}
					} else {
						<-swept
					}
					_, err := os.Lstat(dir)
					if made := step != "recorded"; (err == nil) != made {
						t.Errorf("the layout: %v", err)
					}
					if _, err := os.Lstat(filepath.Join(s.root, "scanner", filepath.Base(dir))); err != nil {
						t.Errorf("the record: %v", err)
					}
				})
				if _, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(raw)); err != nil {
					t.Errorf("the upload: %v", err)
				}
				if swept == nil {
					t.Fatal("the step did not come")
				}
				select {
				case <-swept:
				case <-time.After(20 * time.Second):
					t.Fatal("the sweep does not end")
				}
				nothingLeft(t, s, temp)
			})
		}
	}
}

// Files that are clean, under the names a scan reads.
func layClean(t *testing.T, dir string) {
	t.Helper()
	for _, sub := range []string{scanNeutral, scanNamed} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o777); err != nil {
			t.Error(err)
		}
		mustWrite(t, filepath.Join(dir, sub, "clean.txt"), "nothing\n")
	}
	mustWrite(t, filepath.Join(dir, "theirs"), "x")
}

// Whoever has the name of the layout when it was locked, when it is
// scanned, or when what was found is used: a revision with a secret is not
// accepted. When the directory is not the one that is held, the scan could
// not be done; and what took the name is not removed. (The other directory
// is the same user's here. linux.sh of P1-003J's evidence has another's.)
func TestALayoutWhoseNameIsAnothersIsNotUsed(t *testing.T) {
	for _, step := range []string{"made", "locked", "laid out", "scanned"} {
		for name, take := range map[string]func(t *testing.T, dir string){
			"gone": func(*testing.T, string) {},
			"another directory": func(t *testing.T, dir string) {
				if err := os.Mkdir(dir, 0o777); err != nil {
					t.Error(err)
				}
				layClean(t, dir)
			},
			"a link": func(t *testing.T, dir string) {
				other := t.TempDir()
				layClean(t, other)
				if err := os.Symlink(other, dir); err != nil {
					t.Error(err)
				}
			},
		} {
			t.Run(step+", "+name, func(t *testing.T) {
				tempPlace(t)
				inner := &fakeScanner{}
				s, c := newStoreWith(t, scannerFunc(func(dir string) ([]finding, error) {
					found, err := inner.scan(context.Background(), dir, "")
					if err != nil {
						return nil, ErrScanner // as gitleaks' own failure is
					}
					return found, nil
				})), newClient(t)
				commit := c.revision(map[string]string{"a.txt": fakeMarker + "x\n"})
				raw := c.bundle("")
				var at string
				atStep(t, step, func(dir string) {
					at = dir
					if err := os.RemoveAll(dir); err != nil {
						t.Error(err)
					}
					take(t, dir)
				})
				_, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(raw))
				if err == nil {
					t.Fatal("a secret was accepted")
				}
				if _, err := s.Staged(testKey, commit); !errors.Is(err, ErrUnknownCommit) {
					t.Fatalf("the commit waits: %v", err)
				}
				if at == "" {
					t.Fatal("the step did not come")
				}
				if step == "made" {
					return // it is locked after this, as the server's own
				}
				if !errors.Is(err, ErrScanner) || telemetry.Class(err) != telemetry.CodeScanFailed || strings.Contains(err.Error(), at) {
					t.Errorf("refused with %v", err)
				}
				if name != "gone" {
					if _, err := os.Stat(filepath.Join(at, "theirs")); err != nil {
						t.Errorf("what took the name was removed: %v", err)
					}
					if laid := listed(t, filepath.Join(at, "scan-neutral")); step == "locked" && len(laid) != 1 {
						t.Errorf("the revision was written to what took the name: %v", laid)
					}
				}
				if left := listed(t, filepath.Join(s.root, "scanner")); len(left) != 0 {
					t.Errorf("the records %v stay", left)
				}
			})
		}
	}
}

// After the last scan nothing is laid out any more that would notice it: the
// name is looked at once more before what was found counts.
func TestALayoutThatIsAnothersAfterTheLastScanIsNotUsed(t *testing.T) {
	tempPlace(t)
	s, scans, last := newStore(t), 0, 0
	scanStep = func(step, dir string) {
		if step != "scanned" {
			return
		}
		if scans++; scans == last {
			if err := os.RemoveAll(dir); err != nil {
				t.Error(err)
			}
			if err := os.Mkdir(dir, 0o777); err != nil {
				t.Error(err)
			}
			layClean(t, dir)
		}
	}
	t.Cleanup(func() { scanStep = func(string, string) {} })
	if _, err := receive(t, s, map[string]string{"a.txt": "one\n"}); err != nil || scans < 2 {
		t.Fatalf("%d scans, %v", scans, err)
	}
	scans, last = 0, scans
	commit, err := receive(t, s, map[string]string{"a.txt": "two\n"})
	if scans != last || !errors.Is(err, ErrScanner) || telemetry.Class(err) != telemetry.CodeScanFailed {
		t.Errorf("%d of %d scans: %v", scans, last, err)
	}
	if _, err := s.Staged(testKey, commit); !errors.Is(err, ErrUnknownCommit) {
		t.Errorf("the commit waits: %v", err)
	}
}

// The name must be the directory's own, not a way to it: gitleaks and the
// server would follow a link that leads elsewhere a moment later.
func TestALayoutBehindALinkIsNotIntact(t *testing.T) {
	temp := tempPlace(t)
	s := newStore(t)
	l, err := s.scans.make(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer l.remove()
	aside := filepath.Join(temp, "aside")
	if err := os.Rename(l.dir, aside); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(aside, l.dir); err != nil {
		t.Fatal(err)
	}
	if err := l.intact(); !errors.Is(err, ErrScanner) {
		t.Errorf("a link to the layout: %v", err)
	}
}

// Servers sweep without pause, this one and another process, and somebody
// takes every name that becomes free: every layout stays the check's own,
// and every upload with a secret is refused for its secret.
func TestNoSecretIsAcceptedWhateverSweeps(t *testing.T) {
	temp := tempPlace(t)
	s, c := newStore(t), newClient(t)
	secondSweeper(t, s, "AEOS_TEST_SWEEP_FOREVER=1")
	stop := make(chan bool)
	var wg sync.WaitGroup
	defer func() { close(stop); wg.Wait() }()
	loop := func(do func()) {
		wg.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
					do()
				}
			}
		})
	}
	loop(func() { s.scans.sweep(context.Background()) })
	seen := map[string]bool{}
	loop(func() {
		entries, _ := os.ReadDir(temp)
		here := map[string]bool{}
		for _, e := range entries {
			here[e.Name()], seen[e.Name()] = true, true
		}
		for name := range seen {
			if !here[name] {
				delete(seen, name)
				_ = os.MkdirAll(filepath.Join(temp, name, "scan-neutral"), 0o777)
				_ = os.MkdirAll(filepath.Join(temp, name, scanNamed), 0o777)
			}
		}
	})
	for i := range 150 {
		l, err := s.scans.make(context.Background())
		if err != nil {
			t.Fatalf("layout %d: %v", i, err)
		}
		mustWrite(t, filepath.Join(l.dir, "x"), "x")
		if err := l.intact(); err != nil {
			t.Fatalf("layout %d: %v", i, err)
		}
		l.remove()
	}
	c.revision(map[string]string{"a.txt": fakeMarker + "x\n"})
	raw := c.bundle("")
	for i := range 25 {
		if _, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(raw)); !isRejected(err) {
			t.Fatalf("upload %d: %v", i, err)
		}
	}
}

// The record is there before the directory: a server killed in between
// leaves nothing that no record tells of.
func TestTheRecordComesFirst(t *testing.T) {
	tempPlace(t)
	s := newStore(t)
	steps := []string{}
	scanStep = func(step, dir string) {
		_, record := os.Lstat(filepath.Join(s.root, "scanner", filepath.Base(dir)))
		_, there := os.Lstat(dir)
		steps = append(steps, step)
		if record != nil || (there == nil) != (step != "recorded") {
			t.Errorf("%s: the record: %v, the directory: %v", step, record, there)
		}
	}
	defer func() { scanStep = func(string, string) {} }()
	l, err := s.scans.make(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	l.remove()
	if strings.Join(steps, " ") != "recorded made locked" {
		t.Errorf("the steps were %v", steps)
	}
}

type sameBytes struct{}

func (sameBytes) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 0xab
	}
	return len(p), nil
}

// What has the name already is not used and not removed, a link included.
func TestALayoutTakesNothingThatIsThere(t *testing.T) {
	for _, kind := range []string{"a directory", "a link"} {
		t.Run(kind, func(t *testing.T) {
			temp := tempPlace(t)
			s := newStore(t)
			elsewhere := t.TempDir()
			mustWrite(t, filepath.Join(elsewhere, "theirs"), "x")
			name := filepath.Join(temp, scanDirPrefix+strings.Repeat("ab", 16))
			var err error
			if kind == "a link" {
				err = os.Symlink(elsewhere, name)
			} else if err = os.Mkdir(name, 0o700); err == nil {
				mustWrite(t, filepath.Join(name, "theirs"), "x")
			}
			if err != nil {
				t.Fatal(err)
			}
			real := rand.Reader
			rand.Reader = sameBytes{}
			l, err := s.scans.make(context.Background())
			rand.Reader = real
			if err == nil {
				t.Fatalf("took %s", l.dir)
			}
			if !errors.Is(err, ErrScanner) || !strings.Contains(err.Error(), "TMPDIR") {
				t.Errorf("refused with %v", err)
			}
			if _, err := os.Stat(filepath.Join(name, "theirs")); err != nil {
				t.Errorf("what was there is gone: %v", err)
			}
			if left := listed(t, filepath.Join(s.root, "scanner")); len(left) != 0 {
				t.Errorf("the records %v stay", left)
			}
		})
	}
}

// A layout is locked until it is gone, when its check ends and when a sweep
// removes it: another sweep never meets it half removed.
func TestALayoutIsHeldUntilItIsGone(t *testing.T) {
	temp := tempPlace(t)
	s := newStore(t)
	removals := 0
	removeScanDir = func(dir string) error {
		removals++
		if _, err := dirlock.Try(dir, scanLockFile); !errors.Is(err, dirlock.ErrBusy) {
			t.Errorf("removed without its lock: %v", err)
		}
		return os.RemoveAll(dir)
	}
	defer func() { removeScanDir = os.RemoveAll }()
	l, err := s.scans.make(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	l.remove()
	leaveLayout(t, s)
	s.scans.sweep(context.Background())
	if removals != 2 {
		t.Errorf("removed %d times", removals)
	}
	nothingLeft(t, s, temp)
}

// leaveLayout leaves what a killed server does: its locks are free and the
// directory and the record are there.
func leaveLayout(t *testing.T, s *Store) {
	t.Helper()
	l, err := s.scans.make(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(l.dir, "x"), "x")
	_ = l.root.Close()
	l.unlock()
	_ = l.held.Close()
}

// A start sweeps once.
func TestAStartSweepsOnce(t *testing.T) {
	tempPlace(t)
	s := newStore(t)
	leaveLayout(t, s)
	left := listed(t, filepath.Join(s.root, "scanner"))[0]
	tries := 0
	removeScanDir = func(dir string) error {
		if filepath.Base(dir) == left {
			tries++
			return fs.ErrPermission
		}
		return os.RemoveAll(dir)
	}
	defer func() { removeScanDir = os.RemoveAll }()
	if _, err := open(context.Background(), s.root, s.git, &fakeScanner{}); err != nil {
		t.Fatal(err)
	}
	if tries != 1 {
		t.Errorf("a start tried %d times to remove what was left", tries)
	}
}

// Layouts in use cost a sweep a moment each, and whoever makes a layout
// waits no longer than that.
func TestLayoutsInUseDoNotHoldASweepUp(t *testing.T) {
	tempPlace(t)
	s := newStore(t)
	for range 8 {
		l, err := s.scans.make(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		defer l.remove()
	}
	began := time.Now()
	s.scans.sweep(context.Background())
	if took := time.Since(began); took > 4*time.Second {
		t.Errorf("a sweep past eight layouts in use took %v", took)
	}
	if left := listed(t, filepath.Join(s.root, "scanner")); len(left) != 8 {
		t.Errorf("the records are %v", left)
	}
}

// An error of a layout says which directory could not be used and why, and
// names no path: at the start, for the operator, and in a check.
func TestAnErrorOfALayoutNamesNoPath(t *testing.T) {
	const path = "/secret-name/x"
	for _, err := range []error{
		&fs.PathError{Op: "open", Path: path, Err: syscall.EACCES},
		&os.LinkError{Op: "link", Old: path, New: path, Err: syscall.EPERM},
		errors.New("the directory " + path + " is writable by others"),
		errors.Join(errors.New(path), dirlock.ErrBusy),
	} {
		if got := scanLayout(inTemp, err); strings.Contains(got.Error(), "secret-name") || !errors.Is(got, ErrScanner) {
			t.Errorf("%v became %v", err, got)
		}
	}
	if os.Geteuid() == 0 {
		return // everything is writable to root
	}
	temp := tempPlace(t)
	s := newStore(t)
	records := filepath.Join(s.root, "scanner")
	for _, tt := range []struct {
		dir   string
		mode  fs.FileMode
		names string
	}{
		{temp, 0o500, "TMPDIR"},
		{records, 0o500, "--config-dir"},
		{records, 0o777, "--config-dir"},
	} {
		if err := os.Chmod(tt.dir, tt.mode); err != nil {
			t.Fatal(err)
		}
		_, atStart := open(context.Background(), s.root, s.git, &fakeScanner{})
		_, inCheck := s.scans.make(context.Background())
		if err := os.Chmod(tt.dir, 0o700); err != nil {
			t.Fatal(err)
		}
		for _, err := range []error{atStart, inCheck} {
			if !errors.Is(err, ErrScanner) || !strings.Contains(err.Error(), tt.names) || strings.Contains(err.Error(), tt.dir) {
				t.Errorf("mode %v: %v", tt.mode, err)
			}
		}
	}
}

// A check that is out of time while others have the records says so.
func TestWaitingForALayoutEndsWithTheCheck(t *testing.T) {
	temp := tempPlace(t)
	s := newStore(t)
	unlock, err := dirlock.Lock(context.Background(), s.scans.records, scanLockFile)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	began := time.Now()
	_, err = s.scans.make(ctx)
	if took := time.Since(began); took > ownLockWait/2 {
		t.Errorf("a check with 100ms left waited %v", took)
	}
	if !errors.Is(err, ErrScanner) || telemetry.Class(err) != telemetry.CodeScanTimeout {
		t.Errorf("ended with %v (%s)", err, telemetry.Class(err))
	}
	unlock()
	nothingLeft(t, s, temp)
}

// holdRecords holds the lock of the records, as a process does that was
// stopped in the middle, with some layouts that were left.
func holdRecords(t *testing.T, s *Store, left int) {
	t.Helper()
	for range left {
		leaveLayout(t, s)
	}
	unlock, err := dirlock.Lock(context.Background(), s.scans.records, scanLockFile)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(unlock)
}

// A start and an upload that are cancelled stop waiting for it at once.
func TestWaitingForTheRecordsEndsWithACancellation(t *testing.T) {
	tempPlace(t)
	s, c := newStore(t), newClient(t)
	c.revision(basic)
	raw := c.bundle("")
	holdRecords(t, s, 2)
	for name, do := range map[string]func(context.Context) error{
		"a start": func(ctx context.Context) error {
			_, err := open(ctx, s.root, s.git, &fakeScanner{})
			return err
		},
		"an upload": func(ctx context.Context) error {
			_, err := s.Receive(ctx, testKey, "", bytes.NewReader(raw))
			return err
		},
	} {
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(time.Second, cancel)
		began := time.Now()
		err := do(ctx)
		if took := time.Since(began); err == nil || took > ownLockWait/2 {
			t.Errorf("%s that was cancelled ended after %v with %v", name, took, err)
		}
	}
}

// A start waits once for all the records it finds, not for each.
func TestAStartWaitsOnceForTheRecords(t *testing.T) {
	tempPlace(t)
	s := newStore(t)
	holdRecords(t, s, 20)
	defer func(was time.Duration) { ownLockWait = was }(ownLockWait)
	ownLockWait = 500 * time.Millisecond
	began := time.Now()
	_, err := open(context.Background(), s.root, s.git, &fakeScanner{})
	if took := time.Since(began); !errors.Is(err, ErrScanner) || took > 8*ownLockWait {
		t.Errorf("a start past 20 records ended after %v with %v", took, err)
	}
}

// What could not be removed is left to a later sweep: once its lock is free
// another sweep may hold it.
func TestARemovalThatFailedIsNotRepeatedWithoutTheLock(t *testing.T) {
	temp := tempPlace(t)
	s := newStore(t)
	l, err := s.scans.make(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(l.dir, "x"), "x")
	tries := 0
	removeScanDir = func(dir string) error {
		tries++
		if unlock, err := dirlock.Try(dir, scanLockFile); err == nil {
			t.Error("removed by name while the lock was free for another sweep")
			unlock()
		}
		return fs.ErrPermission
	}
	l.remove()
	removeScanDir = os.RemoveAll
	if tries != 1 || len(listed(t, l.dir)) != 1 || len(listed(t, filepath.Join(s.root, "scanner"))) != 1 {
		t.Errorf("after %d tries %v is left, and the records %v", tries, listed(t, l.dir), listed(t, filepath.Join(s.root, "scanner")))
	}
	s.scans.sweep(context.Background())
	nothingLeft(t, s, temp)
}
