//go:build darwin || linux

package configsync

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// The reproductions of Codex's sixth review (R6-H1, R6-H2 and the
// continued R5 findings), written from the steps the review gives.

// crashWhere runs a look that panics (crash) at the step fault says, and
// starts the Worker again.
func (e *env) crashWhere(fault func(step, path string) error) {
	e.t.Helper()
	e.syncer.fault = fault
	func() {
		defer func() {
			if r := recover(); r != nil {
				if _, ours := r.(crash); !ours {
					panic(r)
				}
			}
		}()
		_ = e.once()
	}()
	e.restart()
}

// Codex R6-H1. A stop leaves a journal of the personal directory, with a
// save the Worker took out of its place. The Worker starts again with
// the same state directory and another sync directory: the journal is of
// the first directory, and nothing of it is done in the other (not
// undone, not settled, not ended), nor is anything written there or in
// the record from that directory. When the first directory is given
// back, the journal is taken up there and the save is at its path.
func TestR6CodexH1AJournalIsTakenUpOnlyInItsOwnDirectory(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n"}, map[string]string{"a.md": "B\n"})
	saved, stopped := false, false
	e.crashWhere(func(step, p string) error {
		if p != "a.md" {
			return nil
		}
		switch {
		case step == "swap" && !saved:
			saved = true
			saveByRename(t, e.path("personal/a.md"), "save\n")
		case step == "held" && saved && !stopped:
			stopped = true
			panic(crash{})
		}
		return nil
	})
	if !stopped {
		t.Fatal("the look did not stop where the save is held: the test does not run what it names")
	}
	if !e.journalLeft(e.personal) {
		t.Fatal("no journal was left by the stop")
	}
	before := e.onDisk(e.personal)

	first := e.syncDir
	e.syncDir = filepath.Join(t.TempDir(), "sync")
	e.restart()
	for range 3 {
		_ = e.once()
	}
	if !e.journalLeft(e.personal) {
		t.Fatal("the journal of the first directory was taken up in another")
	}
	if _, err := os.Stat(e.path("personal/a.md")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a file was written in the other directory: %v", err)
	}
	if l := e.onDisk(e.personal); l.RevisionID != before.RevisionID || l.Dir != before.Dir || len(l.Uncertain) != len(before.Uncertain) {
		t.Fatalf("the record was written from the other directory: %+v (before %+v)", l, before)
	}
	if r := e.last(e.personal); !r.Failed || r.Reason != "apply.not_undone" {
		t.Fatalf("reported %+v", r)
	}

	e.syncDir = first
	e.restart()
	e.someLooks(4)
	if e.journalLeft(e.personal) {
		t.Fatal("the journal stays in its own directory")
	}
	e.holds("personal/a.md", "save\n")
	if k := keptAside(t, e.path("personal")); len(k) != 0 {
		t.Fatalf("kept aside: %q", k)
	}
}

// Codex R6-H2. A file of the revision that was never put in the personal
// directory (Unplaced: the directory was made anew) is written and
// verified there; the user removes it right after. The removal is the
// user's: the file is not written again. With no stop, and with a stop
// right there and a start.
func TestR6CodexH2ARemovalAfterAVerifiedPlacementStands(t *testing.T) {
	t.Parallel()
	for _, stop := range []bool{false, true} {
		name := "no stop"
		if stop {
			name = "a stop and a start"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b\n"})
			e.looks(2)
			if err := os.RemoveAll(e.path("personal")); err != nil {
				t.Fatal(err)
			}
			removed := false
			fault := func(step, p string) error {
				if step == "held" && p == "a.md" && !removed {
					if fileHolds(t, e.path("personal/a.md")) != "A\n" {
						return nil
					}
					removed = true
					e.remove("personal/a.md")
					if stop {
						panic(crash{})
					}
				}
				return nil
			}
			if stop {
				e.crashWhere(fault)
			} else {
				e.syncer.fault = fault
				_ = e.once()
				e.syncer.fault = nil
				if l := e.onDisk(e.personal); l.Unplaced["a.md"] {
					t.Fatalf("a file placed and verified is still never placed: %v", l.Unplaced)
				}
			}
			if !removed {
				t.Fatal("a.md was not placed: the test does not run what it names")
			}
			e.someLooks(4)
			if got := fileHolds(t, e.path("personal/a.md")); got != "" {
				t.Fatalf("a.md was written again after the user removed it: %q", got)
			}
			e.holds("personal/b.md", "b\n")
		})
	}
}
