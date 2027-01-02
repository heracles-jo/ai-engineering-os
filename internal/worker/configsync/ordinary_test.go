//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"testing"
)

// Owner decision 29, the third text (2026-12-26): an ordinary save, by a
// temporary file and a rename as editors make it or written in place, is
// synchronised by itself as before, and needs no 'config resolve'. Only a
// save that falls in the instant of the Worker's own move at that very
// path, so that the Worker cannot tell where the object came from, is
// kept in place and marked (that instant: TestCodexH2aSaveRightBeforeTheMove,
// TestR3CodexH2aASaveRightBeforeTheMoveEndsInPlace, and the cells of the
// matrix at the boundary "rename"). The rows here are the saves around it.

// saved saves content at the path of the scope directory the way how
// names.
func (e *env) saved(how, rel, content string) {
	e.t.Helper()
	if how == "rename" {
		saveByRename(e.t, e.path(rel), content)
		return
	}
	writeInPlace(e.t, e.path(rel), content)
}

// clean says that nothing in the scope sc waits for a person: no path is
// marked, none is in conflict, and the status lists none.
func (e *env) clean(sc *Scope, when string) {
	e.t.Helper()
	l := e.ledger(sc)
	if len(l.Uncertain) != 0 || len(l.Conflicts) != 0 {
		e.t.Fatalf("%s: marked %v, in conflict %v; an ordinary save waits for nobody", when, e.unsure(sc), l.Conflicts)
	}
	if st := e.statusOf(sc); len(st.Conflicts) != 0 || len(st.Uncertain) != 0 {
		e.t.Fatalf("%s: the status lists %+v %+v", when, st.Conflicts, st.Uncertain)
	}
}

// publishedLast says that the newest publication holds content at p.
func (e *env) publishedLast(p, content string) {
	e.t.Helper()
	n := len(e.plane.published)
	if n == 0 {
		e.t.Fatalf("nothing was published; want %q at %s", content, p)
	}
	if got := e.plane.sentFiles(e.t, n-1)[p]; got != content {
		e.t.Fatalf("the newest publication holds %q at %s; want %q", got, p, content)
	}
}

var saveHows = []string{"rename", "in place"}

// No application in flight: a save in the owner's own scope is published
// as an ordinary change; one in the shared scope, which this PC does not
// publish, is left alone as ever. Nothing is marked in either.
func TestD29AnOrdinarySaveIsPublishedAndWaitsForNobody(t *testing.T) {
	t.Parallel()
	for _, how := range saveHows {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "d/b.md": "b\n"})
			e.plane.publish(e.shared, map[string]string{"s.md": "S\n"})
			e.looks(2)
			e.saved(how, "personal/a.md", "mine\n")
			e.saved(how, "personal/d/b.md", "mine too\n")
			e.saved(how, "shared/s.md", "changed here\n")
			e.looks(3)
			e.holds("personal/a.md", "mine\n")
			e.publishedLast("a.md", "mine\n")
			e.publishedLast("d/b.md", "mine too\n")
			e.clean(e.personal, "after the save")
			e.clean(e.shared, "after the save")
			e.holds("shared/s.md", "changed here\n")
			if st := e.statusOf(e.shared); st.Drift != 1 {
				t.Fatalf("the shared scope: %+v; want the one file changed here and left alone", st)
			}
			if got := append(e.keptOf("personal"), e.keptOf("shared")...); len(got) != 0 {
				t.Fatalf("kept %+v", got)
			}
			// And again, on top of what was published.
			e.saved(how, "personal/a.md", "mine again\n")
			e.looks(3)
			e.publishedLast("a.md", "mine again\n")
			e.clean(e.personal, "after the second save")
		})
	}
}

// An application is in flight at another path: the save of a file the
// revision does not change is an ordinary change, the revision is
// applied, and nothing is marked.
func TestD29ASaveBesideAnApplicationIsOrdinary(t *testing.T) {
	t.Parallel()
	for _, how := range saveHows {
		for _, at := range []string{"commit", "place", "rename", justMoved, "held"} {
			t.Run(how+"/at "+at, func(t *testing.T) {
				t.Parallel()
				e, _, two := atFirstOwn(t,
					map[string]string{"a.md": "A\n", "b.md": "b1\n", "c.md": "c\n"},
					map[string]string{"a.md": "B\n", "b.md": "b2\n", "c.md": "c\n"})
				hit := false
				e.syncer.fault = func(step, p string) error {
					if step == at && p == "a.md" && !hit {
						hit = true
						e.saved(how, "personal/c.md", "mine\n")
					}
					return nil
				}
				e.mustOnce()
				if !hit {
					t.Fatalf("the application did not pass %s at a.md: the test does not run what it names", at)
				}
				e.syncer.fault = nil
				e.looks(3)
				// (The publication of the save is a revision of its own,
				// applied after the one that was in flight.)
				if l := e.ledger(e.personal); l.Seq < two.Seq {
					t.Fatalf("the revision is not applied: %+v", e.last(e.personal))
				}
				e.holds("personal/a.md", "B\n")
				e.holds("personal/b.md", "b2\n")
				e.holds("personal/c.md", "mine\n")
				e.publishedLast("c.md", "mine\n")
				e.clean(e.personal, "after the application")
				if got := e.keptOf("personal"); len(got) != 0 {
					t.Fatalf("kept %+v", got)
				}
			})
		}
	}
}

// The same path as the application, saved before the Worker's move
// there: before the Worker read the path (the boundary "commit"), and
// after it read it and before its last look at it (the boundaries
// "place" and "exchange", with the record of the move and the rest of the
// batch between). The save stays at its path, the revision's file does
// not replace it, and nothing is marked: it is a change of this PC that
// meets a newer revision of the same file, which is the ordinary conflict
// of ADR-015, as it was before this change. Nothing is kept aside: the
// file never left its path.
func TestD29ASaveBeforeTheWorkersMoveMeetsTheRevisionAsEver(t *testing.T) {
	t.Parallel()
	for _, how := range saveHows {
		for _, at := range []string{"commit", "place", "exchange"} {
			t.Run(how+"/at "+at, func(t *testing.T) {
				t.Parallel()
				e, one, _ := atFirstOwn(t,
					map[string]string{"a.md": "A\n", "b.md": "b1\n"},
					map[string]string{"a.md": "B\n", "b.md": "b2\n"})
				hit := false
				e.syncer.fault = func(step, p string) error {
					if step == at && p == "a.md" && !hit {
						hit = true
						e.saved(how, "personal/a.md", "mine\n")
					}
					return nil
				}
				_ = e.once()
				if !hit {
					t.Fatalf("the application did not pass %s at a.md: the test does not run what it names", at)
				}
				e.holds("personal/a.md", "mine\n")
				if r := e.last(e.personal); !r.Failed || r.Reason != "apply.changed_meanwhile" || r.AppliedRevisionID != one.ID {
					t.Fatalf("the look that met the save reported %+v", r)
				}
				e.syncer.fault = nil
				e.someLooks(4)
				e.holds("personal/a.md", "mine\n")
				if u := e.unsure(e.personal); len(u) != 0 {
					t.Fatalf("marked %v: a save made before the Worker's move is no doubt of the Worker's", u)
				}
				e.conflicting(e.personal, "a.md")
				e.neverPublished("a.md", "B\n")
				if got := e.keptOf("personal"); len(got) != 0 {
					t.Fatalf("kept %+v: the save never left its path", got)
				}
			})
		}
	}
}

// The same path, saved after the Worker's move there was made and
// judged (the boundary "held", and after the application ended): the
// revision is applied, and the save, made on top of it, is published as
// an ordinary change. Nothing is marked.
func TestD29ASaveAfterTheWorkersMoveIsOrdinary(t *testing.T) {
	t.Parallel()
	for _, how := range saveHows {
		for _, at := range []string{"held", "after the application"} {
			t.Run(how+"/"+at, func(t *testing.T) {
				t.Parallel()
				e, _, two := atFirstOwn(t,
					map[string]string{"a.md": "A\n", "b.md": "b1\n"},
					map[string]string{"a.md": "B\n", "b.md": "b2\n"})
				hit := false
				e.syncer.fault = func(step, p string) error {
					if step == at && p == "a.md" && !hit {
						hit = true
						e.saved(how, "personal/a.md", "mine\n")
					}
					return nil
				}
				e.mustOnce()
				if at == "after the application" {
					e.saved(how, "personal/a.md", "mine\n")
				} else if !hit {
					t.Fatalf("the application did not pass %s at a.md: the test does not run what it names", at)
				}
				e.syncer.fault = nil
				e.looks(3)
				if l := e.ledger(e.personal); l.Seq < two.Seq {
					t.Fatalf("the revision is not applied: %+v", e.last(e.personal))
				}
				e.holds("personal/a.md", "mine\n")
				e.holds("personal/b.md", "b2\n")
				e.publishedLast("a.md", "mine\n")
				e.publishedLast("b.md", "b2\n")
				e.clean(e.personal, "after the save")
				if got := e.keptOf("personal"); len(got) != 0 {
					t.Fatalf("kept %+v", got)
				}
			})
		}
	}
}

// Saves made while the Worker was not running are ordinary at its next
// start: after a Worker that ended between two looks, and after one that
// died in the middle of an application whose journal does not cover the
// path saved. The journal is taken up, and the save is published.
func TestD29ASaveWhileTheWorkerWasDownIsOrdinary(t *testing.T) {
	t.Parallel()
	for _, how := range saveHows {
		for _, died := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/died in an application=%v", how, died), func(t *testing.T) {
				t.Parallel()
				e, _, two := atFirstOwn(t,
					map[string]string{"a.md": "A\n", "b.md": "b1\n", "c.md": "c\n"},
					map[string]string{"a.md": "B\n", "b.md": "b2\n", "c.md": "c\n"})
				if died {
					if !e.stopAt(func(step, p string) error {
						if step == justMoved && p == "a.md" {
							panic(crash{})
						}
						return nil
					}) || !e.journalLeft(e.personal) {
						t.Fatal("the application did not stop with a journal left: the test does not run what it names")
					}
				} else {
					e.looks(2)
				}
				// The Worker is down.
				e.saved(how, "personal/c.md", "mine\n")
				e.restart()
				e.looks(4)
				if l := e.ledger(e.personal); l.Seq < two.Seq || e.journalLeft(e.personal) {
					t.Fatalf("after the start: applied revision %d (want %d or the one after), journal %v", l.Seq, two.Seq, e.journalLeft(e.personal))
				}
				e.holds("personal/a.md", "B\n")
				e.holds("personal/c.md", "mine\n")
				e.publishedLast("c.md", "mine\n")
				e.clean(e.personal, "after the start")
				if got := e.keptOf("personal"); len(got) != 0 {
					t.Fatalf("kept %+v", got)
				}
			})
		}
	}
}

// The last look stands before the two moves of an undoing as before the
// moves of an application (owner decision 29, item 1, the owner's third
// text: an ordinary save by a rename is no doubt of the Worker's). An
// application placed its files at a.md (which held a file) and at c.md
// (which held none) and failed at the move of a later path; while it is undone, the
// user saves the file by a rename after the Worker read its own file at
// the path and before it moves it: at the record of that move. The Worker
// looks once more right before the move, finds another object, and moves
// nothing: the save is at its path, unmarked, an ordinary change of this
// PC, and nothing of it is kept anywhere else.
func TestD29ASaveBeforeAMoveOfAnUndoingIsOrdinary(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, path string }{
		{"the path held a file", "a.md"},
		{"the path held none", "c.md"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e, one, _ := atFirstOwn(t,
				map[string]string{"a.md": "A\n", "z.md": "z1\n"},
				map[string]string{"a.md": "B\n", "c.md": "new\n", "z.md": "z2\n"})
			failed, undoing, acted := false, false, false
			e.syncer.fault = func(step, p string) error {
				switch {
				case step == "rename" && p == "z.md" && !failed:
					// The two files before it are placed.
					failed = true
					return errors.New("the disk fails")
				case step == "undo" && p == c.path:
					undoing = true
				case step == "journal" && p == c.path && undoing && !acted:
					acted = true
					saveByRename(t, e.path("personal/"+c.path), "mine\n")
				}
				return nil
			}
			_ = e.once()
			if !acted {
				t.Fatalf("no move of the undoing was recorded at %s: the test does not run what it names", c.path)
			}
			check := func(when string) {
				t.Helper()
				e.holds("personal/"+c.path, "mine\n")
				if u := e.unsure(e.personal); len(u) != 0 {
					t.Fatalf("%s: marked %v: a save made before the Worker's move is no doubt of the Worker's", when, u)
				}
				if got := e.keptOf("personal"); len(got) != 0 {
					t.Fatalf("%s: kept %+v: the save never left its path", when, got)
				}
			}
			check("after the look that was undone")
			if r := e.last(e.personal); !r.Failed || r.AppliedRevisionID != one.ID {
				t.Fatalf("the look reported %+v", r)
			}
			e.syncer.fault = nil
			e.someLooks(4)
			check("after four more looks")
		})
	}
}
