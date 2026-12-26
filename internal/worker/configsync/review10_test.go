//go:build darwin || linux

package configsync

import (
	"os"
	"testing"
	"time"
)

// Codex round 10, R9-M3 (the stale reading): a glance reads "half" in a
// draft. The draft is written whole ("done") with its modification time
// set back, so its size and time are what the glance read it with; it is
// moved into place; and there "half" is written again through a new
// handle, the time set back once more. A glance's reading holds only for
// the stamp it was taken with, the inode change time included: the draft
// that was written is read again, what a look reads in place is not what
// it held before its move, and the file did not arrive whole. (Before,
// the reading was kept for the file's size and modification time, the
// glances took "half" for what the draft held all along, and it was
// published after the quiet time of a file that arrived whole.)
func TestR10AGlancesReadingHoldsOnlyForTheStampItWasTakenWith(t *testing.T) {
	t.Parallel()
	for _, between := range []string{"glances only", "a look before the move"} {
		t.Run(between, func(t *testing.T) {
			t.Parallel()
			q := newQuietEnv(t)
			draft, notes := q.path("personal/draft.md"), q.path("personal/notes.md")
			writeInPlace(t, draft, "half")
			info, err := os.Stat(draft)
			if err != nil {
				t.Fatal(err)
			}
			q.glance()
			writeInPlace(t, draft, "done")
			if err := os.Chtimes(draft, info.ModTime(), info.ModTime()); err != nil {
				t.Fatal(err)
			}
			q.glance()
			if between != "glances only" {
				q.mustOnce()
			}
			if err := os.Rename(draft, notes); err != nil {
				t.Fatal(err)
			}
			writeInPlace(t, notes, "half")
			if err := os.Chtimes(notes, info.ModTime(), info.ModTime()); err != nil {
				t.Fatal(err)
			}
			if now, err := os.Stat(notes); err != nil || now.Size() != info.Size() || !now.ModTime().Equal(info.ModTime()) || !os.SameFile(now, info) {
				t.Fatalf("the file is not the draft with its size and time: the test does not run what it names (%v)", err)
			}
			q.glance()
			q.mustOnce() // the content is found in place
			if a := q.syncer.ages[q.personal.ID]["notes.md"]; a.whole {
				t.Fatalf("a file written after its move is taken as one that arrived whole: %+v", a)
			}
			for i := range 11 {
				q.after(time.Second)
				for k := range q.plane.published {
					if got := q.plane.sentFiles(t, k)["notes.md"]; got != "" {
						t.Fatalf("notes.md published as %q %d s after it was found", got, i+1)
					}
				}
			}
		})
	}
}
