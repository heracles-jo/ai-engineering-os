//go:build darwin || linux

package configsync

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// Codex R9-M3 in round 16: half a file is found and found again; its writer
// writes other bytes, of the same length, and a plan looks at the name then.
// Before the plan has the file open the same half is written once more, its
// modification time set back. What was seen at the name is no less an
// observation than what is seen of the open file: the half did not stay, and
// waits its whole time anew.
func TestR20WhatWasSeenAtTheNameIsNotForgotten(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	notes := q.path("personal/notes.md")
	const half, done = "half\n", "done\n"
	writeInPlace(t, notes, half)
	at, err := os.Stat(notes)
	if err != nil {
		t.Fatal(err)
	}
	q.after(time.Second) // 0 s: the half is found
	q.after(8 * time.Second)
	q.plane.publish(q.personal, map[string]string{"notes.md": "v1\n", "u.md": "u\n"})
	writeInPlace(t, notes, done)
	later := at.ModTime().Add(time.Second)
	if err := os.Chtimes(notes, later, later); err != nil {
		t.Fatal(err)
	}
	seen := false
	q.syncer.observe = func(call, p string) error {
		// Asked right before the first look at the open file.
		if call == "stat" && p == "notes.md" && !seen {
			seen = true
			putBack(t, notes, half, at)
		}
		return nil
	}
	_ = q.once()
	q.syncer.observe = nil
	if !seen {
		t.Fatal("the file was not opened: the test does not run what it names")
	}
	sent := func() (n int) {
		for i := range q.plane.published {
			if q.plane.sentFiles(t, i)["notes.md"] == half {
				n++
			}
		}
		return n
	}
	q.c.pass(4 * time.Second) // 12 s
	q.glance()
	_ = q.once()
	if sent() != 0 {
		t.Fatal("the half was published 4 s after it was written again")
	}
	for range 3 {
		q.c.pass(defaultTiming.unsure)
		q.glance()
		_ = q.once()
	}
	if sent() != 1 {
		t.Fatalf("the half, there for its whole time, was published %d times, want once", sent())
	}
}

// A path that could not be looked at, or opened once it was seen, was not
// seen to stay either: that is told as what no change is, as a reading that
// failed is.
func TestR20ALookThatFailsIsTold(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	at := filepath.Join(dir, "a.md")
	if err := os.WriteFile(at, []byte("A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	var told []string
	tr := tree{root: root, saw: func(_ tree, p, found string, _ fileStamp) { told = append(told, p+" "+found) }}
	tr.observe = func(string, string) error { return syscall.EIO }
	if _, _, err := tr.measure("a.md"); !errors.Is(err, syscall.EIO) {
		t.Fatalf("measured: %v", err)
	}
	if len(told) != 1 || told[0] != "a.md "+unsafe {
		t.Errorf("told %q", told)
	}
}
