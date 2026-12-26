// The reproductions of the fifth review that go through the Syncer are run
// where the Worker places by an exchange (ADR-037 A 1), as those of
// review4_sync_test.go are, whose helpers they use.

//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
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
	// The flush that fails is one that is made.
	unsyncedDirs.Delete(dir)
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

// Codex R5-M1, first part. The flush that makes a new log durable fails:
// createLog says so (its error was lost to a shadowed variable).
func TestR5CodexM1ALogWhoseFlushFailedIsNoLog(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	syncFaults.Store(dir, func() error { return errors.New("the names of the directory could not be flushed") })
	t.Cleanup(func() { syncFaults.Delete(dir) })
	l, err := createLog(dir, "0123456789abcdef")
	if err == nil {
		l.close()
		t.Fatal("a log whose directory could not be flushed was returned as durable")
	}
}

// Codex R5-M1, second part. Every ending of a journal makes the names it
// changed durable before the journal goes: of the paths' directories and
// of the kept directory. Two endings: (a) the undoing of an application
// whose record could not be written puts what the path held back, and a
// save made right before the undoing's exchange goes back after it: the
// directory of the path is flushed after the last move there; (b) a save
// that came out of the Worker's exchange cannot go back, because the user
// removed the file the Worker put there: it is kept, and the kept
// directory is flushed. Each flush is seen while the journal's head is
// still on the disk.
func TestR5CodexM1EveryEndingFlushesWhatItChangedBeforeTheJournalGoes(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		want []string
		// fault is the outside action at a boundary of d/a.md; it returns
		// whether the last move at the path was just made.
		fault func(e *env, step string) (error, bool)
	}{
		{"an undoing and a save given back", []string{"d"}, func() func(e *env, step string) (error, bool) {
			failed, renames := false, 0
			return func(e *env, step string) (error, bool) {
				switch {
				case step == "record" && !failed:
					failed = true
					return errors.New("the record could not be written"), false
				case step == "rename":
					// The second exchange at the path is the undoing's.
					if renames++; renames == 2 {
						saveByRename(e.t, e.path("personal/d/a.md"), "mine\n")
					}
				case step == justMoved && renames >= 2:
					return nil, true
				}
				return nil, false
			}
		}()},
		{"a save kept", []string{"d", asideDir}, func() func(e *env, step string) (error, bool) {
			saved := false
			return func(e *env, step string) (error, bool) {
				switch {
				case step == "rename" && !saved:
					saved = true
					saveByRename(e.t, e.path("personal/d/a.md"), "mine\n")
				case step == "held" && saved:
					if err := os.Remove(e.path("personal/d/a.md")); err == nil {
						return nil, true
					}
				}
				return nil, false
			}
		}()},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, map[string]string{"d/a.md": "A\n", "b.md": "b1\n"}, map[string]string{"d/a.md": "B\n", "b.md": "b1\n"})
			head := filepath.Join(e.recordsOf(e.personal), journalFile)
			last := false
			flushed := map[string]bool{}
			e.syncer.fault = func(step, p string) error {
				if p == "d/a.md" || step == "record" {
					err, now := c.fault(e, step)
					if now {
						last = true
						// What was flushed before does not count.
						clear(flushed)
					}
					return err
				}
				if _, err := os.Stat(head); err == nil && step == "flushdir" && last {
					flushed[p] = true
				}
				return nil
			}
			_ = e.once()
			if !last {
				t.Fatal("the run did not go as the test says")
			}
			if j := e.journalOf(e.personal); j != nil {
				t.Fatal("the journal is left")
			}
			for _, dir := range c.want {
				if !flushed[dir] {
					t.Errorf("%s was not flushed after the last move and before the journal went (flushed: %v)", dir, flushed)
				}
			}
		})
	}
}

// Codex R5-H1. A revision removes a.md; right before the Worker takes the
// file out, the user saves it by rename, so the save comes out, and goes
// back into the path, which is empty then, by a move that replaces
// nothing. Right after that move another program makes a file at the name
// the save left in the staging directory. Nothing can have come out of a
// move that replaces nothing: that file is no later save. The user's save
// stays in place, the other file is kept, and it is never published.
func TestR5CodexH1NothingComesOutOfAMoveIntoAnEmptyPath(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"b.md": "b1\n"})
	saved, afters, planted := false, 0, false
	e.syncer.fault = func(step, p string) error {
		if p != "a.md" {
			return nil
		}
		switch {
		case step == "rename" && !saved:
			saved = true
			saveByRename(t, e.path("personal/a.md"), "mine\n")
		case step == justMoved && saved:
			// The second move at the path: the save going back.
			if afters++; afters == 2 {
				for _, name := range e.stagedHolding("personal", "mine\n") {
					t.Fatalf("the save is still in the staging directory at %s", name)
				}
				// The name the save had: the take's held-<i>-<n>.
				name := e.path("personal/" + tmpDir + "/held-0-1")
				if err := os.WriteFile(name, []byte("foreign\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				planted = true
			}
		}
		return nil
	}
	_ = e.once()
	if !planted {
		t.Fatalf("the run did not go as the reproduction says (saved %v, %d moves)", saved, afters)
	}
	e.restart()
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b3\n"})
	e.someLooks(4)
	e.holds("personal/a.md", "mine\n")
	e.neverPublished("a.md", "foreign\n")
	e.keeps("personal", "a.md", "foreign\n")
}

// Codex R5-H2 (TestZZMissedMark, TestZZDoubt), Claude R5-L1
// (TestX5ADoubtfulSaveAndASecondStop, TestX5AForeignObjectOutAndASecondStop).
// An application stops right after its exchange, and what came out is not
// what the Worker held: a save by rename made right before the exchange,
// or another program's file put at the staged name. The recovery gives it
// its place back and marks the path. A second stop at any boundary of
// that recovery changes neither: the mark is on the disk before the
// corrective move (J3, J7), and nothing takes it away.
func TestR5ADoubtfulSaveIsMarkedAfterASecondStop(t *testing.T) {
	t.Parallel()
	evilThenCrash := action{"crash", false, func(m *matrixCell) error { _ = m.replaceEntry(false); panic(crash{}) }}
	for _, fail := range []failMode{failNone, failMid} {
		trace := runMatrix(t, matrixRun{op: matrixOps[0], fail: fail}).trace
		iMove, iAfter := -1, -1
		for i, b := range trace {
			if iMove < 0 && b == "rename "+matrixPath {
				iMove = i
			}
			if iMove >= 0 && iAfter < 0 && b == "after "+matrixPath {
				iAfter = i
			}
		}
		if iMove < 0 || iAfter < 0 {
			t.Fatalf("trace: %v", trace)
		}
		for _, c := range []struct {
			name string
			run  matrixRun
		}{
			{"a save by rename", matrixRun{op: matrixOps[0], fail: fail, at: map[int]action{iMove: actionNamed("save by rename"), iAfter: actionNamed("crash")}}},
			{"another program's file", matrixRun{op: matrixOps[0], fail: fail, at: map[int]action{iAfter: evilThenCrash}}},
		} {
			name := fmt.Sprintf("%s, fails %d", c.name, fail)
			one := runMatrix(t, c.run)
			if _, u := one.ledger.Uncertain[matrixPath]; !u || one.journal {
				t.Fatalf("%s, one stop: marked %v, journal left %v", name, u, one.journal)
			}
			for k, b := range one.recTrace {
				run := c.run
				run.rec = map[int]action{k: actionNamed("stop")}
				two := runMatrix(t, run)
				if _, u := two.ledger.Uncertain[matrixPath]; !u {
					t.Errorf("%s, a second stop at %q: the path holds %q and is not marked (journal left %v)", name, b, two.files[matrixPath], two.journal)
				}
				if two.files[matrixPath] != one.files[matrixPath] {
					t.Errorf("%s, a second stop at %q: the path holds %q; after one stop %q", name, b, two.files[matrixPath], one.files[matrixPath])
				}
				for _, bad := range two.check(run) {
					t.Errorf("%s, a second stop at %q: %s", name, b, bad)
				}
			}
		}
	}
}

// Codex R5-H2, through the Worker: revision two replaces A with B in a
// personal scope; another program puts its file at the staged name A came
// out to, and the Worker stops before it reads that name. The recovery
// finds a save nobody saw come out, and stops again right after it gave
// it its place back. After a third start and a later revision that keeps
// A, the path is marked, and the other program's file is never published.
func TestR5CodexH2ASecondStopKeepsTheMark(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b1\n"})
	if !e.stopAt(func(step, p string) error {
		if step == justMoved && p == "a.md" {
			if !e.replaceStaged("personal", "A\n", "foreign\n") {
				t.Fatal("A is not in the staging directory after the exchange")
			}
			panic(crash{})
		}
		return nil
	}) {
		t.Fatal("the application did not stop")
	}
	e.restart()
	afters := 0
	if !e.stopAt(func(step, p string) error {
		// The recovery's first move at the path gives the save back.
		if step == justMoved && p == "a.md" {
			if afters++; afters == 1 {
				panic(crash{})
			}
		}
		return nil
	}) {
		t.Fatal("the recovery did not stop")
	}
	e.restart()
	e.someLooks(3)
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b4\n"})
	e.someLooks(4)
	if u := e.unsure(e.personal); len(u) != 1 || u[0] != "a.md" {
		t.Errorf("marked: %v; want a.md", u)
	}
	e.neverPublished("a.md", "foreign\n")
}

// Codex R5-M2 (TestZZParent). The directory of a file the revision removes
// is moved away right before the Worker takes the file out, and an empty
// directory is made at its name. The directory the Worker took the file
// from is not the one it looked at: no removal somebody else made of the
// file. The revision is not recorded as applied (apply.changed_meanwhile),
// and the file is where its directory went.
func TestR5CodexM2ARecreatedParentIsNoRemoval(t *testing.T) {
	t.Parallel()
	e, one, _ := atFirstOwn(t, map[string]string{"d/a.md": "A\n", "b.md": "b1\n"}, map[string]string{"b.md": "b2\n"})
	hit := false
	e.syncer.fault = func(step, p string) error {
		if step == "rename" && p == "d/a.md" && !hit {
			hit = true
			if err := os.Rename(e.path("personal/d"), e.path("personal/other")); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(e.path("personal/d"), 0o755); err != nil {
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
	if l := e.onDisk(e.personal); l.RevisionID != one.ID {
		t.Fatalf("the record names %s: the revision is recorded as applied", l.RevisionID)
	}
	if r := e.last(e.personal); !r.Failed || r.Reason != "apply.changed_meanwhile" {
		t.Fatalf("reported %+v", r)
	}
}

// Codex R5-M5. Two results the oracle of the matrix let pass, each made
// from a real cell's result by the change the reviewer described: the
// oracle must reject both. (1) A save given back in a failing application
// is an ordinary change; the result is given a mark. (2) The staging
// directory was changed before the exchange, and the user saved right
// after it; the result has that save moved from the path into the kept
// directory, the mark left.
func TestR5CodexM5TheOracleRejectsBothFalsePasses(t *testing.T) {
	t.Parallel()
	op := matrixOps[0]
	trace := runMatrix(t, matrixRun{op: op, fail: failMid}).trace
	index := func(b string) int {
		for i, x := range trace {
			if x == b+" "+matrixPath {
				return i
			}
		}
		t.Fatalf("no boundary %q in %v", b, trace)
		return -1
	}
	t.Run("a mark where nothing made the path uncertain", func(t *testing.T) {
		run := matrixRun{op: op, fail: failMid, at: map[int]action{index("held"): actionNamed("save by rename")}}
		res := runMatrix(t, run)
		if bad := res.check(run); len(bad) > 0 || len(res.cell.made) == 0 {
			t.Fatalf("the cell itself: %v (made %v)", bad, res.cell.made)
		}
		res.ledger.Uncertain = map[string]conflict{matrixPath: {}}
		if bad := res.check(run); len(bad) == 0 {
			t.Error("a mark nothing justifies passed the oracle")
		}
	})
	t.Run("the latest save displaced, the mark left", func(t *testing.T) {
		run := matrixRun{op: op, fail: failMid, at: map[int]action{
			index("rename"): actionNamed("staged replaced by rename"),
			index("after"):  actionNamed("save by rename"),
		}}
		res := runMatrix(t, run)
		if bad := res.check(run); len(bad) > 0 {
			t.Fatalf("the cell itself: %v", bad)
		}
		latest := res.files[matrixPath]
		if _, u := res.ledger.Uncertain[matrixPath]; !u || latest == "" || latest != res.cell.latest {
			t.Fatalf("the cell is not as the reviewer described: marked %v, the path holds %q, the latest is %q", u, latest, res.cell.latest)
		}
		files := map[string]string{}
		for p, c := range res.files {
			if p != matrixPath {
				files[p] = c
			}
		}
		files[asideDir+"/1-0/"+matrixPath] = latest
		res.files = files
		if bad := res.check(run); len(bad) == 0 {
			t.Error("the latest save, displaced into the kept directory with the mark left, passed the oracle")
		}
	})
}
