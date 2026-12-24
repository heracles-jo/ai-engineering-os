package configsync

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// The reproductions of the second review of P1-003J, each as it was
// reported (ADR-037 A). Each failed on the code before the placement of
// ADR-037 A was rebuilt.

// atFirstOwn returns a Worker that follows the first revision of the
// owner's own scope, with the second published.
func atFirstOwn(t *testing.T, first, second map[string]string) (e *env, one, two *Revision) {
	t.Helper()
	e = newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	one = e.plane.publish(e.personal, first)
	e.looks(2)
	two = e.plane.publish(e.personal, second)
	return e, one, two
}

// stopAt runs a look that panics (crash) at the step fault says, and
// returns whether it did.
func (e *env) stopAt(fault func(step, path string) error) (stopped bool) {
	e.t.Helper()
	e.syncer.fault = fault
	defer func() {
		if r := recover(); r != nil {
			if _, ours := r.(crash); !ours {
				panic(r)
			}
			stopped = true
		}
	}()
	_ = e.once()
	return false
}

// restart is a Worker started again on the same directories.
func (e *env) restart() {
	e.syncer = e.newSyncer()
}

func (e *env) holds(rel, want string) {
	e.t.Helper()
	if got := fileHolds(e.t, e.path(rel)); got != want {
		e.t.Fatalf("%s: %q; want %q", rel, got, want)
	}
}

func (e *env) conflicting(sc *Scope, p string) {
	e.t.Helper()
	if _, ok := e.ledger(sc).Conflicts[p]; !ok {
		e.t.Fatalf("%s is no conflict: %+v", p, e.ledger(sc).Conflicts)
	}
}

// waits says that p is uncertain in the record of sc (owner decision 28,
// ADR-037 A 2): it waits for the user, and is no ordinary conflict.
func (e *env) waits(sc *Scope, p string) {
	e.t.Helper()
	l := e.ledger(sc)
	if _, ok := l.Uncertain[p]; !ok {
		e.t.Fatalf("%s is not marked uncertain: %+v (conflicts %+v)", p, l.Uncertain, l.Conflicts)
	}
}

// justMoved is the step right after the Worker moved a file to or from a
// path, before it read what is at the two ends of the move.
const justMoved = "after"

// unsure returns the paths that are uncertain in the record of sc, sorted.
func (e *env) unsure(sc *Scope) []string {
	e.t.Helper()
	var out []string
	for p := range e.ledger(sc).Uncertain {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// stampsTellHere says whether a look's stamp tells a file written again
// on this system.
func stampsTellHere() bool { return stampsTell() }

// keptLink says that the kept directory of the scope dir holds one entry,
// the link to target that stood where the staging directory goes: it was
// not followed and not deleted (ADR-037 A 5).
func (e *env) keptLink(dir, target string) {
	e.t.Helper()
	n := 0
	for p, content := range e.listing() {
		if !strings.HasPrefix(p, dir+"/"+asideDir+"/") {
			continue
		}
		n++
		if !strings.HasSuffix(p, "/"+tmpDir) || content != "-> "+target {
			e.t.Fatalf("kept %s: %q; want the link to %s", p, content, target)
		}
	}
	if n != 1 {
		e.t.Fatalf("%d entries are kept; want the link alone", n)
	}
}

// Codex H1: an undoing of a removal that failed is undone at the start
// that follows, from what the journal says the Worker took out; it never
// becomes a removal that is published.
func TestH1AFailedUndoingOfARemovalIsNeverPublished(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "B\n"}, map[string]string{"a.md": "A2\n", "c.md": "C\n"})
	e.syncer.fault = func(step, p string) error {
		switch {
		// Right after the last file was put: the two before it are
		// changed already (the changes of a batch are judged first, then
		// made).
		case step == "after" && p == "c.md", step == "undo" && p == "b.md":
			return errors.New("the disk said no")
		}
		return nil
	}
	_ = e.once()
	if r := e.last(e.personal); r.Reason != "apply.not_undone" {
		t.Fatalf("reported %+v", r)
	}
	// What was taken out of b.md is in the staging directory still: an
	// undoing that failed empties nothing.
	if !e.staged("personal", "B\n") {
		t.Fatal("what was taken out of b.md is gone from the staging directory")
	}
	e.restart()
	e.plane.publish(e.personal, map[string]string{"a.md": "A3\n", "b.md": "B\n", "c.md": "C\n"})
	e.looks(3)
	e.wantFiles(map[string]string{"personal/a.md": "A3\n", "personal/b.md": "B\n", "personal/c.md": "C\n"})
	e.nothingPublished()
}

// Codex H2: a write at the path right after the Worker put its file
// there, before the Worker read it there, is what the path holds, and
// waits for the user (owner decision 28), whatever it holds: another
// path's content too. It is never published, nor kept aside, nor undone.
func TestH2AWriteAfterTheExchangeStaysAsAConflict(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, path, content string }{
		{"written into the file put in place", "a.md", "mine\n"},
		{"written into the file made", "c.md", "mine\n"},
		{"another path's content written into it", "a.md", "B\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e, one, two := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "B\n"}, map[string]string{"a.md": "A2\n", "c.md": "C\n"})
			hit := false
			e.syncer.fault = func(step, p string) error {
				if step == "after" && p == c.path && !hit {
					hit = true
					writeInPlace(t, e.path("personal/"+c.path), c.content)
				}
				return nil
			}
			_ = e.once()
			if !hit {
				t.Fatal("the application never reached the step")
			}
			if r := e.last(e.personal); !r.Failed || r.Reason != "apply.changed_meanwhile" || r.FailedRevisionID != two.ID || r.AppliedRevisionID != one.ID {
				t.Fatalf("reported %+v", r)
			}
			e.holds("personal/"+c.path, c.content)
			e.waits(e.personal, c.path)
			if got := keptFiles(t, e.path("personal")); len(got) != 0 {
				t.Fatalf("kept %+v", got)
			}
			e.syncer.fault = nil
			e.looks(3)
			e.holds("personal/"+c.path, c.content)
			e.waits(e.personal, c.path)
			e.nothingPublished()
		})
	}
}

// Codex H2: of three saves by rename around the exchange, the latest is
// in place, and a save that came out of an exchange and is not the latest
// is kept, by the path's name: one saved right before the exchange (it
// comes out of it), one right before it is given its place back (it comes
// out of that exchange, and the first is in place), one right before the
// second is given its place (it replaces the first where the user saved
// it, as any save replaces the one before; it comes out, and goes in place
// last). The boundary is the last before each exchange (the seam "rename":
// after the Worker read what the path holds and recorded the move).
func TestH2ThreeSavesAroundTheExchange(t *testing.T) {
	t.Parallel()
	e, first, second := atFirst(t)
	exchanges := 0
	e.syncer.fault = func(step, p string) error {
		if p != "a.md" || step != "rename" {
			return nil
		}
		exchanges++
		if exchanges <= 3 {
			saveByRename(t, e.path("shared/a.md"), fmt.Sprintf("save%d\n", exchanges))
		}
		return nil
	}
	_ = e.once()
	if exchanges != 4 {
		t.Fatalf("%d exchanges", exchanges)
	}
	e.holds("shared/a.md", "save3\n")
	got := keptFiles(t, e.path("shared"))
	sort.Slice(got, func(i, j int) bool { return got[i].content < got[j].content })
	if want := []kept{{"a.md", "save2\n"}}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("kept %+v; want %+v", got, want)
	}
	if r := e.last(e.shared); !r.Failed || r.Reason != "apply.changed_meanwhile" || r.FailedRevisionID != second.ID || r.AppliedRevisionID != first.ID {
		t.Fatalf("reported %+v", r)
	}
}

// Codex H3: a file the Worker put in place and the user removed right
// after, before the Worker read it there, is not made again by the
// undoing: the removal waits for the user (owner decision 28), and a later
// revision is not put there either.
func TestH3ARemovalAfterTheExchangeIsNotUndone(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "B\n"}, map[string]string{"a.md": "A2\n", "b.md": "B2\n"})
	hit := false
	e.syncer.fault = func(step, p string) error {
		if step == "after" && p == "a.md" && !hit {
			hit = true
			e.remove("personal/a.md")
		}
		return nil
	}
	_ = e.once()
	e.holds("personal/a.md", "")
	e.waits(e.personal, "a.md")
	e.syncer.fault = nil
	e.plane.publish(e.personal, map[string]string{"a.md": "Y\n", "b.md": "B2\n"})
	e.looks(3)
	e.holds("personal/a.md", "")
	e.holds("personal/b.md", "B2\n")
	e.waits(e.personal, "a.md")
	e.nothingPublished()
}

// Codex H3: the same, the file removed after it was put in place, while
// the next path is placed and fails: the undoing does not put the old
// file back where the user removed the Worker's. The Worker had read its
// file at the path before the user removed it, so the removal is a change
// of this PC like any other and the path is not marked (Codex R4-M3, the
// second observation; until then this test asked for the mark). The other
// PC changed the file too: the looks that follow record that as an
// ordinary conflict, and neither side's is published or put in place.
func TestH3ARemovalBeforeTheUndoingIsNotUndone(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "B\n"}, map[string]string{"a.md": "A2\n", "b.md": "B2\n"})
	failed := false
	e.syncer.fault = func(step, p string) error {
		if step == "after" && p == "b.md" && !failed {
			failed = true
			e.remove("personal/a.md")
			return errors.New("the disk said no")
		}
		return nil
	}
	_ = e.once()
	e.holds("personal/a.md", "")
	e.holds("personal/b.md", "B\n")
	if u := e.unsure(e.personal); len(u) != 0 {
		t.Fatalf("a removal the user made after the Worker's file was in place is marked: %v", u)
	}
	e.syncer.fault = nil
	e.looks(3)
	e.holds("personal/a.md", "")
	if u := e.unsure(e.personal); len(u) != 0 {
		t.Fatalf("marked after the looks: %v", u)
	}
	if _, ok := e.ledger(e.personal).Conflicts["a.md"]; !ok {
		t.Fatalf("a removal here and a change on the other PC are no conflict: %+v", e.ledger(e.personal).Conflicts)
	}
	e.nothingPublished()
}

// Codex H4, after a stop: a staging directory that is not the one the
// Worker made (another directory took its place while the Worker was
// stopped) is not taken up: nothing in it is the Worker's, though a file
// there has a name the Worker gives and the content a path held before.
// All of it is kept.
func TestH4AStagingDirectoryReplacedWhileStoppedIsKept(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n"}, map[string]string{"a.md": "A2\n"})
	if !e.stopAt(func(step, p string) error {
		if step == "commit" {
			panic(crash{})
		}
		return nil
	}) {
		t.Fatal("the look did not stop")
	}
	staging := e.path("personal/" + tmpDir)
	if err := os.Rename(staging, staging+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(staging, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staging, "0"), []byte("A\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.restart()
	e.looks(2)
	e.holds("personal/a.md", "A2\n")
	found := false
	for _, k := range keptFiles(t, e.path("personal")) {
		if k.content == "A\n" {
			found = true
		}
	}
	if !found {
		t.Fatalf("the file of the other directory is not kept: %+v", keptFiles(t, e.path("personal")))
	}
}

// staged says whether a file of the staging directory of scope dir holds
// content.
func (e *env) staged(dir, content string) bool {
	e.t.Helper()
	entries, err := os.ReadDir(e.path(dir + "/" + tmpDir))
	if err != nil {
		return false
	}
	for _, en := range entries {
		if raw, err := os.ReadFile(e.path(dir + "/" + tmpDir + "/" + en.Name())); err == nil && string(raw) == content {
			return true
		}
	}
	return false
}

// Codex H4: the staging directory replaced by a link at the first
// staging: nothing is written where the link points.
func TestH4AStagingDirectoryReplacedByALinkIsNotWrittenThrough(t *testing.T) {
	t.Parallel()
	e, first, _ := atFirst(t)
	hit := false
	e.syncer.fault = func(step, p string) error {
		if step == "stage" && !hit {
			hit = true
			if err := os.Mkdir(e.path("shared/other"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(e.path("shared/" + tmpDir)); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("other", e.path("shared/"+tmpDir)); err != nil {
				t.Fatal(err)
			}
		}
		return nil
	}
	_ = e.once()
	if !hit {
		t.Fatal("the application never reached the step")
	}
	if entries, err := os.ReadDir(e.path("shared/other")); err != nil || len(entries) != 0 {
		t.Fatalf("other: %v, %v", entries, err)
	}
	if r := e.last(e.shared); !r.Failed || r.AppliedRevisionID != first.ID {
		t.Fatalf("reported %+v", r)
	}
	// The link is kept as a link, not deleted (ADR-037 A 5).
	e.keptLink("shared", "other")
	e.wantFilesButKept(withFirst)
	e.syncer.fault = nil
	e.mustOnce()
	e.keptLink("shared", "other")
	e.wantFilesButKept(withSecond)
}

// Codex H5: a staged file replaced right before the exchange, by a rename
// or by a link, is not put in place: verified by its identity and content
// right before (owner decision 28), it is no longer the Worker's.
func TestH5AStagedFileReplacedBeforeTheExchangeIsNotPlaced(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"a rename", "a link"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			e, first, second := atFirst(t)
			hit := false
			staged := e.path("shared/" + tmpDir + "/0")
			e.syncer.fault = func(step, p string) error {
				if step == "swap" && p == "a.md" && !hit {
					hit = true
					if how == "a rename" {
						other := e.path("shared/" + tmpDir + "/x")
						if err := os.WriteFile(other, []byte("unsigned\n"), 0o644); err != nil {
							t.Fatal(err)
						}
						if err := os.Rename(other, staged); err != nil {
							t.Fatal(err)
						}
					} else {
						if err := os.Remove(staged); err != nil {
							t.Fatal(err)
						}
						if err := os.Symlink("../mine.md", staged); err != nil {
							t.Fatal(err)
						}
					}
				}
				return nil
			}
			_ = e.once()
			if !hit {
				t.Fatal("the application never reached the step")
			}
			if info, err := os.Lstat(e.path("shared/a.md")); err != nil || !info.Mode().IsRegular() {
				t.Fatalf("a.md: %v, %v", info, err)
			}
			e.holds("shared/a.md", "a1\n")
			if r := e.last(e.shared); !r.Failed || r.Reason != "apply.failed" || r.FailedRevisionID != second.ID || r.AppliedRevisionID != first.ID {
				t.Fatalf("reported %+v", r)
			}
			if err := os.RemoveAll(e.path("shared/" + asideDir)); err != nil {
				t.Fatal(err)
			}
			e.syncer.fault = nil
			e.mustOnce()
			e.wantFiles(withSecond)
		})
	}
}

// Codex H5, with owner decision 28: the staged file changed in place
// after it was verified and before the exchange, the Worker stopped right
// after the exchange. After the start that follows, what the path holds
// is not what the Worker verified: it stays, waits for the user, and is
// never published (the owner accepted that such damage stays in place so).
func TestH5AStagedFileChangedAfterItWasVerifiedIsAConflict(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "B\n"}, map[string]string{"a.md": "A2\n", "b.md": "B2\n"})
	changed := false
	stopped := e.stopAt(func(step, p string) error {
		switch {
		case step == "exchange" && p == "a.md" && !changed:
			changed = true
			writeInPlace(t, e.path("personal/"+tmpDir+"/0"), "not what was verified\n")
		case step == "after" && p == "a.md":
			panic(crash{})
		}
		return nil
	})
	if !stopped {
		t.Fatal("the application did not stop where the test stops it")
	}
	e.restart()
	e.looks(3)
	e.holds("personal/a.md", "not what was verified\n")
	e.holds("personal/b.md", "B2\n")
	e.waits(e.personal, "a.md")
	e.nothingPublished()
}

// Codex H8: saves made before the Worker put anything in place are not
// undone after a stop, though they hold what the revision was to put
// there: the journal says the Worker put nothing there.
func TestH8SavesBeforeAnyExchangeAreNotUndoneAfterAStop(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n"}, map[string]string{"a.md": "new\n", "c.md": "C\n"})
	saved := false
	stopped := e.stopAt(func(step, p string) error {
		switch {
		case step == "place" && p == "a.md" && !saved:
			saved = true
			writeInPlace(t, e.path("personal/a.md"), "new\n")
			writeInPlace(t, e.path("personal/c.md"), "C\n")
		case step == "swap" && p == "a.md":
			panic(crash{})
		}
		return nil
	})
	if !stopped {
		t.Fatal("the application did not stop where the test stops it")
	}
	e.restart()
	e.plane.publish(e.personal, map[string]string{"a.md": "Y\n", "c.md": "Z\n"})
	e.looks(3)
	l := e.ledger(e.personal)
	for p, want := range map[string]string{"a.md": "new\n", "c.md": "C\n"} {
		got := fileHolds(t, e.path("personal/"+p))
		if _, conflicting := l.Conflicts[p]; got != want && !conflicting {
			t.Fatalf("%s: %q, no conflict; the save %q is lost", p, got, want)
		}
		if got != want {
			t.Fatalf("%s: %q; want the save %q", p, got, want)
		}
	}
}

// Codex H9: a file that is at a name of the staging directory before the
// Worker makes its own there is not the Worker's: it is kept, not
// removed, under its own name (the name says nothing of which path's it
// is: Codex H9 of the third review).
func TestH9AStagedNameTakenBeforeIsNotTheWorkers(t *testing.T) {
	t.Parallel()
	e, first, second := atFirst(t)
	hit := false
	e.syncer.fault = func(step, p string) error {
		if step == "stage" && p == "a.md" && !hit {
			hit = true
			writeInPlace(t, e.path("shared/"+tmpDir+"/0"), "unknown\n")
		}
		return nil
	}
	_ = e.once()
	if !hit {
		t.Fatal("the application never reached the step")
	}
	if r := e.last(e.shared); !r.Failed || r.Reason != "apply.failed" || r.FailedRevisionID != second.ID || r.AppliedRevisionID != first.ID {
		t.Fatalf("reported %+v", r)
	}
	if got := keptFiles(t, e.path("shared")); fmt.Sprint(got) != fmt.Sprint([]kept{{"0", "unknown\n"}}) {
		t.Fatalf("kept %+v", got)
	}
	e.wantFilesButKept(withFirst)
}

// Owner decision 28: where the path does not hold the Worker's file with
// its content after the exchange, what is there stays and waits for the
// user; the other paths of the revision are undone (all or nothing), and
// the revision fails as changed meanwhile. The try that follows applies
// the rest, the path still waiting; nothing publishes it, after a restart
// and a later revision either, until the user resolves it.
func TestDecision28ARevisionWithAPathNotAsPlaced(t *testing.T) {
	t.Parallel()
	e, one, two := atFirstOwn(t, map[string]string{"a.md": "a1\n", "b.md": "b1\n"}, map[string]string{"a.md": "a2\n", "b.md": "b2\n"})
	hit := false
	e.syncer.fault = func(step, p string) error {
		if step == "after" && p == "a.md" && !hit {
			hit = true
			writeInPlace(t, e.path("personal/a.md"), "mine\n")
		}
		return nil
	}
	_ = e.once()
	if !hit {
		t.Fatal("the application never reached the step")
	}
	if r := e.last(e.personal); !r.Failed || r.Reason != "apply.changed_meanwhile" || r.FailedRevisionID != two.ID || r.AppliedRevisionID != one.ID || len(r.Conflicts) != 1 || r.Conflicts[0].Path != "a.md" {
		t.Fatalf("reported %+v", r)
	}
	if l := e.ledger(e.personal); l.RevisionID != one.ID {
		t.Fatalf("the record names %s", l.RevisionID)
	}
	e.wantFiles(map[string]string{"personal/a.md": "mine\n", "personal/b.md": "b1\n"})
	e.waits(e.personal, "a.md")

	e.syncer.fault = nil
	e.looks(2)
	e.wantFiles(map[string]string{"personal/a.md": "mine\n", "personal/b.md": "b2\n"})
	if l := e.ledger(e.personal); l.RevisionID != two.ID {
		t.Fatalf("the record names %s after the try that follows", l.RevisionID)
	}
	e.waits(e.personal, "a.md")

	e.restart()
	e.looks(2)
	e.waits(e.personal, "a.md")
	e.plane.publish(e.personal, map[string]string{"a.md": "a3\n", "b.md": "b3\n"})
	e.looks(3)
	e.wantFiles(map[string]string{"personal/a.md": "mine\n", "personal/b.md": "b3\n"})
	e.waits(e.personal, "a.md")
	e.nothingPublished()
}

// Codex M5: a file put in the Worker's staging directory with a long name
// is kept under that name (the kept directory gives it a directory of its
// own, not a longer name), where nothing is renamed without replacing
// either: the look ends. (A staging directory left with no journal is kept
// whole, as it is: TestAStagingDirectoryNoJournalTellsOfIsKeptWhole.)
func TestM5ALongNameLeftInStagingIsKept(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirst(t)
	long := strings.Repeat("x", 250)
	put := false
	e.syncer.fault = func(step, p string) error {
		if step == "stage" && !put {
			put = true
			e.write("shared/"+tmpDir+"/"+long, "unknown\n")
		}
		return noSwap(step, p)
	}
	_ = e.once()
	if got := keptFiles(t, e.path("shared")); fmt.Sprint(got) != fmt.Sprint([]kept{{long, "unknown\n"}}) {
		t.Fatalf("kept %+v", got)
	}
	e.wantFilesButKept(withSecond)
}

// Codex M6: a removal whose file held a save is put back where the file
// system has neither an exchange nor links: the Worker says so. The
// revision changes nothing but that removal (the third review: another
// change of the revision could give the warning by itself).
func TestM6APutBackWithNothingHeldIsWarned(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.shared}
	e.plane.publish(e.shared, map[string]string{"keep.md": "k\n", "b.md": "b1\n"})
	e.looks(2)
	e.plane.publish(e.shared, map[string]string{"keep.md": "k\n"})
	var logs bytes.Buffer
	e.syncer.log = slog.New(slog.NewJSONHandler(&logs, nil))
	saved := false
	e.syncer.fault = func(step, p string) error {
		switch {
		case step == "rename":
			return errNoSwap
		case step == "link":
			return errors.ErrUnsupported
		case step == "place" && p == "b.md" && !saved:
			saved = true
			writeInPlace(t, e.path("shared/b.md"), "saved\n")
		}
		return nil
	}
	_ = e.once()
	if !saved {
		t.Fatal("the application never reached the step")
	}
	e.holds("shared/b.md", "saved\n")
	if !strings.Contains(logs.String(), `"msg":"files are put in place with nothing held`) {
		t.Fatalf("no warning:\n%s", logs.String())
	}
}

// Codex M6: the tree a command opens (Resolve) warns as the Worker's does.
func TestM6TheCommandsTreeWarns(t *testing.T) {
	// Not parallel: a command warns through the default logger, which
	// this test sets for itself while no parallel test runs.
	var logs bytes.Buffer
	was := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	defer slog.SetDefault(was)
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "a\n"})
	e.looks(2)
	d, err := openDesk(context.Background(), e.stateDir)
	if err != nil {
		t.Fatal(err)
	}
	defer d.close()
	if d.t.unheld == nil || d.t.unswapped == nil || d.t.kept == nil {
		t.Fatal("the tree of a command does not warn")
	}
	d.t.unheld()
	d.t.unswapped()
	d.t.kept(1)
	for _, want := range []string{"with nothing held", "without an exchange", "are kept in " + asideDir} {
		if !strings.Contains(logs.String(), want) {
			t.Fatalf("no warning %q: %s", want, logs.String())
		}
	}
}
