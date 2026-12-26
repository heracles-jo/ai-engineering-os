//go:build darwin || linux

package configsync

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The reproductions of Codex's eighth review that are the engine's
// (R8-H1, R8-H2, R8-M1), written from the steps the review gives. The
// invariants they are cases of are tested whole in ways_test.go.

// wayStart is a Worker at the first revision of wayOp's files, the second
// published.
func wayStart(t *testing.T, op wayOp) (e *env, one, two *Revision, first map[string]string) {
	t.Helper()
	first = map[string]string{"d/sub/b.md": "b\n", "top.md": "t\n"}
	second := map[string]string{"d/sub/b.md": "b\n", "top.md": "t\n"}
	if op.before != "" {
		first[wayPath] = op.before
	}
	if op.after != "" {
		second[wayPath] = op.after
	}
	e, one, two = atFirstOwn(t, first, second)
	return e, one, two, first
}

// publishedHolds says whether a commit this PC sent to be published holds
// a file with content, and whether one holds none with it.
func (e *env) publishedHolds(content string) (some, missing bool) {
	e.t.Helper()
	for _, pub := range e.plane.published {
		has := false
		for _, name := range strings.Split(e.plane.author.Git(nil, "ls-tree", "-r", "--name-only", pub.commit), "\n") {
			if name == "" || strings.HasPrefix(name, ".aeos") {
				continue
			}
			if e.plane.author.Git(nil, "cat-file", "blob", pub.commit+":"+name)+"\n" == content {
				has = true
			}
		}
		some = some || has
		missing = missing || !has
	}
	return some, missing
}

// Codex R8-H1. The Worker placed its file; right before the record of the
// revision, somebody moves the directory above aside, makes it anew and
// moves the path's directory back under it; the record fails. The file at
// the path is still the Worker's own: a directory that changed above it
// does not make it the user's. It is not published, not now and not with
// a later revision; the scope waits, marked, until the directory is back,
// and then the application is undone.
func TestR8CodexH1AFailedApplicationDoesNotPublishTheWorkersFile(t *testing.T) {
	t.Parallel()
	for _, op := range wayOps[:2] {
		t.Run(op.name, func(t *testing.T) {
			t.Parallel()
			e, one, _, first := wayStart(t, op)
			personal := e.path("personal")
			change := wayChanges[0]
			done := false
			e.syncer.fault = func(step, p string) error {
				if step != "record" || done {
					return nil
				}
				done = true
				if err := change.do(personal); err != nil {
					t.Fatal(err)
				}
				return errors.New("the record could not be written")
			}
			_ = e.once()
			e.syncer.fault = nil
			if !done {
				t.Fatal("the record was not reached")
			}
			// A later revision: what the first held, and another file.
			third := map[string]string{"other.md": "o\n"}
			for p, content := range first {
				third[p] = content
			}
			e.plane.publish(e.personal, third)
			for range 4 {
				_ = e.once()
			}
			if some, _ := e.publishedHolds("B\n"); some {
				t.Fatal("the Worker's file of the revision that failed was published")
			}
			if l := e.onDisk(e.personal); l.RevisionID != one.ID {
				t.Fatalf("the record moved to %s while the path waits", l.RevisionID)
			}
			if !e.journalLeft(e.personal) {
				t.Fatal("the journal is gone, with the Worker's file left in a directory that changed")
			}
			e.waits(e.personal, wayPath)
			if got := e.last(e.personal).Reason; got != "apply.not_undone" {
				t.Fatalf("the scope reports %q", got)
			}
			// The directory is back: the application is undone.
			if err := change.back(personal); err != nil {
				t.Fatal(err)
			}
			for range 3 {
				_ = e.once()
			}
			if e.journalLeft(e.personal) {
				t.Fatalf("the directory is back, and the journal stays: %+v", e.last(e.personal))
			}
			if got := fileHoldsOrNone(personal, wayPath); got != op.before {
				t.Fatalf("the path holds %q after the undoing; it held %q before", got, op.before)
			}
			if some, _ := e.publishedHolds("B\n"); some {
				t.Fatal("the Worker's file of the revision that failed was published")
			}
		})
	}
}

// Codex R8-H2. A removal is undone (the record failed). Somebody makes the
// path's directory anew, before the undoing looks at it (undo) or right
// before its move (the second rename). Nothing was put back: the undoing
// is not done, the file taken out stays in the staging directory, the
// journal stays and the path waits; no removal is published. When the
// directory is back, the file is too.
func TestR8CodexH2ADirectoryChangedDuringTheUndoIsNoRestoration(t *testing.T) {
	t.Parallel()
	for _, at := range []struct {
		name, step string
		n          int
	}{
		{"before the undoing looks", "undo", 1},
		{"right before the move back", "rename", 2},
	} {
		t.Run(at.name, func(t *testing.T) {
			t.Parallel()
			e, one, _, _ := wayStart(t, wayOps[2])
			personal := e.path("personal")
			change := wayChanges[1]
			failed, done, seen := false, false, 0
			var made uint64
			e.syncer.fault = func(step, p string) error {
				if step == "record" && !failed {
					failed = true
					return errors.New("the record could not be written")
				}
				if p != wayPath || step != at.step || done {
					return nil
				}
				if seen++; seen != at.n {
					return nil
				}
				done = true
				if err := change.do(personal); err != nil {
					t.Fatal(err)
				}
				made = dirIno(t, filepath.Join(personal, "d", "sub"))
				return nil
			}
			_ = e.once()
			e.syncer.fault = nil
			if !done {
				t.Fatalf("the boundary was not reached")
			}
			for range 3 {
				_ = e.once()
			}
			if !e.journalLeft(e.personal) {
				t.Fatal("the journal is gone, and nothing was put back")
			}
			e.waits(e.personal, wayPath)
			if l := e.onDisk(e.personal); l.RevisionID != one.ID {
				t.Fatalf("the record is of %s", l.RevisionID)
			}
			if !holdsAnywhere(t, filepath.Join(personal, tmpDir), "A\n") {
				t.Fatal("the file taken out is not in the staging directory")
			}
			if got := dirIno(t, filepath.Join(personal, "d", "sub")); got != made {
				t.Fatal("the directory somebody made is gone or another")
			}
			if ents, err := os.ReadDir(filepath.Join(personal, "d", "sub")); err != nil || len(ents) != 0 {
				t.Fatalf("something was put in the directory somebody made: %v, %v", ents, err)
			}
			if len(e.plane.published) != 0 {
				t.Fatal("something was published while the path waits")
			}
			if err := change.back(personal); err != nil {
				t.Fatal(err)
			}
			for range 3 {
				_ = e.once()
			}
			if e.journalLeft(e.personal) {
				t.Fatalf("the directory is back, and the journal stays: %+v", e.last(e.personal))
			}
			e.holds("personal/"+wayPath, "A\n")
			if _, missing := e.publishedHolds("A\n"); missing {
				t.Fatal("a removal nobody made was published")
			}
		})
	}
}

// Codex R8-M1. A batch removes the last file of a directory and replaces
// another file. The record of the directory the Worker removed cannot be
// written: the batch stops there, and the other file is not moved (J6).
// The seam reaches records that name no path (step "note").
func TestR8CodexM1AWayRecordThatFailsStopsTheBatch(t *testing.T) {
	t.Parallel()
	e, one, _ := atFirstOwn(t,
		map[string]string{"d/a.md": "A\n", "z.md": "A\n"},
		map[string]string{"z.md": "B\n"})
	failed := false
	var later []string
	e.syncer.fault = func(step, p string) error {
		if step == "note" && p == "d" && !failed {
			failed = true
			return errors.New("short write")
		}
		if failed && p == "z.md" && (step == "rename" || step == justMoved) {
			later = append(later, step+" "+p)
		}
		return nil
	}
	_ = e.once()
	e.syncer.fault = nil
	if !failed {
		t.Fatal("no record of a directory removed was written: the test does not run what it names")
	}
	if len(later) != 0 {
		t.Fatalf("after a record that could not be written, the batch went on: %q", later)
	}
	e.looks(2)
	if l := e.onDisk(e.personal); l.RevisionID == one.ID {
		t.Fatalf("the revision is not applied by the looks after: %+v", e.last(e.personal))
	}
	e.holds("personal/z.md", "B\n")
}
