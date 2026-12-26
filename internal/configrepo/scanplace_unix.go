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
