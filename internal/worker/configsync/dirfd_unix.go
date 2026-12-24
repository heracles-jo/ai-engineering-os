//go:build unix

package configsync

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// handles: the directory of a scope is changed through directory handles
// opened one name at a time without following a link (ADR-037 A 2). A
// directory on the way that was replaced by a link or a file since it was
// looked at stops the operation (errUnsafePath): it does not lead it to
// another directory, inside the scope or out of it.

// dirAt opens the directory dir of the scope ("." for the top) and
// returns its handle.
func (t tree) dirAt(dir string) (int, error) {
	top, err := t.root.Open(".")
	if err != nil {
		return -1, err
	}
	fd, err := unix.Dup(int(top.Fd()))
	top.Close()
	if err != nil {
		return -1, err
	}
	unix.CloseOnExec(fd)
	if dir == "." || dir == "" {
		return fd, nil
	}
	for _, name := range strings.Split(dir, "/") {
		next, err := unix.Openat(fd, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
		unix.Close(fd)
		if err != nil {
			return -1, pathErr(err)
		}
		fd = next
	}
	return fd, nil
}

// pathErr says what an error of a directory on the way is: a link or a
// file where a directory was is errUnsafePath; missing stays missing.
func pathErr(err error) error {
	switch {
	case errors.Is(err, unix.ELOOP), errors.Is(err, unix.ENOTDIR), errors.Is(err, unix.EMLINK):
		// (FreeBSD says EMLINK for a link that O_NOFOLLOW meets.)
		return errUnsafePath
	}
	return err
}

// renameOS moves from to to, both paths of the scope, as how says.
func (t tree) renameOS(from, to string, how renameHow) error {
	fromDir, err := t.dirAt(path.Dir(from))
	if err != nil {
		return err
	}
	defer unix.Close(fromDir)
	toDir, err := t.dirAt(path.Dir(to))
	if err != nil {
		return err
	}
	defer unix.Close(toDir)
	return renameAt(fromDir, path.Base(from), toDir, path.Base(to), how)
}

// link makes to a hard link to the file from, both paths of the scope; it
// replaces nothing. The fault seam is asked first with at, the path the
// link is for.
func (t tree) link(from, to, at string) error {
	if err := t.check("link", at); err != nil {
		return err
	}
	fromDir, err := t.dirAt(path.Dir(from))
	if err != nil {
		return err
	}
	defer unix.Close(fromDir)
	toDir, err := t.dirAt(path.Dir(to))
	if err != nil {
		return err
	}
	defer unix.Close(toDir)
	err = unix.Linkat(fromDir, path.Base(from), toDir, path.Base(to), 0)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, unix.ENOTSUP), errors.Is(err, unix.EOPNOTSUPP), errors.Is(err, unix.ENOSYS):
		return &os.LinkError{Op: "link", Old: from, New: to, Err: errors.ErrUnsupported}
	}
	return &os.LinkError{Op: "link", Old: from, New: to, Err: err}
}

// removeFile removes the file name of the scope: never a directory.
func (t tree) removeFile(name string) error {
	dir, err := t.dirAt(path.Dir(name))
	if err != nil {
		return err
	}
	defer unix.Close(dir)
	if err := unix.Unlinkat(dir, path.Base(name), 0); err != nil {
		return &os.PathError{Op: "remove", Path: name, Err: err}
	}
	return nil
}

// removeDir removes the directory name of the scope when it is empty:
// never a file, or a link (ADR-037 A 2).
func (t tree) removeDir(name string) error {
	dir, err := t.dirAt(path.Dir(name))
	if err != nil {
		return err
	}
	defer unix.Close(dir)
	if err := unix.Unlinkat(dir, path.Base(name), unix.AT_REMOVEDIR); err != nil {
		return &os.PathError{Op: "remove", Path: name, Err: err}
	}
	return nil
}

// makeDirs makes the directory dir of the scope and those on its way that
// are not there. One that is there as a link or a file is errUnsafePath.
func (t tree) makeDirs(dir string) error {
	if dir == "." || dir == "" {
		return nil
	}
	fd, err := t.dirAt(".")
	if err != nil {
		return err
	}
	for _, name := range strings.Split(dir, "/") {
		err := unix.Mkdirat(fd, name, 0o755)
		if err != nil && !errors.Is(err, unix.EEXIST) {
			unix.Close(fd)
			return pathErr(err)
		}
		next, err := unix.Openat(fd, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
		unix.Close(fd)
		if err != nil {
			return pathErr(err)
		}
		fd = next
	}
	unix.Close(fd)
	return nil
}

// identity says which file is at name of the scope (its device and inode),
// not following a link: "" and fs.ErrNotExist where nothing is.
func (t tree) identity(name string) (string, error) {
	dir, err := t.dirAt(path.Dir(name))
	if err != nil {
		return "", err
	}
	defer unix.Close(dir)
	var st unix.Stat_t
	if err := unix.Fstatat(dir, path.Base(name), &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		if errors.Is(err, unix.ENOENT) {
			return "", fs.ErrNotExist
		}
		return "", pathErr(err)
	}
	return strconv.FormatUint(uint64(st.Dev), 10) + ":" + strconv.FormatUint(uint64(st.Ino), 10), nil
}

// openFile opens the file name of the scope to read, not following a
// link at it or on its way.
func (t tree) openFile(name string) (*os.File, error) {
	dir, err := t.dirAt(path.Dir(name))
	if err != nil {
		return nil, err
	}
	defer unix.Close(dir)
	fd, err := unix.Openat(dir, path.Base(name), unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, pathErr(&os.PathError{Op: "open", Path: name, Err: err})
	}
	return os.NewFile(uintptr(fd), name), nil
}

// identityOf says which file f is, as identity does.
func identityOf(f *os.File) (string, error) {
	var st unix.Stat_t
	if err := unix.Fstat(int(f.Fd()), &st); err != nil {
		return "", err
	}
	return strconv.FormatUint(uint64(st.Dev), 10) + ":" + strconv.FormatUint(uint64(st.Ino), 10), nil
}
