//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// Codex R9-M3 in round 14: half a file is found and read again; its writer
// writes the whole of it, which the Worker reads, and the same half once
// more, the modification time set back. The half did not stay, whatever
// becomes of the plan, the merge or the look that read the whole, and
// under whichever spelling of its name it was read: it waits its whole time
// anew. So does one that a plan found with the same content and another
// time.
func TestR14NoReadingIsForgotten(t *testing.T) {
	t.Parallel()
	for _, how := range []string{
		"by a plan that fails after it",
		"by a plan, under the name the file had",
		"by the reading before a merge",
		"its time alone, by a plan",
		"by a plan, at another name of the same file",
	} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			q := newQuietEnv(t)
			name := "notes.md"
			if how == "by a plan, under the name the file had" {
				if !caseBlind(t) {
					t.Skip("the plan reads the name the file had, and nothing is there: nobody reads the file meanwhile")
				}
				if err := os.Rename(q.path("personal/notes.md"), q.path("personal/Notes.md")); err != nil {
					t.Fatal(err)
				}
				name = "Notes.md"
			}
			notes := q.path("personal/" + name)
			half, done := "half\n", "done\n"
			if how == "by the reading before a merge" {
				// What the other PC changed is here as well: the merge
				// has nothing to write, and leaves the file as it is.
				q.plane.publish(q.personal, map[string]string{"notes.md": "1\n2\n3\n4\n5\n"})
				q.after(time.Second)
				half, done = "one\n2\n3\n4\nhalf\n", "one\n2\n3\n4\ndone\n"
			}
			writeInPlace(t, notes, half)
			at, err := os.Stat(notes)
			if err != nil {
				t.Fatal(err)
			}
			q.after(time.Second) // 0 s: the half is found
			q.after(8 * time.Second)
			next := map[string]string{"notes.md": "v1\n", "u.md": "u\n"}
			step, p := "spell", "u.md"
			whole := func() { putBack(t, notes, done, at) }
			switch how {
			case "by the reading before a merge":
				next["notes.md"] = "one\n2\n3\n4\n5\n"
				step, p = "merge", "notes.md"
			case "its time alone, by a plan":
				later := at.ModTime().Add(time.Second)
				if err := os.Chtimes(notes, later, later); err != nil {
					t.Fatal(err)
				}
			case "by a plan, at another name of the same file":
				// (Codex R9-M3 in round 15.) A hard link, that the
				// revision has a file for: it is read as any path of it.
				if err := os.Link(notes, q.path("personal/a.md")); err != nil {
					t.Fatal(err)
				}
				next["a.md"], p = "a\n", "a.md"
				whole()
			default:
				whole()
			}
			q.plane.publish(q.personal, next)
			read := false
			q.syncer.fault = func(s, at2 string) error {
				if how == "by the reading before a merge" && s == "spell" && at2 == "u.md" && !read {
					whole()
				}
				if s != step || at2 != p || read {
					return nil
				}
				read = true
				putBack(t, notes, half, at)
				if how == "by a plan that fails after it" {
					return errors.New("the disk said no")
				}
				return nil
			}
			_ = q.once()
			q.syncer.fault = nil
			if !read {
				t.Fatal("the file was not read between: the test does not run what it names")
			}
			sent := func() (n int) {
				for i := range q.plane.published {
					if q.plane.sentFiles(t, i)[name] == half {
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
			if how == "by a plan, at another name of the same file" {
				// The other name is in conflict now, so nothing of the file goes out
				// before its user says so of both (besides).
				if !q.ledger(q.personal).marks(name) {
					t.Fatalf("%s does not wait with its other name: %v", name, q.unsynced())
				}
				for p, mine := range map[string]bool{"a.md": false, name: true} {
					if err := Resolve(t.Context(), q.stateDir, p, mine); err != nil {
						t.Fatal(err)
					}
				}
			}
			for range 3 {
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

// failing is read with a tree whose every look at a file it holds open
// fails; that read does not say so is an error.
func failing(tr tree, read func(tree) error) func() error {
	tr.observe = func(call, _ string) error {
		if call == "stat" {
			return syscall.EIO
		}
		return nil
	}
	return func() error {
		if err := read(tr); !errors.Is(err, syscall.EIO) {
			return fmt.Errorf("read: %v", err)
		}
		return nil
	}
}

// Each function that looks at a path of the scope, or reads one, tells what it
// saw (tree.saw): what becomes of it afterwards has no part in it. What could
// not be read whole, or looked at, is told as what no change is.
func TestR14EveryReaderTellsWhatItRead(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := errors.Join(
		os.Mkdir(filepath.Join(dir, "d"), 0o755),
		os.Symlink("a.md", filepath.Join(dir, "link")),
		os.WriteFile(filepath.Join(dir, "a.md"), []byte("A\n"), 0o644),
		os.WriteFile(filepath.Join(dir, "large"), make([]byte, configspec.MaxFileBytes+2), 0o644)); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	var told []string
	stamps := map[string]bool{}
	tr := tree{root: root, unsynced: true, saw: func(_ tree, p, found string, stamp fileStamp) {
		told = append(told, p+" "+found)
		if p == "a.md" && stamp.id != "" {
			stamps[stamp.written] = true
		}
	}}
	a, seen := "a.md "+sha256Hex([]byte("A\n")), "a.md there"
	none := func(err error) error {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	lstat := func(p string) func() error {
		return func() error { _, err := tr.lstat(p); return none(err) }
	}
	entry := func(p string) func() error {
		return func() error { _, err := tr.entry(p); return none(err) }
	}
	for _, c := range []struct {
		name string
		read func() error
		want []string
	}{
		{"lstat", lstat("a.md"), []string{seen}},
		{"lstat of nothing", lstat("none"), []string{"none " + absent}},
		{"lstat of a directory", lstat("d"), []string{"d directory"}},
		{"lstat of a link", lstat("link"), []string{"link " + unsafe}},
		{"entry", entry("a.md"), []string{seen}},
		{"entry of nothing", entry("none"), []string{"none " + absent}},
		{"entry below nothing", entry("none/a.md"), []string{"none/a.md " + absent}},
		{"entry of a directory", entry("d"), []string{"d directory"}},
		{"entry of a link", entry("link"), []string{"link " + unsafe}},
		{"entry, and it is gone when its time is asked", func() error {
			bornOther.Store(dir, func(string) (string, error) { return "", syscall.ENOENT })
			defer bornOther.Delete(dir)
			if _, err := tr.entry("a.md"); !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("entry: %v", err)
			}
			return nil
		}, []string{seen, "a.md " + absent}},
		{"open of nothing", func() error { _, err := tr.open("none"); return none(err) }, []string{"none " + absent}},
		{"pin of nothing", func() error { _, err := tr.pin("none"); return err }, []string{"none " + absent, "none " + absent}},
		{"measure", func() error { _, _, err := tr.measure("a.md"); return err }, []string{seen, seen, seen, a}},
		{"readStamped", func() error { _, _, _, err := tr.readStamped("a.md"); return err }, []string{seen, seen, a}},
		{"pin", func() error {
			h, err := tr.pin("a.md")
			if err == nil {
				h.close()
			}
			return err
		}, []string{seen, seen, a}},
		{"readStamped, not whole", func() error {
			if _, _, _, err := tr.readStamped("large"); !errors.Is(err, errChanging) {
				return fmt.Errorf("read: %v", err)
			}
			return nil
		}, []string{"large there", "large there", "large " + unsafe}},
		// Codex R9-M3 in round 15: what was read is told though the last
		// look at the file fails, as something no change is.
		{"measure, and a look that fails after it", failing(tr, func(tr tree) error { _, _, err := tr.measure("a.md"); return err }), []string{seen, "a.md " + unsafe, "a.md " + unsafe}},
		{"readStamped, and a look that fails after it", failing(tr, func(tr tree) error { _, _, _, err := tr.readStamped("a.md"); return err }), []string{"a.md " + unsafe, "a.md " + unsafe}},
		{"pin, and a look that fails after it", failing(tr, func(tr tree) error { _, err := tr.pin("a.md"); return err }), []string{"a.md " + unsafe, "a.md " + unsafe}},
	} {
		told = nil
		if err := c.read(); err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
		if !slices.Equal(told, c.want) {
			t.Errorf("%s told %v, want %v", c.name, told, c.want)
		}
	}
	if len(stamps) != 1 {
		t.Errorf("one file nobody wrote was told with the stamps %v", slices.Collect(maps.Keys(stamps)))
	}
}

// What is seen ends the ages it speaks against, and no other (Syncer.saw): of
// the path itself, and of every file below a name that is no directory. A
// directory at the name of a removed file leaves the removal what it is.
func TestR21WhatIsSeenEndsWhatItSpeaksAgainst(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/gone", "there under this very name\n")
	root, err := os.OpenRoot(e.path("personal"))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	was, now := writtenStamp("1:1", 2, 3), writtenStamp("1:1", 2, 4)
	all := []string{"d/sub/x.md", "gone", "gone/x.md", "n.md"}
	for _, c := range []struct {
		p, found string
		stamp    fileStamp
		left     []string
	}{
		{"n.md", there, was, all},
		{"n.md", "sum", was, all},
		{"n.md", there, now, []string{"d/sub/x.md", "gone", "gone/x.md"}},
		{"n.md", "other", was, []string{"d/sub/x.md", "gone", "gone/x.md"}},
		{"n.md", absent, fileStamp{}, []string{"d/sub/x.md", "gone", "gone/x.md"}},
		{"n.md", directory, fileStamp{}, []string{"d/sub/x.md", "gone", "gone/x.md"}},
		{"n.md", unsafe, fileStamp{}, []string{"d/sub/x.md", "gone", "gone/x.md"}},
		{"d", directory, fileStamp{}, all},
		{"d", absent, fileStamp{}, []string{"gone", "gone/x.md", "n.md"}},
		{"d", unsafe, fileStamp{}, []string{"gone", "gone/x.md", "n.md"}},
		{"d/sub", there, now, []string{"gone", "gone/x.md", "n.md"}},
		{"d/su", absent, fileStamp{}, all},
		{"gone", absent, fileStamp{}, []string{"d/sub/x.md", "gone", "n.md"}},
		{"gone", directory, fileStamp{}, all},
		{"gone", unsafe, fileStamp{}, []string{"d/sub/x.md", "n.md"}},
		{"gone", there, now, []string{"d/sub/x.md", "n.md"}},
	} {
		// "gone" is removed; the others are files.
		ages := map[string]pathAge{"gone": {digest: absent}}
		for _, p := range all {
			if p != "gone" {
				ages[p] = pathAge{digest: "sum", stamp: was}
			}
		}
		// (One name each: no other name of a file is asked for.)
		for p, a := range ages {
			if p != c.p && p != "gone" {
				a.stamp = writtenStamp(p, 2, 3)
				ages[p] = a
			}
		}
		e.syncer.ages[e.personal.ID] = ages
		delete(e.syncer.folded, e.personal.ID)
		e.syncer.saw(e.syncer.tree(e.personal.ID, root), e.personal.ID, c.p, c.found, c.stamp)
		if left := slices.Sorted(maps.Keys(ages)); !slices.Equal(left, c.left) {
			t.Errorf("%s seen as %s %s: the ages left are %v, want %v", c.p, c.found, c.stamp.written, left, c.left)
		}
	}
}
