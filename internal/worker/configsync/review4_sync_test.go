// The reproductions of the fourth review that go through the Syncer are
// run where the Worker places by an exchange (ADR-037 A 1), as those of
// review3_test.go are, whose helpers they use.

//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// The reproductions of the fourth review of P1-003J that are of the
// placement, its undoing, its recovery and its journal, each named by its
// finding and run through the Syncer or the command: what the path holds,
// what the record says, what waits for the user and what was proposed
// (ADR-037 I1–I5). They are laid out by what must hold and by where the
// Worker is when it must hold: while it applies, while it undoes, in a
// command, after a start.
//
// Where a reproduction needs "immediately before an exchange", it is the
// boundary "rename" of the path: the seam is asked there right before
// every move that exchanges or must replace nothing.

// journalOf returns the journal left in the records of sc, nil for none.
func (e *env) journalOf(sc *Scope) *journal {
	e.t.Helper()
	j, err := loadJournal(filepath.Join(e.stateDir, ledgerDir, sc.ID))
	if err != nil {
		e.t.Fatal(err)
	}
	return j
}

// keeps says that the kept directory of the scope directory dir holds
// content as a file of the path p.
func (e *env) keeps(dir, p, content string) {
	e.t.Helper()
	got := e.keptOf(dir)
	for _, k := range got {
		if k.path == p && k.content == content {
			return
		}
	}
	e.t.Fatalf("%q is not kept as %s: kept %+v", content, p, got)
}

// Codex R4-H2. While the Worker applies a removal, the file it took out of
// its path is gone from the staging directory before the Worker read it
// there; the Worker is not stopped. Nothing is at either end: nobody can
// tell who removed the file. As after a stop (R3 H1), no deletion is
// recorded and none is proposed, and the path waits for the user.
func TestR4CodexH2ARemovalWhoseFileIsGoneWhileApplyingIsNoDeletion(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"b.md": "b1\n"})
	hit := false
	e.syncer.fault = func(step, p string) error {
		if step == justMoved && p == "a.md" && !hit {
			for _, name := range e.stagedHolding("personal", "A\n") {
				if err := os.Remove(name); err != nil {
					t.Fatal(err)
				}
				hit = true
			}
		}
		return nil
	}
	_ = e.once()
	if !hit {
		t.Fatal("nothing was taken out of the path")
	}
	// A head that still has the file.
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b2\n"})
	e.someLooks(4)
	e.holds("personal/a.md", "")
	e.nothingPublished()
	e.waits(e.personal, "a.md")
	if l := e.ledger(e.personal); l.Files["a.md"] != sha256Hex([]byte("A\n")) {
		t.Fatalf("the record has %q at a.md: a deletion nobody made", l.Files["a.md"])
	}
	if j := e.journalOf(e.personal); j != nil {
		t.Fatal("the journal is left")
	}
}

// Codex R4-H3, first sequence. A save lands right before the Worker's
// exchange and comes out of it; the user then deletes the file the Worker
// put there, and the Worker stops before the save went back. The deletion
// is the user's latest: after the start the path stays empty, the save is
// kept and is not proposed.
func TestR4CodexH3ADeletionAfterASaveCameOutIsNotUndoneAfterAStart(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b1\n"})
	saved := false
	stopped := e.stopAt(func(step, p string) error {
		switch {
		case p != "a.md":
		case step == "exchange" && !saved:
			saved = true
			saveByRename(t, e.path("personal/a.md"), "one\n")
		case step == "held" && saved:
			// What came out is recorded; it has not gone back.
			if err := os.Remove(e.path("personal/a.md")); err != nil {
				t.Fatal(err)
			}
			panic(crash{})
		}
		return nil
	})
	if !stopped {
		t.Fatal("the application did not stop where the test stops it")
	}
	e.restart()
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b3\n"})
	e.someLooks(4)
	e.holds("personal/a.md", "")
	e.keeps("personal", "a.md", "one\n")
	e.neverPublished("a.md", "one\n")
	if u := e.unsure(e.personal); len(u) != 0 {
		t.Fatalf("a deletion the user made after the Worker's file was in place is marked: %v", u)
	}
}

// Codex R4-H3, second sequence. A save lands right before the Worker's
// exchange, and the Worker stops right after it. After the start the
// Worker gives the save its place back by an exchange; a second save lands
// right before that exchange and comes out of it. The second save is the
// latest: it ends in place, the first is kept.
func TestR4CodexH3ASaveRightBeforeTheExchangeOfARecovery(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b1\n"})
	saved := false
	stopped := e.stopAt(func(step, p string) error {
		switch {
		case p != "a.md":
		case step == "exchange" && !saved:
			saved = true
			saveByRename(t, e.path("personal/a.md"), "one\n")
		case step == justMoved && saved:
			panic(crash{})
		}
		return nil
	})
	if !stopped {
		t.Fatal("the application did not stop where the test stops it")
	}
	e.restart()
	again := false
	e.syncer.fault = func(step, p string) error {
		if step == "rename" && p == "a.md" && !again {
			again = true
			saveByRename(t, e.path("personal/a.md"), "two\n")
		}
		return nil
	}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b3\n"})
	e.someLooks(4)
	if !again {
		t.Fatal("the recovery made no exchange at the path")
	}
	e.holds("personal/a.md", "two\n")
	e.keeps("personal", "a.md", "one\n")
	e.neverPublished("a.md", "one\n")
}

// Codex R4-H3, third sequence. A save lands right before the Worker's
// exchange, the Worker stops right after it, and the Worker that starts
// next stops again right before the exchange that gives the save its place
// back. What the recovery was doing is in its journal: the start after
// that takes it up, and the save ends in place, not only in the kept
// directory under the Worker's file.
func TestR4CodexH3ARecoveryStoppedBeforeItsExchangeIsTakenUp(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b1\n"})
	saved := false
	stopped := e.stopAt(func(step, p string) error {
		switch {
		case p != "a.md":
		case step == "exchange" && !saved:
			saved = true
			saveByRename(t, e.path("personal/a.md"), "one\n")
		case step == justMoved && saved:
			panic(crash{})
		}
		return nil
	})
	if !stopped {
		t.Fatal("the application did not stop where the test stops it")
	}
	e.restart()
	if !e.stopAt(func(step, p string) error {
		if step == "rename" && p == "a.md" {
			panic(crash{})
		}
		return nil
	}) {
		t.Fatal("the recovery made no exchange at the path")
	}
	e.restart()
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b3\n"})
	e.someLooks(4)
	e.holds("personal/a.md", "one\n")
	e.neverPublished("a.md", "B\n")
	if j := e.journalOf(e.personal); j != nil {
		t.Fatal("the journal is left")
	}
}

// Codex R4-H4. The record of a revision cannot be written, and while the
// Worker undoes the replacement the file it took out of the path is gone
// from the staging directory, right before the exchange that puts it back.
// The undoing does not end as done with the revision's content left at the
// path under a record that says the content before: that content would be
// proposed as a change of this PC. What the path held is in the
// repository, and goes back.
func TestR4CodexH4AnUndoingWhoseStagedOriginalIsGone(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b1\n"})
	moves, failed, removed := 0, false, false
	e.syncer.fault = func(step, p string) error {
		switch {
		case step == "record" && !failed:
			failed = true
			return errors.New("the record could not be written")
		case step == "rename" && p == "a.md":
			if moves++; moves == 2 {
				// The exchange of the undoing.
				for _, name := range e.stagedHolding("personal", "A\n") {
					if err := os.Remove(name); err != nil {
						t.Fatal(err)
					}
					removed = true
				}
			}
		}
		return nil
	}
	_ = e.once()
	if !removed {
		t.Fatalf("the undoing made no exchange at the path (%d moves, the record failed: %v)", moves, failed)
	}
	e.restart()
	// A head that still has what the path held.
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b3\n"})
	e.someLooks(4)
	e.neverPublished("a.md", "B\n")
	e.holds("personal/a.md", "A\n")
	e.holds("personal/b.md", "b3\n")
}

// Codex R4-H7, the command. A save lands right before the exchange of
// config resolve and comes out of it, and the record of the journal that
// follows cannot be written. The command reports the failure; its journal
// stays until the save has gone back: at once, from the disk, or by the
// Worker that runs next.
func TestR4CodexH7ACommandWhoseJournalFailsKeepsWhatIsUnfinished(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.looks(2)
	e.write("personal/a.md", "mine\n")
	ctx := context.Background()
	d, err := openDesk(ctx, e.stateDir)
	if err != nil {
		t.Fatal(err)
	}
	saved, failed := false, false
	d.t.fault = func(step, p string) error {
		switch {
		case p != "a.md":
		case step == "rename" && !saved:
			saved = true
			saveByRename(t, e.path("personal/a.md"), "saved meanwhile\n")
		case step == "journal" && saved && !failed:
			failed = true
			return errors.New("the disk said no")
		}
		return nil
	}
	var cmdErr error
	if stopDesk(d, func() { cmdErr = d.resolve(ctx, "a.md", false, false, false) }) {
		t.Fatal("the command stopped")
	}
	if !failed {
		t.Fatal("no record of the journal followed the exchange")
	}
	if cmdErr == nil {
		t.Fatal("the command reported no failure")
	}
	// The error ended the command's run, and what it left was taken up at
	// once from the disk (round 6, stop on error): the save went back
	// then, and the journal went only after that. (Before, the journal
	// stayed for the Worker that runs next; what must hold is the same:
	// nothing unfinished is lost with it.)
	if j := e.journalOf(e.personal); j != nil {
		e.holds("personal/a.md", "mine\n")
	} else {
		e.holds("personal/a.md", "saved meanwhile\n")
	}
	e.restart()
	e.someLooks(4)
	e.holds("personal/a.md", "saved meanwhile\n")
	if j := e.journalOf(e.personal); j != nil {
		t.Fatal("the journal is left after the Worker ran")
	}
}

// Codex R4-H7, Syncer.put. A file of the shared revision that went missing
// is written again, and the step right after its move fails: what the move
// did is not judged yet. The journal stays until it is.
func TestR4CodexH7APutThatFailsMidwayKeepsItsJournal(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.shared}
	e.plane.publish(e.shared, map[string]string{"a.md": "A\n", "b.md": "b\n"})
	e.looks(2)
	if err := os.Remove(e.path("shared/a.md")); err != nil {
		t.Fatal(err)
	}
	failed := false
	e.syncer.fault = func(step, p string) error {
		if step == justMoved && p == "a.md" && !failed {
			failed = true
			return errors.New("cut short")
		}
		return nil
	}
	_ = e.once()
	if !failed {
		t.Fatal("the file was not written again")
	}
	// The error ended the run, and the move was judged at once from the
	// disk (round 6, stop on error): the file is there and the journal
	// went after that. (Before, the journal stayed for the next look; what
	// must hold is the same: the journal goes only once the move is
	// judged.)
	if j := e.journalOf(e.shared); j == nil {
		e.holds("shared/a.md", "A\n")
	}
	e.someLooks(2)
	e.holds("shared/a.md", "A\n")
	if j := e.journalOf(e.shared); j != nil {
		t.Fatal("the journal is left")
	}
	if u := e.unsure(e.shared); len(u) != 0 {
		t.Fatalf("marked: %v", u)
	}
}

// Codex R4-H9. On a file system with no exchange the undoing renames what
// stood at the path over the Worker's file. What it renames is replaced in
// the staging directory right before: what lands is not what the Worker
// held. It is read back, as after an exchange: the path is marked, and
// what is there is not proposed.
func TestR4CodexH9WhatAnUndoingWithoutAnExchangePutsBackIsReadBack(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b1\n"})
	moves, failed, swapped := 0, false, false
	e.syncer.fault = func(step, p string) error {
		switch {
		case step == "record" && !failed:
			failed = true
			return errors.New("the record could not be written")
		case step == "rename":
			if p == "a.md" {
				if moves++; moves == 2 {
					// The move of the undoing.
					swapped = e.replaceStaged("personal", "A\n", "unsigned\n")
				}
			}
			return errNoSwap
		}
		return nil
	}
	_ = e.once()
	if !swapped {
		t.Fatalf("the undoing moved nothing to the path (%d moves, the record failed: %v)", moves, failed)
	}
	e.restart()
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b3\n"})
	e.someLooks(4)
	e.neverPublished("a.md", "unsigned\n")
	e.waits(e.personal, "a.md")
	e.holds("personal/a.md", "unsigned\n")
}

// Codex R4-M2. The directory of a file is moved away while the Worker
// removes the file: nothing is at the path, and nothing is where its
// directory was. That is no removal somebody else made of the file: the
// revision is not recorded as applied (apply.changed_meanwhile), and the
// file is where its directory went.
func TestR4CodexM2AParentMovedAwayDuringARemovalIsNotApplied(t *testing.T) {
	t.Parallel()
	e, one, _ := atFirstOwn(t, map[string]string{"d/a.md": "A\n", "b.md": "b1\n"}, map[string]string{"b.md": "b2\n"})
	hit := false
	e.syncer.fault = func(step, p string) error {
		if step == "rename" && p == "d/a.md" && !hit {
			hit = true
			if err := os.Rename(e.path("personal/d"), e.path("personal/other")); err != nil {
				t.Fatal(err)
			}
		}
		return nil
	}
	_ = e.once()
	if !hit {
		t.Fatal("the path was not moved")
	}
	e.holds("personal/other/a.md", "A\n")
	if l := e.ledger(e.personal); l.RevisionID != one.ID {
		t.Fatalf("the record names %s: the revision is recorded as applied", l.RevisionID)
	}
	if r := e.last(e.personal); !r.Failed || r.Reason != "apply.changed_meanwhile" {
		t.Fatalf("reported %+v", r)
	}
}

// Codex R4-M3, second observation. The user deletes the file the Worker put
// at the path after the Worker found it there as it made it; the record of
// the revision then fails and the application is undone. The deletion is a
// change the user made later, as it is while a save is given its place
// back: the path stays empty and is not marked.
func TestR4CodexM3ADeletionAfterThePlacementIsAnOrdinaryChangeWhenUndone(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name          string
		first, second map[string]string
	}{
		{"a file replaced", map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b1\n"}},
		{"a new file", map[string]string{"b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b1\n"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, c.first, c.second)
			deleted, failed := false, false
			e.syncer.fault = func(step, p string) error {
				switch {
				case step == "held" && p == "a.md" && !deleted:
					deleted = true
					if err := os.Remove(e.path("personal/a.md")); err != nil {
						t.Fatal(err)
					}
				case step == "record" && !failed:
					failed = true
					return errors.New("the record could not be written")
				}
				return nil
			}
			_ = e.once()
			if !deleted || !failed {
				t.Fatalf("deleted %v, the record failed %v", deleted, failed)
			}
			e.holds("personal/a.md", "")
			if u := e.unsure(e.personal); len(u) != 0 {
				t.Fatalf("a deletion the user made after the Worker's file was in place is marked: %v", u)
			}
			if j := e.journalOf(e.personal); j != nil {
				t.Fatal("the journal is left")
			}
		})
	}
}

// Codex R4-M4. A file system that has no exchange, no rename that replaces
// nothing and no hard link, for the files of the scope and for those of
// the staging directory alike. A first revision is placed by a copy; the
// Worker's own staged file is then deleted from the staging directory, the
// journal goes, and the looks that follow fail at nothing.
func TestR4CodexM4CleaningEndsWhereNothingIsRenamedOrLinked(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.syncer.fault = func(step, _ string) error {
		switch step {
		case "rename":
			return errNoSwap
		case "link":
			return errors.ErrUnsupported
		}
		return nil
	}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	for i := range 3 {
		if err := e.once(); err != nil {
			t.Fatalf("look %d: %v", i+1, err)
		}
	}
	e.holds("personal/a.md", "A\n")
	if j := e.journalOf(e.personal); j != nil {
		t.Fatal("the journal is left")
	}
	if _, err := os.Lstat(e.path("personal/" + tmpDir)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the staging directory is left: %v", err)
	}
	if got := e.keptOf("personal"); len(got) != 0 {
		t.Fatalf("kept %+v: the staged file was the Worker's own", got)
	}
}

// Claude R4-L6 (Codex, "Durability"). A path ends uncertain while an
// application is undone. The record says so before anything of the
// staging directory is deleted: a stop at the first deletion finds the
// path marked.
func TestR4TheMarkIsWrittenBeforeAnythingIsCleaned(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b1\n"})
	hit := false
	stopped := e.stopAt(func(step, p string) error {
		switch {
		case step == justMoved && p == "a.md" && !hit:
			hit = true
			writeInPlace(t, e.path("personal/a.md"), "written right after\n")
		case step == "unlink" && hit:
			panic(crash{})
		}
		return nil
	})
	if !stopped {
		t.Fatal("nothing was deleted from the staging directory")
	}
	e.waits(e.personal, "a.md")
	e.restart()
	e.someLooks(3)
	e.waits(e.personal, "a.md")
	e.holds("personal/a.md", "written right after\n")
	e.nothingPublished()
}

// What the fourth review's findings leave at a path is judged here by what
// the Worker then proposes, not by the placement alone: after each
// outcome, with a head that still has the file, no look proposes content
// nobody saved, a deletion nobody made, or a save that is only kept.
func TestR4WhatIsProposedAfterAnOutcome(t *testing.T) {
	t.Parallel()
	first := map[string]string{"a.md": "A\n", "b.md": "b1\n"}
	for _, c := range []struct {
		name   string
		second map[string]string
		// fault is the seam of the first look; stop says it ends in a crash.
		fault func(t *testing.T, e *env) func(step, p string) error
		stop  bool
		// never is content that must not be proposed at a.md.
		never []string
		// holds is what a.md holds in the end.
		holds string
	}{
		{
			name:   "written in place right after the exchange",
			second: map[string]string{"a.md": "B\n", "b.md": "b1\n"},
			fault: func(t *testing.T, e *env) func(step, p string) error {
				hit := false
				return func(step, p string) error {
					if step == justMoved && p == "a.md" && !hit {
						hit = true
						writeInPlace(t, e.path("personal/a.md"), "half\n")
					}
					return nil
				}
			},
			never: []string{"half\n", "B\n"},
			holds: "half\n",
		},
		{
			name:   "a removal stopped with the file gone from both ends",
			second: map[string]string{"b.md": "b1\n"},
			fault: func(t *testing.T, e *env) func(step, p string) error {
				return func(step, p string) error {
					if step == justMoved && p == "a.md" {
						for _, name := range e.stagedHolding("personal", "A\n") {
							_ = os.Remove(name)
						}
						panic(crash{})
					}
					return nil
				}
			},
			stop:  true,
			never: []string{""},
			holds: "",
		},
		{
			name:   "the staged file replaced right before the exchange",
			second: map[string]string{"a.md": "B\n", "b.md": "b1\n"},
			fault: func(t *testing.T, e *env) func(step, p string) error {
				hit := false
				return func(step, p string) error {
					if step == "rename" && p == "a.md" && !hit {
						hit = true
						e.replaceStaged("personal", "B\n", "unsigned\n")
					}
					return nil
				}
			},
			never: []string{"unsigned\n"},
			holds: "unsigned\n",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, first, c.second)
			if stopped := e.stopAt(c.fault(t, e)); stopped != c.stop {
				t.Fatalf("stopped: %v", stopped)
			}
			e.restart()
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b3\n"})
			e.someLooks(5)
			e.holds("personal/a.md", c.holds)
			for _, content := range c.never {
				if content == "" {
					for i := range e.plane.published {
						if _, ok := e.plane.sentFiles(t, i)["a.md"]; !ok {
							t.Fatalf("publication %d has no a.md: a deletion nobody made", i)
						}
					}
					continue
				}
				e.neverPublished("a.md", content)
			}
			e.waits(e.personal, "a.md")
			if got := fmt.Sprint(e.unsure(e.personal)); got != "[a.md]" {
				t.Fatalf("marked %s", got)
			}
		})
	}
}
