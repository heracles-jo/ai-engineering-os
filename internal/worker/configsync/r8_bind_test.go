//go:build darwin || linux

package configsync

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Codex review 8, section 7 (low). The invariant: a journal is bound only
// by what identifies the directory it is of for the Worker: the identity
// the system gives (root), or the mark the Worker itself wrote there
// (dir). The Worker marks the owner's own directory and no other, so the
// journal of a shared directory has no dir, and a file named like the
// mark in a shared directory, which is not the Worker's, neither binds a
// journal nor keeps one from being taken up. (started read the mark of
// every tree: on a system that gives no identity, a shared journal was
// bound by such a file, and stayed for ever once the file was gone.)

// stoppedInAnApplication publishes a second revision of sc and stops the
// Worker right after it moved a.md into place: a journal is left.
func (e *env) stoppedInAnApplication(sc *Scope) {
	e.t.Helper()
	e.plane.publish(sc, map[string]string{"a.md": "B\n", "b.md": "b1\n"})
	stopped := false
	e.crashWhere(func(step, p string) error {
		if step == justMoved && p == "a.md" && !stopped {
			stopped = true
			panic(crash{})
		}
		return nil
	})
	if !stopped || !e.journalLeft(sc) {
		e.t.Fatalf("stopped %v, journal %v: the test does not run what it names", stopped, e.journalLeft(sc))
	}
}

// journalHead is the head of the journal of sc as it is on the disk.
func (e *env) journalHead(sc *Scope) map[string]any {
	e.t.Helper()
	raw, err := os.ReadFile(filepath.Join(e.stateDir, ledgerDir, sc.ID, journalFile))
	if err != nil {
		e.t.Fatal(err)
	}
	var head map[string]any
	if err := json.Unmarshal(raw, &head); err != nil {
		e.t.Fatal(err)
	}
	return head
}

// withoutRoot makes the journal of sc what a system that gives no
// identity of a directory would have written: its head without root. (A
// seam: this PC always gives one, so the binding by the mark is reached
// here only so.)
func (e *env) withoutRoot(sc *Scope) {
	e.t.Helper()
	head := e.journalHead(sc)
	if head["root"] == nil {
		e.t.Fatal("the journal has no root: the test does not run what it names")
	}
	delete(head, "root")
	raw, err := json.Marshal(head)
	if err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.stateDir, ledgerDir, sc.ID, journalFile), raw, 0o600); err != nil {
		e.t.Fatal(err)
	}
}

// The writing (the normal path): the journal of the owner's own directory
// carries the mark the Worker wrote there; the journal of the shared
// directory carries none, whatever file is at the mark's name.
func TestR8AJournalCarriesTheMarkOnlyWhereTheWorkerMarks(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"user", "tenant"} {
		t.Run(kindDirs[kind], func(t *testing.T) {
			t.Parallel()
			e := r5Both(t)
			sc := e.personal
			if kind == "tenant" {
				sc = e.shared
				e.write("shared/"+markFile, "stray\n")
			}
			e.plane.scopes = []*Scope{sc}
			e.stoppedInAnApplication(sc)
			head := e.journalHead(sc)
			switch got, _ := head["dir"].(string); {
			case kind == "user" && (got == "" || got != e.onDisk(sc).Dir):
				t.Fatalf("the journal of the owner's own directory carries the mark %q; the record's is %q", got, e.onDisk(sc).Dir)
			case kind == "tenant" && head["dir"] != nil:
				t.Fatalf("the journal of the shared directory carries a mark the Worker did not write: %v", head["dir"])
			}
			if head["root"] == nil {
				t.Fatal("the journal carries no identity of its directory")
			}
		})
	}
}

// The restart and the recovery, where the system gives no identity
// (withoutRoot). A shared journal is taken up whatever became of the file
// at the mark's name since: left, changed, or removed. The journal of the
// owner's own directory is taken up with its mark as it was, and is not
// with another mark there (the binding by the mark still holds where it
// is the Worker's).
func TestR8ASharedJournalIsNotBoundByAFileAtTheMarksName(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		kind  string
		since func(e *env)
		taken bool
	}{
		"shared, the file left":               {"tenant", func(*env) {}, true},
		"shared, the file removed":            {"tenant", func(e *env) { e.remove("shared/" + markFile) }, true},
		"shared, the file changed":            {"tenant", func(e *env) { e.write("shared/"+markFile, "another\n") }, true},
		"shared, a file put there since":      {"tenant", nil, true},
		"personal, the mark as it was":        {"user", func(*env) {}, true},
		"personal, another mark in its place": {"user", func(e *env) { e.write("personal/"+markFile, "another\n") }, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := r5Both(t)
			sc := e.personal
			if c.kind == "tenant" {
				sc = e.shared
				if c.since != nil {
					e.write("shared/"+markFile, "stray\n")
				}
			}
			e.plane.scopes = []*Scope{sc}
			e.stoppedInAnApplication(sc)
			e.withoutRoot(sc)
			if c.since == nil {
				e.write("shared/"+markFile, "stray\n")
			} else {
				c.since(e)
			}
			e.restart()
			for range 3 {
				_ = e.once()
			}
			if left := e.journalLeft(sc); left == c.taken {
				t.Fatalf("the journal is left: %v, want taken up: %v", left, c.taken)
			}
			if c.taken {
				// Undone and applied again: the revision's file, whole.
				e.holds(kindDirs[c.kind]+"/a.md", "B\n")
			}
		})
	}
}
