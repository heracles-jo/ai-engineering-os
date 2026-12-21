//go:build !unix

package worker

import (
	"errors"
	"os"
)

// lockState does not lock where the lock of lock_unix.go is not to be had
// (there is no Worker build for such a system yet: ADR-013 limitation 16).
// It still tells a directory that does not exist.
func lockState(dir string, _ bool) (unlock func(), err error) {
	if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
		return nil, os.ErrNotExist
	}
	return func() {}, nil
}
