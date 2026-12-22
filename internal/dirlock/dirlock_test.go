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
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := Lock(ctx, dir, "x.lock"); !errors.Is(err, ErrBusy) {
		t.Fatalf("a second holder: %v", err)
	}
	if waited := time.Since(start); waited < 150*time.Millisecond || waited > 5*time.Second {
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
