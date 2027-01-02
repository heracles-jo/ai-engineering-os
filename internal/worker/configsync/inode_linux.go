package configsync

import (
	"fmt"
	"io/fs"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// inode says of a file what a write cannot leave as it was, and a read
// does: its inode number and its inode change time. Not the link count,
// nor the access time.
func inode(info fs.FileInfo) string {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return ""
	}
	return fmt.Sprintf(" %d %d.%d", st.Ino, st.Ctim.Sec, st.Ctim.Nsec)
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
	return time.Unix(st.Ctim.Unix())
}

// clockStep is by how much the time of a file may be behind the clock when it is given: the kernel has one for it that goes
// by steps, of ten milliseconds at most by how it is built. (Measured in a virtual machine: up to 6.4 ms, with a kernel
// whose steps are of one.)
const clockStep = 10 * time.Millisecond

// writtenSinceMade says that the file at path, which info is of, was last written after it was made, by the times it has.
// No, where the file system says not when it was made.
func writtenSinceMade(path string, info fs.FileInfo) (bool, error) {
	born, err := bornOf(unix.AT_FDCWD, path, nil)
	return born != "" && dateIsOfAnother(textOf(info.ModTime(), 0), born), err
}

// dateIsOfAnother says that a file last written at the one time and made at the other was not dated by this Worker, which
// sets a date of before the making (ledger.surveyed). Both in one step of the clock of the file system is the same: a copy
// has that.
func dateIsOfAnother(written, made string) bool { return !sooner(written, made) }
