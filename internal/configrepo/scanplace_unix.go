//go:build unix

package configrepo

import (
	"io/fs"
	"os"
	"syscall"
)

// lockIsAFile: the lock of a layout is that of the directory itself, and
// its removal needs no second step (dirlock).
const lockIsAFile = false

// namesAreSafe says nobody but root and the server's user can rename or
// remove what the server's user makes in the directory: it is owned by one
// of the two, and is writable by its owner only or sticky.
func namesAreSafe(info fs.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || (st.Uid != 0 && int(st.Uid) != os.Geteuid()) {
		return false
	}
	return info.Mode().Perm()&0o022 == 0 || info.Mode()&fs.ModeSticky != 0
}

// openDir opens the directory of that name to hold it. It follows no link
// and waits for nothing, and what is no directory is refused before it is
// opened.
func openDir(name string) (*os.File, error) {
	return os.OpenFile(name, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
}

func isOwn(info fs.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Geteuid()
}

// writable gives the directory of that name the mode the store makes its own
// with, when it may not be written to: macOS 15 renames none such, wherever it
// is to go. It asks and changes what it opened, follows no link, and
// touches nothing of another user. When it cannot, the rename fails.
func writable(name string) {
	dir, err := openDir(name)
	if err != nil {
		return
	}
	defer func() { _ = dir.Close() }()
	if info, err := dir.Stat(); err == nil && info.IsDir() && isOwn(info) && info.Mode().Perm()&0o200 == 0 {
		_ = dir.Chmod(0o700)
	}
}
