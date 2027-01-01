package configsync

import (
	"fmt"
	"io/fs"
	"syscall"
	"time"
)

// inode says of a file what a write cannot leave as it was, and a read
// does: its inode number and its inode change time. Not the link count,
// nor the access time.
func inode(info fs.FileInfo) string {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return ""
	}
	return fmt.Sprintf(" %d %d.%d", st.Ino, st.Ctimespec.Sec, st.Ctimespec.Nsec)
}

// fileID says which file info is: its device and inode number.
func fileID(info fs.FileInfo) string {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return ""
	}
	return fmt.Sprintf("%d:%d", st.Dev, st.Ino)
}

// touched is when anything of the file info tells of was last changed, its
// name included: the inode change time, which no program can set.
func touched(info fs.FileInfo) time.Time {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return time.Time{}
	}
	return time.Unix(st.Ctimespec.Unix())
}

// writtenSinceMade says that the file that info is of was last written after it was made, by the times it has. (Here a
// time of writing that a program sets to before that moves the time of making back with it: they are the same then.)
func writtenSinceMade(_ string, info fs.FileInfo) (bool, error) {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && info.ModTime().After(time.Unix(st.Birthtimespec.Unix())), nil
}
