//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// movedToWhatWaits are the ways a file of the revision, q.md, comes to be under
// a name that is held, one for each reason there is to hold one: first has the
// name wait, and move moves q.md to the name to.
var movedToWhatWaits = map[string]struct {
	first, move func(e *env) error
	to          string
	// with is the file to is another name of, which has to be added too.
	with string
	root bool // as root nothing is hidden, and the row is none
}{
	"onto a held name": {
		first: func(e *env) error { e.write("personal/h.md", "held\n"); return nil },
		move:  func(e *env) error { return os.Rename(e.path("personal/q.md"), e.path("personal/h.md")) }, to: "h.md"},
	"onto the other case of a held name": {
		first: func(e *env) error { e.write("personal/h.md", "held\n"); return nil },
		move: func(e *env) error {
			return errors.Join(os.Remove(e.path("personal/h.md")), os.Rename(e.path("personal/q.md"), e.path("personal/H.md")))
		}, to: "H.md"},
	"into a directory at a held name": {
		first: func(e *env) error { e.write("personal/h", "held\n"); return nil },
		move: func(e *env) error {
			return errors.Join(os.Remove(e.path("personal/h")), os.Mkdir(e.path("personal/h"), 0o755),
				os.Rename(e.path("personal/q.md"), e.path("personal/h/q.md")))
		}, to: "h/q.md"},
	"into a held directory, listed by then": {root: true,
		first: func(e *env) error {
			e.write("personal/d/i.md", "held\n")
			return os.Chmod(e.path("personal/d"), 0)
		},
		move: func(e *env) error {
			return errors.Join(os.Chmod(e.path("personal/d"), 0o755), os.Rename(e.path("personal/q.md"), e.path("personal/d/q.md")))
		}, to: "d/q.md"},
	"onto the other case of a name in conflict with its removal": {
		first: func(e *env) error {
			e.looks(2)
			e.write("personal/c.md", "mine\n")
			e.plane.publish(e.personal, map[string]string{"q.md": "Q\n", "z.md": "z\n"})
			e.looks(1)
			return nil
		},
		move: func(e *env) error {
			return errors.Join(os.Remove(e.path("personal/c.md")), os.Rename(e.path("personal/q.md"), e.path("personal/C.md")))
		}, to: "C.md"},
	"another name of a held file": {with: "p.md",
		first: func(e *env) error {
			e.write("personal/p.md", "Q\n")
			e.looks(2)
			return errors.Join(os.Remove(e.path("personal/q.md")), os.Link(e.path("personal/p.md"), e.path("personal/q.md")))
		},
		move: func(e *env) error {
			return os.Rename(e.path("personal/q.md"), e.path("personal/r.md"))
		}, to: "r.md"},
}

// The removal of a file waits as long as the file is here under a name that is
// held, whatever that is held for: else the other PCs lose a file its user only
// moved, and nobody there is told. The status says so. Added, the file and the
// removal go out in one revision; moved back, nothing has happened; deleted
// under its new name, the removal goes. (Codex R9-M3's finder, X20-1.)
func TestR21ARemovalWaitsForWhereTheFileIsHeld(t *testing.T) {
	t.Parallel()
	since := map[string]func(e *env, at string) error{
		"as it was": func(*env, string) error { return nil },
		"edited in place before the look": func(e *env, at string) error {
			f, err := os.OpenFile(at, os.O_APPEND|os.O_WRONLY, 0)
			if err != nil {
				return err
			}
			_, err = f.WriteString("more\n")
			return errors.Join(err, f.Close())
		},
		"saved by a rename after the look": func(e *env, at string) error {
			e.looks(1)
			return errors.Join(os.WriteFile(e.path("saved"), []byte("saved\n"), 0o644), os.Rename(e.path("saved"), at))
		},
		"moved in the first look after a start": func(e *env, _ string) error { e.restart(); return nil },
	}
	for where, c := range movedToWhatWaits {
		for how, then := range since {
			for _, end := range []string{"added", "moved back", "deleted"} {
				t.Run(where+", "+how+", "+end, func(t *testing.T) {
					t.Parallel()
					if c.root && os.Geteuid() == 0 {
						t.Skip("as root every directory can be listed")
					}
					e := newEnv(t)
					e.plane.scopes = []*Scope{e.personal}
					e.plane.publish(e.personal, map[string]string{"c.md": "C\n", "q.md": "Q\n", "z.md": "z\n"})
					if err := c.first(e); err != nil {
						t.Fatal(err)
					}
					e.looks(3)
					q, at := e.path("personal/q.md"), e.path("personal/"+c.to)
					if err := errors.Join(c.move(e), then(e, at)); err != nil {
						t.Fatal(err)
					}
					e.looks(4)
					e.nothingPublished()
					if why := e.unsynced(); why["q.md"] != "file.moved:"+c.to || why[c.to] != Held {
						t.Fatalf("the status says %v", why)
					}
					holds := fileHoldsOrNone(e.path("personal"), c.to)
					switch end {
					case "added":
						added := []string{c.to}
						if c.with != "" && how != "saved by a rename after the look" {
							added = append(added, c.with)
						}
						if _, err := Add(context.Background(), e.stateDir, added, false); err != nil {
							t.Fatal(err)
						}
						e.looks(4)
						if n := len(e.plane.published); n != 1 {
							t.Fatalf("%d revisions", n)
						}
						if got := e.plane.sentFiles(t, 0); got["q.md"] != "" || got[c.to] != holds {
							t.Errorf("published %v", got)
						}
					case "moved back":
						if err := os.Rename(at, q); err != nil {
							t.Fatal(err)
						}
						e.looks(4)
						for i := range e.plane.published { // an edit goes out as one
							if got := e.plane.sentFiles(t, i); got["q.md"] != holds {
								t.Errorf("published %v", got)
							}
						}
						if why := e.unsynced(); why["q.md"] != "" || why[c.to] != "" {
							t.Errorf("the status says %v", why)
						}
					case "deleted":
						if err := os.Remove(at); err != nil {
							t.Fatal(err)
						}
						e.looks(4)
						if n := len(e.plane.published); n != 1 || e.plane.sentFiles(t, 0)["q.md"] != "" {
							t.Errorf("the removal did not go, after %d revisions", n)
						}
					}
				})
			}
		}
	}
}

// A file that was deleted is no file that was moved: what is held was there
// already, under its own name, with the same content or as the very same file.
func TestR21ARemovalWaitsForNoOtherHeldFile(t *testing.T) {
	t.Parallel()
	for what, first := range map[string]func(e *env) error{
		"a held file with its content": func(e *env) error { e.write("personal/h.md", "Q\n"); return nil },
		"another name of a held file": func(e *env) error {
			e.write("personal/h.md", "Q\n")
			e.looks(2)
			return errors.Join(os.Remove(e.path("personal/q.md")), os.Link(e.path("personal/h.md"), e.path("personal/q.md")))
		},
	} {
		for _, renamed := range []bool{false, true} {
			t.Run(what, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.plane.publish(e.personal, map[string]string{"q.md": "Q\n", "z.md": "z\n"})
				if err := first(e); err != nil {
					t.Fatal(err)
				}
				e.looks(3)
				held := "h.md"
				if renamed && what == "a held file with its content" {
					e.recase("h.md", "H.md")
					held = "H.md"
				}
				e.remove("personal/q.md")
				e.looks(4)
				if n := len(e.plane.published); n != 1 || !maps.Equal(e.plane.sentFiles(t, 0), map[string]string{"z.md": "z\n"}) {
					t.Errorf("%d revisions, the status says %v", n, e.unsynced())
				}
				if l := e.ledger(e.personal); !maps.Equal(l.Held, map[string]bool{held: true}) {
					t.Errorf("held %v", l.Held)
				}
			})
		}
	}
}

// What a revision removed is no secret: a file that is a hard link of it is an
// ordinary one, and so is renamed as one (X20-1). What an application had put
// there that was undone still is held under any name (TestD31).
func TestR21ALinkOfWhatWasRemovedIsAFileAsAnyOther(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	base := map[string]string{"q.md": "S\n", "z.md": "z\n"}
	e.plane.publish(e.personal, with(base, "p.md", "S\n"))
	e.looks(2)
	if err := errors.Join(os.Remove(e.path("personal/q.md")), os.Link(e.path("personal/p.md"), e.path("personal/q.md"))); err != nil {
		t.Fatal(err)
	}
	e.looks(2)
	e.plane.publish(e.personal, base)
	e.looks(2)
	if got := asideWith(t, e.path("personal"), "S\n"); len(got) != 1 {
		t.Fatalf("kept %v", got)
	}
	if err := errors.Join(os.Mkdir(e.path("personal/d"), 0o755), os.Rename(e.path("personal/q.md"), e.path("personal/d/q.md"))); err != nil {
		t.Fatal(err)
	}
	e.looks(3)
	if n := len(e.plane.published); n != 1 || !maps.Equal(e.plane.sentFiles(t, 0), map[string]string{"d/q.md": "S\n", "z.md": "z\n"}) {
		t.Errorf("%d revisions, the status says %v", n, e.unsynced())
	}
}

// 'config add' of two names of one file that wait: both, named together or with
// --all. One alone is refused, and the text says that both can be named. With
// --all what cannot be added is said, and is not passed over (X20-1).
func TestR21AddOfTwoNamesOfOneFile(t *testing.T) {
	t.Parallel()
	setup := func(t *testing.T) *env {
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		e.plane.publish(e.personal, map[string]string{"c.md": "C\n", "z.md": "z\n"})
		e.write("personal/p.md", "held\n")
		e.looks(2)
		if err := os.Link(e.path("personal/p.md"), e.path("personal/q.md")); err != nil {
			t.Fatal(err)
		}
		e.looks(2)
		return e
	}
	add := func(e *env, all bool, ps ...string) ([]string, error) {
		return Add(context.Background(), e.stateDir, ps, all)
	}
	both := []string{"p.md", "q.md"}
	for name, c := range map[string]struct {
		all bool
		ps  []string
	}{"named": {ps: both}, "--all": {all: true}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := setup(t)
			for _, p := range both {
				if added, err := add(e, false, p); len(added) != 0 || err == nil || !strings.Contains(err.Error(), "Name both in one command") {
					t.Fatalf("%s alone: %v, %v", p, added, err)
				}
			}
			if added, err := add(e, c.all, c.ps...); err != nil || !slices.Equal(added, both) {
				t.Fatalf("added %v, %v", added, err)
			}
			e.looks(3)
			if got := e.plane.sentFiles(t, 0); got["p.md"] != "held\n" || got["q.md"] != "held\n" {
				t.Errorf("published %v", got)
			}
		})
	}
	t.Run("--all, and one waits for something else", func(t *testing.T) {
		t.Parallel()
		e := setup(t)
		e.write("personal/c.md", "mine\n")
		e.plane.publish(e.personal, map[string]string{"c.md": "theirs\n", "z.md": "z\n"})
		e.looks(1)
		if err := os.Link(e.path("personal/c.md"), e.path("personal/n.md")); err != nil {
			t.Fatal(err)
		}
		e.looks(2)
		for _, want := range [][]string{both, nil} {
			added, err := add(e, true)
			if !slices.Equal(added, want) || err == nil || !strings.Contains(err.Error(), "n.md is the same file as c.md") || strings.Contains(err.Error(), "Name both") {
				t.Fatalf("added %v, want %v: %v", added, want, err)
			}
		}
		// What the text says is done, step by step: the name is never empty,
		// and so stays what was asked about.
		if err := errors.Join(os.WriteFile(filepath.Join(e.stateDir, "copy"), []byte("mine\n"), 0o600), os.Rename(filepath.Join(e.stateDir, "copy"), e.path("personal/n.md"))); err != nil {
			t.Fatal(err)
		}
		e.looks(1)
		if added, err := add(e, false, "n.md"); err != nil || len(added) != 1 {
			t.Errorf("a file of its own: %v, %v", added, err)
		}
	})
}

// Another connection of the same process has a Syncer of its own, which takes
// over where the one before last saw each file (Memory): the wait does not end
// by that, though the content alone tells nothing.
func TestR21ARemovalWaitsOverAConnection(t *testing.T) {
	t.Parallel()
	if !stampsTell() {
		t.Skip("nothing is kept from one Syncer to the next here")
	}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"q.md": "Q\n", "z.md": "z\n"})
	e.write("personal/h.md", "held\n")
	e.looks(3)
	if err := os.Rename(e.path("personal/q.md"), e.path("personal/h.md")); err != nil {
		t.Fatal(err)
	}
	e.write("personal/h.md", "and edited\n")
	e.looks(3)
	over, stop := context.WithCancel(context.Background())
	stop() // Run takes over, gives back, and does nothing between
	mem := NewMemory()
	e.syncer.o.Memory = mem
	e.syncer.Run(over)
	e.restart()
	next := e.syncer
	quiet, unsure, group := next.confirmAge, next.unsureAge, next.groupWait
	next.o.Memory = mem
	next.Run(over)
	next.confirmAge, next.unsureAge, next.groupWait = quiet, unsure, group
	e.looks(3)
	e.nothingPublished()
	if why := e.unsynced(); why["q.md"] != "file.moved:h.md" {
		t.Errorf("the status says %v", why)
	}
}
