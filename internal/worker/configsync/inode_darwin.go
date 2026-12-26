package configsync

import (
	"fmt"
	"io/fs"
	"syscall"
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
