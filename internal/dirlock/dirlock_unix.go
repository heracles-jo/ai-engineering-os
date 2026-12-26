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
type lock struct {
	f *os.File
	// theirs: the caller opened f and closes it.
	theirs bool
}

func open(dir, _ string) (*lock, error) {
	// Without waiting: what is spelled as the directory may be a pipe no
	// one writes to, whose opening would wait for a writer before the
	// lock could be tried (the fourth review's B-L11).
	f, err := os.OpenFile(dir, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, fmt.Errorf("dirlock: open the directory: %w", err)
	}
	if info, err := f.Stat(); err != nil || !info.IsDir() {
		_ = f.Close()
		return nil, fmt.Errorf("dirlock: %s is not a directory", dir)
	}
	return &lock{f: f}, nil
}

func of(d *os.File, _ string) (*lock, error) {
	return &lock{f: d, theirs: true}, nil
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

func (l *lock) close() {
	if !l.theirs {
		_ = l.f.Close()
	}
}

func (l *lock) release() {
	_ = syscall.Flock(int(l.f.Fd()), syscall.LOCK_UN)
	l.close()
}
