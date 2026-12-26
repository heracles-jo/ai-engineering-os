//go:build darwin || linux

package configsync

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Codex R12-M3, P9: the record of the scope names the revision, and then
// the journal's log cannot be flushed. The journal and the staging
// directory stay, and the look reports it: what the journal says is not on the
// disk, and nothing that rests on it goes. The next look ends it.
func TestR12AJournalWhoseLogCannotBeFlushedStays(t *testing.T) {
	t.Parallel()
	e, _, two := atFirstOwn(t, map[string]string{"a.md": "A\n"}, map[string]string{"a.md": "x\n"})
	state := filepath.Join(e.stateDir, ledgerDir, e.personal.ID)
	failed := false
	e.syncer.fault = func(step, _ string) error {
		if step == "recorded" {
			logSyncFaults.Store(state, func() error { failed = true; return errors.New("the disk fails") })
		}
		return nil
	}
	e.mustOnce()
	logSyncFaults.Delete(state)
	e.syncer.fault = nil
	if !failed {
		t.Fatal("the log was not flushed after the record was written")
	}
	if l := e.ledger(e.personal); l.RevisionID != two.ID {
		t.Fatalf("the record names %s: the test does not fail where it says", l.RevisionID)
	}
	if _, err := os.Lstat(filepath.Join(state, journalFile)); err != nil {
		t.Fatalf("the journal did not stay: %v", err)
	}
	if r := e.last(e.personal); !r.Failed || r.Reason != "apply.not_undone" {
		t.Fatalf("the look reports %+v; want it failed", r)
	}
	e.holds("personal/a.md", "x\n")
	e.restart()
	e.looks(2)
	if _, err := os.Lstat(filepath.Join(state, journalFile)); err == nil {
		t.Fatal("the journal is still there after the flush worked again")
	}
	e.wantFiles(map[string]string{"personal/a.md": "x\n"})
	e.nothingPublished()
}

// Codex R12-M3, P10: an application is undone in the reverse of its order,
// whether or not one path needs the other: stopped before the second
// undoing, the last path is as it was before and the first still as the
// revision has it.
func TestR12AnApplicationIsUndoneFromItsEnd(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "B\n"}, map[string]string{"a.md": "x\n", "b.md": "y\n"})
	if !e.stopAt(func(step, _ string) error {
		if step == "record" {
			panic(crash{})
		}
		return nil
	}) {
		t.Fatal("the application did not stop before its record")
	}
	e.holds("personal/a.md", "x\n")
	e.holds("personal/b.md", "y\n")
	e.restart()
	undone := 0
	if !e.stopAt(func(step, _ string) error {
		if step == "undo" {
			if undone++; undone == 2 {
				panic(crash{})
			}
		}
		return nil
	}) {
		t.Fatal("the undoing did not stop between the two paths")
	}
	if a, b := fileHolds(t, e.path("personal/a.md")), fileHolds(t, e.path("personal/b.md")); a != "x\n" || b != "B\n" {
		t.Fatalf("after the first undoing a.md holds %q and b.md %q; want the last path undone first", a, b)
	}
	e.restart()
	e.looks(3)
	e.wantFiles(map[string]string{"personal/a.md": "x\n", "personal/b.md": "y\n"})
	e.nothingPublished()
}
