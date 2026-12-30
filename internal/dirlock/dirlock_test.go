package dirlock

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// One holder at a time; waiting ends with the context, and the lock is
// taken as soon as it is released.
func TestLock(t *testing.T) {
	dir := t.TempDir()
	unlock, err := Lock(context.Background(), dir, "x.lock")
	if err != nil {
		t.Fatal(err)
	}
	// The clock is read before the deadline is set: what was waited is
	// at least the context's time, however the test is scheduled (the
	// fourth review's B timing table).
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if _, err := Lock(ctx, dir, "x.lock"); !errors.Is(err, ErrBusy) {
		t.Fatalf("a second holder: %v", err)
	}
	if waited := time.Since(start); waited < 200*time.Millisecond || waited > 5*time.Second {
		t.Fatalf("waited %v for a context of 200ms", waited)
	}

	got := make(chan error, 1)
	go func() {
		u, err := Lock(context.Background(), dir, "x.lock")
		if err == nil {
			u()
		}
		got <- err
	}()
	select {
	case err := <-got:
		t.Fatalf("taken while held: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	unlock()
	select {
	case err := <-got:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("not taken once released")
	}

	if _, err := Lock(context.Background(), filepath.Join(dir, "none"), "x.lock"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a directory that does not exist: %v", err)
	}
}

// The lock is of the directory Dir names, which is the one the files
// filepath.Join names in it are in: "d/link/.." is d, whatever link points
// to, for the lock as for the files (the fourth review's B-M5, A-N14).
func TestLockIsOfTheDirectoryAsSpelled(t *testing.T) {
	base := t.TempDir()
	d, e := filepath.Join(base, "d"), filepath.Join(base, "e")
	for _, dir := range []string{d, filepath.Join(e, "sub")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(e, "sub"), filepath.Join(d, "alias")); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	spelled := filepath.Join(d, "alias") + string(filepath.Separator) + ".."
	if got := Dir(spelled); got != d {
		t.Fatalf("Dir(%q) = %q, want %q", spelled, got, d)
	}
	unlock, err := Lock(context.Background(), spelled, "x.lock")
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	t.Chdir(base)
	for _, same := range []string{d, d + string(filepath.Separator), "d", filepath.Join("d", ".", "x", "..")} {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		_, err := Lock(ctx, same, "x.lock")
		cancel()
		if !errors.Is(err, ErrBusy) {
			t.Errorf("%q, the same directory: %v", same, err)
		}
	}
	// Where the link points is another directory, with a lock of its own.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	other, err := Lock(ctx, e, "x.lock")
	if err != nil {
		t.Fatalf("where the link points: %v", err)
	}
	other()
}

// A lock that is free when the context has ended already is not taken
// (the fourth review's B-L12): the caller stopped waiting.
func TestLockAfterTheContextEnded(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Lock(ctx, dir, "x.lock"); !errors.Is(err, ErrBusy) {
		t.Fatalf("a free lock with an ended context: %v", err)
	}
	unlock, err := Lock(context.Background(), dir, "x.lock")
	if err != nil {
		t.Fatalf("left held: %v", err)
	}
	unlock()
}

// What is spelled as the directory and is a file is refused at once, not
// waited for.
func TestLockRefusesAFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := Lock(ctx, file, "x.lock"); err == nil || errors.Is(err, ErrBusy) {
		t.Fatalf("a file: %v", err)
	}
}

// The lock of an open directory is that of the directory, and the directory
// stays the caller's: held or not, it is open afterwards.
func TestLockOpen(t *testing.T) {
	dir := t.TempDir()
	d, err := os.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d.Close() }()
	for range 2 {
		unlock, err := Lock(context.Background(), dir, "x.lock")
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		if _, err := LockOpen(ctx, d, "x.lock"); !errors.Is(err, ErrBusy) {
			t.Fatalf("a second holder: %v", err)
		}
		cancel()
		unlock()
		if unlock, err = LockOpen(context.Background(), d, "x.lock"); err != nil {
			t.Fatal(err)
		}
		ctx, cancel = context.WithTimeout(context.Background(), 50*time.Millisecond)
		if _, err := Lock(ctx, dir, "x.lock"); !errors.Is(err, ErrBusy) {
			t.Fatalf("taken while the open directory is locked: %v", err)
		}
		cancel()
		unlock()
	}
	if _, err := d.Stat(); err != nil {
		t.Fatalf("the caller's directory was closed: %v", err)
	}
}

// Try waits for nobody, and what it took is free after.
func TestTry(t *testing.T) {
	dir := t.TempDir()
	unlock, err := Try(dir, "x.lock")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Try(dir, "x.lock"); !errors.Is(err, ErrBusy) {
		t.Errorf("a held lock: %v", err)
	}
	unlock()
	if unlock, err = Try(dir, "x.lock"); err != nil {
		t.Fatalf("a free one: %v", err)
	}
	unlock()
	if _, err := Try(filepath.Join(dir, "none"), "x.lock"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("no directory: %v", err)
	}
}
