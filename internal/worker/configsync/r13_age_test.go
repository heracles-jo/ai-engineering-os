//go:build darwin || linux

package configsync

import (
	"errors"
	"os"
	"testing"
	"time"
)

// Codex R9-M3 in round 13: what the Worker reads of a file counts for its
// age, also when something else is read there later in the same look. Half
// a file is found and read again; its writer writes the whole of it, which
// the Worker reads, and the same half once more, the modification time set
// back, before the look reads the file again. The half did not stay: it
// waits its whole time anew. The whole is read by the survey before a file
// that was never put here is written, or by the plan of a revision that
// came in, applied or not.
func TestR13WhateverALookReadCountsForTheAge(t *testing.T) {
	t.Parallel()
	for _, read := range []string{"the first survey of two", "the plan of a revision", "the plan of a revision that is not applied"} {
		t.Run(read, func(t *testing.T) {
			t.Parallel()
			q := newQuietEnv(t)
			notes := q.path("personal/notes.md")
			next := map[string]string{"notes.md": "v1\n", "d/u.md": "u\n"}
			if read == "the first survey of two" {
				// Something is in the way of d/u.md, which waits.
				q.write("personal/d", "in the way\n")
				q.plane.publish(q.personal, next)
				q.after(time.Second)
				if !q.ledger(q.personal).Unplaced["d/u.md"] {
					t.Fatal("d/u.md does not wait: the test does not run what it names")
				}
			}
			writeInPlace(t, notes, "half\n")
			at, err := os.Stat(notes)
			if err != nil {
				t.Fatal(err)
			}
			q.after(time.Second) // 0 s: the half is found
			q.after(8 * time.Second)
			if read == "the first survey of two" {
				q.remove("personal/d")
			} else {
				q.plane.publish(q.personal, next)
			}
			putBack(t, notes, "done\n", at)
			again := false
			q.syncer.fault = func(step, p string) error {
				if step != "place" || p != "d/u.md" || again {
					return nil
				}
				again = true
				putBack(t, notes, "half\n", at)
				if read == "the plan of a revision that is not applied" {
					return errors.New("the disk said no")
				}
				return nil
			}
			_ = q.once()
			q.syncer.fault = nil
			if !again {
				t.Fatal("d/u.md was not come to: the test does not run what it names")
			}
			sent := func() (n int) {
				for i := range q.plane.published {
					if q.plane.sentFiles(t, i)["notes.md"] == "half\n" {
						n++
					}
				}
				return n
			}
			q.after(4 * time.Second) // 12 s
			if sent() != 0 {
				t.Fatal("the half was published 4 s after it was written again")
			}
			q.after(defaultTiming.unsure)
			q.after(defaultTiming.unsure)
			if sent() != 1 {
				t.Fatalf("the half, there for its whole time, was published %d times, want once", sent())
			}
		})
	}
}

// A file given another spelling of its name keeps its age while revisions
// come in: a plan that finds it under the name it has now did not find
// something else at the one it had.
func TestR13ARenameToAnotherSpellingKeepsItsAge(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	if err := os.Rename(q.path("personal/notes.md"), q.path("personal/Notes.md")); err != nil {
		t.Fatal(err)
	}
	q.after(time.Second) // 0 s: found
	q.after(8 * time.Second)
	q.plane.publish(q.personal, map[string]string{"notes.md": "v1\n", "u.md": "u\n"})
	q.after(3 * time.Second)
	q.after(2 * time.Second) // 13 s
	if len(q.plane.published) != 1 {
		t.Fatalf("%d publications 13 s after the rename, want one", len(q.plane.published))
	}
	files := q.plane.sentFiles(t, 0)
	if _, old := files["notes.md"]; old || files["Notes.md"] != "v1\n" {
		t.Fatalf("published %v", files)
	}
}

// While a revision comes in at every look, so that a plan and a survey
// read the directory each time, a save goes out all the same, well within
// the 30 s a save has to the other PC.
func TestR13ASaveGoesOutWhileRevisionsComeIn(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	q.write("personal/notes.md", "mine\n")
	for n, since := 0, time.Duration(0); ; n++ {
		q.plane.publish(q.personal, map[string]string{"notes.md": "v1\n", "u.md": string(rune('a'+n)) + "\n"})
		q.after(4 * time.Second)
		if len(q.plane.published) > 0 {
			if got := q.plane.sentFiles(t, 0)["notes.md"]; got != "mine\n" {
				t.Fatalf("published %q", got)
			}
			return
		}
		if since += 4 * time.Second; since > 20*time.Second {
			t.Fatalf("not published %s after the save", since)
		}
	}
}
