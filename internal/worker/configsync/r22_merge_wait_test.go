//go:build darwin || linux

package configsync

import (
	"testing"
	"time"
)

// A file that a merge put in its place waits the whole unsure time from there,
// and from the next merge again: it is another content than the one that was
// found before, and the file the merge took out may still be written (owner
// decision 29, item 6; Codex R9-M3 in round 17). For a while it took over the
// age of the edit it was made of. Which of the two gives way, this time or the
// 30 seconds, is with the owner (ADR-037, what waits for approval, 22).
func TestR22AMergedFileWaitsFromTheMerge(t *testing.T) {
	t.Parallel()
	text := func(first, last string) string { return first + "\n2\n3\n4\n5\n6\n" + last + "\n" }
	q := newQuietEnv(t)
	q.plane.publish(q.personal, map[string]string{"notes.md": text("1", "7")})
	q.after(time.Second)
	q.write("personal/notes.md", text("mine", "7"))
	q.after(time.Second)
	q.after(11 * time.Second)
	for i, last := range []string{"theirs", "theirs again"} {
		q.plane.publish(q.personal, map[string]string{"notes.md": text("1", last)})
		q.after(500 * time.Millisecond)
		q.holds("personal/notes.md", text("mine", last))
		q.after(11 * time.Second)
		if got := q.asked(q.personal).Pending; got != 1 {
			t.Fatalf("after merge %d, %d changes wait; want the merged file", i+1, got)
		}
	}
	q.after(time.Second)
	q.publishedLast("notes.md", text("mine", "theirs again"))
}
