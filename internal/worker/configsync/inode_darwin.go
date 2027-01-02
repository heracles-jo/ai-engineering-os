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

// clockStep is by how much the time of a file may be behind the clock when it is given: not at all here. (APFS, 20,000
// files: each had a time of between the clock before it was made and the clock after.)
const clockStep time.Duration = 0

// writtenSinceMade says that the file that info is of was last written after it was made, by the times it has. No, where
// the file system says not when it was made.
func writtenSinceMade(_ string, info fs.FileInfo) (bool, error) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Birthtimespec == (syscall.Timespec{}) {
		return false, nil
	}
	return dateIsOfAnother(textOf(info.ModTime(), 0), textOf(time.Unix(st.Birthtimespec.Unix()), 0)), nil
}

// dateIsOfAnother says that a file last written at the one time and made at the other was not dated by this Worker. Here a
// time of writing that is set to before the making moves that back with it, so this Worker's own record has both the same
// (ledger.surveyed). So has a copy made and written in one step of the clock of the file system, and that is believed:
// nothing tells the two apart.
func dateIsOfAnother(written, made string) bool { return sooner(made, written) }
