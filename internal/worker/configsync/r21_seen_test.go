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

// Class 4 of the search after round 16: places that see a file as another, or
// see it gone, and keep that to themselves. In each history half a file is
// found, seen otherwise by the Worker 8 s later, and is the same half with the
// same modification time before anything reads it again. It did not stay, and
// waits its whole time anew.
func TestR21WhatAnythingSawOfAFileIsNotForgotten(t *testing.T) {
	t.Parallel()
	const half, done = "1\n2\n3\n4\nhalf\n", "1\n2\n3\n4\ndone\n"
	const base = "1\n2\n3\n4\n5\n"
	type history struct {
		*quietEnv
		name, path string
		at         os.FileInfo
		aside      string
		// did says that the Worker came by where it saw the file otherwise.
		did bool
	}
	away := func(t *testing.T, h *history) {
		if err := os.Rename(h.path, h.aside); err != nil {
			t.Error(err)
		}
	}
	back := func(t *testing.T, h *history) {
		writeInPlace(t, h.aside, done)
		putBack(t, h.aside, half, h.at)
		if err := os.Rename(h.aside, h.path); err != nil {
			t.Error(err)
		}
		h.did = true
	}
	merging := map[string]string{"notes.md": "one\n2\n3\n4\n5\n", "u.md": "u\n", "z.md": "z\n"}
	for _, c := range []struct {
		how, name string
		look      func(t *testing.T, h *history)
	}{
		{"a look that fails after it found the name gone", "notes.md", func(t *testing.T, h *history) {
			away(t, h)
			h.syncer.observe = func(call, p string) error {
				if call == "lstat" && p == "z.md" && !h.did {
					back(t, h)
					return syscall.EIO
				}
				return nil
			}
			_ = h.once()
		}},
		{"a merge that finds the file gone", "notes.md", func(t *testing.T, h *history) {
			h.plane.publish(h.personal, merging)
			gone := false
			h.syncer.fault = func(step, p string) error {
				if step == "spell" && p == "u.md" && !gone {
					gone = true
					away(t, h)
				}
				return nil
			}
			h.syncer.observe = func(call, p string) error {
				if gone && !h.did && p == h.name {
					back(t, h)
				}
				return nil
			}
			_ = h.once()
			h.plane.publish(h.personal, map[string]string{"notes.md": base, "z.md": "z\n"})
		}},
		{"a last look before a move", "notes.md", func(t *testing.T, h *history) {
			h.plane.publish(h.personal, merging)
			written := false
			h.syncer.fault = func(step, p string) error {
				if step == "exchange" && p == h.name && !written {
					written = true
					putBack(t, h.path, done+"more\n", h.at)
				}
				return nil
			}
			h.syncer.observe = func(call, p string) error {
				// The next reading; the last look itself asks "stat" alone.
				if written && !h.did && call == "lstat" && p == h.name {
					if fileHolds(t, h.path) != done+"more\n" {
						t.Error("the file written since was moved: the test does not run what it names")
					}
					h.did = true
					putBack(t, h.path, half, h.at)
				}
				return nil
			}
			_ = h.once()
			h.plane.publish(h.personal, map[string]string{"notes.md": base, "z.md": "z\n"})
		}},
		{"a plan of a name that differs in case", "n.md", func(t *testing.T, h *history) {
			putBack(t, h.path, done+"more\n", h.at)
			h.plane.publish(h.personal, map[string]string{"notes.md": base, "N.md": "N\n", "u.md": "u\n", "z.md": "z\n"})
			h.syncer.fault = func(step, p string) error {
				if step == "spell" && p == "u.md" && !h.did {
					h.did = true
					putBack(t, h.path, half, h.at)
					return errors.New("the disk said no")
				}
				return nil
			}
			_ = h.once()
			h.plane.publish(h.personal, map[string]string{"notes.md": base, "z.md": "z\n"})
		}},
		{"the reading after a glance", "notes.md", func(t *testing.T, h *history) {
			if err := os.Chmod(h.path, 0o600); err != nil {
				t.Fatal(err)
			}
			g := h.syncer.glance()
			later := h.at.ModTime().Add(time.Second)
			if err := os.Chtimes(h.path, later, later); err != nil {
				t.Fatal(err)
			}
			h.syncer.observed(g, g.ownChanges(h.was))
			h.was = g
			putBack(t, h.path, half, h.at)
			h.did = true
		}},
	} {
		t.Run(c.how, func(t *testing.T) {
			t.Parallel()
			q := newQuietEnv(t)
			q.plane.publish(q.personal, map[string]string{"notes.md": base, "z.md": "z\n"})
			q.after(time.Second)
			h := &history{quietEnv: q, name: c.name, path: q.path("personal/" + c.name), aside: filepath.Join(t.TempDir(), "aside")}
			writeInPlace(t, h.path, half)
			var err error
			if h.at, err = os.Stat(h.path); err != nil {
				t.Fatal(err)
			}
			q.after(time.Second) // 0 s: the half is found
			q.after(7 * time.Second)
			q.c.pass(time.Second)
			c.look(t, h) // 8 s
			q.syncer.fault, q.syncer.observe = nil, nil
			if !h.did {
				t.Fatal("the Worker did not come by: the test does not run what it names")
			}
			sent := func() (n int) {
				for i := range q.plane.published {
					if q.plane.sentFiles(t, i)[c.name] == half {
						n++
					}
				}
				return n
			}
			if sent() != 0 || fileHolds(t, h.path) != half {
				t.Fatalf("published %d times by now, and the file holds %q: the test does not run what it names", sent(), fileHolds(t, h.path))
			}
			q.c.pass(4500 * time.Millisecond) // 12.5 s
			q.glance()
			_ = q.once()
			if sent() != 0 {
				t.Fatal("the half was published 4.5 s after it was written again")
			}
			for range 4 {
				q.c.pass(defaultTiming.unsure)
				q.glance()
				_ = q.once()
			}
			if sent() != 1 {
				t.Fatalf("the half, there for its whole time, was published %d times, want once", sent())
			}
		})
	}
}
