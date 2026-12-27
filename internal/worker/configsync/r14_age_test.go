//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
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
	} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			q := newQuietEnv(t)
			name := "notes.md"
			if how == "by a plan, under the name the file had" {
				if !caseBlind(t) {
					t.Skip("names one case apart are two files here")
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

// Each function that reads a file of the scope tells what it read, once
// (tree.saw): what becomes of the reading afterwards has no part in it. One
// that could not be read whole is told as what no change is.
func TestR14EveryReaderTellsWhatItRead(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := errors.Join(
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
	tr := tree{root: root, unsynced: true, saw: func(_ tree, p, found string, _ fileStamp) { told = append(told, p+" "+found) }}
	a := "a.md " + sha256Hex([]byte("A\n"))
	for _, c := range []struct {
		name string
		read func() error
		want string
	}{
		{"measure", func() error { _, _, err := tr.measure("a.md"); return err }, a},
		{"readStamped", func() error { _, _, _, err := tr.readStamped("a.md"); return err }, a},
		{"pin", func() error {
			h, err := tr.pin("a.md")
			if err == nil {
				h.close()
			}
			return err
		}, a},
		{"readStamped, not whole", func() error {
			if _, _, _, err := tr.readStamped("large"); !errors.Is(err, errChanging) {
				return fmt.Errorf("read: %v", err)
			}
			return nil
		}, "large " + unsafe},
	} {
		told = nil
		if err := c.read(); err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
		if len(told) != 1 || told[0] != c.want {
			t.Errorf("%s told %v, want %s", c.name, told, c.want)
		}
	}
}
