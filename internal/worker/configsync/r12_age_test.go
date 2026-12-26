//go:build darwin || linux

package configsync

import (
	"os"
	"strings"
	"testing"
	"time"
)

// Codex R9-M3 in round 12: half a file is found and read again; its writer
// writes the whole of it and the same half once more. What the Worker saw
// of that is only that the file was written: a glance finds another
// modification time, or a look that fails in the end reads the whole. The
// writer sets the modification time back after. The half did not stay: it
// waits its whole time anew.
func TestR12AFileSeenToBeWrittenBeginsItsAgeAnew(t *testing.T) {
	t.Parallel()
	for _, seen := range []string{"a glance sees the time of the second half", "a glance sees another file with the half", "a look that fails reads the whole"} {
		t.Run(seen, func(t *testing.T) {
			t.Parallel()
			q := newQuietEnv(t)
			notes := q.path("personal/notes.md")
			writeInPlace(t, notes, "half\n")
			at, err := os.Stat(notes)
			if err != nil {
				t.Fatal(err)
			}
			q.after(time.Second) // 0 s: the half is found
			q.after(8 * time.Second)
			switch seen {
			case "a glance sees the time of the second half":
				writeInPlace(t, notes, "done\n")
				writeInPlace(t, notes, "half\n")
				if err := os.Chtimes(notes, at.ModTime().Add(time.Second), at.ModTime().Add(time.Second)); err != nil {
					t.Fatal(err)
				}
				q.glance()
			case "a glance sees another file with the half":
				aside := q.path("personal/.aside")
				if err := os.Rename(notes, aside); err != nil {
					t.Fatal(err)
				}
				putBack(t, notes, "half\n", at)
				q.glance()
				if err := os.Rename(aside, notes); err != nil {
					t.Fatal(err)
				}
			default:
				putBack(t, notes, "done\n", at)
				// A path the record names that no file system can look at
				// ends the look after everything was read.
				long := strings.Repeat("n", 300)
				q.editRecord(q.personal, func(m map[string]any) { m["held"] = map[string]any{long: true} })
				if err := q.once(); err == nil {
					t.Fatal("the look did not fail")
				}
				q.editRecord(q.personal, func(m map[string]any) { delete(m, "held") })
			}
			putBack(t, notes, "half\n", at)
			q.after(4 * time.Second) // 12 s
			if n := len(q.plane.published); n != 0 {
				t.Fatalf("the half was published %d s after it was written again", 4)
			}
			q.after(defaultTiming.unsure)
			q.after(defaultTiming.unsure)
			q.wantSent("notes.md", "half\n")
		})
	}
}
