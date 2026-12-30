//go:build !darwin && !linux

package configrepo

import (
	"io/fs"
	"time"
)

// changeTime is the time of the last write where the server is not built and
// tested to read the other.
func changeTime(info fs.FileInfo) time.Time { return info.ModTime() }
