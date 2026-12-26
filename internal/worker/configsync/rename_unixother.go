//go:build unix && !darwin && !linux

package configsync

import "os"

// renameAt: this system has no exchange and no rename that replaces
// nothing the Worker knows of (errNoSwap): every scope is refused here
// (tree.probe; owner decision 29, item 4), and nothing is moved.
func renameAt(int, string, int, string, renameHow) error { return errNoSwap }

// flushAll makes what was written to files durable, one by one.
func (t tree) flushAll(files []*os.File) error { return syncEach(files, 1) }
