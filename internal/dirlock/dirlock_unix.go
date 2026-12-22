//go:build unix

package dirlock

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// The lock of the directory itself (flock), so that it leaves no file
// behind. It goes with the process that holds it.
type lock struct{ f *os.File }

func open(dir, _ string) (*lock, error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, fmt.Errorf("dirlock: open the directory: %w", err)
	}
	return &lock{f}, nil
}

func (l *lock) try() (bool, error) {
	for {
		err := syscall.Flock(int(l.f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		switch {
		case err == nil:
			return true, nil
		case errors.Is(err, syscall.EINTR):
			continue
		case errors.Is(err, syscall.EWOULDBLOCK):
			return false, nil
		default:
			return false, fmt.Errorf("dirlock: lock the directory: %w", err)
		}
	}
}

func (l *lock) close() { _ = l.f.Close() }

func (l *lock) release() {
	_ = syscall.Flock(int(l.f.Fd()), syscall.LOCK_UN)
	_ = l.f.Close()
}
