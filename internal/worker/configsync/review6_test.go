package configsync

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// Pre-review check F1 (round 6, not a reviewer of this PR). An application
// fails, and its undoing fails too: the journal stays and the directory
// holds half of the revision, though the record was read back from the
// disk. Nothing the look finds in that directory may be written into the
// record or published from it: before the fix the survey dropped the
// files never placed (Unplaced) and wrote a conflict nobody made, and the
// looks after the undoing published a deletion of b.md the user never
// made.
func TestR6F1AnApplicationNotUndoneWritesNothingFoundInTheDirectory(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	sc := e.personal
	if err := os.RemoveAll(e.path("personal")); err != nil {
		t.Fatal(err)
	}
	e.plane.publish(sc, map[string]string{"a.md": "A2\n", "b.md": "b1\n"})
	failing := false
	e.syncer.fault = func(step, _ string) error {
		if step == "record" {
			failing = true
		}
		if failing {
			return errors.New("injected I/O error")
		}
		return nil
	}
	_ = e.once()
	e.syncer.fault = nil
	if !failing {
		t.Fatal("the application did not come to its record: the test does not run what it names")
	}
	if !e.journalLeft(sc) {
		t.Fatal("the undoing ended: the test does not run what it names")
	}
	l := e.ledger(sc)
	if !l.Unplaced["a.md"] || !l.Unplaced["b.md"] {
		t.Fatalf("what was never placed was written over from the half-applied directory: %v", l.Unplaced)
	}
	if len(l.Conflicts) > 0 {
		t.Fatalf("a conflict found in the half-applied directory was written: %v", l.Conflicts)
	}
	if r := e.last(sc); !r.Failed || r.Reason != "apply.not_undone" {
		t.Fatalf("reported %+v", r)
	}
	e.someLooks(6)
	for _, pub := range e.plane.published {
		if tree := e.plane.author.Git(nil, "ls-tree", "-r", pub.commit); !strings.Contains(tree, "\tb.md") {
			t.Fatalf("a deletion of b.md nobody made was published:\n%s", tree)
		}
	}
	if l := e.ledger(sc); len(l.Conflicts) > 0 {
		t.Fatalf("a conflict nobody made: %v", l.Conflicts)
	}
	e.holds("personal/a.md", "A2\n")
	e.holds("personal/b.md", "b1\n")
}
