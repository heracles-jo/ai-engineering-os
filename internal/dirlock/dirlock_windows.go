//go:build windows

package dirlock

import (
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

const (
	lockfileFailImmediately = 0x1
	lockfileExclusiveLock   = 0x2
	errorLockViolation      = syscall.Errno(33)
)

// A directory cannot be locked here: the lock is that of an empty file in
// it, which stays.
type lock struct{ f *os.File }

func open(dir, file string) (*lock, error) {
	if info, err := os.Stat(dir); err != nil {
		return nil, fmt.Errorf("dirlock: open the directory: %w", err)
	} else if !info.IsDir() {
		return nil, fmt.Errorf("dirlock: %s is not a directory", dir)
	}
	f, err := os.OpenFile(filepath.Join(dir, file), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("dirlock: open the lock file: %w", err)
	}
	return &lock{f}, nil
}

func of(d *os.File, file string) (*lock, error) { return open(d.Name(), file) }

func (l *lock) try() (bool, error) {
	var ol syscall.Overlapped
	r, _, err := procLockFileEx.Call(l.f.Fd(), lockfileExclusiveLock|lockfileFailImmediately, 0, 1, 0, uintptr(unsafe.Pointer(&ol)))
	if r != 0 {
		return true, nil
	}
	if err == errorLockViolation {
		return false, nil
	}
	return false, fmt.Errorf("dirlock: lock the directory: %w", err)
}

func (l *lock) close() { _ = l.f.Close() }

func (l *lock) release() {
	var ol syscall.Overlapped
	_, _, _ = procUnlockFileEx.Call(l.f.Fd(), 0, 1, 0, uintptr(unsafe.Pointer(&ol)))
	_ = l.f.Close()
}
