package configsync

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// The owner's own scope (ADR-016, AT-008): what is changed in the
// directory becomes the next revision, and what was changed in two places
// is joined or kept as a conflict. Nothing is lost on the way.

func hashOf(content string) string { return sha256Hex([]byte(content)) }

// commitText returns a commit of the author's repository as git stores it.
func (e *env) commitText(commit string) string {
	e.t.Helper()
	return e.plane.author.Git(nil, "cat-file", "commit", commit)
}

// AT-008: a file that was changed, added or removed on a PC reaches the
// owner's other PC: the removal too.
func TestPublishesWhatWasChangedHere(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	first := e.plane.publish(e.personal, map[string]string{"edit.md": "v1\n", "gone.md": "v1\n", "d/keep.md": "v1\n"})
	e.mustOnce()
	other := e.peer()
	other.mustOnce()

	e.write("personal/edit.md", "edited here\n")
	e.write("personal/d/deep/new.md", "new here\n")
	e.remove("personal/gone.md")
	e.mustOnce()
	// Seen once: nothing is sent yet.
	if len(e.plane.published) != 0 {
		t.Fatal("changes were published at the look that found them")
	}
	e.wantReport(e.personal, Report{AppliedRevisionID: first.ID, Drift: 2, Pending: 3})
	e.mustOnce()
	if len(e.plane.published) != 1 {
		t.Fatalf("published %d times", len(e.plane.published))
	}
	sent := e.plane.published[0]
	if sent.scopeID != e.personal.ID || sent.parentID != first.ID {
		t.Fatalf("published to %s on %s", sent.scopeID, sent.parentID)
	}
	head := e.personal.Head
	if head.GitCommit != sent.commit || head.Seq != 2 {
		t.Fatalf("the head is %+v", head)
	}
	e.wantReport(e.personal, Report{AppliedRevisionID: head.ID})
	want := map[string]string{"personal/edit.md": "edited here\n", "personal/d/deep/new.md": "new here\n", "personal/d/keep.md": "v1\n"}
	e.wantFiles(want)
	if l := e.ledger(e.personal); l.RevisionID != head.ID || len(l.Files) != 3 || l.Files["d/deep/new.md"] != hashOf("new here\n") || l.Proposed != nil {
		t.Fatalf("the record: %+v", l)
	}

	// The commit is on the revision it was made from, and says nothing of
	// the PC it was made on: neither a name nor a time zone.
	text := e.commitText(sent.commit)
	if !strings.Contains(text, "parent "+first.GitCommit+"\n") ||
		strings.Count(text, "aeos-worker <worker@aeos.invalid> ") != 2 || strings.Count(text, " +0000\n") != 2 {
		t.Fatalf("the commit:\n%s", text)
	}
	if host, err := os.Hostname(); err == nil && host != "" && strings.Contains(text, host) {
		t.Fatal("the commit names the PC")
	}
	// Only what is new was sent: the file that did not change is not in
	// the bundle.
	if bytes.Contains(sent.bundle, []byte("-"+first.GitCommit+" ")) == false {
		t.Fatal("the bundle does not name the revision it is made on")
	}

	// Nothing is left to send.
	e.looks(2)
	if len(e.plane.published) != 1 {
		t.Fatal("published again with nothing changed")
	}

	// The other PC: the edit, the new file, and the file is gone.
	other.mustOnce()
	other.wantFiles(want)
	other.wantReport(e.personal, Report{AppliedRevisionID: head.ID})
	other.looks(2)
	if len(other.plane.published) != 0 {
		t.Fatal("the PC that only received published something")
	}
}

// A scope that has no revision yet gets its first from a PC.
func TestPublishesTheFirstRevision(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.mustOnce()
	e.write("personal/claude/settings.json", "{}\n")
	e.looks(2)
	if len(e.plane.published) != 1 || e.plane.published[0].parentID != "" {
		t.Fatalf("published: %+v", e.plane.published)
	}
	if text := e.commitText(e.personal.Head.GitCommit); strings.Contains(text, "parent ") {
		t.Fatalf("the first commit has a parent:\n%s", text)
	}
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
	other := e.peer()
	other.mustOnce()
	other.wantFiles(map[string]string{"personal/claude/settings.json": "{}\n"})
}

// A file that is still being written is not sent half way: the changes
// are sent when two looks find the same.
func TestWaitsUntilTheChangesAreStill(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"a.md": "v1\n"})
	e.mustOnce()
	for _, content := range []string{"h", "ha", "hal", "half\n"} {
		e.write("personal/a.md", content)
		e.mustOnce()
	}
	if len(e.plane.published) != 0 {
		t.Fatal("a file that changed between every two looks was published")
	}
	e.mustOnce()
	if len(e.plane.published) != 1 {
		t.Fatal("the changes were not published once they were still")
	}
	other := e.peer()
	other.mustOnce()
	other.wantFiles(map[string]string{"personal/a.md": "half\n"})
}

// The shared scope is only received: a change there is published nowhere.
func TestTheSharedScopeIsNotPublished(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	head := e.plane.publish(e.shared, map[string]string{"ours.md": "v1\n", "gone.md": "v1\n"})
	e.mustOnce()
	e.write("shared/ours.md", "edited here\n")
	e.write("shared/new.md", "new here\n")
	e.remove("shared/gone.md")
	e.looks(3)
	if len(e.plane.published) != 0 {
		t.Fatalf("published %d times from the shared scope", len(e.plane.published))
	}
	// The file that went missing is written again; the edit is left.
	e.wantFiles(map[string]string{"shared/ours.md": "edited here\n", "shared/new.md": "new here\n", "shared/gone.md": "v1\n"})
	e.wantReport(e.shared, Report{AppliedRevisionID: head.ID, Drift: 1})
}

// Files that were in the directory before the Worker kept a record of it
// are not published until their owner adds them: nobody said they are
// configuration.
func TestFilesThatWereThereBeforeAreHeld(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/before.md", "was here\n")
	e.write("personal/d/also.md", "was here too\n")
	e.looks(3)
	if len(e.plane.published) != 0 {
		t.Fatal("files that were there before were published")
	}
	e.wantReport(e.personal, Report{Unsynced: 2})
	if st, err := ReadStatus(e.stateDir); err != nil || len(st) != 1 || st[0].Unsynced["before.md"] != Held || st[0].Unsynced["d/also.md"] != Held {
		t.Fatalf("status: %+v, %v", st, err)
	}
	// A file made after that is published, and the held ones still not.
	e.write("personal/after.md", "new\n")
	e.looks(2)
	if len(e.plane.published) != 1 {
		t.Fatal("a file made later was not published")
	}
	other := e.peer()
	other.mustOnce()
	other.wantFiles(map[string]string{"personal/after.md": "new\n"})

	// A held file that is changed is still held.
	e.write("personal/before.md", "was here, changed\n")
	e.looks(2)
	if len(e.plane.published) != 1 {
		t.Fatal("a held file was published once it changed")
	}

	if _, err := Add(context.Background(), e.stateDir, []string{"nothing.md"}, false); err == nil {
		t.Fatal("a file that is not held was added")
	}
	if _, err := Add(context.Background(), e.stateDir, []string{"../before.md"}, false); err == nil {
		t.Fatal("a path outside the directory was taken")
	}
	added, err := Add(context.Background(), e.stateDir, []string{"before.md"}, false)
	if err != nil || len(added.Paths) != 1 || added.Paths[0] != "before.md" {
		t.Fatalf("added %v, %v", added, err)
	}
	e.looks(2)
	other.mustOnce()
	other.wantFiles(map[string]string{"personal/after.md": "new\n", "personal/before.md": "was here, changed\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID, Unsynced: 1})

	for _, name := range []string{"/before.md", e.path("personal/d/also.md"), "..", "d/../d/also.md", ""} {
		if _, err := Add(context.Background(), e.stateDir, []string{name}, false); err == nil || !strings.Contains(err.Error(), "not a path under") {
			t.Fatalf("Add(%q): %v", name, err)
		}
	}
	added, err = Add(context.Background(), e.stateDir, nil, true)
	if err != nil || len(added.Paths) != 1 || added.Paths[0] != "d/also.md" {
		t.Fatalf("added %v, %v", added, err)
	}
	e.looks(2)
	other.mustOnce()
	other.wantFiles(map[string]string{"personal/after.md": "new\n", "personal/before.md": "was here, changed\n", "personal/d/also.md": "was here too\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
	// A held file that is removed is no longer held, and nothing more.
	if added, err := Add(context.Background(), e.stateDir, nil, true); err != nil || len(added.Paths) != 0 {
		t.Fatalf("added %v, %v", added, err)
	}
}

// A file is held as long as it is the file that was there. Removed, it is
// held no more, and a file made at its path later is a new file like any
// other; a file a revision brings to its path is the platform's.
func TestWhatIsHeldIsTheFileThatWasThere(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/old.md", "was here\n")
	e.write("personal/same.md", "the same on both PCs\n")
	e.looks(2)
	if l := e.ledger(e.personal); !l.Held["old.md"] || !l.Held["same.md"] {
		t.Fatalf("held: %+v", l.Held)
	}
	e.remove("personal/old.md")
	e.mustOnce()
	if l := e.ledger(e.personal); l.Held["old.md"] {
		t.Fatal("a file that is gone is still held")
	}
	e.write("personal/old.md", "made anew\n")
	e.looks(2)
	if len(e.plane.published) != 1 {
		t.Fatalf("published %d times", len(e.plane.published))
	}
	// Another PC publishes a file at the path of the held one, with the
	// same content: it is a file of the revision now, and a change to it
	// is published.
	other := e.peer()
	other.mustOnce()
	other.write("personal/same.md", "the same on both PCs\n")
	other.looks(2)
	e.mustOnce()
	if l := e.ledger(e.personal); len(l.Held) != 0 || l.Files["same.md"] == "" {
		t.Fatalf("held %+v, files %+v", l.Held, l.Files)
	}
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
	e.write("personal/same.md", "changed here\n")
	e.looks(2)
	other.mustOnce()
	other.wantFiles(map[string]string{"personal/old.md": "made anew\n", "personal/same.md": "changed here\n"})
}

// AT-008 (tombstone): a PC that lost its record does not bring back what
// was removed, and does not remove what it merely lacks.
func TestALostRecordNeitherRemovesNorBringsBack(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "a\n", "b.md": "b\n", "removed.md": "old\n"})
	e.mustOnce()
	other := e.peer()
	other.mustOnce()
	// The file is removed on the other PC while this one is off.
	other.remove("personal/removed.md")
	other.looks(2)
	head := e.personal.Head
	if head.Seq != 2 {
		t.Fatalf("the removal was not published: %+v", head)
	}

	// This PC lost its record, and a file with it.
	if err := os.RemoveAll(filepath.Join(e.stateDir, ledgerDir)); err != nil {
		t.Fatal(err)
	}
	e.remove("personal/b.md")
	e.syncer = e.newSyncer()
	e.looks(3)
	if len(e.plane.published) != 0 {
		t.Fatalf("a PC without a record published: %+v", e.plane.published)
	}
	// What it lacked is written again; what was removed elsewhere stays
	// here as a file of this PC, held, and is in no revision. The mark of
	// the record that was lost is no longer known for the Worker's: it is
	// kept, and another is written.
	if kept := e.keptOf("personal"); len(kept) != 1 || kept[0].path != markFile {
		t.Errorf("kept aside: %v, want the mark of before", kept)
	}
	e.wantFilesButKept(map[string]string{"personal/a.md": "a\n", "personal/b.md": "b\n", "personal/removed.md": "old\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: head.ID, Unsynced: 1})
	if e.personal.Head != head {
		t.Fatal("the head moved")
	}
	other.looks(2)
	other.wantFiles(map[string]string{"personal/a.md": "a\n", "personal/b.md": "b\n"})
}

// A record of the version before (ADR-015) is brought forward. It says
// nothing of the directory: what is there and is not the platform's was
// there before, and is held; what was changed there conflicts; what is
// missing is written. Nothing is published unasked.
func TestARecordOfTheVersionBefore(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	head := e.plane.publish(e.personal, map[string]string{"a.md": "a\n", "b.md": "b\n", "c.md": "c\n"})
	e.mustOnce()
	l := e.ledger(e.personal)
	l.Version, l.Surveyed, l.Held, l.Dir = 1, false, nil, ""
	dir := filepath.Join(e.stateDir, ledgerDir, e.personal.ID)
	if err := l.forged(dir); err != nil {
		t.Fatal(err)
	}
	e.remove("personal/" + markFile)
	e.write("personal/mine.md", "was here under the version before\n")
	e.write("personal/a.md", "changed under the version before\n")
	e.remove("personal/b.md")
	// The commands do not work with a record the Worker has not brought
	// forward: nothing in it says what is held.
	if _, err := Add(context.Background(), e.stateDir, nil, true); err != ErrNoOwnScope {
		t.Fatalf("a command with a record of the version before: %v", err)
	}
	if err := Resolve(context.Background(), e.stateDir, "a.md", false); err != ErrNoOwnScope {
		t.Fatalf("a command with a record of the version before: %v", err)
	}
	e.syncer = e.newSyncer()
	e.looks(3)
	if len(e.plane.published) != 0 {
		t.Fatal("a file from before the record was brought forward was published")
	}
	if l := e.ledger(e.personal); l.Version != ledgerVersion || !l.Surveyed || !l.Held["mine.md"] || l.Dir == "" || len(l.Unplaced) != 0 {
		t.Fatalf("the record: %+v", l)
	}
	e.wantFiles(map[string]string{
		"personal/a.md": "changed under the version before\n", "personal/b.md": "b\n", "personal/c.md": "c\n",
		"personal/mine.md": "was here under the version before\n",
	})
	e.wantReport(e.personal, Report{AppliedRevisionID: head.ID, Drift: 1, Unsynced: 1, Conflicts: []Conflict{
		{Path: "a.md", Mine: hashOf("changed under the version before\n"), Theirs: hashOf("a\n")},
	}})
}

// AT-008 (reordering): two PCs change different files at the same time.
// Whoever is second builds on the first, and both end with both changes.
func TestTwoPCsChangeDifferentFiles(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "a1\n", "b.md": "b1\n"})
	e.mustOnce()
	other := e.peer()
	other.mustOnce()

	e.write("personal/a.md", "a2\n")
	other.write("personal/b.md", "b2\n")
	other.write("personal/c.md", "c2\n")
	e.mustOnce()
	other.mustOnce()
	e.mustOnce() // publishes
	other.mustOnce()
	// The other PC was told the scope moved, or followed first: either
	// way it has not lost its changes and publishes them on the new head.
	other.looks(3)
	e.looks(2)
	want := map[string]string{"personal/a.md": "a2\n", "personal/b.md": "b2\n", "personal/c.md": "c2\n"}
	e.wantFiles(want)
	other.wantFiles(want)
	if e.personal.Head.Seq != 3 {
		t.Fatalf("the head is revision %d, want one from each PC after the first", e.personal.Head.Seq)
	}
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
	other.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
}

// A commit made on a head that is no longer the head is not taken: the
// Worker follows and sends again.
func TestAPublicationOnAnOldHeadIsSentAgain(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	first := e.plane.publish(e.personal, map[string]string{"a.md": "a1\n", "b.md": "b1\n"})
	e.mustOnce()
	e.write("personal/a.md", "a2\n")
	e.mustOnce()
	// The scope moves after this PC was shown its head and before its
	// commit arrives.
	var moved *Revision
	e.plane.onPublish = func() {
		e.plane.onPublish = nil
		moved = e.plane.publish(e.personal, map[string]string{"a.md": "a1\n", "b.md": "b2\n"})
	}
	e.mustOnce()
	if len(e.plane.published) != 1 || e.plane.published[0].parentID != first.ID || moved == nil || e.personal.Head != moved {
		t.Fatalf("published: %+v, head %+v", e.plane.published, e.personal.Head)
	}
	// Nothing was lost and nothing was taken.
	e.wantFiles(map[string]string{"personal/a.md": "a2\n", "personal/b.md": "b1\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: first.ID, Drift: 1, Pending: 1})
	e.looks(3)
	e.wantFiles(map[string]string{"personal/a.md": "a2\n", "personal/b.md": "b2\n"})
	if head := e.personal.Head; head.Seq != 3 || head.ParentID != moved.ID || len(e.plane.published) != 2 {
		t.Fatalf("the head: %+v, sent %d times", head, len(e.plane.published))
	}
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
}

const (
	poemBase   = "one\ntwo\nthree\nfour\nfive\nsix\nseven\n"
	poemTop    = "ONE\ntwo\nthree\nfour\nfive\nsix\nseven\n"
	poemBottom = "one\ntwo\nthree\nfour\nfive\nsix\nSEVEN\n"
	poemBoth   = "ONE\ntwo\nthree\nfour\nfive\nsix\nSEVEN\n"
	poemOther  = "uno\ntwo\nthree\nfour\nfive\nsix\nseven\n"
)

// twoPCs returns two PCs of one owner that follow the same revision of
// the owner's own scope.
func twoPCs(t *testing.T, files map[string]string) (e, other *env) {
	t.Helper()
	e = newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, files)
	e.mustOnce()
	other = e.peer()
	other.mustOnce()
	return e, other
}

// AT-008: the same file changed on two PCs in places that do not touch is
// joined, and the joined file reaches both.
func TestTheSameFileChangedInTwoPlacesIsMerged(t *testing.T) {
	t.Parallel()
	e, other := twoPCs(t, map[string]string{"poem.md": poemBase, "x.md": "x\n"})
	other.write("personal/poem.md", poemTop)
	other.looks(2)
	e.write("personal/poem.md", poemBottom)
	e.mustOnce()
	e.wantFiles(map[string]string{"personal/poem.md": poemBoth, "personal/x.md": "x\n"})
	if l := e.ledger(e.personal); len(l.Conflicts) != 0 || l.Files["poem.md"] != hashOf(poemTop) {
		t.Fatalf("the record after the merge: %+v", l)
	}
	// What was kept for undoing is gone.
	if _, err := os.Stat(filepath.Join(e.stateDir, ledgerDir, e.personal.ID, keptDir)); !os.IsNotExist(err) {
		t.Fatalf("the content kept for undoing is still there: %v", err)
	}
	e.looks(2)
	other.mustOnce()
	other.wantFiles(map[string]string{"personal/poem.md": poemBoth, "personal/x.md": "x\n"})
	if e.personal.Head.Seq != 3 {
		t.Fatalf("the head is revision %d", e.personal.Head.Seq)
	}
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
}

// AT-008: the same lines changed on two PCs are a conflict. The file
// stays as it is here, is not published, and the rest is.
func TestTheSameLinesChangedOnTwoPCsConflict(t *testing.T) {
	t.Parallel()
	e, other := twoPCs(t, map[string]string{"poem.md": poemBase, "x.md": "x\n"})
	other.write("personal/poem.md", poemTop)
	other.looks(2)
	theirs := e.personal.Head
	e.write("personal/poem.md", poemOther)
	e.write("personal/x.md", "x changed here\n")
	e.mustOnce()
	e.wantFiles(map[string]string{"personal/poem.md": poemOther, "personal/x.md": "x changed here\n"})
	conflict := Conflict{Path: "poem.md", Base: hashOf(poemBase), Mine: hashOf(poemOther), Theirs: hashOf(poemTop)}
	e.wantReport(e.personal, Report{AppliedRevisionID: theirs.ID, Drift: 2, Pending: 1, Conflicts: []Conflict{conflict}})
	e.looks(2)
	// The change that conflicts with nothing was published; the file in
	// conflict is in the revision as the other PC left it.
	if len(e.plane.published) != 1 {
		t.Fatalf("published %d times", len(e.plane.published))
	}
	other.mustOnce()
	other.wantFiles(map[string]string{"personal/poem.md": poemTop, "personal/x.md": "x changed here\n"})
	e.wantFiles(map[string]string{"personal/poem.md": poemOther, "personal/x.md": "x changed here\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID, Drift: 1, Conflicts: []Conflict{conflict}})
	if st, err := ReadStatus(e.stateDir); err != nil || len(st[0].Conflicts) != 1 || st[0].Conflicts[0] != conflict {
		t.Fatalf("status: %+v, %v", st, err)
	}
	// The file is changed again here: the conflict says what it holds
	// now, and from what both sides began.
	e.write("personal/poem.md", poemOther+"and one more line\n")
	e.mustOnce()
	conflict.Mine = hashOf(poemOther + "and one more line\n")
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID, Drift: 1, Conflicts: []Conflict{conflict}})
	e.write("personal/poem.md", poemOther)
	e.mustOnce()
	conflict.Mine = hashOf(poemOther)
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID, Drift: 1, Conflicts: []Conflict{conflict}})

	// The scope changes the file again: the conflict stays, with what
	// the scope has now.
	other.write("personal/poem.md", poemBoth)
	other.looks(2)
	e.looks(3)
	e.wantFiles(map[string]string{"personal/poem.md": poemOther, "personal/x.md": "x changed here\n"})
	conflict.Theirs = hashOf(poemBoth)
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID, Drift: 1, Conflicts: []Conflict{conflict}})
	if len(e.plane.published) != 1 {
		t.Fatal("a file in conflict was published")
	}

	// The difference can be read, from the scope's to this PC's.
	diff, err := Diff(context.Background(), e.stateDir, "poem.md")
	if err != nil || !strings.Contains(diff, "-ONE\n+uno\n") || !strings.Contains(diff, "-SEVEN\n+seven\n") ||
		!strings.HasPrefix(diff, "--- the scope: poem.md\n+++ this PC: poem.md\n@@") || strings.Contains(diff, e.stateDir) {
		t.Fatalf("diff: %v\n%s", err, diff)
	}
	if diff, err := Diff(context.Background(), e.stateDir, "x.md"); err != nil || diff != "" {
		t.Fatalf("diff of a file that does not differ: %q, %v", diff, err)
	}
}

// A conflict ends when its owner chooses a side, or makes the file what
// the scope has.
func TestAConflictIsResolved(t *testing.T) {
	t.Parallel()
	start := func(t *testing.T) (e, other *env) {
		e, other = twoPCs(t, map[string]string{"poem.md": poemBase})
		other.write("personal/poem.md", poemTop)
		other.looks(2)
		e.write("personal/poem.md", poemOther)
		e.looks(3)
		if l := e.ledger(e.personal); len(l.Conflicts) != 1 {
			t.Fatalf("no conflict to resolve: %+v", l)
		}
		if len(e.plane.published) != 0 {
			t.Fatal("a file in conflict was published")
		}
		return e, other
	}
	ctx := context.Background()
	t.Run("mine", func(t *testing.T) {
		e, other := start(t)
		if err := Resolve(ctx, e.stateDir, "poem.md", true); err != nil {
			t.Fatal(err)
		}
		e.looks(2)
		other.mustOnce()
		other.wantFiles(map[string]string{"personal/poem.md": poemOther})
		e.wantFiles(map[string]string{"personal/poem.md": poemOther})
		e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
		if err := Resolve(ctx, e.stateDir, "poem.md", true); err == nil {
			t.Fatal("a file that is not in conflict was resolved as mine")
		}
	})
	t.Run("theirs", func(t *testing.T) {
		e, other := start(t)
		if err := Resolve(ctx, e.stateDir, "poem.md", false); err != nil {
			t.Fatal(err)
		}
		e.wantFiles(map[string]string{"personal/poem.md": poemTop})
		e.looks(3)
		if len(e.plane.published) != 0 {
			t.Fatal("taking the scope's side published something")
		}
		e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
		other.mustOnce()
		other.wantFiles(map[string]string{"personal/poem.md": poemTop})
	})
	t.Run("the file is made what the scope has", func(t *testing.T) {
		e, _ := start(t)
		e.write("personal/poem.md", poemTop)
		e.looks(3)
		if l := e.ledger(e.personal); len(l.Conflicts) != 0 {
			t.Fatalf("the conflict is still recorded: %+v", l.Conflicts)
		}
		if len(e.plane.published) != 0 {
			t.Fatal("published though nothing differs")
		}
		e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
	})
	t.Run("theirs takes back a change that conflicts with nothing", func(t *testing.T) {
		e, _ := twoPCs(t, map[string]string{"poem.md": poemBase, "gone.md": "v1\n"})
		e.write("personal/poem.md", poemOther)
		e.remove("personal/gone.md")
		e.mustOnce()
		for _, p := range []string{"poem.md", "gone.md"} {
			if err := Resolve(ctx, e.stateDir, p, false); err != nil {
				t.Fatal(err)
			}
		}
		e.wantFiles(map[string]string{"personal/poem.md": poemBase, "personal/gone.md": "v1\n"})
		e.looks(3)
		if len(e.plane.published) != 0 {
			t.Fatal("a change that was taken back was published")
		}
		if err := Resolve(ctx, e.stateDir, "nothing.md", false); err == nil {
			t.Fatal("a file the scope does not have was resolved")
		}
	})
}

// AT-008 (tombstone): a file removed on one PC and changed on another is
// a conflict, whichever way round; a file removed on one and untouched on
// the other is removed.
func TestRemovedOnOnePCAndChangedOnAnother(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("removed there, changed here", func(t *testing.T) {
		e, other := twoPCs(t, map[string]string{"f.md": "v1\n", "plain.md": "v1\n"})
		other.remove("personal/f.md")
		other.remove("personal/plain.md")
		other.looks(2)
		e.write("personal/f.md", "changed here\n")
		e.looks(3)
		// The untouched file went; the changed one stays, in conflict.
		e.wantFiles(map[string]string{"personal/f.md": "changed here\n"})
		conflict := Conflict{Path: "f.md", Base: hashOf("v1\n"), Mine: hashOf("changed here\n")}
		e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID, Conflicts: []Conflict{conflict}})
		if len(e.plane.published) != 0 {
			t.Fatal("the file that was removed elsewhere was published again")
		}
		diff, err := Diff(ctx, e.stateDir, "f.md")
		if err != nil || !strings.HasPrefix(diff, "--- the scope has no such file\n+++ this PC: f.md\n") {
			t.Fatalf("diff: %v\n%s", err, diff)
		}
		if err := Resolve(ctx, e.stateDir, "f.md", false); err != nil {
			t.Fatal(err)
		}
		e.wantFiles(map[string]string{})
		e.looks(2)
		e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
	})
	t.Run("removed here, changed there", func(t *testing.T) {
		e, other := twoPCs(t, map[string]string{"f.md": "v1\n"})
		other.write("personal/f.md", "changed there\n")
		other.looks(2)
		e.remove("personal/f.md")
		e.looks(3)
		e.wantFiles(map[string]string{})
		conflict := Conflict{Path: "f.md", Base: hashOf("v1\n"), Theirs: hashOf("changed there\n")}
		e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID, Drift: 1, Conflicts: []Conflict{conflict}})
		if len(e.plane.published) != 0 {
			t.Fatal("a removal in conflict was published")
		}
		// Mine: the removal is published.
		if err := Resolve(ctx, e.stateDir, "f.md", true); err != nil {
			t.Fatal(err)
		}
		e.looks(2)
		other.mustOnce()
		other.wantFiles(map[string]string{})
	})
	t.Run("removed on both", func(t *testing.T) {
		e, other := twoPCs(t, map[string]string{"f.md": "v1\n", "k.md": "k\n"})
		other.remove("personal/f.md")
		other.looks(2)
		e.remove("personal/f.md")
		e.looks(3)
		e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
		if len(e.plane.published) != 0 {
			t.Fatal("the same removal was published twice")
		}
	})
}

// The same new file on two PCs: the same content is no conflict, another
// content is one.
func TestTheSameNewFileOnTwoPCs(t *testing.T) {
	t.Parallel()
	e, other := twoPCs(t, map[string]string{"k.md": "k\n"})
	other.write("personal/same.md", "the same\n")
	other.write("personal/differs.md", "theirs\n")
	other.looks(2)
	e.write("personal/same.md", "the same\n")
	e.write("personal/differs.md", "mine\n")
	e.looks(3)
	e.wantFiles(map[string]string{"personal/k.md": "k\n", "personal/same.md": "the same\n", "personal/differs.md": "mine\n"})
	conflict := Conflict{Path: "differs.md", Mine: hashOf("mine\n"), Theirs: hashOf("theirs\n")}
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID, Drift: 1, Conflicts: []Conflict{conflict}})
	if len(e.plane.published) != 0 {
		t.Fatal("published though the only difference is a conflict")
	}
}

// A file that could not be in a revision is left out by itself, with the
// rule it breaks, and the rest is published.
func TestFilesThatCannotBePublishedAreLeftOut(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"k.md": "k\n", "Readme.md": "r\n"})
	e.mustOnce()
	e.write("personal/good.md", "good\n")
	e.write("personal/binary.bin", "a\x00b")
	e.write("personal/.hidden/x.md", "x\n")
	e.write("personal/has space.md", "x\n")
	e.write("personal/home.md", "see /Users/someone/notes\n")
	// Where the names of files differ by case alone. Not everywhere:
	// the usual file system of a Mac has one file for both names.
	_, err := os.Stat(e.path("personal/README.MD"))
	cased := err != nil
	if cased {
		e.write("personal/readme.md", "another case\n")
	}
	e.write("personal/large.md", strings.Repeat("x", configspec.MaxFileBytes+1))
	e.write("personal/"+configspec.ManifestPath, "{}\n")
	e.write("personal/k.md", "k with C:\\Users\\someone\\file\n")
	e.looks(2)
	if len(e.plane.published) != 1 {
		t.Fatalf("published %d times", len(e.plane.published))
	}
	st, err := ReadStatus(e.stateDir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"binary.bin": "content.not_text", ".hidden/x.md": "path.hidden", "has space.md": "path.charset",
		"home.md": "content.device_path", "large.md": whyUnsafe,
		configspec.ManifestPath: "path.reserved", "k.md": "content.device_path",
	}
	if cased {
		want["readme.md"] = "path.case_conflict"
	}
	if !sameText(st[0].Unsynced, want) {
		t.Fatalf("not sent:\n got  %v\n want %v", st[0].Unsynced, want)
	}
	other := e.peer()
	other.mustOnce()
	other.wantFiles(map[string]string{"personal/k.md": "k\n", "personal/Readme.md": "r\n", "personal/good.md": "good\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID, Drift: 1, Unsynced: len(want)})
	// Made right, a file is published.
	e.write("personal/home.md", "see the notes\n")
	e.looks(2)
	other.mustOnce()
	if got := other.listing()["personal/home.md"]; got != "see the notes\n" {
		t.Fatalf("the file that was made right: %q", got)
	}
}

// What only the Control Plane can judge comes back with the file it is
// about: that file is left out while it holds that content.
func TestAFileTheControlPlaneRefuses(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"k.md": "k\n"})
	e.mustOnce()
	e.write("personal/good.md", "good\n")
	e.write("personal/leak.md", "something only the Control Plane finds\n")
	e.mustOnce()
	e.plane.answer = &Published{Violations: []Violation{{Rule: "secret.github-pat", Path: "leak.md"}, {Rule: "Not A Rule", Path: "good.md"}}}
	e.mustOnce()
	if len(e.plane.published) != 1 {
		t.Fatalf("sent %d times", len(e.plane.published))
	}
	e.plane.answer = nil
	e.looks(2)
	if len(e.plane.published) != 2 {
		t.Fatalf("the rest was sent %d times", len(e.plane.published)-1)
	}
	other := e.peer()
	other.mustOnce()
	other.wantFiles(map[string]string{"personal/k.md": "k\n", "personal/good.md": "good\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID, Unsynced: 1})
	if st, _ := ReadStatus(e.stateDir); st[0].Unsynced["leak.md"] != "secret.github-pat" {
		t.Fatalf("status: %+v", st)
	}
	e.looks(3)
	if len(e.plane.published) != 2 {
		t.Fatal("the refused file was sent again as it was")
	}
	// Changed, it is tried again.
	e.write("personal/leak.md", "nothing to find\n")
	e.looks(2)
	if len(e.plane.published) != 3 {
		t.Fatal("the file was not sent again once it changed")
	}
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
	// And what was refused of it is forgotten.
	if l := e.ledger(e.personal); len(l.RefusedFiles) != 0 {
		t.Fatalf("the record still says a file is refused: %+v", l.RefusedFiles)
	}
}

// A refusal that names no file of the changes is about all of them: they
// are not sent again for a while, unless they change.
func TestChangesRefusedAsAWhole(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	e.syncer.now = func() time.Time { return now }
	e.plane.scopes = []*Scope{e.personal}
	head := e.plane.publish(e.personal, map[string]string{"k.md": "k\n"})
	e.mustOnce()
	e.write("personal/a.md", "a\n")
	e.mustOnce()
	e.plane.answer = &Published{Violations: []Violation{{Rule: "tree.too_large"}}}
	e.looks(4)
	if len(e.plane.published) != 1 {
		t.Fatalf("sent %d times", len(e.plane.published))
	}
	e.wantReport(e.personal, Report{AppliedRevisionID: head.ID, Pending: 1})
	if st, _ := ReadStatus(e.stateDir); st[0].ProposalRefused != "tree.too_large" {
		t.Fatalf("status: %+v", st)
	}
	now = now.Add(refusalRetry)
	e.mustOnce()
	if len(e.plane.published) != 2 {
		t.Fatal("not sent again after the wait")
	}
	// Other changes are another proposal.
	e.write("personal/b.md", "b\n")
	e.plane.answer = nil
	e.looks(2)
	if len(e.plane.published) != 3 || e.personal.Head.Seq != 2 {
		t.Fatalf("sent %d times, head %d", len(e.plane.published), e.personal.Head.Seq)
	}
}

// A publication whose answer did not arrive may have happened. The file
// it changed, changed again since, is the next change and no conflict.
func TestAnAnswerThatDidNotArrive(t *testing.T) {
	t.Parallel()
	e, other := twoPCs(t, map[string]string{"poem.md": poemBase, "gone.md": "v1\n"})
	e.write("personal/poem.md", poemTop)
	e.remove("personal/gone.md")
	e.mustOnce()
	e.plane.loseAnswer = true
	e.mustOnce()
	e.plane.loseAnswer = false
	if e.personal.Head.Seq != 2 {
		t.Fatal("the publication did not happen")
	}
	// Before the Worker sees the head: the same lines again, and the
	// removed file is back.
	e.write("personal/poem.md", poemOther)
	e.write("personal/gone.md", "back\n")
	e.looks(3)
	if l := e.ledger(e.personal); len(l.Conflicts) != 0 {
		t.Fatalf("the Worker conflicts with itself: %+v", l.Conflicts)
	}
	other.mustOnce()
	other.wantFiles(map[string]string{"personal/poem.md": poemOther, "personal/gone.md": "back\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
}

// The same when another PC published on top before this Worker saw its
// own revision: the head is another commit, and it still has what this
// Worker sent of the file.
func TestAnAnswerThatDidNotArriveAndAnotherPCWentOn(t *testing.T) {
	t.Parallel()
	e, other := twoPCs(t, map[string]string{"poem.md": poemBase, "x.md": "x1\n"})
	e.write("personal/poem.md", poemTop)
	e.mustOnce()
	e.plane.loseAnswer = true
	e.mustOnce()
	e.plane.loseAnswer = false
	other.mustOnce()
	other.write("personal/x.md", "x2\n")
	other.looks(2)
	if e.personal.Head.Seq != 3 {
		t.Fatalf("the head is revision %d", e.personal.Head.Seq)
	}
	e.write("personal/poem.md", poemOther)
	e.looks(3)
	if l := e.ledger(e.personal); len(l.Conflicts) != 0 || l.Proposed != nil {
		t.Fatalf("the Worker conflicts with itself: %+v, %+v", l.Conflicts, l.Proposed)
	}
	other.mustOnce()
	want := map[string]string{"personal/poem.md": poemOther, "personal/x.md": "x2\n"}
	other.wantFiles(want)
	e.wantFiles(want)
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
}

// A merge is part of the application: when the application fails or is
// cut off, the file is again what its owner wrote.
func TestAMergeIsUndoneWithTheApplication(t *testing.T) {
	t.Parallel()
	start := func(t *testing.T) *env {
		e, other := twoPCs(t, map[string]string{"poem.md": poemBase, "x.md": "x1\n", "z.md": "z1\n"})
		other.write("personal/poem.md", poemTop)
		other.write("personal/z.md", "z2\n")
		other.looks(2)
		e.write("personal/poem.md", poemBottom)
		return e
	}
	before := map[string]string{"personal/poem.md": poemBottom, "personal/x.md": "x1\n", "personal/z.md": "z1\n"}
	after := map[string]string{"personal/poem.md": poemBoth, "personal/x.md": "x1\n", "personal/z.md": "z2\n"}
	kept := func(e *env) bool {
		_, err := os.Stat(filepath.Join(e.stateDir, ledgerDir, e.personal.ID, keptDir))
		return err == nil
	}
	t.Run("it fails", func(t *testing.T) {
		e := start(t)
		hit := false
		e.syncer.fault = func(step, path string) error {
			if step == "record" {
				hit = true
				return os.ErrPermission
			}
			return nil
		}
		e.mustOnce()
		if !hit {
			t.Fatal("the application never reached the step the test breaks")
		}
		e.wantFiles(before)
		if kept(e) {
			t.Fatal("what was kept for undoing is still there")
		}
		e.syncer.fault = nil
		e.mustOnce()
		e.wantFiles(after)
	})
	t.Run("it is cut off", func(t *testing.T) {
		e := start(t)
		if !e.crashAt("record", "") {
			t.Fatal("the application did not stop where the test stops it")
		}
		// The merged file is in place and the record does not say so.
		e.wantFilesButStaging(maps.Clone(after))
		if !kept(e) {
			t.Fatal("nothing was kept to undo the merge with")
		}
		e.syncer = e.newSyncer()
		// The head is hidden, so that the look only undoes.
		head := e.personal.Head
		e.personal.Head = nil
		e.plane.scopes = []*Scope{{ID: e.personal.ID, Kind: "user", Head: nil}}
		_ = e.once()
		e.personal.Head = head
		e.wantFiles(before)
		if kept(e) {
			t.Fatal("what was kept for undoing is still there")
		}
		e.plane.scopes = []*Scope{e.personal}
		e.mustOnce()
		e.wantFiles(after)
	})
}

// A merged file is a file of a revision like any other: one that would
// break the rules is a conflict, and the file is left as it is.
func TestAMergeThatBreaksTheRulesIsAConflict(t *testing.T) {
	t.Parallel()
	// Lines that make a megabyte with what either side adds, and more
	// than a file may hold with both.
	line := func(i int) string { return fmt.Sprintf("%06d %s\n", i, strings.Repeat("abcdefghij", 9)) }
	var base, top, bottom strings.Builder
	for i := range 4000 {
		base.WriteString(line(i))
	}
	for i := range 4000 {
		top.WriteString(line(100000 + i))
		bottom.WriteString(line(200000 + i))
	}
	if n := top.Len() + base.Len(); n > configspec.MaxFileBytes || n+bottom.Len() <= configspec.MaxFileBytes {
		t.Fatalf("the test's files are %d and %d bytes", n, n+bottom.Len())
	}
	for name, tt := range map[string]struct{ base, theirs, mine string }{
		"what is here is no text":                 {poemBase, poemTop, "one\ntwo\nthree\nfour\nfive\nsix\nsev\x00en\n"},
		"the merged file names a path of this PC": {poemBase, poemTop, strings.Replace(poemBase, "seven", "see /Users/alice/notes", 1)},
		"the merged file is larger than a file":   {base.String(), top.String() + base.String(), base.String() + bottom.String()},
	} {
		t.Run(name, func(t *testing.T) {
			e, other := twoPCs(t, map[string]string{"poem.md": tt.base})
			other.write("personal/poem.md", tt.theirs)
			other.looks(2)
			e.write("personal/poem.md", tt.mine)
			e.looks(2)
			if l := e.ledger(e.personal); len(l.Conflicts) != 1 || l.Conflicts["poem.md"].Theirs != hashOf(tt.theirs) || l.Conflicts["poem.md"].Mine != hashOf(tt.mine) {
				t.Fatalf("the record: %+v", l.Conflicts)
			}
			if got := e.listing()["personal/poem.md"]; got != tt.mine {
				t.Fatalf("the file was replaced (%d bytes, was %d)", len(got), len(tt.mine))
			}
		})
	}
}

// A file that changes while the Worker reads it is not sent, and nothing
// else is at that look: a set of changes is sent as it was at one moment.
func TestAFileThatChangesWhileItIsRead(t *testing.T) {
	t.Parallel()
	e, other := twoPCs(t, map[string]string{"a.md": "a\n"})
	e.write("personal/a.md", "being written 0\n")
	e.write("personal/still.md", "still\n")
	n := 0
	e.syncer.fault = func(step, path string) error {
		if step == "read" && path == "a.md" {
			n++
			e.write("personal/a.md", fmt.Sprintf("being written %d\n", n))
		}
		return nil
	}
	e.looks(4)
	if n < 4 {
		t.Fatalf("the file was read %d times", n)
	}
	if len(e.plane.published) != 0 {
		t.Fatal("changes were published while a file was being written")
	}
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID, Drift: 1, Pending: 1, Unsynced: 1})
	if st, err := ReadStatus(e.stateDir); err != nil || st[0].Unsynced["a.md"] != "file.changing" {
		t.Fatalf("status: %+v, %v", st, err)
	}
	// It is still: at the second look that finds it so, both are sent.
	e.syncer.fault = nil
	e.looks(2)
	if len(e.plane.published) != 1 {
		t.Fatalf("published %d times once the file was still", len(e.plane.published))
	}
	other.mustOnce()
	other.wantFiles(map[string]string{"personal/a.md": fmt.Sprintf("being written %d\n", n), "personal/still.md": "still\n"})
}

// A revision holds so many files and no more: the new files over that are
// left out, and the rest is published.
func TestMoreFilesThanARevisionHolds(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("writes two thousand files")
	}
	e, _ := twoPCs(t, map[string]string{"a.md": "a\n"})
	for i := range configspec.MaxFiles + 1 {
		e.write(fmt.Sprintf("personal/n/%04d.md", i), fmt.Sprintf("%d\n", i))
	}
	e.looks(2)
	if len(e.plane.published) != 1 {
		t.Fatalf("published %d times", len(e.plane.published))
	}
	l := e.ledger(e.personal)
	last, before := fmt.Sprintf("n/%04d.md", configspec.MaxFiles), fmt.Sprintf("n/%04d.md", configspec.MaxFiles-2)
	if len(l.Files) != configspec.MaxFiles || l.Files["a.md"] == "" || l.Files[before] == "" || l.Files[last] != "" {
		t.Fatalf("the revision holds %d files", len(l.Files))
	}
	// Two are over: the file of the revision counts, and it stays.
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID, Unsynced: 2})
	if st, err := ReadStatus(e.stateDir); err != nil || st[0].Unsynced[last] != "tree.too_many_files" {
		t.Fatalf("status: %v, %v", st[0].Unsynced, err)
	}
}

// More content than a revision may hold in all is not read to be sent:
// what is over is left out, file by file, and the rest goes. (The Control
// Plane counts the whole revision, which the Worker does not.)
func TestMoreContentThanARevisionHolds(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("writes twenty megabytes")
	}
	// Text that does not compress much: a megabyte of hashes in base64
	// to a file.
	large := func(i int) string {
		var b strings.Builder
		for j := 0; b.Len() < configspec.MaxFileBytes-45; j++ {
			sum := sha256.Sum256(fmt.Appendf(nil, "%d %d", i, j))
			b.WriteString(base64.RawStdEncoding.EncodeToString(sum[:]) + "\n")
		}
		return b.String()
	}
	// The revision holds two megabytes already: they count. The other
	// PC, which checks a revision as a whole, takes what is sent.
	e, other := twoPCs(t, map[string]string{"a.md": large(-1), "b.md": large(-2)})
	const files = 24
	for i := range files {
		e.write(fmt.Sprintf("personal/big/%02d.md", i), large(i))
	}
	e.looks(2)
	st, err := ReadStatus(e.stateDir)
	if err != nil || len(e.plane.published) != 1 {
		t.Fatalf("published %d times, %v", len(e.plane.published), err)
	}
	left := 0
	for p, why := range st[0].Unsynced {
		if why != "tree.too_large" || !strings.HasPrefix(p, "big/") {
			t.Fatalf("not sent: %s (%s)", p, why)
		}
		left++
	}
	other.mustOnce()
	sentBytes, got := 0, other.listing()
	for p, content := range got {
		if strings.HasPrefix(p, "personal/big/") {
			sentBytes += len(content)
		}
	}
	if left < files-14 || left == files || len(got) != 2+files-left || sentBytes > configspec.MaxTotalBytes-2*(configspec.MaxFileBytes-100) {
		t.Fatalf("%d files left out, %d bytes in %d files sent (%+v)", left, sentBytes, len(got)-2, other.last(e.personal))
	}
	// They go when there is room: here, when the others are gone.
	for p := range got {
		if strings.HasPrefix(p, "personal/big/") {
			e.remove(p)
		}
	}
	e.looks(4)
	other.mustOnce()
	if st, _ := ReadStatus(e.stateDir); len(st[0].Unsynced) != 0 || len(other.listing()) != 2+left {
		t.Fatalf("after the first ones were removed: %+v, %d files on the other PC (%+v)", st[0], len(other.listing()), other.last(e.personal))
	}
}

// A bundle the Control Plane would not take for its size is not sent, and
// the changes are not built again at every look.
func TestChangesTooLargeToSend(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		limit func(s *Syncer)
	}{
		{"the bundle", func(s *Syncer) { s.maxBundle = 2000 }},
		// git is stopped when it writes more than the Worker lets it.
		{"the pack", func(s *Syncer) { s.git.OutputLimit = 2000 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, _ := twoPCs(t, map[string]string{"a.md": "a\n"})
			var b strings.Builder
			for j := 0; b.Len() < 8000; j++ {
				sum := sha256.Sum256(fmt.Appendf(nil, "%d", j))
				b.WriteString(base64.RawStdEncoding.EncodeToString(sum[:]) + "\n")
			}
			e.write("personal/big.md", b.String())
			limit := e.syncer.git.OutputLimit
			tc.limit(e.syncer)
			built := 0
			e.syncer.fault = func(step, _ string) error {
				if step == "read" {
					built++
				}
				return nil
			}
			e.looks(4)
			if len(e.plane.published) != 0 {
				t.Fatalf("a bundle larger than the limit was sent (%d bytes)", len(e.plane.published[0].bundle))
			}
			if st, err := ReadStatus(e.stateDir); err != nil || st[0].ProposalRefused != "publish.too_large" || st[0].Pending != 1 {
				t.Fatalf("status: %+v, %v", st, err)
			}
			// With the limit as it is, and the changes another, it goes.
			e.syncer.maxBundle, e.syncer.git.OutputLimit = maxBundleBytes, limit
			e.write("personal/big.md", "small now\n")
			e.looks(2)
			if len(e.plane.published) != 1 {
				t.Fatalf("published %d times", len(e.plane.published))
			}
		})
	}
}

// The commands wait for a Worker that is looking, and do not work around
// an application that did not end.
func TestTheCommandsAndTheWorker(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	if _, err := Add(ctx, t.TempDir(), nil, true); err != ErrNoOwnScope {
		t.Fatalf("with no record: %v", err)
	}
	e, _ := twoPCs(t, map[string]string{"a.md": "a\n"})
	unlock, err := lockDir(filepath.Join(e.stateDir, ledgerDir))
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- Resolve(ctx, e.stateDir, "a.md", false) }()
	select {
	case err := <-done:
		t.Fatalf("a command did not wait for the lock: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	unlock()
	if err := <-done; err != nil {
		t.Fatalf("after the lock was given back: %v", err)
	}
	// A command gives up with its caller.
	unlock, err = lockDir(filepath.Join(e.stateDir, ledgerDir))
	if err != nil {
		t.Fatal(err)
	}
	short, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	if err := Resolve(short, e.stateDir, "a.md", false); err == nil {
		t.Fatal("a command worked while another process held the lock")
	}
	unlock()

	j := journal{Version: journalVersion, FromCommit: e.ledger(e.personal).GitCommit, ToCommit: strings.Repeat("0", 40)}
	if err := j.save(filepath.Join(e.stateDir, ledgerDir, e.personal.ID)); err != nil {
		t.Fatal(err)
	}
	e.write("personal/a.md", "changed\n")
	if err := Resolve(ctx, e.stateDir, "a.md", false); err == nil {
		t.Fatal("a command worked around an application that did not end")
	}
	e.wantFiles(map[string]string{"personal/a.md": "changed\n"})
}

// The commands do nothing through a link.
func TestTheCommandsDoNothingThroughALink(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	e, _ := twoPCs(t, map[string]string{"a.md": "a\n"})
	dir, file := outside(t)
	e.remove("personal/a.md")
	link(t, file, e.path("personal/a.md"))
	if err := Resolve(ctx, e.stateDir, "a.md", false); err == nil {
		t.Fatal("a link was replaced")
	}
	if _, err := Diff(ctx, e.stateDir, "a.md"); err == nil {
		t.Fatal("a link was read")
	}
	wantOutside(t, dir, map[string]string{"target.md": "outside\n"})
	e.looks(3)
	if len(e.plane.published) != 0 {
		t.Fatal("a link was published, or the file as removed")
	}
}
