//go:build unix && !darwin && !linux

package configsync

import "golang.org/x/sys/unix"

// renameAt: this system has no exchange and no rename that replaces
// nothing (errNoSwap): the Worker places as it did before, with a warning
// (ADR-037 A 5, the limit owner decision 27 accepted).
func renameAt(fromDir int, from string, toDir int, to string, how renameHow) error {
	if how != plain {
		return errNoSwap
	}
	if err := unix.Renameat(fromDir, from, toDir, to); err != nil {
		return pathErr(err)
	}
	return nil
}
