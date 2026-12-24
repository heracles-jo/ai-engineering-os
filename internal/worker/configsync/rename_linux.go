package configsync

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// renameAt is renameat2: RENAME_EXCHANGE exchanges the two names in one
// step, RENAME_NOREPLACE replaces nothing (ADR-037 A 1, 3). A file system
// that does either not (EINVAL, ENOTSUP, ENOSYS), or a move across
// devices, is errNoSwap: the Worker places as it did before, with a
// warning.
func renameAt(fromDir int, from string, toDir int, to string, how renameHow) error {
	var flags uint
	switch how {
	case exchange:
		flags = unix.RENAME_EXCHANGE
	case noReplace:
		flags = unix.RENAME_NOREPLACE
	}
	return renameErr(unix.Renameat2(fromDir, from, toDir, to, flags), how)
}

func renameErr(err error, how renameHow) error {
	switch {
	case err == nil:
		return nil
	case how != plain && (errors.Is(err, unix.ENOTSUP) || errors.Is(err, unix.EOPNOTSUPP) || errors.Is(err, unix.EINVAL) ||
		errors.Is(err, unix.ENOSYS) || errors.Is(err, unix.EXDEV)):
		return errNoSwap
	}
	return pathErr(err)
}

// flushAll makes what was written to files durable: each is synced
// (fsync), several at a time, so that the file system can commit them
// together.
func (t tree) flushAll(files []*os.File) error { return syncEach(files, 16) }
