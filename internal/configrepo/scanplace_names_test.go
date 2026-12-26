//go:build unix

package configrepo

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
)

func mustMkfifo(t *testing.T, path string) {
	t.Helper()
	if err := syscall.Mkfifo(path, 0o666); err != nil {
		t.Fatal(err)
	}
	// Whoever waits in the opening goes on when the test ends.
	t.Cleanup(func() {
		if f, err := os.OpenFile(path, os.O_RDWR|syscall.O_NONBLOCK, 0); err == nil {
			_ = f.Close()
		}
	})
}

func mustLink(t *testing.T, to, at string) {
	t.Helper()
	if err := os.Symlink(to, at); err != nil {
		t.Fatal(err)
	}
}

// inTime fails when do has not ended after ten seconds.
func inTime(t *testing.T, what string, do func()) {
	t.Helper()
	done := make(chan bool)
	go func() { defer close(done); do() }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatalf("%s does not end", what)
	}
}

// A sweep waits for the lock of a layout whose check ends meanwhile, and
// the name is somebody's pipe when the sweep has the lock. It opened the
// name once more and stayed in that for ever, with the lock of the records:
// no check could be made again (the finding N1 of the review of 03ed7ad,
// and its test).
func TestATakenNameNeverHoldsASweepUp(t *testing.T) {
	for kind, take := range map[string]func(t *testing.T, dir string){
		"a pipe": mustMkfifo,
		"a link to a pipe": func(t *testing.T, dir string) {
			pipe := filepath.Join(t.TempDir(), "pipe")
			mustMkfifo(t, pipe)
			mustLink(t, pipe, dir)
		},
	} {
		t.Run(kind, func(t *testing.T) {
			temp := tempPlace(t)
			s := newStore(t)
			defer func(was time.Duration) { leftLockWait = was }(leftLockWait)
			leftLockWait = 20 * time.Second
			l, err := s.scans.make(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			swept := make(chan bool)
			go func() { defer close(swept); s.scans.sweep(context.Background()) }()
			inTime(t, "the wait for the sweep", func() {
				for {
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
					unlock, err := dirlock.Lock(ctx, s.scans.records, scanLockFile)
					cancel()
					if errors.Is(err, dirlock.ErrBusy) {
						return
					}
					if err == nil {
						unlock()
					}
					time.Sleep(time.Millisecond)
				}
			})
			// It has the lock of the records and comes to that of the layout.
			time.Sleep(300 * time.Millisecond)
			removeScanDir = func(dir string) error {
				err := os.RemoveAll(dir)
				take(t, dir)
				return err
			}
			l.remove()
			removeScanDir = os.RemoveAll
			inTime(t, "the sweep", func() { <-swept })
			if left := listed(t, temp); len(left) != 1 {
				t.Errorf("what took the name was removed: %v", left)
			}
			again, err := s.scans.make(context.Background())
			if err != nil {
				t.Fatalf("no check can be made after the sweep: %v", err)
			}
			again.remove()
			if left := listed(t, s.scans.records); len(left) != 0 {
				t.Errorf("the records %v stay", left)
			}
		})
	}
}

// Whatever has the name of a layout when it is opened: nothing but the
// directory itself is locked, no link is followed, and nothing waits.
func TestOnlyTheDirectoryItselfIsHeld(t *testing.T) {
	target := t.TempDir()
	for kind, take := range map[string]func(t *testing.T, dir string){
		"nothing": func(*testing.T, string) {},
		"a pipe":  mustMkfifo,
		"a link to a pipe": func(t *testing.T, dir string) {
			mustMkfifo(t, dir+"-pipe")
			mustLink(t, dir+"-pipe", dir)
		},
		"a link to a device":    func(t *testing.T, dir string) { mustLink(t, "/dev/tty", dir) },
		"a link to a directory": func(t *testing.T, dir string) { mustLink(t, target, dir) },
		"a file":                func(t *testing.T, dir string) { mustWrite(t, dir, "x") },
		"a socket": func(t *testing.T, dir string) {
			// The path of a socket is short: it is made in the directory.
			t.Chdir(filepath.Dir(dir))
			l, err := net.Listen("unix", filepath.Base(dir))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = l.Close() })
		},
	} {
		t.Run(kind, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "x")
			take(t, dir)
			inTime(t, "holding it", func() {
				l, err := hold(context.Background(), dir, "")
				if err == nil {
					t.Error("held")
					l.unlock()
					_ = l.held.Close()
				}
			})
		})
	}
}

// Were a layout gone while it is laid out and its name somebody's
// directory, nothing is written there: a pipe in it would hold the check up,
// and a link would have the server write to its own files, or make new ones
// among them.
func TestNothingIsWrittenToWhatTookTheName(t *testing.T) {
	for _, kind := range []string{"nothing", "pipes", "links", "a link to a directory"} {
		t.Run(kind, func(t *testing.T) {
			tempPlace(t)
			s, c := newStore(t), newClient(t)
			c.revision(basic)
			raw := c.bundle("")
			keys := t.TempDir()
			own := filepath.Join(keys, "own")
			mustWrite(t, own, "the server's")
			var theirs string
			take := func(layout string) {
				if err := os.RemoveAll(layout); err != nil {
					t.Error(err)
				}
				theirs = filepath.Join(layout, "scan-neutral")
				if err := os.Mkdir(layout, 0o777); err != nil {
					t.Error(err)
				}
				switch kind {
				case "nothing":
					return
				case "a link to a directory":
					mustLink(t, keys, theirs)
					return
				}
				if err := os.Mkdir(theirs, 0o777); err != nil {
					t.Error(err)
				}
				for i := range 8 {
					if at := filepath.Join(theirs, neutralName(i)); kind == "pipes" {
						mustMkfifo(t, at)
					} else {
						mustLink(t, own, at)
					}
				}
			}
			was := layScanDir
			defer func() { layScanDir = was }()
			layScanDir = func(root *os.Root, name string, mode os.FileMode) error {
				if theirs == "" {
					take(filepath.Clean(root.Name()))
				}
				return was(root, name, mode)
			}
			inTime(t, "the check", func() {
				if _, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(raw)); !errors.Is(err, ErrScanner) {
					t.Errorf("got %v, want ErrScanner", err)
				}
			})
			if raw, err := os.ReadFile(own); err != nil || string(raw) != "the server's" {
				t.Errorf("the server's own file holds %q, %v", raw, err)
			}
			if now := listed(t, filepath.Dir(theirs)); kind == "nothing" && len(now) != 0 {
				t.Errorf("made in another's directory: %v", now)
			}
			if now := listed(t, keys); len(now) != 1 {
				t.Errorf("made beside the server's own file: %v", now)
			}
		})
	}
}

// The same between the lock and the first file: what is written to is what
// is locked, or nothing.
func TestTheRootIsWhatIsHeld(t *testing.T) {
	for kind, take := range map[string]func(t *testing.T, dir string){
		"another directory": func(t *testing.T, dir string) {
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
		},
		"a link": func(t *testing.T, dir string) { mustLink(t, t.TempDir(), dir) },
		"a pipe": mustMkfifo,
	} {
		t.Run(kind, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "x")
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			l, err := hold(context.Background(), dir, "")
			if err != nil {
				t.Fatal(err)
			}
			defer l.remove()
			if err := os.Remove(dir); err != nil {
				t.Fatal(err)
			}
			take(t, dir)
			inTime(t, "opening the root", func() {
				if err := l.openRoot(); err == nil {
					t.Error("another's place would be written to")
				}
			})
		})
	}
}

// Who stopped waiting is not told that another process holds a lock that is
// free (N2 of the same review): before a layout is begun, and when it is
// made and not locked. Nothing stays then, where the lock is a file in the
// directory (Windows) that file included (N3).
func TestWhoStoppedWaitingIsToldSo(t *testing.T) {
	temp := tempPlace(t)
	s := newStore(t)
	told := func(t *testing.T, err error, want string) {
		t.Helper()
		if !errors.Is(err, ErrScanner) || strings.Contains(err.Error(), "holds its lock") || !strings.Contains(err.Error(), want) {
			t.Errorf("told %v, want %q", err, want)
		}
		nothingLeft(t, s, temp)
	}
	for name, ends := range map[string]struct {
		how  func() (context.Context, context.CancelFunc)
		want string
	}{
		"cancelled":   {func() (context.Context, context.CancelFunc) { return context.WithCancel(context.Background()) }, "cancelled"},
		"out of time": {func() (context.Context, context.CancelFunc) { return context.WithTimeout(context.Background(), 1) }, "time"},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := ends.how()
			cancel()
			_, err := open(ctx, s.root, s.git, &fakeScanner{})
			told(t, err, ends.want)
		})
	}
	t.Run("cancelled before the lock", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		atStep(t, "made", func(dir string) {
			mustWrite(t, filepath.Join(dir, scanLockFile), "")
			cancel()
		})
		_, err := s.scans.make(ctx)
		told(t, err, "cancelled")
	})
	t.Run("held", func(t *testing.T) {
		holdRecords(t, s, 0)
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()
		if _, err := s.scans.make(ctx); err == nil || !strings.Contains(err.Error(), "another process holds its lock") {
			t.Errorf("told %v of a lock that is held", err)
		}
	})
}

// Without its lock only an empty directory of the server's user goes: not
// what is in it, and not what took its name.
func TestRemoveEmptyRemovesNothingElse(t *testing.T) {
	dir := t.TempDir()
	pipe, full, empty := filepath.Join(dir, "pipe"), filepath.Join(dir, "full"), filepath.Join(dir, "empty")
	mustMkfifo(t, pipe)
	for _, d := range []string{full, empty} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
		mustWrite(t, filepath.Join(d, scanLockFile), "")
	}
	mustWrite(t, filepath.Join(full, "x"), "x")
	if removeEmpty(pipe) == nil || removeEmpty(full) == nil {
		t.Error("removed what is not an empty directory")
	}
	if err := removeEmpty(empty); err != nil {
		t.Error(err)
	}
	if left := listed(t, dir); len(left) != 2 || len(listed(t, full)) != 1 {
		t.Errorf("left: %v, and %v in the one that is not empty", left, listed(t, full))
	}
}

// What is no file among the records is not read.
func TestARecordThatIsNoFileIsNotRead(t *testing.T) {
	tempPlace(t)
	s := newStore(t)
	mustMkfifo(t, filepath.Join(s.scans.records, scanDirPrefix+strings.Repeat("0", 32)))
	inTime(t, "the sweep", func() { s.scans.sweep(context.Background()) })
}
