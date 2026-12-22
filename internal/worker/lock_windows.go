//go:build windows

package worker

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

// LockFileEx and UnlockFileEx of kernel32, which the standard library does
// not export. kernel32 is a known DLL: Windows loads it from the system
// directory only.
var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	procLockFileEx   = kernel32.NewProc("LockFileEx")
	procUnlockFileEx = kernel32.NewProc("UnlockFileEx")
)

const lockfileExclusiveLock = 0x2

// lockState waits for the lock of the state directory dir and returns
// what releases it (see lock_unix.go). A directory cannot be locked here,
// so the lock is that of an empty file in it, worker.lock, which stays.
func lockState(dir string) (unlock func(), err error) {
	f, err := os.OpenFile(filepath.Join(dir, "worker.lock"), os.O_RDWR|os.O_CREATE, 0o600)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotEnrolled
	}
	if err != nil {
		return nil, fmt.Errorf("worker: open the lock of the state directory: %w", err)
	}
	var ol syscall.Overlapped
	if r, _, err := procLockFileEx.Call(f.Fd(), lockfileExclusiveLock, 0, 1, 0, uintptr(unsafe.Pointer(&ol))); r == 0 {
		_ = f.Close()
		return nil, fmt.Errorf("worker: lock the state directory: %w", err)
	}
	return func() {
		var ol syscall.Overlapped
		_, _, _ = procUnlockFileEx.Call(f.Fd(), 0, 1, 0, uintptr(unsafe.Pointer(&ol)))
		_ = f.Close()
	}, nil
}
