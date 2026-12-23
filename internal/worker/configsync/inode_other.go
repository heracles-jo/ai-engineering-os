//go:build !darwin && !linux

package configsync

import "io/fs"

// inode is nothing where the Worker is not built and tested to read it:
// there a glance sees sizes, modes and modification times only, and a
// write that keeps all three is seen by the look at the interval.
func inode(fs.FileInfo) string { return "" }
