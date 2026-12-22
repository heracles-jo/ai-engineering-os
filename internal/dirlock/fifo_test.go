//go:build unix

package dirlock

import (
	"context"
	"errors"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// A pipe no one writes to, spelled as the directory, is refused: opening
// it does not wait for a writer before the lock is tried (the fourth
// review's B-L11).
func TestLockRefusesAPipe(t *testing.T) {
	fifo := filepath.Join(t.TempDir(), "fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skipf("no pipe here: %v", err)
	}
	got := make(chan error, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		_, err := Lock(ctx, fifo, "x.lock")
		got <- err
	}()
	select {
	case err := <-got:
		if err == nil || errors.Is(err, ErrBusy) {
			t.Fatalf("a pipe: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("opening a pipe waited for a writer")
	}
}
