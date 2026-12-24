package configsync

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// renameAt is renameatx_np: RENAME_SWAP exchanges the two names in one
// step, RENAME_EXCL replaces nothing (ADR-037 A 1, 3). A file system that
// does either not (ENOTSUP, EINVAL, ENOSYS), or a move across devices, is
// errNoSwap: the Worker places as it did before, with a warning.
func renameAt(fromDir int, from string, toDir int, to string, how renameHow) error {
	var flags uint32
	switch how {
	case exchange:
		flags = unix.RENAME_SWAP
	case noReplace:
		flags = unix.RENAME_EXCL
	}
	return renameErr(unix.RenameatxNp(fromDir, from, toDir, to, flags), how)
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

// flushAll makes what was written to files durable: each is pushed to the
// drive (fsync), and then the drive's cache is flushed once for all of
// them (F_FULLFSYNC), which is what fsync alone does not do on macOS.
func (t tree) flushAll(files []*os.File) error {
	if len(files) == 0 {
		return nil
	}
	for _, f := range files {
		if err := unix.Fsync(int(f.Fd())); err != nil {
			return err
		}
	}
	_, err := unix.FcntlInt(files[0].Fd(), unix.F_FULLFSYNC, 0)
	return err
}
