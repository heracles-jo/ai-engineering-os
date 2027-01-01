//go:build !darwin && !linux

package configsync

import (
	"io/fs"
	"time"
)

// inode is nothing where the Worker is not built and tested to read it:
// there a glance sees sizes, modes and modification times only, and a
// write that keeps all three is seen by the look at the interval.
func inode(fs.FileInfo) string { return "" }

// fileID is nothing there too: every change is taken as one that may still
// be being written (ADR-037 C).
func fileID(fs.FileInfo) string { return "" }

// touched is not known there.
func touched(fs.FileInfo) time.Time { return time.Time{} }

// clockStep is not known there: as the longest that is.
const clockStep = 10 * time.Millisecond

// writtenSinceMade is not known there.
func writtenSinceMade(string, fs.FileInfo) (bool, error) { return false, nil }
