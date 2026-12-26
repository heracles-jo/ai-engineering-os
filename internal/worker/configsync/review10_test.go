//go:build darwin || linux

package configsync

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// substituted has a directory with a file ("foreign\n" in child.md) put
// where the Worker's staged file for the path at is, right before the
// Worker moves it into place: the path ends holding that directory, and
// marked. want is what the staged file holds.
func (e *env) substituted(at, want string) {
	e.t.Helper()
	hit := false
	e.syncer.fault = func(step, p string) error {
		if step == "rename" && p == at && !hit {
			for _, name := range e.stagedHolding("personal", want) {
				if err := os.Rename(name, name+".x"); err != nil {
					e.t.Fatal(err)
				}
				if err := os.Mkdir(name, 0o755); err != nil {
					e.t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(name, "child.md"), []byte("foreign\n"), 0o644); err != nil {
					e.t.Fatal(err)
				}
				hit = true
			}
		}
		return nil
	}
	_ = e.once()
	if !hit {
		e.t.Fatal("nothing was substituted: the test does not run what it names")
	}
	e.syncer.fault = nil
}

// nonePublishedBelow says that no publication holds a file below the path
// at, under any spelling of it that differs in case only.
func (e *env) nonePublishedBelow(at string) {
	e.t.Helper()
	for i := range e.plane.published {
		for p, c := range e.plane.sentFiles(e.t, i) {
			if strings.HasPrefix(strings.ToLower(p), at+"/") {
				e.t.Errorf("publication %d holds %s (%q)", i, p, c)
			}
		}
	}
}

// Codex round 10, R9-H1: a mark covers its path as the file system
// compares names. a.md is marked and holds a directory somebody put where
// the Worker's staged file was. The user (or a program) renames it to
// A.md, or renames the directory above it from d to D: on a file system
// that takes the two for one name it is the same path still, and nothing
// below it is published before the user resolves the mark. (Before, the
// mark was compared as a string: A.md/child.md was a new file, and was
// published with the mark still standing.) On a file system that tells
// the two apart the same holds: a revision cannot hold both spellings
// (configspec.CaseConflicts), so they are one path to the platform.
func TestR10AMarkCoversItsPathUnderAnotherSpelling(t *testing.T) {
	t.Parallel()
	for _, then := range []string{"nothing else", "the head moves, with the file", "the head moves, without the file"} {
		t.Run("the marked path is renamed, "+then, func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, map[string]string{"top.md": "t\n"}, map[string]string{"top.md": "t\n", "a.md": "A\n"})
			e.substituted("a.md", "A\n")
			e.someLooks(3)
			e.waits(e.personal, "a.md")
			if err := os.Rename(e.path("personal/a.md"), e.path("personal/A.md")); err != nil {
				t.Fatal(err)
			}
			switch then {
			case "the head moves, with the file":
				e.plane.publish(e.personal, map[string]string{"top.md": "t2\n", "a.md": "A\n"})
			case "the head moves, without the file":
				e.plane.publish(e.personal, map[string]string{"top.md": "t2\n"})
			}
			e.write("personal/local.md", "mine\n")
			e.someLooks(6)
			e.holds("personal/A.md/child.md", "foreign\n")
			e.waits(e.personal, "a.md")
			e.nonePublishedBelow("a.md")
			if err := Resolve(context.Background(), e.stateDir, "A.md", true); err == nil || !strings.Contains(err.Error(), "under another spelling") {
				t.Errorf("--mine of the marked path under another spelling: %v", err)
			}
			found := false
			for i := range e.plane.published {
				found = found || e.plane.sentFiles(t, i)["local.md"] == "mine\n"
			}
			if !found {
				t.Errorf("a file beside the marked path was not published: %d publications", len(e.plane.published))
			}
		})
	}
	t.Run("a directory above it is renamed, the Worker starts again, the head moves", func(t *testing.T) {
		t.Parallel()
		e, _, _ := atFirstOwn(t, map[string]string{"top.md": "t\n"}, map[string]string{"top.md": "t\n", "d/a.md": "A\n"})
		e.substituted("d/a.md", "A\n")
		if err := os.Rename(e.path("personal/d"), e.path("personal/D")); err != nil {
			t.Fatal(err)
		}
		e.restart()
		e.someLooks(4)
		e.waits(e.personal, "d/a.md")
		e.plane.publish(e.personal, map[string]string{"top.md": "t2\n"})
		e.someLooks(6)
		e.holds("personal/D/a.md/child.md", "foreign\n")
		e.waits(e.personal, "d/a.md")
		e.nonePublishedBelow("d/a.md")
	})
}

// Codex round 10, R10-M1: what is below a marked path is left out of an
// application like the marked path itself, and the rest of the revision
// goes on. a.md is marked and holds a directory. A revision has a file
// below it (a.md/next.md) and a change of top.md; the user saves
// local.md. top.md is written, local.md is published, nothing is put
// below a.md, and the scope is no failure. (Before, the file below the
// marked path made the whole application fail, look after look: top.md
// stayed, and local.md was never published.) After the user's word
// (--mine) the revision's file is put there.
func TestR10WhatIsBelowAMarkedPathDoesNotHoldUpTheRest(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"top.md": "t\n"}, map[string]string{"top.md": "t\n", "a.md": "A\n"})
	e.substituted("a.md", "A\n")
	e.someLooks(3)
	e.waits(e.personal, "a.md")
	three := e.plane.publish(e.personal, map[string]string{"top.md": "t2\n", "a.md/next.md": "n\n"})
	e.write("personal/local.md", "mine\n")
	e.someLooks(7)
	e.holds("personal/top.md", "t2\n")
	e.holds("personal/a.md/child.md", "foreign\n")
	if _, err := os.Lstat(e.path("personal/a.md/next.md")); err == nil {
		t.Errorf("a file of the revision was put below a path that waits")
	}
	e.waits(e.personal, "a.md")
	if l := e.ledger(e.personal); l.Seq < three.Seq {
		t.Errorf("the record is of revision %d, the revision published was %d: the application did not go on", l.Seq, three.Seq)
	}
	if last := e.last(e.personal); last.Reason == "apply.failed" {
		t.Errorf("the scope reports %s", last.Reason)
	}
	found := false
	for i := range e.plane.published {
		found = found || e.plane.sentFiles(t, i)["local.md"] == "mine\n"
	}
	if !found {
		t.Errorf("the user's file beside the marked path was not published: %d publications", len(e.plane.published))
	}
	e.neverPublished("a.md/child.md", "foreign\n")
	if err := Resolve(context.Background(), e.stateDir, "a.md", true); err != nil {
		t.Fatal(err)
	}
	e.someLooks(6)
	e.holds("personal/a.md/next.md", "n\n")
	e.holds("personal/a.md/child.md", "foreign\n")
}

// Codex round 10, R9-M3 (the stale reading): a glance reads "half" in a
// draft. The draft is written whole ("done") with its modification time
// set back, so its size and time are what the glance read it with; it is
// moved into place; and there "half" is written again through a new
// handle, the time set back once more. A glance's reading holds only for
// the stamp it was taken with, the inode change time included: the draft
// that was written is read again, what a look reads in place is not what
// it held before its move, and the file did not arrive whole. (Before,
// the reading was kept for the file's size and modification time, the
// glances took "half" for what the draft held all along, and it was
// published after the quiet time of a file that arrived whole.)
func TestR10AGlancesReadingHoldsOnlyForTheStampItWasTakenWith(t *testing.T) {
	t.Parallel()
	for _, between := range []string{"glances only", "a look before the move"} {
		t.Run(between, func(t *testing.T) {
			t.Parallel()
			q := newQuietEnv(t)
			draft, notes := q.path("personal/draft.md"), q.path("personal/notes.md")
			writeInPlace(t, draft, "half")
			info, err := os.Stat(draft)
			if err != nil {
				t.Fatal(err)
			}
			q.glance()
			writeInPlace(t, draft, "done")
			if err := os.Chtimes(draft, info.ModTime(), info.ModTime()); err != nil {
				t.Fatal(err)
			}
			q.glance()
			if between != "glances only" {
				q.mustOnce()
			}
			if err := os.Rename(draft, notes); err != nil {
				t.Fatal(err)
			}
			writeInPlace(t, notes, "half")
			if err := os.Chtimes(notes, info.ModTime(), info.ModTime()); err != nil {
				t.Fatal(err)
			}
			if now, err := os.Stat(notes); err != nil || now.Size() != info.Size() || !now.ModTime().Equal(info.ModTime()) || !os.SameFile(now, info) {
				t.Fatalf("the file is not the draft with its size and time: the test does not run what it names (%v)", err)
			}
			q.glance()
			q.mustOnce() // the content is found in place
			if a := q.syncer.ages[q.personal.ID]["notes.md"]; a.whole {
				t.Fatalf("a file written after its move is taken as one that arrived whole: %+v", a)
			}
			for i := range 11 {
				q.after(time.Second)
				for k := range q.plane.published {
					if got := q.plane.sentFiles(t, k)["notes.md"]; got != "" {
						t.Fatalf("notes.md published as %q %d s after it was found", got, i+1)
					}
				}
			}
		})
	}
}
