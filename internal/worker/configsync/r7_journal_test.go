//go:build darwin || linux

package configsync

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The binding of an application that did not end to its directory
// (ADR-037 J5/J7; Codex R7-H1): a journal is acted on only through
// ownJournal, on every branch of a look.

// stateBytes is what the record and the journal of sc hold on disk, byte
// for byte.
func (e *env) stateBytes(sc *Scope) []byte {
	e.t.Helper()
	var all []byte
	for _, name := range []string{ledgerFile, journalFile, logFile} {
		raw, err := os.ReadFile(filepath.Join(e.stateDir, ledgerDir, sc.ID, name))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			e.t.Fatal(err)
		}
		all = append(append(all, name...), raw...)
	}
	return all
}

// untouched says that nothing of the Worker's is in the personal
// directory given now: no mark, no staging directory, no file.
func (e *env) untouched() {
	e.t.Helper()
	entries, err := os.ReadDir(e.path("personal"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		e.t.Fatal(err)
	}
	for _, entry := range entries {
		e.t.Errorf("the Worker wrote %s in a directory the journal is not of", entry.Name())
	}
}

// stoppedAfterARemovalOfAVerifiedPlacement is the R7-H1 situation: a
// personal revision followed, the personal directory made anew, the
// revision's file written there (put) and verified, the user's removal of
// it right after, and a stop: a put journal of that directory stays.
func stoppedAfterARemovalOfAVerifiedPlacement(t *testing.T) *env {
	t.Helper()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b\n"})
	e.looks(2)
	if err := os.RemoveAll(e.path("personal")); err != nil {
		t.Fatal(err)
	}
	removed := false
	e.crashWhere(func(step, p string) error {
		if step == "held" && p == "a.md" && !removed && fileHolds(t, e.path("personal/a.md")) == "A\n" {
			removed = true
			e.remove("personal/a.md")
			panic(crash{})
		}
		return nil
	})
	if !removed || !e.journalLeft(e.personal) {
		t.Fatalf("removed %v, journal %v: the test does not run what it names", removed, e.journalLeft(e.personal))
	}
	return e
}

// lookTwiceWithinTheRetry looks, and looks again 2.1 s later while the
// failure of the first is remembered for 3.2 s: the second look is the
// stalled branch of follow.
func (e *env) lookTwiceWithinTheRetry(check func(look int)) {
	e.t.Helper()
	c := &clock{at: time.Now()}
	e.syncer.now, e.syncer.retryAfter = c.now, 3200*time.Millisecond
	for look := range 2 {
		_ = e.once()
		check(look)
		c.pass(2100 * time.Millisecond)
	}
}

// The deletion stands: in the personal directory of the Worker, and for
// another PC once it was published.
func (e *env) deletionStands() {
	e.t.Helper()
	e.someLooks(4)
	if got := fileHolds(e.t, e.path("personal/a.md")); got != "" {
		e.t.Fatalf("a.md was written again after the user removed it: %q", got)
	}
	e.holds("personal/b.md", "b\n")
	other := e.peer()
	other.plane.scopes = e.plane.scopes
	other.looks(2)
	if got := fileHolds(e.t, other.path("personal/a.md")); got != "" {
		e.t.Fatalf("the removal was not published: another PC has a.md %q", got)
	}
	other.holds("personal/b.md", "b\n")
}

// Codex R7-H1 (TestZZAfterVerified/stall). With the same state directory
// and another sync directory, the first look refuses the journal (another
// directory) and the second, within the retry time, took the stalled
// branch, which compared only the journal's revision: it rebound the
// record while the journal stayed, and back in the first directory the
// removed file was written again. Now neither look writes the record,
// the journal or the other directory, and the removal stands.
func TestR7CodexH1AStalledLookInAnotherSyncDirLeavesJournalAndRecord(t *testing.T) {
	t.Parallel()
	e := stoppedAfterARemovalOfAVerifiedPlacement(t)
	before := e.stateBytes(e.personal)
	first := e.syncDir
	e.syncDir = filepath.Join(t.TempDir(), "sync")
	e.restart()
	e.lookTwiceWithinTheRetry(func(look int) {
		if !bytes.Equal(e.stateBytes(e.personal), before) {
			t.Fatalf("look %d in another sync directory wrote the record or the journal", look)
		}
		e.untouched()
	})
	e.syncDir = first
	e.restart()
	e.deletionStands()
}

// The same in one sync directory: the personal directory with the journal
// is moved aside and another made at its path, two looks 2.1 s apart, and
// the first moved back.
func TestR7H1SameRootPersonalMovedAsideWhileAJournalWaits(t *testing.T) {
	t.Parallel()
	e := stoppedAfterARemovalOfAVerifiedPlacement(t)
	before := e.stateBytes(e.personal)
	aside := e.path("personal-aside")
	if err := os.Rename(e.path("personal"), aside); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(e.path("personal"), 0o755); err != nil {
		t.Fatal(err)
	}
	e.restart()
	e.lookTwiceWithinTheRetry(func(look int) {
		if !bytes.Equal(e.stateBytes(e.personal), before) {
			t.Fatalf("look %d in a directory made anew wrote the record or the journal", look)
		}
		e.untouched()
	})
	if err := os.Remove(e.path("personal")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(aside, e.path("personal")); err != nil {
		t.Fatal(err)
	}
	e.restart()
	e.deletionStands()
}

// journalDir is the mark the journal left for sc was written under (its
// "dir"), as a person reads it from journal.json.
func (e *env) journalDir(sc *Scope) string {
	e.t.Helper()
	raw, err := os.ReadFile(filepath.Join(e.stateDir, ledgerDir, sc.ID, journalFile))
	if err != nil {
		e.t.Fatal(err)
	}
	var head struct {
		Dir string `json:"dir"`
	}
	if err := json.Unmarshal(raw, &head); err != nil || head.Dir == "" {
		e.t.Fatalf("the journal names no mark: %v, %s", err, raw)
	}
	return head.Dir
}

// A journal of the owner's own directory is bound by the identity of the
// directory and by the mark in it, both (Codex R9-H3): the mark removed
// in place while a journal waits is evidence against the directory, and
// the journal is not taken up. Nothing is written, in the directory or in
// the record, look after look and after a restart. (Until the ninth
// review the identity alone decided where there is one, and such a
// journal was taken up: a directory made anew that the system gives the
// same identity has no mark either.)
//
// The way out is the runbook's: the directory is the journal's own, so
// the person writes the mark the journal names ("dir" in journal.json)
// back into .aeos-dir, and the next look takes the journal up.
func TestR9AMarkRemovedInPlaceLeavesTheJournalUntilItIsWrittenBack(t *testing.T) {
	t.Parallel()
	e := stoppedAfterARemovalOfAVerifiedPlacement(t)
	before := e.stateBytes(e.personal)
	mark := e.journalDir(e.personal)
	if got := fileHolds(t, e.path("personal/"+markFile)); got != mark+"\n" {
		t.Fatalf("the mark in the directory is %q and the journal names %q: the test does not run what it names", got, mark)
	}
	if err := os.Remove(e.path("personal/" + markFile)); err != nil {
		t.Fatal(err)
	}
	was := everything(t, e.path("personal"))
	for look := range 4 {
		err := e.once()
		if !errors.Is(err, errOtherDirectory) || !strings.Contains(err.Error(), "RECOVERY.md") || !strings.Contains(err.Error(), markFile) {
			t.Fatalf("look %d: %v; want the journal left for a directory with its mark, and where to read on", look, err)
		}
		if look == 1 {
			e.restart()
		}
	}
	if !bytes.Equal(e.stateBytes(e.personal), before) {
		t.Fatal("a look wrote the record or the journal of a directory without its mark")
	}
	if diff := sameEverything(was, everything(t, e.path("personal"))); diff != "" {
		t.Fatalf("a look changed the directory without its mark: %s", diff)
	}
	// The way out.
	if err := os.WriteFile(e.path("personal/"+markFile), []byte(mark+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.restart()
	e.deletionStands()
	if e.journalLeft(e.personal) {
		t.Fatal("the journal of this very directory, its mark written back, was not taken up")
	}
}

// No rebind while a journal exists (invariant 1). A journal of this very
// directory waits (its recovery failed and is remembered), and the mark
// of the directory is removed in place. The stalled look within the retry
// time used to rebind the record over the journal; now it waits
// (errUnfinished) and the record's directory stays. After the retry time
// the journal is still not taken up, and the record still not rebound:
// the directory has not the mark the journal was written under (R9-H3).
// With the mark written back the journal ends, and the record is of the
// directory it was of.
func TestR7NoRebindWhileAJournalExists(t *testing.T) {
	t.Parallel()
	e := stoppedAfterARemovalOfAVerifiedPlacement(t)
	c := &clock{at: time.Now()}
	e.syncer.now, e.syncer.retryAfter = c.now, 3200*time.Millisecond
	failing := errors.New("the disk said no")
	e.syncer.fault = func(step, p string) error { return failing }
	_ = e.once()
	e.syncer.fault = nil
	if !e.journalLeft(e.personal) {
		t.Fatal("the recovery did not fail: the test does not run what it names")
	}
	was := e.onDisk(e.personal).Dir
	mark := e.journalDir(e.personal)
	if err := os.Remove(e.path("personal/" + markFile)); err != nil {
		t.Fatal(err)
	}
	c.pass(2100 * time.Millisecond)
	if err := e.once(); !errors.Is(err, errUnfinished) {
		t.Fatalf("the stalled look: %v, want errUnfinished", err)
	}
	if l := e.onDisk(e.personal); l.Dir != was || !e.journalLeft(e.personal) {
		t.Fatalf("the record was rebound while a journal waits: dir %q (was %q), journal %v", l.Dir, was, e.journalLeft(e.personal))
	}
	c.pass(2100 * time.Millisecond)
	if err := e.once(); !errors.Is(err, errOtherDirectory) {
		t.Fatalf("the look after the retry time: %v, want the journal left for a directory with its mark", err)
	}
	if l := e.onDisk(e.personal); l.Dir != was || !e.journalLeft(e.personal) {
		t.Fatalf("after the retry time: dir %q (was %q), journal %v; want both as they were", l.Dir, was, e.journalLeft(e.personal))
	}
	if err := os.WriteFile(e.path("personal/"+markFile), []byte(mark+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c.pass(4 * time.Second)
	_ = e.once()
	_ = e.once()
	if e.journalLeft(e.personal) {
		t.Fatal("the journal was not taken up with the mark written back")
	}
	if l := e.onDisk(e.personal); l.Dir != was {
		t.Fatalf("the record is of %q now, was of %q", l.Dir, was)
	}
}

// The same with the personal directory copied, mark and all, into another
// sync directory (as RECOVERY advises for a move): the mark is the
// record's, so nothing rebinds, and only the judgement of the journal on
// the stalled branch stops the second look from reading the copy while
// the journal of the first directory waits.
func TestR7H1StalledLookInACopyWithTheMark(t *testing.T) {
	t.Parallel()
	e := stoppedAfterARemovalOfAVerifiedPlacement(t)
	before := e.stateBytes(e.personal)
	mark := fileHolds(t, e.path("personal/"+markFile))
	first := e.syncDir
	e.syncDir = filepath.Join(t.TempDir(), "sync")
	e.write("personal/"+markFile, mark)
	e.write("personal/b.md", "b\n")
	e.write("personal/c.md", "made in the copy\n")
	e.restart()
	sent := e.plane.attempts
	e.lookTwiceWithinTheRetry(func(look int) {
		if !bytes.Equal(e.stateBytes(e.personal), before) {
			t.Fatalf("look %d in a copy with the mark wrote the record or the journal", look)
		}
		entries, err := os.ReadDir(e.path("personal"))
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 3 {
			t.Fatalf("look %d wrote in the copy: %v", look, entries)
		}
	})
	if n := e.plane.attempts - sent; n != 0 {
		t.Fatalf("%d bundles were sent from the copy", n)
	}
	e.syncDir = first
	e.restart()
	e.deletionStands()
}
