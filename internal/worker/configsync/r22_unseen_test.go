//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

// The directory d is renamed D and cannot be listed when the next look comes.
// Where the file system tells the two names apart, nothing is at d/k.md then,
// and D was listed and not seen: that look does not know that the file is gone.
// What the record says of d/k.md stays, and so does the file for the other PCs;
// once D can be listed it goes as if D had been readable all the while (Codex
// R17-H2). The rows where D is readable passed before.
func TestR22ADirectoryRenamedByCaseThatCannotBeListed(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every directory can be listed")
	}
	apart := !insensitive(t)
	base := map[string]string{"z.md": "z\n"}
	for _, c := range []struct {
		name  string
		files map[string]string // the revision's
		first func(e *env)      // before the rename
		then  func(e *env)      // after it, before a look
		check func(e *env)      // once D can be listed, or was all the time
	}{
		{"held", base, func(e *env) { e.write("personal/d/k.md", "private\n") }, nil, func(e *env) {
			e.nothingPublished()
			if l := e.ledger(e.personal); !l.Held["D/k.md"] {
				e.t.Errorf("held %v", l.Held)
			}
		}},
		{"changed here, removed there", with(base, "d/k.md", "K\n"),
			func(e *env) { e.looks(2); e.write("personal/d/k.md", "private\n") },
			func(e *env) { e.plane.publish(e.personal, base) }, func(e *env) {
				e.nothingPublished()
				if l := e.ledger(e.personal); !l.Held["D/k.md"] {
					e.t.Errorf("held %v", l.Held)
				}
			}},
		{"agreed", with(base, "d/k.md", "K\n"), nil, nil, func(e *env) {
			if n := len(e.plane.published); n != 1 || !maps.Equal(e.plane.sentFiles(e.t, 0), with(base, "D/k.md", "K\n")) {
				e.t.Errorf("%d revisions were sent, want one with the new name alone", n)
			}
		}},
	} {
		for _, shut := range []bool{false, true} {
			t.Run(c.name+map[bool]string{false: "", true: ", not listed"}[shut], func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				if c.files["d/k.md"] == "" {
					c.first(e)
				}
				e.plane.publish(e.personal, c.files)
				e.looks(2)
				if c.files["d/k.md"] != "" && c.first != nil {
					c.first(e)
				}
				if err := os.Rename(e.path("personal/d"), e.path("personal/D")); err != nil {
					t.Fatal(err)
				}
				if shut {
					if err := os.Chmod(e.path("personal/D"), 0); err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() { _ = os.Chmod(e.path("personal/D"), 0o755) })
				}
				if c.then != nil {
					c.then(e)
				}
				if shut {
					e.someLooks(3)
					e.restart()
					e.someLooks(3)
					e.nothingPublished()
					if says := e.unsynced(); apart && says["D"] != whyUnsafe {
						t.Errorf("the status says %v", says)
					}
					if err := os.Chmod(e.path("personal/D"), 0o755); err != nil {
						t.Fatal(err)
					}
				}
				e.someLooks(6)
				c.check(e)
			})
		}
	}
}

// The same of a conflict: what the user answers is asked of the file, and not
// of a file that is taken for removed because its directory is not seen.
func TestR22AConflictInADirectoryRenamedByCaseThatCannotBeListed(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every directory can be listed")
	}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	base := map[string]string{"z.md": "z\n", "d/k.md": "K\n"}
	e.plane.publish(e.personal, base)
	e.looks(2)
	e.write("personal/d/k.md", "mine\n")
	e.plane.publish(e.personal, with(base, "d/k.md", "theirs\n"))
	e.someLooks(1)
	e.conflicting(e.personal, "d/k.md")
	if err := errors.Join(os.Rename(e.path("personal/d"), e.path("personal/D")), os.Chmod(e.path("personal/D"), 0)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(e.path("personal/D"), 0o755) })
	e.someLooks(2)
	if c := e.ledger(e.personal).Conflicts["d/k.md"]; c.Mine != sha256Hex([]byte("mine\n")) {
		t.Errorf("the record says that %q is here", c.Mine)
	}
	for _, mine := range []bool{true, false} {
		if err := Resolve(context.Background(), e.stateDir, "d/k.md", mine); err == nil {
			t.Errorf("resolved (mine %v) of what nobody can see", mine)
		}
	}
	e.someLooks(4)
	e.nothingPublished()
}

// The first look holds what is there before the Worker, and it holds a name it
// listed also where the file or the directory of it is away when its turn comes,
// and comes back later (Codex R15-H4). What is away when its directory is
// listed is seen by nobody: that is a limit (ADR-037).
func TestR22WhatIsAwayDuringTheFirstLookIsHeld(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, what, file string }{
		{"a directory", "d", "d/private.md"},
		{"a file", "d.md", "d.md"},
	} {
		for _, back := range []string{"in the look", "after it"} {
			t.Run(c.name+", back "+back, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				for _, p := range []string{"a.md", c.file, "z.md"} {
					e.write("personal/"+p, "private\n")
				}
				e.plane.publish(e.personal, map[string]string{"k.md": "K\n"})
				at, aside, moves := e.path("personal/"+c.what), e.path("aside"), 0
				e.syncer.observe = func(_, p string) error {
					switch {
					case p == "a.md" && moves == 0:
						moves++
						return os.Rename(at, aside)
					case p == "z.md" && moves == 1 && back == "in the look":
						moves++
						return os.Rename(aside, at)
					}
					return nil
				}
				e.looks(1)
				e.syncer.observe = nil
				if moves == 1 {
					if err := os.Rename(aside, at); err != nil {
						t.Fatal(err)
					}
				} else if moves != 2 {
					t.Fatal("nothing was moved: the test does not run what it names")
				}
				e.someLooks(3)
				e.restart()
				e.someLooks(3)
				e.nothingPublished()
				if got := slices.Sorted(maps.Keys(e.ledger(e.personal).Held)); !slices.Contains(got, c.file) {
					t.Errorf("held %v", got)
				}
			})
		}
	}
}

// And a later look: what it listed and then does not find has not been seen to
// be gone, so its hold does not end. (A look that lists no such name ends it:
// TestAHeldFileThatWasAwayIsANewFile.)
func TestR22WhatGoesWhileItsDirectoryIsWalkedStaysHeld(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, what, file string }{
		{"a directory", "d", "d/private.md"},
		{"a file", "d.md", "d.md"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			for _, p := range []string{"a.md", c.file} {
				e.write("personal/"+p, "private\n")
			}
			e.plane.publish(e.personal, map[string]string{"k.md": "K\n"})
			e.looks(2)
			at, aside, moved := e.path("personal/"+c.what), e.path("aside"), false
			e.syncer.observe = func(_, p string) error {
				if p == "a.md" && !moved {
					moved = true
					return os.Rename(at, aside)
				}
				return nil
			}
			e.looks(1)
			e.syncer.observe = nil
			if !moved {
				t.Fatal("nothing was moved: the test does not run what it names")
			}
			if says := e.unsynced(); !strings.HasPrefix(says[c.file], whyUnsafe) {
				t.Errorf("the status says %v", says)
			}
			if err := os.Rename(aside, at); err != nil {
				t.Fatal(err)
			}
			e.someLooks(4)
			e.nothingPublished()
			// And one that does not come back is over at the next look.
			if err := os.RemoveAll(at); err != nil {
				t.Fatal(err)
			}
			e.someLooks(2)
			if l := e.ledger(e.personal); l.Held[c.file] || l.Held[c.what] {
				t.Errorf("held %v", l.Held)
			}
		})
	}
}

// A limit (ADR-037, 37), where the file system tells d and D apart: a D that
// cannot be listed may be what d was, so the removal of d/k.md waits for it, though
// d is there and was listed without it. The status names both, and either way out
// ends it: D can be listed, or is not there any more.
func TestR23AnUnlistedNeighbourKeepsARemovalBack(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every directory can be listed")
	}
	if insensitive(t) {
		t.Skip("d and D are one directory here")
	}
	for name, out := range map[string]func(e *env) error{
		"it can be listed": func(e *env) error { return os.Chmod(e.path("personal/D"), 0o755) },
		"it is moved out": func(e *env) error {
			return errors.Join(os.Chmod(e.path("personal/D"), 0o755), os.Rename(e.path("personal/D"), e.path("away")))
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"z.md": "z\n", "d/k.md": "K\n", "d/l.md": "L\n"})
			e.looks(2)
			e.does(func(e *env) error { return os.Mkdir(e.path("personal/D"), 0) })
			t.Cleanup(func() { _ = os.Chmod(e.path("personal/D"), 0o755) })
			e.looks(2)
			e.remove("personal/d/k.md")
			e.looks(4)
			e.restart()
			e.looks(3)
			e.nothingPublished()
			if why := e.unsynced(); why["D"] != whyUnsafe || why["d/k.md"] != whyUnsafe {
				t.Errorf("the status says %v", why)
			}
			e.does(out)
			e.looks(3)
			if n := len(e.plane.published); n != 1 || !maps.Equal(e.plane.sentFiles(t, 0), map[string]string{"z.md": "z\n", "d/l.md": "L\n"}) {
				t.Errorf("%d revisions were sent once it could be told, want the removal; the status says %v", n, e.unsynced())
			}
		})
	}
}
