package configrepo

import (
	"io/fs"
	"syscall"
	"time"
)

// changeTime is when the file was last changed in any way, its mode, owner
// and name included. No tool that copies files can bring it along.
func changeTime(info fs.FileInfo) time.Time {
	return time.Unix(info.Sys().(*syscall.Stat_t).Ctimespec.Unix())
}
