// The reproductions of the fifth review that go through the Syncer are run
// where the Worker places by an exchange (ADR-037 A 1), as those of
// review4_sync_test.go are, whose helpers they use.

//go:build darwin || linux

package configsync

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// The reproductions of the fifth review of P1-003J that are of the
// placement, its recovery and its journal, each named by its finding and
// run as its reviewer described it: what the path holds, what the record
// on the disk says, and what was proposed.
//
// An error "after the effect" is injected where the names of the directory
// of records are flushed (syncFaults): the write before it is done.

// recordsOf is the directory of the records of sc.
func (e *env) recordsOf(sc *Scope) string {
	return filepath.Join(e.stateDir, ledgerDir, sc.ID)
}

// failFlush makes the flush of the names of the records of sc fail once,
// the first time when says so; it returns whether it did.
func (e *env) failFlush(sc *Scope, when func() bool) *bool {
	e.t.Helper()
	dir, failed := e.recordsOf(sc), false
	syncFaults.Store(dir, func() error {
		if failed || !when() {
			return nil
		}
		failed = true
		return errors.New("the names of the directory could not be flushed")
	})
	e.t.Cleanup(func() { syncFaults.Delete(dir) })
	return &failed
}

// onDisk is the record of sc as the disk has it.
func (e *env) onDisk(sc *Scope) ledger {
	e.t.Helper()
	var l ledger
	if _, err := readJSON(filepath.Join(e.recordsOf(sc), ledgerFile), &l); err != nil {
		e.t.Fatal(err)
	}
	return l
}

// Codex R5-H4, case A. The record of the revision is installed (its rename
// took effect) and the flush of the directory's names that follows fails.
// Whether the revision is applied is what the record on the disk says: it
// is. The file the revision added is not taken out again, and no deletion
// of it, which nobody made, is proposed.
func TestR5CodexH4AARecordInstalledBeforeItsFlushFailedIsApplied(t *testing.T) {
	t.Parallel()
	e, _, two := atFirstOwn(t, map[string]string{"a.md": "A\n"}, map[string]string{"a.md": "A\n", "added.md": "new\n"})
	failed := e.failFlush(e.personal, func() bool { return e.onDisk(e.personal).GitCommit == two.GitCommit })
	_ = e.once()
	if !*failed {
		t.Fatal("no flush followed the record of the revision")
	}
	e.restart()
	e.someLooks(4)
	e.holds("personal/added.md", "new\n")
	e.nothingPublished()
	if l := e.onDisk(e.personal); l.GitCommit != two.GitCommit {
		t.Fatalf("the record on the disk names %q, not the revision applied", l.GitCommit)
	}
	if j := e.journalOf(e.personal); j != nil {
		t.Fatal("the journal is left")
	}
}

// Codex R5-H4, case B. The record of the revision is installed, the head
// of the journal is removed, and the flush that follows fails. Nothing the
// look held of the record from before the error is written afterwards: the
// record on the disk stays the revision's, and the revision's file is not
// proposed as a change of this PC when a later head is followed.
func TestR5CodexH4BAnErrorAfterTheJournalWentWritesNoStaleRecord(t *testing.T) {
	t.Parallel()
	e, _, two := atFirstOwn(t, map[string]string{"a.md": "A\n"}, map[string]string{"a.md": "B\n"})
	failed := e.failFlush(e.personal, func() bool {
		if e.onDisk(e.personal).GitCommit != two.GitCommit {
			return false
		}
		_, err := os.Stat(filepath.Join(e.recordsOf(e.personal), journalFile))
		return errors.Is(err, os.ErrNotExist)
	})
	_ = e.once()
	if !*failed {
		t.Fatal("no flush followed the removal of the journal's head")
	}
	e.holds("personal/a.md", "B\n")
	if l := e.onDisk(e.personal); l.GitCommit != two.GitCommit {
		t.Errorf("the record on the disk names %q after the look: what the look held before the error was written", l.GitCommit)
	}
	// A head that has again what the first had.
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.someLooks(4)
	e.neverPublished("a.md", "B\n")
	e.holds("personal/a.md", "A\n")
}

// tear writes the beginning of a record, with no end of line, at the end
// of the log of sc's journal: what an append that was cut short leaves.
func (e *env) tear(sc *Scope) {
	e.t.Helper()
	r4Append(e.t, filepath.Join(e.recordsOf(sc), logFile), []byte(`{"g":"0000000000000000","path":"a.md","step":{"i":0,"pla`))
}

// Codex R5-H3, case A. The append of the record that follows the Worker's
// exchange is cut short and fails. Nothing more is added to that log: the
// undoing is taken up from the disk, after the cut line is cut off. A save
// made right before the undoing's exchange, with a stop right after it,
// ends in place: the start after it reads the undoing's move, which was
// recorded whole.
func TestR5CodexH3AnAppendCutShortIsNotAppendedBehind(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b1\n"})
	records, renames, torn, saved := 0, 0, false, false
	stopped := e.stopAt(func(step, p string) error {
		if p != "a.md" {
			return nil
		}
		switch step {
		case "journal":
			// The third record of the path: what the exchange did.
			if records++; records == 3 {
				torn = true
				e.tear(e.personal)
				return errors.New("short write")
			}
		case "rename":
			// The second move at the path is the undoing's.
			if renames++; renames == 2 {
				saved = true
				saveByRename(t, e.path("personal/a.md"), "newer\n")
			}
		case justMoved:
			if saved {
				panic(crash{})
			}
		}
		return nil
	})
	if !torn || !saved || !stopped {
		t.Fatalf("the run did not go as the reproduction says: torn %v, saved %v, stopped %v", torn, saved, stopped)
	}
	e.restart()
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b3\n"})
	e.someLooks(4)
	e.holds("personal/a.md", "newer\n")
	e.neverPublished("a.md", "B\n")
	if j := e.journalOf(e.personal); j != nil {
		t.Fatal("the journal is left")
	}
}

// Codex R5-H3, case B. A whole record of another journal stands before the
// records of this one in the log. That is damage, not the log of another
// journal: nothing of the journal is read as empty, the journal stays,
// nothing in the scope is touched, and the revision's file, which no
// record says is applied, is not proposed.
func TestR5CodexH3BAForeignRecordBeforeThisJournalsIsDamage(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n"}, map[string]string{"a.md": "B\n"})
	if !e.stopAt(func(step, p string) error {
		if step == "record" {
			panic(crash{})
		}
		return nil
	}) {
		t.Fatal("the application did not stop where the test stops it")
	}
	e.holds("personal/a.md", "B\n")
	logPath := filepath.Join(e.recordsOf(e.personal), logFile)
	own, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	foreign := []byte(`{"g":"0123456789abcdef","stage":"1:2"}` + "\n")
	if err := os.WriteFile(logPath, append(foreign, own...), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadJournal(e.recordsOf(e.personal)); !errors.Is(err, errDamaged) {
		t.Fatalf("the journal was read: %v; want %v", err, errDamaged)
	}
	e.restart()
	e.someLooks(4)
	e.nothingPublished()
	e.holds("personal/a.md", "B\n")
	if got, err := os.ReadFile(logPath); err != nil || string(got) != string(foreign)+string(own) {
		t.Fatalf("the log was changed (%v)", err)
	}
	if e.stagedHolding("personal", "A\n") == nil {
		t.Fatal("what the Worker took out of the path is gone from the staging directory")
	}
}
