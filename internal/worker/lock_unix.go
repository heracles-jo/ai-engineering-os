//go:build unix

package worker

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// lockState takes the lock of the state directory dir, without waiting:
// exclusive for a command that changes worker.json or the credentials it
// names, shared for one that reads them. The lock is the operating
// system's lock of the directory itself, so it leaves no file behind and
// goes with the process however the process ends. A directory that does
// not exist is os.ErrNotExist.
func lockState(dir string, exclusive bool) (unlock func(), err error) {
	f, err := os.Open(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, os.ErrNotExist
		}
		return nil, fmt.Errorf("worker: open the state directory to lock it: %w", err)
	}
	how := syscall.LOCK_SH
	if exclusive {
		how = syscall.LOCK_EX
	}
	if err := syscall.Flock(int(f.Fd()), how|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrStateBusy
		}
		return nil, fmt.Errorf("worker: lock the state directory: %w", err)
	}
	return func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		_ = f.Close()
	}, nil
}
