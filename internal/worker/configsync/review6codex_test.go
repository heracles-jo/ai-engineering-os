//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The reproductions of Codex's sixth review (R6-H1, R6-H2 and the
// continued R5 findings), written from the steps the review gives.

// crashWhere runs a look that panics (crash) at the step fault says, and
// starts the Worker again.
func (e *env) crashWhere(fault func(step, path string) error) {
	e.t.Helper()
	e.syncer.fault = fault
	func() {
		defer func() {
			if r := recover(); r != nil {
				if _, ours := r.(crash); !ours {
					panic(r)
				}
			}
		}()
		_ = e.once()
	}()
	e.restart()
}

// Codex R6-H1. A stop leaves a journal of the personal directory, with a
// save the Worker took out of its place. The Worker starts again with
// the same state directory and another sync directory: the journal is of
// the first directory, and nothing of it is done in the other (not
// undone, not settled, not ended), nor is anything written there or in
// the record from that directory. When the first directory is given
// back, the journal is taken up there and the save is at its path.
func TestR6CodexH1AJournalIsTakenUpOnlyInItsOwnDirectory(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n"}, map[string]string{"a.md": "B\n"})
	saved, stopped := false, false
	e.crashWhere(func(step, p string) error {
		if p != "a.md" {
			return nil
		}
		switch {
		case step == "rename" && !saved:
			saved = true
			saveByRename(t, e.path("personal/a.md"), "save\n")
		case step == "held" && saved && !stopped:
			stopped = true
			panic(crash{})
		}
		return nil
	})
	if !stopped {
		t.Fatal("the look did not stop where the save is held: the test does not run what it names")
	}
	if !e.journalLeft(e.personal) {
		t.Fatal("no journal was left by the stop")
	}
	before := e.onDisk(e.personal)

	first := e.syncDir
	e.syncDir = filepath.Join(t.TempDir(), "sync")
	e.restart()
	for range 3 {
		_ = e.once()
	}
	if !e.journalLeft(e.personal) {
		t.Fatal("the journal of the first directory was taken up in another")
	}
	if _, err := os.Stat(e.path("personal/a.md")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a file was written in the other directory: %v", err)
	}
	if l := e.onDisk(e.personal); l.RevisionID != before.RevisionID || l.Dir != before.Dir || len(l.Uncertain) != len(before.Uncertain) {
		t.Fatalf("the record was written from the other directory: %+v (before %+v)", l, before)
	}
	if r := e.last(e.personal); !r.Failed || r.Reason != "apply.not_undone" {
		t.Fatalf("reported %+v", r)
	}

	e.syncDir = first
	e.restart()
	e.someLooks(4)
	if e.journalLeft(e.personal) {
		t.Fatal("the journal stays in its own directory")
	}
	e.holds("personal/a.md", "save\n")
	if k := keptAside(t, e.path("personal")); len(k) != 0 {
		t.Fatalf("kept aside: %q", k)
	}
}

// Codex R6-H2. A file of the revision that was never put in the personal
// directory (Unplaced: the directory was made anew) is written and
// verified there; the user removes it right after. The removal is the
// user's: the file is not written again. With no stop, and with a stop
// right there and a start.
func TestR6CodexH2ARemovalAfterAVerifiedPlacementStands(t *testing.T) {
	t.Parallel()
	for _, stop := range []bool{false, true} {
		name := "no stop"
		if stop {
			name = "a stop and a start"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b\n"})
			e.looks(2)
			if err := os.RemoveAll(e.path("personal")); err != nil {
				t.Fatal(err)
			}
			removed := false
			fault := func(step, p string) error {
				if step == "held" && p == "a.md" && !removed {
					if fileHolds(t, e.path("personal/a.md")) != "A\n" {
						return nil
					}
					removed = true
					e.remove("personal/a.md")
					if stop {
						panic(crash{})
					}
				}
				return nil
			}
			if stop {
				e.crashWhere(fault)
			} else {
				e.syncer.fault = fault
				_ = e.once()
				e.syncer.fault = nil
				if l := e.onDisk(e.personal); l.Unplaced["a.md"] {
					t.Fatalf("a file placed and verified is still never placed: %v", l.Unplaced)
				}
			}
			if !removed {
				t.Fatal("a.md was not placed: the test does not run what it names")
			}
			e.someLooks(4)
			if got := fileHolds(t, e.path("personal/a.md")); got != "" {
				t.Fatalf("a.md was written again after the user removed it: %q", got)
			}
			e.holds("personal/b.md", "b\n")
		})
	}
}

// Codex R5-M2 (continued in the sixth review). Right before the move of
// d/a.md (the "rename" boundary) its directory is moved away and another
// made in its place; for a replacement and a removal the file the Worker
// looked at is moved into the new directory. The Worker moves nothing
// through a directory other than the one it looked at: the revision is
// not recorded as applied, and the failure is apply.changed_meanwhile.
func TestR6CodexM2AMoveGoesThroughTheDirectoryLookedAt(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name          string
		first, second map[string]string
		carry         bool
	}{
		{"a new file", map[string]string{"d/b.md": "b\n"}, map[string]string{"d/b.md": "b\n", "d/a.md": "A\n"}, false},
		{"a removal", map[string]string{"d/a.md": "A\n", "d/b.md": "b\n"}, map[string]string{"d/b.md": "b\n"}, true},
		{"a replacement", map[string]string{"d/a.md": "A\n"}, map[string]string{"d/a.md": "B\n"}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e, one, _ := atFirstOwn(t, c.first, c.second)
			swapped := false
			e.syncer.fault = func(step, p string) error {
				if step == "rename" && p == "d/a.md" && !swapped {
					swapped = true
					if err := os.Rename(e.path("personal/d"), e.path("personal/other")); err != nil {
						t.Fatal(err)
					}
					if err := os.Mkdir(e.path("personal/d"), 0o755); err != nil {
						t.Fatal(err)
					}
					if c.carry {
						if err := os.Rename(e.path("personal/other/a.md"), e.path("personal/d/a.md")); err != nil {
							t.Fatal(err)
						}
					}
				}
				return nil
			}
			_ = e.once()
			e.syncer.fault = nil
			if !swapped {
				t.Fatal("the move of d/a.md was not reached: the test does not run what it names")
			}
			if l := e.onDisk(e.personal); l.RevisionID != one.ID {
				t.Fatalf("the revision was recorded as applied through another directory (record %s)", l.RevisionID)
			}
			if r := e.last(e.personal); !r.Failed || r.Reason != "apply.changed_meanwhile" {
				t.Fatalf("reported %+v", r)
			}
		})
	}
}

// Codex R5-M2 (continued). The move of an earlier file of a batch fails
// after the directory made for a later new file was moved away and an
// empty one made in its place by the user: cancelling the later file does
// not remove the user's directory.
func TestR6CodexM2CancellingLeavesADirectoryThatIsNotTheOneMade(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n"}, map[string]string{"a.md": "B\n", "d/n.md": "N\n"})
	failed := false
	e.syncer.fault = func(step, p string) error {
		if step == "rename" && p == "a.md" && !failed {
			failed = true
			if err := os.Rename(e.path("personal/d"), e.path("personal/other")); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(e.path("personal/d"), 0o755); err != nil {
				t.Fatal(err)
			}
			return errors.New("the move failed")
		}
		return nil
	}
	_ = e.once()
	e.syncer.fault = nil
	if !failed {
		t.Fatal("the move of a.md was not reached: the test does not run what it names")
	}
	if fi, err := os.Stat(e.path("personal/d")); err != nil || !fi.IsDir() {
		t.Fatalf("the directory the user made is gone: %v", err)
	}
}

// Codex R5-M1 (continued in the sixth review). A save the exchange took
// out of its place is kept (the user removed the file the Worker put
// there), and the Worker stops before the names of the kept directory
// were flushed. The recovery that ends the journal flushes them before
// the journal goes: what it kept is known from the disk, not from the
// memory of the run that stopped.
func TestR6CodexM1WhatWasKeptIsFlushedAfterAStop(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n"}, map[string]string{"a.md": "B\n"})
	saved, removed, stopped := false, false, false
	e.crashWhere(func(step, p string) error {
		switch {
		case step == "rename" && p == "a.md" && !saved:
			saved = true
			saveByRename(t, e.path("personal/a.md"), "save\n")
		case step == "held" && p == "a.md" && saved && !removed:
			removed = true
			e.remove("personal/a.md")
		case step == "flushdir" && strings.HasPrefix(p, asideDir+"/") && !stopped:
			stopped = true
			panic(crash{})
		}
		return nil
	})
	if !stopped {
		t.Fatalf("the look did not stop before the kept directory was flushed (saved %v, removed %v): the test does not run what it names", saved, removed)
	}
	if !e.journalLeft(e.personal) {
		t.Fatal("no journal was left by the stop")
	}
	var flushed []string
	e.syncer.fault = func(step, p string) error {
		if step == "flushdir" && e.journalLeft(e.personal) {
			flushed = append(flushed, p)
		}
		return nil
	}
	_ = e.once()
	e.syncer.fault = nil
	if e.journalLeft(e.personal) {
		t.Fatal("the journal stays")
	}
	kept := false
	for _, d := range flushed {
		if strings.HasPrefix(d, asideDir+"/") {
			kept = true
		}
	}
	if !kept {
		t.Fatalf("the journal went before the kept directory was flushed: %q", flushed)
	}
	if k := keptAside(t, e.path("personal")); len(k) != 1 || k[0] != "save\n" {
		t.Fatalf("kept aside: %q", k)
	}
}

// The directory a revision empties and fills again in one batch: the
// removal of its last file takes it, the first new file makes it again,
// and the next new files go through that one, the Worker's own (the check
// of Codex R5-M2 refused them before this: the identity it compared was
// the directory's that went).
func TestR6CodexM2ADirectoryEmptiedAndFilledAgainIsApplied(t *testing.T) {
	t.Parallel()
	e, _, two := atFirstOwn(t,
		map[string]string{"d/a.md": "a\n", "d/b.md": "b\n"},
		map[string]string{"d/c.md": "c\n", "d/d.md": "d\n"})
	e.mustOnce()
	if l := e.onDisk(e.personal); l.RevisionID != two.ID {
		t.Fatalf("not applied: %+v", e.last(e.personal))
	}
	e.holds("personal/d/c.md", "c\n")
	e.holds("personal/d/d.md", "d\n")
}

// The Claude reviewer's N6 (Y14). A recovery whose taking up of the moves
// a stop cut short fails part way (here the record of the second path's
// judgement) still marks in the ledger every path the journal says is
// uncertain by then: while the scope waits, `config status` shows them.
// What is uncertain is the journal's say (judge); the test compares the
// ledger with the journal, and does not decide which rows are uncertain.
func TestAFailedSettlingMarksWhatItFoundUncertain(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t,
		map[string]string{"a.md": "A\n", "b.md": "b\n"},
		map[string]string{"a.md": "B\n", "b.md": "c\n"})
	stopped := false
	e.crashWhere(func(step, p string) error {
		if step == "rename" && p == "a.md" && !stopped {
			stopped = true
			ents, _ := os.ReadDir(e.path("personal/.aeos-tmp"))
			for _, x := range ents {
				saveByRename(t, e.path("personal/.aeos-tmp/"+x.Name()), "other\n")
			}
			panic(crash{})
		}
		return nil
	})
	failed := false
	e.syncer.fault = func(step, p string) error {
		if step == "journal" && p == "b.md" && !failed {
			failed = true
			return errors.New("injected")
		}
		return nil
	}
	_ = e.once()
	if !stopped || !failed {
		t.Fatalf("the test does not run what it names: stopped %v, failed %v", stopped, failed)
	}
	if !e.journalLeft(e.personal) {
		t.Fatal("the journal was ended after a failed settling")
	}
	j, err := loadJournal(filepath.Join(e.stateDir, ledgerDir, e.personal.ID))
	if err != nil {
		t.Fatal(err)
	}
	l, uncertain := e.onDisk(e.personal), 0
	for at, st := range j.Steps {
		if st.Uncertain {
			uncertain++
			if _, marked := l.Uncertain[at]; !marked {
				t.Errorf("%s is uncertain in the journal and not marked in the ledger", at)
			}
		}
	}
	if uncertain == 0 {
		t.Fatal("nothing uncertain: the test does not run what it names")
	}
}

// The binding of the Syncer side's R5-H7B fix, for the personal scope:
// each mark records the identity of the directory it was found in
// (conflict.In), in the same save as what it found. A personal directory
// made anew under the same name, with the mark of the directory (.aeos-dir)
// and the same bytes copied in, is another: a command there changes
// nothing and the mark stays, until the Worker looked at it.
func TestThePersonalRecordIsBoundToTheDirectoryLookedAt(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	e.uncertainAt(e.personal, "a.md", "same\n")
	if l := e.onDisk(e.personal); l.Uncertain["a.md"].In == "" {
		t.Fatal("the mark does not name the personal directory it was found in")
	}
	mark, err := os.ReadFile(e.path("personal/" + markFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(e.path("personal"), e.path("personal-before")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(e.path("personal"), 0o755); err != nil {
		t.Fatal(err)
	}
	e.write("personal/"+markFile, string(mark))
	e.write("personal/a.md", "same\n")
	for _, mine := range []bool{false, true} {
		if in, err := ResolveIn(context.Background(), e.stateDir, ScopePersonal, "a.md", mine); err == nil {
			t.Fatalf("mine %v: resolved in %q in a personal directory the Worker never looked at", mine, in.Scope)
		}
		e.holds("personal/a.md", "same\n")
		e.waits(e.personal, "a.md")
	}
	e.mustOnce()
	if _, err := ResolveIn(context.Background(), e.stateDir, ScopePersonal, "a.md", true); err != nil {
		t.Fatal(err)
	}
}
