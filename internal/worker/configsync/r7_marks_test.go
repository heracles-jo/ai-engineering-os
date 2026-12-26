//go:build darwin || linux

package configsync

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// Every mark carries its directory (binding invariants 3 and 4; Codex
// R7-H2, R5-H7B): what a mark says a path holds was found in the
// directory its In names, written in the same save, and resolve acts only
// there.

// savedOverAtTheMove makes the next look apply B over a.md and, right
// after the Worker's file is moved into shared/a.md, saves "same" there by
// rename: the path holds what the Worker did not put, and is marked
// (owner decision 28). It returns the identity of the shared directory
// the mark must name, read at the save of the mark ("marked").
func (e *env) savedOverAtTheMove() (in string) {
	e.t.Helper()
	saved := false
	var atMark string
	e.syncer.fault = func(step, p string) error {
		switch {
		case step == justMoved && p == "a.md" && !saved:
			saved = true
			saveByRename(e.t, e.path("shared/a.md"), "same\n")
		case step == "marked" && saved && atMark == "":
			atMark = e.onDisk(e.shared).Uncertain["a.md"].In
		}
		return nil
	}
	_ = e.once()
	e.syncer.fault = nil
	if !saved || !e.stillWaits(e.shared, "a.md") {
		e.t.Fatalf("saved %v, waits %v: the test does not run what it names", saved, e.stillWaits(e.shared, "a.md"))
	}
	if want := e.selfOf("shared"); atMark != want {
		e.t.Fatalf("the mark was saved naming the directory %q, want %q (the one it was found in), in the same save", atMark, want)
	}
	return atMark
}

// Codex R7-H2 (TestZZWrongBoundAfterStop). Shared revision A followed in
// X, whose a.md the user changed to "same". The same state directory
// with Y, holding A as it was; revision B received there, and "same"
// saved over the Worker's file right after its move: marked, in Y. Back
// in X, resolve --theirs before any look found "same" in X too, and the
// directory the record was bound to was X's (the binding was a later
// step than the mark): it put B over X's save and ended Y's mark. Now the
// mark names Y in its own save; in X nothing is changed and the mark
// stays, until a look in X found what is there; then resolve acts.
//
// The review stopped the look after the journal's removal and before the
// binding was refreshed. There is no seam there; the mark is checked at
// its own save instead ("marked", savedOverAtTheMove), which is where the
// binding is written now.
func TestR7CodexH2AMarkCarriesTheDirectoryItWasFoundIn(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.shared}
	e.plane.publish(e.shared, map[string]string{"a.md": "A\n", "b.md": "b\n"})
	e.looks(2)
	e.write("shared/a.md", "same\n")
	x := e.syncDir
	e.syncDir = filepath.Join(t.TempDir(), "sync")
	e.write("shared/a.md", "A\n")
	e.write("shared/b.md", "b\n")
	e.restart()
	e.mustOnce()
	e.plane.publish(e.shared, map[string]string{"a.md": "B\n", "b.md": "b\n"})
	inY := e.savedOverAtTheMove()

	e.syncDir = x
	e.restart()
	for _, mine := range []bool{false, true} {
		if _, err := ResolveIn(context.Background(), e.stateDir, ScopeShared, "a.md", mine); err == nil {
			t.Fatalf("mine %v: resolved in X a mark found in Y", mine)
		}
		e.holds("shared/a.md", "same\n")
		if c := e.onDisk(e.shared).Uncertain["a.md"]; c.In != inY {
			t.Fatalf("the mark of Y was changed by a refused command: %+v", c)
		}
	}
	e.mustOnce()
	if c := e.onDisk(e.shared).Uncertain["a.md"]; c.In != e.selfOf("shared") || c.Mine != sha256Hex([]byte("same\n")) {
		t.Fatalf("the look in X did not record what it found there: %+v", c)
	}
	if _, err := ResolveIn(context.Background(), e.stateDir, ScopeShared, "a.md", false); err != nil {
		t.Fatal(err)
	}
	e.holds("shared/a.md", "B\n")
}

// The same with the shared directory swapped at its path in one sync
// directory: S1 moved aside, S2 made with A's files, the mark made in S2,
// then S1 put back.
func TestR7H2SharedSwappedInTheSameRoot(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.shared}
	e.plane.publish(e.shared, map[string]string{"a.md": "A\n", "b.md": "b\n"})
	e.looks(2)
	e.write("shared/a.md", "same\n")
	if err := os.Rename(e.path("shared"), e.path("shared-1")); err != nil {
		t.Fatal(err)
	}
	e.write("shared/a.md", "A\n")
	e.write("shared/b.md", "b\n")
	e.mustOnce()
	e.plane.publish(e.shared, map[string]string{"a.md": "B\n", "b.md": "b\n"})
	e.savedOverAtTheMove()
	if err := os.Rename(e.path("shared"), e.path("shared-2")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(e.path("shared-1"), e.path("shared")); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveIn(context.Background(), e.stateDir, ScopeShared, "a.md", false); err == nil {
		t.Fatal("resolved in S1 a mark found in S2")
	}
	e.holds("shared/a.md", "same\n")
	e.waits(e.shared, "a.md")
	e.mustOnce()
	if _, err := ResolveIn(context.Background(), e.stateDir, ScopeShared, "a.md", false); err != nil {
		t.Fatal(err)
	}
	e.holds("shared/a.md", "B\n")
}

// A personal directory made anew, with no journal: the record is rebound,
// the directory marked and the revision's files placed, and every mark
// that was kept names the new directory after that look (sees).
//
// The directory that is removed is held open until the test ends. A file
// system may give the number of a removed directory to the next one made
// (ext4 does, at once, when nothing else was made in between; APFS never
// does), and then the two have one identity and a mark that was never
// written again would pass for one that follows. A number is not given
// out again while its directory is open, so here the directory made anew
// is another one by its identity on both. What the Worker concludes when
// the identity is the same is TestADirectoryMadeAnewIsANewOneWhateverItsIdentity.
func TestR7PersonalMadeAnewIsReboundAndMarksFollow(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	e.uncertainAt(e.personal, "a.md", "mine\n")
	old := e.onDisk(e.personal).Uncertain["a.md"].In
	held, err := os.Open(e.path("personal"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { held.Close() })
	if err := os.RemoveAll(e.path("personal")); err != nil {
		t.Fatal(err)
	}
	e.mustOnce()
	l := e.onDisk(e.personal)
	if len(l.Uncertain) == 0 {
		t.Fatal("the mark was lost with the directory")
	}
	now := e.selfOf("personal")
	for p, c := range l.Uncertain {
		if c.In != now || c.In == old {
			t.Fatalf("%s: the mark names %q after the look, want the new directory %q", p, c.In, now)
		}
	}
}

// Commands before the first look after another sync directory: in the
// personal scope ErrOtherDirectory, in the shared one the waiting path is
// refused; no file changes.
func TestR7CommandsBeforeTheFirstLookAfterAnotherSyncDir(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	e.uncertainAt(e.personal, "a.md", "mine\n")
	e.uncertainAt(e.shared, "a.md", "same\n")
	e.syncDir = filepath.Join(t.TempDir(), "sync")
	e.write("personal/a.md", "mine\n")
	e.write("shared/a.md", "same\n")
	e.restart()
	for _, mine := range []bool{false, true} {
		if _, err := ResolveIn(context.Background(), e.stateDir, ScopePersonal, "a.md", mine); err == nil {
			t.Fatalf("personal, mine %v: resolved in another sync directory", mine)
		}
		if _, err := ResolveIn(context.Background(), e.stateDir, ScopeShared, "a.md", mine); err == nil {
			t.Fatalf("shared, mine %v: resolved in another sync directory", mine)
		}
	}
	e.holds("personal/a.md", "mine\n")
	e.holds("shared/a.md", "same\n")
	e.waits(e.personal, "a.md")
	e.waits(e.shared, "a.md")
}
