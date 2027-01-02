//go:build darwin || linux

package configsync

import (
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

// Codex R14-M1: a file loses what says when it was made after its change was
// judged and before its turn to be moved: another change of the batch is
// judged in between. It is not moved then, as it would not have been at the
// judging; the revision is refused, and applied once the time is told again.
// So is a file whose time is another by then (it is another file), and one
// whose time cannot be asked for.
func TestR14AFileIsNotMovedOnceNothingSaysWhenItWasMade(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		for _, how := range []string{"no time", "another time", "asking fails"} {
			for _, move := range []string{"replaced", "removed"} {
				t.Run(kind+", "+move+", "+how, func(t *testing.T) {
					t.Parallel()
					e := newEnv(t)
					sc := e.shared
					if kind == "personal" {
						sc = e.personal
					}
					e.plane.scopes = []*Scope{sc}
					e.plane.publish(sc, map[string]string{"a.md": "A\n", "z.md": "z\n"})
					e.looks(2)
					next := map[string]string{"a.md": "B\n", "z.md": "z2\n"}
					if move == "removed" {
						delete(next, "a.md")
					}
					e.plane.publish(sc, next)
					was, err := bornNamed(e.path(kind + "/a.md"))
					if err != nil {
						t.Fatal(err)
					}
					moved, lost := 0, false
					e.syncer.fault = func(step, p string) error {
						switch {
						case step == "commit" && p == "z.md":
							lost = true
							switch how {
							case "no time":
								e.madeAt(kind, e.path(kind+"/a.md"), "")
							case "another time":
								e.madeAt(kind, e.path(kind+"/a.md"), bornText(5, 0))
							default:
								var asked atomic.Bool
								e.unanswered(kind, func(born string) bool { return born == was && !asked.Swap(true) })
							}
						case step == justMoved:
							moved++
						}
						return nil
					}
					_ = e.once()
					if !lost {
						t.Fatal("z.md was not judged: the test does not run what it names")
					}
					if moved != 0 {
						t.Errorf("%d moves", moved)
					}
					if got := fileHoldsOrNone(e.path(kind), "a.md"); got != "A\n" {
						t.Errorf("a.md holds %q", got)
					}
					if u := e.unsure(sc); len(u) != 0 || e.journalLeft(sc) {
						t.Errorf("marked %v, or a journal is left", u)
					}
					// What the user is told.
					reason := ""
					for _, r := range e.plane.reports {
						if r.Failed {
							reason = r.Reason
						}
					}
					if want := map[string]string{"no time": "apply.no_birth_time", "another time": "apply.changed_meanwhile", "asking fails": "apply.failed"}[how]; reason != want {
						t.Errorf("reported %q, want %q", reason, want)
					}
					bornOther.Delete(e.path(kind))
					e.syncer.fault = nil
					e.looks(3)
					if got := fileHoldsOrNone(e.path(kind), "a.md"); got != next["a.md"] {
						t.Errorf("in the end a.md holds %q", got)
					}
				})
			}
		}
	}
}

// A file that changed while it was read is not the one that was read: the
// last look before a move says so, though nothing changed since.
func TestR14AFileReadWhileItChangedIsNotMoved(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	name := filepath.Join(dir, "a.md")
	if err := os.WriteFile(name, []byte("A\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	tr := tree{root: root, unsynced: true}
	h, err := tr.pin("a.md")
	if err != nil {
		t.Fatal(err)
	}
	defer h.close()
	if err := still(tr, "a.md", h); err != nil {
		t.Fatalf("as it was read: %v", err)
	}
	h.stamp = "" // readHeld: it was not the same before and after
	if err := still(tr, "a.md", h); !errors.Is(err, errOther) {
		t.Errorf("changed while it was read: %v", err)
	}
}

// L14-1: the file the Worker put is taken back, and between its look and its
// move something is there with the same identity and the same content, made
// at another time. Whether that is the Worker's file nobody can say; it is
// not the user's for it: nothing of the unfinished revision is published,
// and the path is marked. Another file, saved there by a rename in that
// time, is the user's.
func TestR14WhatIsAtThePathOfAFileTakenBackIsJudgedAgain(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"another time", "another file"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			first := map[string]string{"a.md": "A\n"}
			e.plane.publish(e.personal, first)
			e.looks(2)
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "n.md": "N\n"})
			if !e.crashAt("record", "") {
				t.Fatal("no stop before the revision was recorded")
			}
			e.plane.publish(e.personal, first)
			e.restart()
			undoing, recorded := false, 0
			e.syncer.fault = func(step, p string) error {
				switch {
				case step == "undo" && p == "n.md":
					undoing = true
				case step == "journal" && p == "n.md" && undoing:
					if recorded++; recorded > 1 {
						return nil
					}
					if how == "another time" {
						e.madeAt("personal", e.path("personal/n.md"), bornText(5, 0))
						return nil
					}
					x := filepath.Join(t.TempDir(), "x")
					if err := os.WriteFile(x, []byte("mine\n"), 0o644); err != nil {
						t.Fatal(err)
					}
					return os.Rename(x, e.path("personal/n.md"))
				}
				return nil
			}
			err := e.once()
			if recorded == 0 {
				t.Fatal("nothing was recorded: the test does not run what it names")
			}
			if (err != nil) != (how == "another time") {
				t.Errorf("the look: %v", err)
			}
			e.syncer.fault = nil
			e.someLooks(3)
			if how == "another file" {
				if n := len(e.plane.published); n != 1 || e.plane.sentFiles(t, 0)["n.md"] != "mine\n" {
					t.Errorf("%d publications", n)
				}
				return
			}
			e.nothingPublished()
			if u := e.unsure(e.personal); len(u) != 1 {
				t.Errorf("marked: %v", u)
			}
		})
	}
}
