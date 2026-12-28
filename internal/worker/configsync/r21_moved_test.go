//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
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
	// known says that the name to was held already: what was moved there
	// while the Worker did not run cannot be told from what was there before.
	known bool
}{
	"onto a held name": {known: true,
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
		"edited after the look, before a start": func(e *env, at string) error {
			e.looks(3)
			f, err := os.OpenFile(at, os.O_APPEND|os.O_WRONLY, 0)
			if err != nil {
				return err
			}
			_, err = f.WriteString("more\n")
			defer e.restart()
			return errors.Join(err, f.Close())
		},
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
					if c.known && how == "moved in the first look after a start" { // a limit (ADR-037, limit 28)
						if n, why := len(e.plane.published), e.unsynced(); n != 1 || why["q.md"] != "" || why[c.to] != Held {
							t.Errorf("%d revisions, the status says %v", n, why)
						}
						return
					}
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

// 'config add' of a directory and of a file in it, in one command: each is named
// once in the answer.
func TestADirectoryAndAFileInItAreAddedOnce(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/w.md", "mine\n")
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
	e.looks(2)
	e.remove("personal/w.md")
	e.write("personal/w.md/first.md", "1\n")
	e.looks(2)
	added, err := Add(context.Background(), e.stateDir, []string{"w.md", "w.md/first.md"}, false)
	if want := []string{"w.md/", "w.md/first.md"}; err != nil || !slices.Equal(added.Paths, want) {
		t.Errorf("added %v, %v; want %v", added, err, want)
	}
}

// 'config add' of a name adds what is held below it only where a directory is
// there: at a file, it is that file that was asked for, and what waits for the
// directory that had the name before is not published when it comes back (Codex
// R17-H3).
func TestR22AddOfAFileAddsNothingOfTheDirectoryThatWasThere(t *testing.T) {
	t.Parallel()
	for _, looked := range []bool{false, true} {
		t.Run(fmt.Sprintf("published before the directory is back %v", looked), func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.write("personal/rules", "rules\n")
			e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
			e.looks(2)
			at, file, dir := e.path("personal/rules"), e.path("file"), e.path("dir")
			if err := errors.Join(os.Rename(at, file), os.Mkdir(at, 0o755), os.WriteFile(filepath.Join(at, "n.md"), []byte("private\n"), 0o644)); err != nil {
				t.Fatal(err)
			}
			e.looks(1)
			if err := errors.Join(os.Rename(at, dir), os.Rename(file, at)); err != nil {
				t.Fatal(err)
			}
			e.looks(1)
			added, err := Add(context.Background(), e.stateDir, []string{"rules"}, false)
			if l := e.ledger(e.personal); err != nil || !slices.Equal(added.Paths, []string{"rules"}) || !l.Held["rules/n.md"] {
				t.Errorf("added %v, %v; held %v", added, err, l.Held)
			}
			if looked {
				e.looks(3)
				e.publishedLast("rules", "rules\n")
			}
			if err := errors.Join(os.Remove(at), os.Rename(dir, at)); err != nil {
				t.Fatal(err)
			}
			e.looks(4)
			e.neverPublished("rules/n.md", "private\n")
			if looked {
				return // a directory at a path of the revision: the status says so
			}
			if added, err := Add(context.Background(), e.stateDir, []string{"rules/n.md"}, false); err != nil || len(added.Paths) != 1 {
				t.Errorf("then added %v, %v", added, err)
			}
			e.looks(3)
			e.publishedLast("rules/n.md", "private\n")
		})
	}
}

// A limit (ADR-037, 33 (다)), on every volume: a directory with a file stood where a
// file waits, was moved out for one look, and the file is back. It goes out, and
// nobody asked for it. main keeps it there once the directory stood for two
// looks, by the way: it had published what was in the directory, unasked too, and
// the removal of that is still to go. Here that file waits as well, and nothing
// is in the way.
func TestAHeldFilePutBackAfterADirectoryWithAFile(t *testing.T) {
	t.Parallel()
	for _, looks := range []int{1, 6} {
		t.Run(fmt.Sprintf("the directory for %d", looks), func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			at, away := e.path("personal/h.md"), e.path("away")
			e.write("personal/h.md", "mine\n")
			e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
			e.looks(2)
			if err := os.Rename(at, away); err != nil {
				t.Fatal(err)
			}
			e.write("personal/h.md/1.md", "1\n")
			e.looks(looks)
			e.nothingPublished()
			if held, want := e.heldNow(), []string{"h.md", "h.md/1.md"}; !slices.Equal(held, want) {
				t.Errorf("held %v, want %v", held, want)
			}
			if err := os.Rename(at, e.path("out")); err != nil {
				t.Fatal(err)
			}
			e.looks(1)
			if err := os.Rename(away, at); err != nil {
				t.Fatal(err)
			}
			e.looks(4)
			if got, want := e.sentOf(), map[string]string{"h.md": "mine\n", "z.md": "z\n"}; !maps.Equal(got, want) || len(e.unsynced()) != 0 {
				t.Errorf("published %v, want %v; the status says %v", got, want, e.unsynced())
			}
		})
	}
}

// 'config add' of two names of one file that wait: named together, or with --all,
// both go as they are, one file still. Of one alone only that one goes: it is made a
// file of its own, and the other waits as it did, with whatever is written into it
// (Codex R18-H3).
func TestR21AddOfTwoNamesOfOneFile(t *testing.T) {
	t.Parallel()
	both := []string{"p.md", "q.md"}
	for name, c := range map[string]struct {
		all  bool
		ps   []string
		with string // another name of p.md, that waits for something else
	}{"both named": {ps: both}, "--all": {all: true}, "p.md": {ps: both[:1]}, "q.md": {ps: both[1:]},
		"--all, and one is in conflict": {all: true, with: "c.md"}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"c.md": "C\n", "z.md": "z\n"})
			e.write("personal/p.md", "held\n")
			e.looks(2)
			e.does(linked("p.md", "q.md"))
			e.looks(2)
			if c.with != "" {
				e.plane.publish(e.personal, map[string]string{"c.md": "theirs\n", "z.md": "z\n"})
				e.does(linked("p.md", c.with))
				e.looks(1)
				e.conflicting(e.personal, c.with)
			}
			added, err := Add(context.Background(), e.stateDir, c.ps, c.all)
			if err != nil {
				t.Fatal(err)
			}
			goes := both
			if !c.all {
				goes = c.ps
			}
			own := goes
			if c.with == "" && len(goes) == 2 {
				own = nil // nothing that waits is left of it
			}
			if !slices.Equal(added.Paths, goes) || !slices.Equal(added.Own, own) {
				t.Errorf("added %+v, want %v, %v made its own", added, goes, own)
			}
			a, erra := os.Stat(e.path("personal/p.md"))
			b, errb := os.Stat(e.path("personal/q.md"))
			if err := errors.Join(erra, errb); err != nil {
				t.Fatal(err)
			}
			if os.SameFile(a, b) != (own == nil) {
				t.Errorf("p.md and q.md are one file: %v", os.SameFile(a, b))
			}
			e.looks(3)
			got := e.sentOf()
			for _, p := range both {
				if want := map[bool]string{true: "held\n"}[slices.Contains(goes, p)]; got[p] != want {
					t.Errorf("published at %s: %q, want %q", p, got[p], want)
				}
			}
			if c.with != "" {
				if got[c.with] != "theirs\n" {
					t.Errorf("published at %s: %q", c.with, got[c.with])
				}
				return
			}
			if len(goes) == 2 {
				return
			}
			other := both[1-slices.Index(both, goes[0])]
			e.write("personal/"+goes[0], "added, and edited\n")
			e.write("personal/"+other, "private\n")
			e.looks(4)
			if got := e.sentOf(); got[goes[0]] != "added, and edited\n" || got[other] != "" || !e.ledger(e.personal).Held[other] {
				t.Errorf("published %q, held %v", got, e.heldNow())
			}
		})
	}
}

// Another connection of the same process has a Syncer of its own, which takes
// over where the one before last saw each file (Memory): the wait does not end
// by that, and a file that is moved between the two, and edited, is still
// followed, though neither its content nor the record tells anything of it.
func TestR21ARemovalWaitsOverAConnection(t *testing.T) {
	t.Parallel()
	if !stampsTell() {
		t.Skip("nothing is kept from one Syncer to the next here")
	}
	for _, between := range []bool{false, true} {
		t.Run(map[bool]string{false: "moved before", true: "moved between"}[between], func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"q.md": "Q\n", "z.md": "z\n"})
			e.write("personal/h.md", "held\n")
			e.looks(3)
			move := func() {
				if err := os.Rename(e.path("personal/q.md"), e.path("personal/h.md")); err != nil {
					t.Fatal(err)
				}
				e.write("personal/h.md", "and edited\n")
			}
			if !between {
				move()
				e.looks(3)
			}
			over, stop := context.WithCancel(context.Background())
			stop() // Run takes over, gives back, and does nothing between
			mem := NewMemory()
			e.syncer.o.Memory = mem
			e.syncer.Run(over)
			if between {
				move()
			}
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
		})
	}
}

// Where the file is held cannot be seen for a while: the removal waits on, over
// a start as well.
func TestR21ARemovalWaitsWhileTheHeldFileIsHidden(t *testing.T) {
	t.Parallel()
	for how, c := range map[string]struct {
		hide, back func(dir, aside string) error
		root       bool // as root nothing is hidden
	}{
		"its directory is not listed": {root: true,
			hide: func(dir, _ string) error { return os.Chmod(dir, 0) },
			back: func(dir, _ string) error { return os.Chmod(dir, 0o755) }},
		"a link stands for its directory": {
			hide: func(dir, aside string) error { return errors.Join(os.Rename(dir, aside), os.Symlink(aside, dir)) },
			back: func(dir, aside string) error { return errors.Join(os.Remove(dir), os.Rename(aside, dir)) }},
	} {
		for _, started := range []bool{false, true} {
			t.Run(how, func(t *testing.T) {
				t.Parallel()
				if c.root && os.Geteuid() == 0 {
					t.Skip("as root every directory can be listed")
				}
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.plane.publish(e.personal, map[string]string{"q.md": "Q\n", "z.md": "z\n"})
				e.write("personal/h", "held\n")
				e.looks(3)
				dir, aside := e.path("personal/h"), e.path("aside")
				if err := errors.Join(os.Remove(dir), os.Mkdir(dir, 0o755), os.Rename(e.path("personal/q.md"), filepath.Join(dir, "q.md"))); err != nil {
					t.Fatal(err)
				}
				e.looks(3)
				if err := c.hide(dir, aside); err != nil {
					t.Fatal(err)
				}
				if started {
					e.restart()
				}
				e.looks(4)
				if err := c.back(dir, aside); err != nil {
					t.Fatal(err)
				}
				e.looks(4)
				e.nothingPublished()
				if why := e.unsynced(); why["q.md"] != "file.moved:h/q.md" || why["h/q.md"] != Held {
					t.Errorf("the status says %v", why)
				}
			})
		}
	}
}

// The file is followed as it is now: saved by a rename under its held name, and
// then moved on to another one, it is still what was at q.md.
func TestR21ARemovalWaitsForAFileThatIsMovedOn(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"q.md": "Q\n", "z.md": "z\n"})
	e.write("personal/h.md", "held\n")
	e.write("personal/k.md", "held as well\n")
	e.looks(3)
	h, k := e.path("personal/h.md"), e.path("personal/k.md")
	if err := os.Rename(e.path("personal/q.md"), h); err != nil {
		t.Fatal(err)
	}
	e.looks(1)
	if err := errors.Join(os.WriteFile(e.path("saved"), []byte("saved\n"), 0o644), os.Rename(e.path("saved"), h)); err != nil {
		t.Fatal(err)
	}
	e.looks(3)
	if err := os.Rename(h, k); err != nil {
		t.Fatal(err)
	}
	e.looks(4)
	e.nothingPublished()
	if why := e.unsynced(); why["q.md"] != "file.moved:k.md" {
		t.Errorf("the status says %v", why)
	}
}

// Where a file was seen is remembered as long as the revision has it: what is
// remembered does not grow with what comes and goes.
func TestR21WhereAFileWasSeenIsForgottenWithIt(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"q.md": "Q\n", "z.md": "z\n"})
	e.looks(3)
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
	e.looks(3)
	for _, last := range e.syncer.last {
		if got := slices.Sorted(maps.Keys(last)); !slices.Equal(got, []string{"z.md"}) {
			t.Errorf("remembered: %v", got)
		}
	}
	if len(e.syncer.last) == 0 {
		t.Error("nothing is remembered")
	}
}

// What a removal waits for over a start, and what it does not wait for. The last
// look said that it waits, and for which name: it waits as long as that name is
// held and something is there, whatever it holds by then. Else the content tells,
// and only of a name that is held since this look: a held copy that was there all
// along keeps back no removal its user meant. (The finder's x33: M1 to M3, M6, W2,
// W3 and W7.)
func TestR21WhatARemovalWaitsForOverAStart(t *testing.T) {
	t.Parallel()
	hidden := func(e *env, at string, perm os.FileMode) error { return os.Chmod(e.path("personal/"+at), perm) }
	onto := func(e *env, q, h string) error {
		return os.Rename(e.path("personal/"+q), e.path("personal/"+h))
	}
	more := func(e *env, at string) error {
		f, err := os.OpenFile(e.path("personal/"+at), os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			return err
		}
		_, err = f.WriteString("more\n")
		return errors.Join(err, f.Close())
	}
	for what, c := range map[string]struct {
		files, held map[string]string
		first, do   func(e *env) error
		waits       map[string]string // by the path that is gone, the name
		root        bool
	}{
		"M1: moved, waited, edited, started": {
			files: map[string]string{"q.md": "Q\n"}, held: map[string]string{"h.md": "held\n"},
			do: func(e *env) error {
				err := onto(e, "q.md", "h.md")
				e.looks(3)
				err = errors.Join(err, more(e, "h.md"))
				e.restart()
				return err
			}, waits: map[string]string{"q.md": "h.md"}},
		"M3: two moved into a held directory, waited, one edited, started": {root: true,
			files: map[string]string{"p.md": "P\n", "q.md": "Q\n"}, held: map[string]string{"d/i.md": "i\n"},
			first: func(e *env) error { return hidden(e, "d", 0) },
			do: func(e *env) error {
				err := errors.Join(hidden(e, "d", 0o755), onto(e, "p.md", "d/p.md"), onto(e, "q.md", "d/q.md"))
				e.looks(3)
				err = errors.Join(err, more(e, "d/q.md"))
				e.restart()
				return err
			}, waits: map[string]string{"p.md": "d/p.md", "q.md": "d/q.md"}},
		"M2: moved, waited, not to be read, started": {root: true,
			files: map[string]string{"q.md": "Q\n"}, held: map[string]string{"h.md": "held\n"},
			do: func(e *env) error {
				err := onto(e, "q.md", "h.md")
				e.looks(3)
				err = errors.Join(err, hidden(e, "h.md", 0))
				e.looks(2)
				e.restart()
				e.looks(4)
				return errors.Join(err, hidden(e, "h.md", 0o644))
			}, waits: map[string]string{"q.md": "h.md"}},
		"M6: its directory could not be listed before it was moved": {root: true,
			files: map[string]string{"e/q.md": "Q\n", "e/v.md": "V\n"}, held: map[string]string{"h.md": "held\n"},
			do: func(e *env) error {
				err := hidden(e, "e", 0)
				e.looks(3)
				return errors.Join(err, hidden(e, "e", 0o755), onto(e, "e/q.md", "h.md"))
			}, waits: map[string]string{"e/q.md": "h.md"}},
		"a link stood at its name before it was moved back and on": {
			files: map[string]string{"q.md": "Q\n"}, held: map[string]string{"h.md": "held\n"},
			do: func(e *env) error {
				err := errors.Join(os.Rename(e.path("personal/q.md"), e.path("aside")), os.Symlink("z.md", e.path("personal/q.md")))
				e.looks(3)
				return errors.Join(err, os.Remove(e.path("personal/q.md")), os.Rename(e.path("aside"), e.path("personal/h.md")))
			}, waits: map[string]string{"q.md": "h.md"}},
		"W2: a held copy was there, deleted while the Worker did not run": {
			files: map[string]string{"q.md": "Q\n"}, held: map[string]string{"d/i.md": "i\n", "d/q.md": "Q\n"},
			do: func(e *env) error { err := os.Remove(e.path("personal/q.md")); e.restart(); return err }},
		"W3: a held copy was there, deleted, one look, started": {
			files: map[string]string{"q.md": "Q\n"}, held: map[string]string{"d/i.md": "i\n", "d/q.md": "Q\n"},
			do: func(e *env) error {
				err := os.Remove(e.path("personal/q.md"))
				e.looks(1)
				e.restart()
				return err
			}},
		"W7: both are empty, deleted while the Worker did not run": {
			files: map[string]string{"q.md": ""}, held: map[string]string{"h.md": ""},
			do: func(e *env) error { err := os.Remove(e.path("personal/q.md")); e.restart(); return err }},
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			if c.root && os.Geteuid() == 0 {
				t.Skip("as root everything can be read")
			}
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			files := map[string]string{"z.md": "z\n"}
			maps.Copy(files, c.files)
			e.plane.publish(e.personal, files)
			for p, holds := range c.held {
				e.write("personal/"+p, holds)
			}
			if c.first != nil {
				if err := c.first(e); err != nil {
					t.Fatal(err)
				}
			}
			e.looks(3)
			if err := c.do(e); err != nil {
				t.Fatal(err)
			}
			e.looks(4)
			why := e.unsynced()
			if len(c.waits) == 0 {
				if n := len(e.plane.published); n != 1 || e.plane.sentFiles(t, 0)["q.md"] != "" || why["q.md"] != "" {
					t.Errorf("%d revisions, the status says %v", n, why)
				}
				return
			}
			e.nothingPublished()
			for p, at := range c.waits {
				if why[p] != "file.moved:"+at || why[at] != Held {
					t.Errorf("%s: the status says %v", p, why)
				}
			}
		})
	}
}

// What the record says a removal waits for can only make it wait, and only for a
// name that is held and where something is: any other value is none.
func TestR21WhatTheRecordSaysARemovalWaitsFor(t *testing.T) {
	t.Parallel()
	for value, waits := range map[string]bool{
		"file.moved:h.md": true, "file.moved:gone.md": false, "file.moved:z.md": false, "file.moved:q.md": false,
		"file.moved:": false, "file.moved:../personal/h.md": false, "file.moved:H.md\x00": false, "file.moved": false, "h.md": false, "": false,
	} {
		t.Run(strings.ReplaceAll(value, "/", "|"), func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"q.md": "Q\n", "z.md": "z\n"})
			e.write("personal/h.md", "held\n")
			e.looks(3)
			l := e.ledger(e.personal)
			l.Held["gone.md"], l.Why = true, map[string]string{"q.md": value, "h.md": Held}
			if err := l.save(e.recordsOf(e.personal)); err != nil {
				t.Fatal(err)
			}
			e.remove("personal/q.md")
			e.restart()
			e.looks(4)
			if n, why := len(e.plane.published), e.unsynced(); (n == 0) != waits || (why["q.md"] == "file.moved:h.md") != waits {
				t.Errorf("%d revisions, the status says %v", n, why)
			}
		})
	}
}

// What a removal waits for is followed also where its held name is gone and
// the look finds what is held in its place: the removal alone would be the loss
// of the file on the other PCs (Codex R17-H4). In doubt it waits, and the status
// names the file; without that file, it goes. (Not over a start between the
// link and the removal: which names the file had before is not stored. ADR-037.)
func TestR22ARemovalWaitsForWhatMayBeTheFile(t *testing.T) {
	t.Parallel()
	mv := func(from, to string) func(e *env) error {
		return func(e *env) error { return os.Rename(e.path("personal/"+from), e.path("personal/"+to)) }
	}
	ln := func(e *env) error { return os.Link(e.path("personal/h.md"), e.path("personal/m.md")) }
	rm := func(e *env) error { return os.Remove(e.path("personal/h.md")) }
	look := func(e *env) error { e.looks(1); return nil }
	saved := func(at string) func(e *env) error {
		return func(e *env) error { saveByRename(e.t, e.path("personal/"+at), "saved\n"); return nil }
	}
	for name, c := range map[string]struct {
		steps []func(e *env) error
		at    string // "" where both go: a file with one name was renamed
	}{
		"moved, no more": {nil, "h.md"},
		"a hard link, two looks, the name removed": {[]func(e *env) error{ln, look, look, rm}, "m.md"},
		"a hard link and the name removed":         {[]func(e *env) error{ln, rm}, ""},
		"renamed on":                               {[]func(e *env) error{mv("h.md", "m.md")}, ""},
		"another case, a look, saved":              {[]func(e *env) error{mv("h.md", "H.md"), look, saved("H.md")}, "H.md"},
		"another case and saved":                   {[]func(e *env) error{mv("h.md", "H.md"), saved("H.md")}, "H.md"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.write("personal/h.md", "held\n")
			e.plane.publish(e.personal, map[string]string{"q.md": "Q\n", "z.md": "z\n"})
			e.looks(2)
			peer := e.peer()
			peer.looks(2)
			if err := mv("q.md", "h.md")(e); err != nil {
				t.Fatal(err)
			}
			e.looks(2)
			for _, do := range c.steps {
				if err := do(e); err != nil {
					t.Fatal(err)
				}
			}
			e.looks(5)
			peer.looks(3)
			if c.at == "" {
				e.publishedLast("m.md", "Q\n")
				peer.wantFiles(map[string]string{"personal/m.md": "Q\n", "personal/z.md": "z\n"})
				return
			}
			e.nothingPublished()
			peer.wantFiles(map[string]string{"personal/q.md": "Q\n", "personal/z.md": "z\n"})
			if why := e.unsynced(); why["q.md"] != whyMoved+c.at || why[c.at] != Held {
				t.Errorf("the status says %v", why)
			}
			// Deleted, the removal is what is left of it.
			e.remove("personal/" + c.at)
			e.looks(4)
			if n := len(e.plane.published); n != 1 || !maps.Equal(e.plane.sentFiles(t, 0), map[string]string{"z.md": "z\n"}) {
				t.Errorf("%d revisions were sent once it was deleted, want the removal", n)
			}
		})
	}
}

// It waits also for what was another file already when q.md was at its path: a new
// hard link of a held file, a held file renamed by case. That it is that file
// still, by its identity, does not say that it holds what it held: the moved file
// may have been copied over it, edited before that, and be nowhere else (ADR-037,
// limit 29). The status names it, and each way out that it names ends it.
func TestR24ARemovalWaitsForWhatWasAnotherFile(t *testing.T) {
	t.Parallel()
	copied := func(text, over string) func(e *env) error {
		return func(e *env) error { e.write("personal/"+over, text); return nil }
	}
	for name, c := range map[string]struct {
		do    []func(e *env) error
		waits string
		add   []string // what 'config add' takes for it: both names of one file
	}{
		"nothing else":                                        {},
		"a link of a held file":                               {[]func(e *env) error{linked("w.md", "v.md")}, "v.md", []string{"v.md", "w.md"}},
		"a held file, in another case":                        {[]func(e *env) error{renamed("w.md", "W.md")}, "W.md", []string{"W.md"}},
		"copied over a link of a held file":                   {[]func(e *env) error{linked("w.md", "v.md"), copied("Q\n", "v.md")}, "v.md", []string{"v.md", "w.md"}},
		"edited, and copied over a link of a held file":       {[]func(e *env) error{linked("w.md", "v.md"), copied("Q2\n", "v.md")}, "v.md", []string{"v.md", "w.md"}},
		"copied over a held file in another case":             {[]func(e *env) error{renamed("w.md", "W.md"), copied("Q\n", "W.md")}, "W.md", []string{"W.md"}},
		"edited, and copied over a held file in another case": {[]func(e *env) error{renamed("w.md", "W.md"), copied("Q2\n", "W.md")}, "W.md", []string{"W.md"}},
		"a held file, moved to where all is held": {[]func(e *env) error{func(e *env) error {
			e.remove("personal/x")
			return errors.Join(os.Mkdir(e.path("personal/x"), 0o755), renamed("w.md", "x/w.md")(e))
		}}, "x/w.md", []string{"x/w.md"}},
	} {
		for _, way := range []string{"added", "deleted", "moved out"} {
			t.Run(name+", "+way, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.write("personal/h.md", "held\n")
				e.write("personal/w.md", "another\n")
				e.write("personal/x", "a directory comes here\n")
				e.plane.publish(e.personal, map[string]string{"q.md": "Q\n", "z.md": "z\n"})
				e.looks(2)
				e.does(renamed("q.md", "h.md"))
				e.looks(2)
				e.nothingPublished()
				if strings.HasPrefix(name, "edited") {
					e.write("personal/h.md", "Q2\n")
					e.looks(1)
				}
				e.does(func(e *env) error { e.remove("personal/h.md"); return nil })
				e.does(c.do...)
				e.looks(5)
				want := map[string]string{"z.md": "z\n"}
				if c.waits != "" {
					e.nothingPublished()
					if why := e.unsynced(); why["q.md"] != whyMoved+c.waits {
						t.Fatalf("the status says %v", why)
					}
					switch way {
					case "added":
						for _, p := range c.add {
							want[p] = fileHolds(t, e.path("personal/"+p))
						}
						if _, err := Add(context.Background(), e.stateDir, c.add, false); err != nil {
							t.Fatal(err)
						}
					case "deleted":
						e.remove("personal/" + c.waits)
					default:
						e.does(func(e *env) error { return os.Rename(e.path("personal/"+c.waits), e.path("out")) })
					}
					e.looks(5)
				}
				if got := e.sentOf(); !maps.Equal(got, want) {
					t.Errorf("published %q, want %q; the status says %v", got, want, e.unsynced())
				}
			})
		}
	}
}
