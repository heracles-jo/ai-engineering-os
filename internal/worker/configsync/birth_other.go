//go:build !darwin && !linux

package configsync

import "time"

// bornAt: no birth time is read on this system. Every scope is refused
// here (tree.probe), so nothing rests on one.
func bornAt(string) (time.Time, bool) { return time.Time{}, false }
