//go:build darwin || linux

package configsync

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Codex R5-M1, continued in the eighth review: what the Worker kept aside
// is flushed before the journal that tells of it goes, whatever interrupts
// the run in between, and whatever kind of journal it is.

// keptScope is a directory of a scope with a staging directory left in
// it (.aeos-tmp/0), a record at the revision "from", and a tree whose
// seam is fault.
func keptScope(t *testing.T) (dir, state string, l *ledger, tr func(fault func(step, p string) error) tree) {
	t.Helper()
	dir, state = t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, tmpDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, tmpDir, "0"), []byte("B\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	led := ledger{Version: ledgerVersion, ScopeID: "s", Kind: "user", RevisionID: "r-from", GitCommit: matrixFrom}
	if err := led.forged(state); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	return dir, state, &led, func(fault func(step, p string) error) tree {
		return tree{root: root, fault: fault}
	}
}

// keptFlushed says whether a directory of the kept directory is among
// the directories flushed.
func keptFlushed(flushed []string) bool {
	for _, p := range flushed {
		if strings.HasPrefix(p, asideDir+"/") {
			return true
		}
	}
	return false
}

// A journal of version 1, of an application that ended, is taken over, and
// its staging directory is kept
// whole; the name it is kept as is recorded. The recovery is interrupted
// after the mark, before the names are flushed. The next recovery reads
// that record, though the journal is of version 1, and flushes the
// directories of what was kept before the journal goes (TestZZV1Kept,
// twice).
func TestR8CodexM1AVersionOneJournalKeepsItsFlushesOverAStop(t *testing.T) {
	t.Parallel()
	dir, state, l, tr := keptScope(t)
	head := map[string]any{"version": 1, "fromCommit": matrixTo, "toCommit": matrixFrom,
		"changes": []change{{Path: "a.md", Before: sha256Hex([]byte("A\n")), After: sha256Hex([]byte("B\n"))}}}
	raw, _ := json.Marshal(head)
	if err := os.WriteFile(filepath.Join(state, journalFile), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	a := application{dir: state, l: l, undo: func(p *placer) error { return p.undo() }}
	noted, stopped := false, false
	func() {
		defer func() {
			if r := recover(); r != nil {
				if _, ours := r.(crash); !ours {
					panic(r)
				}
				stopped = true
			}
		}()
		_ = tr(func(step, p string) error {
			switch step {
			case "note":
				noted = noted || strings.HasPrefix(p, asideDir+"/")
			case "marked":
				panic(crash{})
			}
			return nil
		}).takeUp(a)
	}()
	if !noted || !stopped {
		t.Fatalf("the first recovery did not go as the reproduction says: kept recorded %v, stopped %v", noted, stopped)
	}
	if len(keptAside(t, dir)) != 1 {
		t.Fatalf("kept: %q", keptAside(t, dir))
	}
	var flushed []string
	err := tr(func(step, p string) error {
		if step == "flushdir" {
			if _, err := os.Stat(filepath.Join(state, journalFile)); err == nil {
				flushed = append(flushed, p)
			}
		}
		return nil
	}).takeUp(a)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(state, journalFile)); err == nil {
		t.Fatal("the journal stays")
	}
	if !keptFlushed(flushed) {
		t.Fatalf("the directory that kept the staging directory was not flushed before the journal went: %q", flushed)
	}
}

// No journal, and a staging directory left: it is kept whole. The flush
// of the names fails. The keeping is told in a journal, which stays: the
// next start flushes the directories of what was kept, though nothing is
// left at .aeos-tmp to find it by.
func TestR8CodexM1AKeepingWithoutAnApplicationIsFlushedAfterAFailedFlush(t *testing.T) {
	t.Parallel()
	dir, state, l, tr := keptScope(t)
	a := application{dir: state, l: l, undo: func(p *placer) error { return p.undo() }}
	failed := false
	err := tr(func(step, p string) error {
		if step == "flushdir" && !failed {
			failed = true
			return errors.New("the names could not be flushed")
		}
		return nil
	}).takeUp(a)
	if !failed || err == nil {
		t.Fatalf("the flush did not fail (%v): the test does not run what it names", err)
	}
	if len(keptAside(t, dir)) != 1 {
		t.Fatalf("kept: %q", keptAside(t, dir))
	}
	var flushed []string
	err = tr(func(step, p string) error {
		if step == "flushdir" {
			flushed = append(flushed, p)
		}
		return nil
	}).takeUp(a)
	if err != nil {
		t.Fatal(err)
	}
	if !keptFlushed(flushed) {
		t.Fatalf("the directory that kept the staging directory was not flushed by the next start: %q", flushed)
	}
	if _, err := os.Stat(filepath.Join(state, journalFile)); err == nil {
		t.Fatal("a journal stays after the flush")
	}
	// Nothing left to keep: a start does nothing, and writes no journal.
	flushed = nil
	if err := tr(func(step, p string) error {
		if step == "flushdir" {
			flushed = append(flushed, p)
		}
		return nil
	}).takeUp(a); err != nil || len(flushed) != 0 {
		t.Fatalf("a start with nothing left flushed %q (%v)", flushed, err)
	}
}

// An application begins where a staging directory was left: that one is
// kept whole, under the new journal. Then the beginning fails (the log
// cannot be flushed when the new staging directory is recorded). The
// journal's head is not removed with the record of the keeping in it: it
// is taken up at once, and the directories of what was kept are flushed
// before it goes.
func TestR8CodexM1AFailedBeginningKeepsTheJournalThatToldOfAKeeping(t *testing.T) {
	t.Parallel()
	dir, state, l, tr := keptScope(t)
	noted, syncs := false, 0
	logSyncFaults.Store(state, func() error {
		if !noted {
			return nil
		}
		// The first flush after the record of the keeping is the
		// keeping's own; the next is of the new staging directory.
		if syncs++; syncs == 2 {
			return errors.New("the log could not be flushed")
		}
		return nil
	})
	t.Cleanup(func() { logSyncFaults.Delete(state) })
	var flushed []string
	a := application{
		dir: state, l: l,
		content: func(string) ([]byte, bool) { return []byte("B\n"), true },
		undo:    func(p *placer) error { return p.undo() },
		record:  func() error { return errors.New("not reached") },
	}
	j := &journal{Version: journalVersion, FromCommit: matrixFrom, ToCommit: matrixTo,
		Changes: []change{{Path: "a.md", Before: sha256Hex([]byte("A\n")), After: sha256Hex([]byte("B\n"))}}}
	err := tr(func(step, p string) error {
		switch step {
		case "note":
			noted = noted || strings.HasPrefix(p, asideDir+"/")
		case "flushdir":
			if _, err := os.Stat(filepath.Join(state, journalFile)); err == nil {
				flushed = append(flushed, p)
			}
		}
		return nil
	}).apply(a, j)
	if err == nil || !noted || syncs < 2 {
		t.Fatalf("the beginning did not fail as the test says (%v; kept recorded %v, flushes %d)", err, noted, syncs)
	}
	if len(keptAside(t, dir)) != 1 {
		t.Fatalf("kept: %q", keptAside(t, dir))
	}
	if !keptFlushed(flushed) {
		t.Fatalf("the directory that kept the staging directory was not flushed before the journal went: %q (%v)", flushed, err)
	}
	if _, serr := os.Stat(filepath.Join(state, journalFile)); serr == nil {
		t.Fatalf("the journal stays: %v", err)
	}
	if fileHoldsOrNone(dir, "a.md") != "A\n" {
		t.Fatal("the path was changed by an application that did not begin")
	}
}
