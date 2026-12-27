package configsync

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// What is gone since the directory above it was listed ends no look. A
// program that makes and removes files and directories of its own in the
// scope would else have the look fail again and again.
func TestR21WhatGoesWhileItIsListedEndsNoLook(t *testing.T) {
	t.Parallel()
	h := newQuietEnv(t)
	h.write("personal/n.md", "new\n")
	for i := range 4 {
		// Somebody else's, of a moment: there when the walk lists the names,
		// and gone when it comes to this one, after n.md.
		h.write("personal/t/x.md", "x\n")
		h.syncer.observe = func(_, p string) error {
			if p == "n.md" {
				if err := os.RemoveAll(h.path("personal/t")); err != nil {
					t.Error(err) // and not returned: the walk would take it for its own
				}
			}
			return nil
		}
		h.c.pass(5 * time.Second)
		if err := h.once(); err != nil {
			t.Errorf("look %d failed: %v", i, err)
		}
		if _, err := os.Lstat(h.path("personal/t")); err == nil {
			t.Fatal("the test does not run what it names")
		}
	}

	// A file, between the look at its name and the opening.
	root, err := os.OpenRoot(h.path("personal"))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	h.write("personal/t.md", "t\n")
	tr := tree{root: root, unsynced: true, saw: func(tree, string, string, fileStamp) { _ = os.Remove(h.path("personal/t.md")) }}
	if now, err := tr.look("t.md"); now != absent || err != nil {
		t.Errorf("a file that goes before it is opened is %q, %v", now, err)
	}

	h.wantSent("n.md", "new\n") // in 20 s
}

// What the walk did not find is not gone by that: a word of the record ends,
// and a file is removed, by the look at its very name that follows, and a
// removal goes out only after a second look, as any does. So a directory that
// is away for the moment the walk comes to it, as when a program puts another
// in its place by renaming, loses nothing. (One that is still away when its
// name is looked at is gone, and a held name in it ends, as it does for any
// file that is moved away and back: BL-296.)
func TestR21WhatIsAwayWhileItIsListedKeepsItsWord(t *testing.T) {
	t.Parallel()
	for _, what := range []string{"held, and cannot be listed", "a held file in it", "a file of the revision in it"} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			revision, held := map[string]string{"a.md": "a\n", "z.md": "z\n"}, []string(nil)
			switch d := e.path("personal/d"); what {
			case "held, and cannot be listed":
				if os.Geteuid() == 0 {
					t.Skip("root lists everything")
				}
				e.write("personal/d/i.md", "mine\n")
				if err := os.Chmod(d, 0); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _, _ = os.Chmod(d, 0o755), os.Chmod(e.path("personal/.away"), 0o755) })
				held = []string{"d"}
			case "a held file in it":
				e.write("personal/d/i.md", "mine\n")
				held = []string{"d/i.md"}
			default:
				revision["d/a.md"] = "agreed\n"
			}
			e.plane.publish(e.personal, revision)
			e.looks(3)

			// Away from the look at a.md, which the walk comes to before d, to
			// the first look at a name of d or in it. z.md it comes to after d.
			at, away := e.path("personal/d"), e.path("personal/.away")
			walked := 0
			closed := what == "held, and cannot be listed"
			move := func(from, to string) {
				t.Helper()
				// Not every system renames a directory that is closed to its
				// owner: it is open for the moment. And what goes wrong here
				// is the test's: returned to the walk, "permission denied" is
				// a file that cannot be read, and the look goes on.
				if closed {
					if err := os.Chmod(from, 0o755); err != nil {
						t.Error(err)
					}
				}
				if err := os.Rename(from, to); err != nil {
					t.Error(err)
				}
				if closed {
					if err := os.Chmod(to, 0); err != nil {
						t.Error(err)
					}
				}
			}
			e.syncer.observe = func(_, p string) error {
				_, err := os.Lstat(away)
				switch gone := err == nil; {
				case p == "a.md" && !gone:
					move(at, away)
				case p == "z.md" && gone:
					walked++
				case (p == "d" || strings.HasPrefix(p, "d/")) && gone:
					move(away, at)
				}
				return nil
			}
			for range 4 {
				e.mustOnce()
			}
			if walked < 4 {
				t.Fatalf("d was away in %d of 4 walks: the test does not run what it names", walked)
			}
			e.syncer.observe = nil
			if _, err := os.Lstat(away); err == nil {
				move(away, at)
			}
			for range 2 {
				var now []string
				for p := range e.ledger(e.personal).Held {
					now = append(now, p)
				}
				if slices.Sort(now); !slices.Equal(now, held) {
					t.Errorf("held is %v, want %v", now, held)
				}
				e.nothingPublished()
				e.looks(2)
			}
		})
	}
}
