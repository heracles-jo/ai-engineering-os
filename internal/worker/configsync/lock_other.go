//go:build !unix

package configsync

import "errors"

// ErrBusy says another process is following with the same state directory.
var ErrBusy = errors.New("configsync: another Worker process is following with this state directory")

// lockDir does nothing where the lock of lock_unix.go is not to be had:
// there, one Worker process for a state directory is the user's to keep.
func lockDir(string) (unlock func(), err error) { return func() {}, nil }
