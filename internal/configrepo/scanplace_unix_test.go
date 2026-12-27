//go:build unix

package configrepo

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"
	"testing"
	"time"
)

type ownedInfo struct {
	mode fs.FileMode
	uid  uint32
}

func (o ownedInfo) Name() string       { return "tmp" }
func (o ownedInfo) Size() int64        { return 0 }
func (o ownedInfo) Mode() fs.FileMode  { return o.mode }
func (o ownedInfo) ModTime() time.Time { return time.Time{} }
func (o ownedInfo) IsDir() bool        { return true }
func (o ownedInfo) Sys() any           { return &syscall.Stat_t{Uid: o.uid} }

// Whose the temporary directory is counts as much as its mode: its owner
// can rename what is in it, sticky or not. And a layout of another user is
// never the server's.
func TestTheOwnerOfTheTemporaryDirectoryCounts(t *testing.T) {
	me := uint32(os.Geteuid())
	other := me + 1
	for name, tt := range map[string]struct {
		info ownedInfo
		safe bool
	}{
		"the server's":              {ownedInfo{0o700, me}, true},
		"root's, sticky":            {ownedInfo{0o777 | fs.ModeSticky, 0}, true},
		"another's":                 {ownedInfo{0o755, other}, false},
		"another's, sticky":         {ownedInfo{0o777 | fs.ModeSticky, other}, false},
		"root's, open and not held": {ownedInfo{0o777, 0}, false},
	} {
		if got := namesAreSafe(tt.info); got != tt.safe {
			t.Errorf("%s: safe %v", name, got)
		}
	}
	if !isOwn(ownedInfo{0o700, me}) || isOwn(ownedInfo{0o700, other}) {
		t.Error("isOwn does not tell the server's directories from another's")
	}
}

// After the server's directory was gone another user took its name, which
// anybody could read while it was there: what is in it is that user's. It
// takes root to make such a directory (the evidence of P1-003J has the
// command); isOwn is tested above for everybody.
func TestAStartLeavesAnotherUsersDirectory(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root, to make a directory of another user")
	}
	temp := tempPlace(t)
	s := newStore(t)
	name := scanDirPrefix + strings.Repeat("f", 32)
	dir := filepath.Join(temp, name)
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(dir, "x"), "x")
	if err := os.Chown(dir, 12345, 12345); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(s.root, "scanner", name), temp+"\n")
	s.scans.sweep(context.Background())
	if _, err := os.Lstat(filepath.Join(dir, "x")); err != nil {
		t.Errorf("a sweep removed another user's file: %v", err)
	}
	if left := listed(t, filepath.Join(s.root, "scanner")); len(left) != 0 {
		t.Errorf("the record stays: %v", left)
	}
}

// Nor is such a directory locked for a moment: it may have taken the name
// after the sweep looked at that. Needs root as well.
func TestAnotherUsersDirectoryIsNotHeld(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root, to make a directory of another user")
	}
	dir := filepath.Join(t.TempDir(), "x")
	if err := os.Mkdir(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(dir, 12345, 12345); err != nil {
		t.Fatal(err)
	}
	if _, err := hold(context.Background(), dir, ""); !errors.Is(err, errNotHeld) {
		t.Errorf("held with %v", err)
	}
	// Empty as it is, it is not removed either, though root could.
	if err := removeEmpty(dir); !errors.Is(err, errNotHeld) {
		t.Errorf("removed with %v", err)
	}
	if _, err := os.Lstat(dir); err != nil {
		t.Errorf("another user's directory is gone: %v", err)
	}
}

// A server lives long: neither a check nor a sweep leaves a descriptor open.
func TestNoDescriptorStaysOpen(t *testing.T) {
	tempPlace(t)
	s := newStore(t)
	count := func() int { return len(listed(t, "/dev/fd")) }
	// A file nobody refers to is closed by the collector, some time.
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	inUse, err := s.scans.make(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer inUse.remove()
	before := count()
	for range 40 {
		// One whose lock another has.
		ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
		if _, err := hold(ctx, inUse.dir, ""); err == nil {
			t.Fatal("held twice")
		}
		cancel()
		l, err := s.scans.make(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		l.remove()
		leaveLayout(t, s)
		s.scans.sweep(context.Background())
	}
	if after := count(); after > before+20 {
		t.Errorf("%d descriptors were open, and %d after 40 layouts and sweeps", before, after)
	}
}
