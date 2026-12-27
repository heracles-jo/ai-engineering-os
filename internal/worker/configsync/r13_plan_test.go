//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Codex R13-M1: what a revision is to move and nothing says the time of is
// looked for in the whole plan, before the journal is begun. The plan was
// asked a batch at a time, and what the batches before held was moved, and
// moved back.
func TestR13TheWholePlanIsAskedBeforeAnythingIsMoved(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		for _, at := range []string{"z.md", "z/y.md", "z"} {
			if kind == "shared" && at != "z/y.md" {
				continue
			}
			t.Run(kind+", "+at, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				sc := e.shared
				if kind == "personal" {
					sc = e.personal
				}
				e.plane.scopes = []*Scope{sc}
				last := at
				if at == "z" {
					last = "z/y.md"
				}
				one, two := map[string]string{last: "A\n"}, map[string]string{last: "B\n"}
				for i := range stageBatch {
					one[fmt.Sprintf("f%03d.md", i)], two[fmt.Sprintf("f%03d.md", i)] = "A\n", "B\n"
				}
				e.plane.publish(sc, one)
				e.looks(2)
				e.untold(kind, e.path(kind+"/"+at))
				e.plane.publish(sc, two)
				did := map[string]int{}
				e.syncer.fault = func(step, _ string) error {
					did[step]++
					return nil
				}
				_ = e.once()
				if did["stage"]+did["commit"]+did[justMoved]+did["rename"] != 0 {
					t.Errorf("the refused revision was begun: %d files staged, %d changes judged, %d moves", did["stage"], did["commit"], did[justMoved])
				}
				if r := e.last(sc); !r.Failed || r.Reason != "apply.no_birth_time" {
					t.Errorf("the report: %+v; want failed, apply.no_birth_time", r)
				}
				e.holds(kind+"/f000.md", "A\n")
				if e.journalLeft(sc) || len(e.unsure(sc)) != 0 || len(e.keptOf(kind)) != 0 {
					t.Errorf("journal left %v, marked %v, kept %v", e.journalLeft(sc), e.unsure(sc), e.keptOf(kind))
				}
				bornOther.Delete(e.path(kind))
				e.syncer.fault = nil
				e.someLooks(3)
				e.holds(kind+"/f000.md", "B\n")
				e.holds(kind+"/"+last, "B\n")
			})
		}
	}
}

// What loses its time between that and its turn is still not moved: the
// revision is undone, and refused by the same rule.
func TestR13WhatLosesItsTimeAfterThePlanWasAskedIsNotMoved(t *testing.T) {
	t.Parallel()
	for _, at := range []string{"d/b.md", "d"} {
		t.Run(at, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			one := map[string]string{"a.md": "A\n", "d/b.md": "A\n"}
			e.plane.publish(e.personal, one)
			e.looks(2)
			e.plane.publish(e.personal, map[string]string{"a.md": "B\n", "d/b.md": "B\n"})
			b, err := os.Lstat(e.path("personal/d/b.md"))
			if err != nil {
				t.Fatal(err)
			}
			hit := false
			e.syncer.fault = func(step, p string) error {
				if step == "commit" && p == "d/b.md" && !hit {
					hit = true
					e.untold("personal", e.path("personal/"+at))
				}
				return nil
			}
			_ = e.once()
			if !hit {
				t.Fatal("the change was not come to: the test does not run what it names")
			}
			if now, err := os.Lstat(e.path("personal/d/b.md")); err != nil || !os.SameFile(b, now) {
				t.Errorf("the file was moved: %v", err)
			}
			if r := e.last(e.personal); !r.Failed || r.Reason != "apply.no_birth_time" {
				t.Errorf("the report: %+v; want failed, apply.no_birth_time", r)
			}
			for p, want := range one {
				e.holds("personal/"+p, want)
			}
			if e.journalLeft(e.personal) || len(e.unsure(e.personal)) != 0 || len(e.keptOf("personal")) != 0 {
				t.Errorf("journal left %v, marked %v, kept %v", e.journalLeft(e.personal), e.unsure(e.personal), e.keptOf("personal"))
			}
			bornOther.Delete(e.path("personal"))
			e.syncer.fault = nil
			e.someLooks(3)
			e.holds("personal/d/b.md", "B\n")
			e.nothingPublished()
		})
	}
}

// Asking of the plan may fail: that is the failure of the application, and
// not a plan of which everything was told.
func TestR13ThePlanOfWhichAskingFailedIsNotBegun(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("A\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	bornOther.Store(dir, func(string) (string, error) { return "", errors.New("the time was not told") })
	t.Cleanup(func() { bornOther.Delete(dir) })
	tr := tree{root: root, unsynced: true}
	if err := tr.dated([]change{{Path: "a.md"}}); !errors.Is(err, errBirthUnasked) {
		t.Errorf("%v", err)
	}
	if err := tr.dated([]change{{Path: "new/x.md"}}); err != nil {
		t.Errorf("a path with nothing there: %v", err)
	}
}
