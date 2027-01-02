//go:build darwin || linux

package configsync

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// What another PC changed of linesR25, joined with what is written here after them.
const joinedR25 = "ONE\n2\n3\n4\n5\n6\n7\n"

// halfR25 is a PC on which a program wrote the first half of what it writes after
// linesR25, found at the time 0, with the file open still; and joins it, 3 s later,
// with a revision that changes the first line.
func halfR25(t *testing.T, fault func(step string, old *os.File)) (q *quietEnv, notes string, old *os.File) {
	t.Helper()
	q = newQuietEnv(t)
	q.plane.publish(q.personal, map[string]string{"notes.md": linesR25})
	q.after(time.Second)
	notes = q.path("personal/notes.md")
	appendTo(t, notes, "the first half")
	old, err := os.OpenFile(notes, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { old.Close() })
	q.after(time.Second)
	q.plane.publish(q.personal, map[string]string{"notes.md": joinedR25})
	if fault != nil {
		q.syncer.fault = func(step, _ string) error { fault(step, old); return nil }
	}
	q.c.pass(3 * time.Second)
	q.glance()
	_ = q.once() // refused, where fault writes into the file before the exchange
	q.syncer.fault = nil
	if fault == nil {
		q.holds("personal/notes.md", joinedR25+"the first half")
	}
	return q, notes, old
}

// The rest, written by the file's name, is written into the joined file: the half
// does not go out, however long after the merge the rest comes within the time a file
// waits, and the whole goes in its time.
func TestR25AHalfThatWasJoinedIsNotPublishedDuringThePause(t *testing.T) {
	t.Parallel()
	for _, pause := range []time.Duration{2 * time.Second, 8 * time.Second, 11 * time.Second} {
		t.Run(pause.String(), func(t *testing.T) {
			t.Parallel()
			q, notes, _ := halfR25(t, nil)
			q.after(pause)
			appendTo(t, notes, ", and the rest\n")
			q.after(time.Second)
			q.after(11 * time.Second)
			q.wantSent("notes.md")
			q.after(time.Second)
			q.wantSent("notes.md", joinedR25+"the first half, and the rest\n")
		})
	}
}

// What the program writes through the file it has open, at whatever step of the
// application that joins, does not let the half go out before the time a file waits
// after it. What it wrote before the Worker looked at that file for the last time is
// kept.
func TestR25AHalfWrittenOnAtAnyStepOfItsMergeWaits(t *testing.T) {
	t.Parallel()
	steps := map[string]bool{}
	halfR25(t, func(step string, _ *os.File) { steps[step] = true })
	if len(steps) < 8 || !steps["unlink"] {
		t.Fatalf("the steps %v: the test does not run what it names", steps)
	}
	for at := range steps {
		t.Run(at, func(t *testing.T) {
			t.Parallel()
			wrote := false
			q, notes, _ := halfR25(t, func(step string, old *os.File) {
				if step == at && !wrote {
					wrote = true
					if _, err := old.WriteString(", and more"); err != nil {
						t.Error(err)
					}
				}
			})
			if !wrote {
				t.Fatal("nothing was written: the test does not run what it names")
			}
			q.after(11 * time.Second)
			q.wantSent("notes.md")
			// (After that a pause as long as a file waits gets the half out, as
			// anywhere: ADR-037 C, limit 6.)
			text := fileHolds(t, notes)
			for _, holds := range everything(t, q.path("personal/"+asideDir)) {
				text += holds
			}
			t.Logf("written at %s: it is here %v", at, strings.Contains(text, ", and more"))
			if seen := map[string]bool{"commit": true, "exchange": true, "rename": true, "after": true, "unlink": true}; seen[at] && !strings.Contains(text, ", and more") {
				t.Error("the Worker looked at that file after it, and what was written is nowhere")
			}
		})
	}
}

// A limit, as it is today (ADR-037, 22 and 32; Codex R18-M1; the owner is asked): the
// program writes on, all the while, through the file it has open, which the merge took
// away. Nothing is written at the path, and the Worker does not see it: the half goes
// out once the joined file has waited its time, and what the program wrote after the
// merge is in no file. Once it saves by the file's name, that goes out as any save.
func TestALimitAHalfGoesOutWhileItsProgramWritesIntoTheFileAMergeTookAway(t *testing.T) {
	t.Parallel()
	q, notes, old := halfR25(t, nil)
	for i := range 11 {
		if _, err := fmt.Fprintf(old, ", more %d", i); err != nil {
			t.Fatal(err)
		}
		q.after(time.Second)
	}
	q.wantSent("notes.md")
	q.after(time.Second)
	q.wantSent("notes.md", joinedR25+"the first half")
	q.holds("personal/notes.md", joinedR25+"the first half")
	for p, holds := range everything(t, q.path("personal")) {
		if strings.Contains(holds, "more 1") {
			t.Errorf("%s has what was written after the merge: the limit is not what it was", p)
		}
	}
	const whole = joinedR25 + "the first half, and all the rest\n"
	saveByRename(t, notes, whole)
	q.after(time.Second)
	q.after(12 * time.Second)
	q.wantSent("notes.md", joinedR25+"the first half", whole)
}

// Two changes that do not join wait for the user; what is decided for is found by the
// look after that, and waits its whole time, however long the edit was there.
func TestR25WhatWasDecidedForWaitsItsWholeTime(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	q.plane.publish(q.personal, map[string]string{"notes.md": linesR25})
	q.after(time.Second)
	const mine = "mine\n2\n3\n4\n5\n6\n7\n"
	writeInPlace(t, q.path("personal/notes.md"), mine)
	q.after(time.Second)
	q.plane.publish(q.personal, map[string]string{"notes.md": joinedR25})
	q.after(8 * time.Second)
	q.conflicting(q.personal, "notes.md")
	q.after(20 * time.Second)
	q.wantSent("notes.md")
	if err := Resolve(context.Background(), q.stateDir, "notes.md", true); err != nil {
		t.Fatal(err)
	}
	q.after(time.Second)
	q.after(11 * time.Second)
	q.wantSent("notes.md")
	q.after(time.Second)
	q.wantSent("notes.md", mine)
}

// Two PCs change one file, each its own line, at nearly the same time: both have both
// changes in the end, and neither is asked anything. How long it takes is no matter
// here (owner decision 32), only that it ends.
func TestR25TwoPCsThatChangeOneFileHaveBothChanges(t *testing.T) {
	t.Parallel()
	const theirs, both = "1\n2\n3\n4\n5\n6\nSEVEN\n", "ONE\n2\n3\n4\n5\n6\nSEVEN\n"
	for _, apart := range []int{0, 1, 3, 5} {
		t.Run(fmt.Sprintf("%d s apart", 2*apart), func(t *testing.T) {
			t.Parallel()
			a := newQuietEnv(t)
			a.plane.publish(a.personal, map[string]string{"notes.md": linesR25})
			b := &quietEnv{env: a.peer(), c: a.c}
			b.syncer.now = a.c.now
			b.syncer.confirmAge, b.syncer.unsureAge, b.syncer.groupWait = a.syncer.confirmAge, a.syncer.unsureAge, a.syncer.groupWait
			a.after(time.Second)
			b.after(time.Second)
			writeInPlace(t, a.path("personal/notes.md"), joinedR25)
			for look := 0; ; look++ {
				if look == apart {
					if here := fileHolds(t, b.path("personal/notes.md")); here != linesR25 {
						t.Fatalf("the other PC has %q already", here)
					}
					writeInPlace(t, b.path("personal/notes.md"), theirs)
				}
				a.after(2 * time.Second)
				b.after(0)
				if fileHolds(t, a.path("personal/notes.md")) == both && fileHolds(t, b.path("personal/notes.md")) == both {
					break
				}
				if look == 30 {
					t.Fatalf("a minute on the PCs hold %q and %q", fileHolds(t, a.path("personal/notes.md")), fileHolds(t, b.path("personal/notes.md")))
				}
			}
			for _, e := range []*env{a.env, b.env} {
				if l := e.ledger(e.personal); len(l.Conflicts)+len(l.Uncertain)+len(l.Held) != 0 {
					t.Errorf("in conflict %v, uncertain %v, held %v", l.Conflicts, l.Uncertain, l.Held)
				}
			}
		})
	}
}

// A file that is saved here at every look, between the reading and the exchange, while
// revisions of the same file come: no revision is put over a save nobody read, each
// look says so, and the newest one is there once the saving ends. (The test of the
// interval, TestAnApplicationThatFailsIsTriedAtTheInterval, saves another file.)
func TestR25AFileThatIsSavedAtEveryLookIsReplacedOnceThatEnds(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.scopeOf(kind)
			e.plane.scopes = []*Scope{sc}
			e.plane.publish(sc, map[string]string{"team.md": "t0\n", "z.md": "z\n"})
			e.looks(2)
			at, touched := e.path(kind+"/team.md"), 0
			e.syncer.fault = func(step, p string) error {
				if step == "exchange" && p == "team.md" {
					touched++
					later := time.Now().Add(time.Duration(touched) * time.Minute)
					return os.Chtimes(at, later, later)
				}
				return nil
			}
			last := ""
			for i := range 5 {
				last = fmt.Sprintf("t%d\n", i+1)
				e.plane.publish(sc, map[string]string{"team.md": last, "z.md": "z\n"})
				_ = e.once()
				if r := e.last(sc); !r.Failed || r.Reason != "apply.changed_meanwhile" {
					t.Errorf("look %d reports %+v", i, r)
				}
				e.holds(kind+"/team.md", "t0\n")
			}
			if touched < 5 {
				t.Fatalf("saved %d times: the test does not run what it names", touched)
			}
			e.syncer.fault = nil
			e.someLooks(2)
			e.wantFiles(map[string]string{kind + "/team.md": last, kind + "/z.md": "z\n"})
			if e.journalLeft(sc) || len(e.unsure(sc)) != 0 {
				t.Error("something is left of it")
			}
		})
	}
}
