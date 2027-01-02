//go:build darwin || linux

package configsync

import (
	"fmt"
	"maps"
	"testing"
	"time"
)

// A file that a merge put in its place waits the whole unsure time from there,
// and from the next merge again: it is another content than the one that was
// found before, and the file the merge took out may still be written (owner
// decision 29, item 6; Codex R9-M3 in round 17). For a while it took over the
// age of the edit it was made of. The owner has not approved that, and accepts
// that the 30 seconds do not hold here (decision 32).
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

// Where several PCs go on changing one file, its merges and its wait begin
// again and again, and the owner accepts that it takes more than 30 seconds
// (decision 32). Only that file, and only while it goes on: what is saved,
// made and removed beside it here goes out in its own time, what the other PC
// does to another file is here at the next look, and once the editing ends the
// file goes out after one wait, also where the Worker was started again.
func TestR22OnlyTheFileBothPCsChangeWaits(t *testing.T) {
	t.Parallel()
	text := func(mine, theirs string) string { return mine + "\n2\n3\n4\n5\n6\n" + theirs + "\n" }
	const every = 5 // seconds from one revision of the other PC to its next
	for _, here := range []string{"changed here once", "changed here all the while"} {
		for _, end := range []string{"goes on running", "is started again"} {
			t.Run(here+"/the Worker "+end, func(t *testing.T) {
				t.Parallel()
				q := newQuietEnv(t)
				head := map[string]string{"notes.md": text("1", "7"), "old.md": "o\n", "gone.md": "g\n", "theirs.md": "0\n"}
				q.plane.publish(q.personal, head)
				q.after(time.Second)
				q.after(time.Second)

				sent, at := 0, map[string]int{} // when each was first in what went out
				look := func(second int) {
					t.Helper()
					q.after(time.Second)
					for ; sent < len(q.plane.published); sent++ {
						head = q.plane.sentFiles(t, sent)
						_, there := head["gone.md"]
						for p, out := range map[string]bool{
							"old.md": head["old.md"] == "saved\n", "new.md": head["new.md"] == "n\n", "gone.md": !there,
							"notes.md": head["notes.md"][:2] != "1\n",
						} {
							if _, before := at[p]; out && !before {
								at[p] = second
							}
						}
					}
				}
				mine, theirs := "1", "7"
				for second := range 90 {
					if second == 0 || here == "changed here all the while" && second%every == 2 {
						mine = fmt.Sprintf("mine at %d", second)
						q.write("personal/notes.md", text(mine, theirs))
					}
					if second%every == 0 {
						theirs = fmt.Sprintf("theirs at %d", second)
						next := maps.Clone(head)
						next["notes.md"], next["theirs.md"] = text("1", theirs), theirs+"\n"
						q.plane.publish(q.personal, next)
						head = next
					}
					switch second {
					case 20:
						q.write("personal/old.md", "saved\n")
						q.write("personal/new.md", "n\n")
					case 50:
						q.remove("personal/gone.md")
					}
					look(second)
					q.holds("personal/notes.md", text(mine, theirs))
					q.holds("personal/theirs.md", theirs+"\n")
				}
				if s, there := at["notes.md"]; there {
					t.Fatalf("notes.md went out %d s on, while the other PC still changed it: this test is of a file that waits", s)
				}
				// A ripe change waits for others as long as ADR-037 C 6 has it.
				for p, limit := range map[string]int{"old.md": 20 + 14, "new.md": 20 + 14, "gone.md": 50 + 4} {
					if s, there := at[p]; !there || s > limit+1 {
						t.Errorf("%s went out %d s on (%v), want %d: notes.md held it up", p, s, there, limit)
					}
				}

				if end == "is started again" {
					q.restart()
					s := q.syncer
					s.now, s.confirmAge, s.unsureAge = q.c.now, defaultTiming.quiet, defaultTiming.unsure
					s.groupWait = time.Duration(defaultTiming.deferMost) * defaultTiming.quiet
				}
				for second := 90; second < 104; second++ {
					look(second)
				}
				if s, there := at["notes.md"]; !there {
					t.Fatal("notes.md did not go out within 14 s of the last change")
				} else if head["notes.md"] != text(mine, theirs) {
					t.Fatalf("notes.md went out %d s on as %q", s, head["notes.md"])
				}
				q.clean(q.personal, "at the end")
				if got := q.asked(q.personal).Pending; got != 0 {
					t.Fatalf("%d changes still wait", got)
				}
			})
		}
	}
}
