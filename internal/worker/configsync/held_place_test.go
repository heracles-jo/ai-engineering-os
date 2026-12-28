//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"testing"
)

// sentOf is what the last publication of this PC holds, nil for none.
func (e *env) sentOf() map[string]string {
	e.t.Helper()
	if len(e.plane.published) == 0 {
		return nil
	}
	return e.plane.sentFiles(e.t, len(e.plane.published)-1)
}

// heldNow are the names the record holds.
func (e *env) heldNow() []string {
	e.t.Helper()
	return slices.Sorted(maps.Keys(e.ledger(e.personal).Held))
}

// A file that waits is moved out, a directory of its name is there for a while,
// and the file is put back, as a tool does that goes from one branch to another
// and back. Nobody asked to publish it, so it waits as before, whatever was the
// matter with it, however long the directory stood there, whether something is
// in it, and over a start. (main keeps it too, but where the other PC removed
// the file meanwhile; before this it went out unasked.)
func TestAHeldFileWaitsBehindADirectory(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	const p = "w.md"
	base := map[string]string{"z.md": "z\n"}
	words := map[string]func(e *env, at string){
		"held": func(e *env, at string) {
			e.write("personal/"+p, "mine\n")
			e.plane.publish(e.personal, base)
			e.looks(2)
		},
		"held, never read": func(e *env, at string) {
			e.write("personal/"+p, "mine\n")
			_ = os.Chmod(at, 0)
			e.plane.publish(e.personal, base)
			e.looks(2)
		},
		"held, read first and then not": func(e *env, at string) {
			e.write("personal/"+p, "mine\n")
			e.plane.publish(e.personal, base)
			e.looks(2)
			_ = os.Chmod(at, 0)
			e.looks(2)
		},
		"edited, not read, and removed there": func(e *env, at string) {
			e.plane.publish(e.personal, with(base, p, "agreed\n"))
			e.looks(2)
			e.write("personal/"+p, "mine\n")
			_ = os.Chmod(at, 0)
			e.plane.publish(e.personal, base)
			e.looks(3)
		},
		"held in another case, removed there": func(e *env, at string) {
			e.plane.publish(e.personal, with(base, p, "agreed\n"))
			e.looks(2)
			e.recase(p, "W.md")
			e.plane.publish(e.personal, base)
			e.looks(3)
		},
	}
	for word, say := range words {
		for _, inside := range []bool{false, true} {
			for _, looks := range []int{1, 5} {
				for _, start := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s; something in it %v; %d looks; a start %v", word, inside, looks, start), func(t *testing.T) {
						t.Parallel()
						e := newEnv(t)
						e.plane.scopes = []*Scope{e.personal}
						at, away := e.path("personal/"+p), e.path("away")
						say(e, at)
						name := p
						if word == "held in another case, removed there" {
							name = "W.md"
							at = e.path("personal/" + name)
						}
						_ = os.Chmod(at, 0o644)
						if got := e.heldNow(); !slices.Equal(got, []string{name}) {
							t.Fatalf("held before: %v", got)
						}
						if err := errors.Join(os.Rename(at, away), os.Mkdir(at, 0o755)); err != nil {
							t.Fatal(err)
						}
						if inside {
							e.write("personal/"+name+"/in.md", "in it\n")
						}
						e.looks(looks)
						if why := e.unsynced()[name]; why != whyCase {
							t.Errorf("while the directory is there the status says %q", why)
						}
						if start {
							e.restart()
						}
						if err := errors.Join(os.RemoveAll(at), os.Rename(away, at)); err != nil {
							t.Fatal(err)
						}
						e.looks(4)
						e.nothingPublished()
						if got := e.heldNow(); !slices.Contains(got, name) || e.unsynced()[name] != whyHeld {
							t.Errorf("at the end held %v, the status says %v", got, e.unsynced())
						}
					})
				}
			}
		}
	}
}

// The directory stays, for the user meant it. What the first look finds in it is
// held, for it may be what was there from the start; what is made in it later
// is new and goes out, also over a start. Each file in it can be added alone,
// the Worker running or not, and what waits at the name waits on; adding the
// name publishes all that is in it and ends the waiting.
func TestADirectoryThatStaysAtAHeldName(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n"}
	for _, start := range []bool{false, true} {
		for _, add := range []string{"w.md/first.md", "w.md", "all"} {
			t.Run(fmt.Sprintf("add %s; a start %v", add, start), func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.write("personal/w.md", "mine\n")
				e.plane.publish(e.personal, base)
				e.looks(2)
				e.remove("personal/w.md")
				e.write("personal/w.md/first.md", "1\n")
				e.write("personal/w.md/sub/second.md", "2\n")
				e.looks(2)
				e.nothingPublished()
				if start {
					e.restart()
				}
				e.write("personal/w.md/later.md", "3\n")
				e.looks(3)
				if got, want := e.sentOf(), with(base, "w.md/later.md", "3\n"); !maps.Equal(got, want) {
					t.Fatalf("published %v, want %v", got, want)
				}
				if got, want := e.unsynced(), map[string]string{"w.md": whyCase, "w.md/first.md": whyHeld, "w.md/sub/second.md": whyHeld}; !maps.Equal(got, want) {
					t.Errorf("the status says %v, want %v", got, want)
				}
				names, all := []string{add}, add == "all"
				if all {
					names = nil
				}
				added, err := Add(context.Background(), e.stateDir, names, all)
				if err != nil {
					t.Fatal(err)
				}
				if start {
					e.restart()
				}
				e.looks(3)
				if add == "w.md/first.md" {
					if got, want := e.sentOf(), with(base, "w.md/later.md", "3\n", "w.md/first.md", "1\n"); !maps.Equal(got, want) {
						t.Errorf("published %v, want %v", got, want)
					}
					if err := os.RemoveAll(e.path("personal/w.md")); err != nil {
						t.Fatal(err)
					}
					e.write("personal/w.md", "mine\n")
					e.looks(4)
					if _, sent := e.sentOf()["w.md"]; sent || e.unsynced()["w.md"] != whyHeld {
						t.Errorf("put back it is published: %v; the status says %v", sent, e.unsynced())
					}
					return
				}
				if want := []string{"w.md/", "w.md/first.md", "w.md/sub/second.md"}; !slices.Equal(added.Paths, want) {
					t.Errorf("added %v, want %v", added, want)
				}
				if got, want := e.sentOf(), with(base, "w.md/later.md", "3\n", "w.md/first.md", "1\n", "w.md/sub/second.md", "2\n"); !maps.Equal(got, want) {
					t.Errorf("published %v, want %v", got, want)
				}
				if l := e.ledger(e.personal); len(l.Held)+len(l.Why) != 0 {
					t.Errorf("held %v, the status says %v", l.Held, l.Why)
				}
			})
		}
	}
}

// Other PCs' revisions while a directory is in the place of a file that waits:
// one with a file of that name, which cannot be put there; one with files
// below it, which are put into the directory; and the directory cannot be
// listed for a while. The file is put back and waits, or is in conflict where
// the revision has another one.
func TestARevisionWhileADirectoryIsAtAHeldName(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every directory can be listed")
	}
	base := map[string]string{"z.md": "z\n"}
	for name, c := range map[string]struct {
		do   func(e *env)
		why  string
		mine bool // it is in conflict at the end
	}{
		"nothing": {do: func(*env) {}, why: whyHeld},
		"a file of that name": {do: func(e *env) {
			e.plane.publish(e.personal, with(base, "w.md", "theirs\n"))
		}, mine: true},
		"a file of that name comes and goes": {do: func(e *env) {
			e.plane.publish(e.personal, with(base, "w.md", "theirs\n"))
			e.looks(2)
			e.plane.publish(e.personal, base)
		}, why: whyHeld},
		"a file below it": {do: func(e *env) {
			e.plane.publish(e.personal, with(base, "w.md/v.md", "V\n"))
			e.looks(2)
			if got := fileHoldsOrNone(e.path("personal"), "w.md/v.md"); got != "V\n" {
				e.t.Errorf("w.md/v.md holds %q", got)
			}
			e.plane.publish(e.personal, base)
		}, why: whyHeld},
		"it cannot be listed for a while": {do: func(e *env) {
			_ = os.Chmod(e.path("personal/w.md"), 0)
			e.looks(2)
			if why := e.unsynced()["w.md"]; why != whyUnsafe {
				e.t.Errorf("not listed, the status says %q", why)
			}
			_ = os.Chmod(e.path("personal/w.md"), 0o755)
		}, why: whyHeld},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.write("personal/w.md", "mine\n")
			e.plane.publish(e.personal, base)
			e.looks(2)
			at, away := e.path("personal/w.md"), e.path("away")
			if err := errors.Join(os.Rename(at, away), os.Mkdir(at, 0o755), os.WriteFile(at+"/in.md", []byte("in it\n"), 0o644)); err != nil {
				t.Fatal(err)
			}
			e.looks(2)
			c.do(e)
			e.looks(3)
			if !slices.Contains(e.heldNow(), "w.md") {
				t.Errorf("held %v", e.heldNow())
			}
			if err := errors.Join(os.RemoveAll(at), os.Rename(away, at)); err != nil {
				t.Fatal(err)
			}
			e.looks(4)
			e.nothingPublished()
			l := e.ledger(e.personal)
			if _, conflicting := l.Conflicts["w.md"]; conflicting != c.mine || l.Why["w.md"] != c.why {
				t.Errorf("held %v, in conflict %v, the status says %v", l.Held, l.Conflicts, l.Why)
			}
		})
	}
}

// The limit of that (ADR-037, as ADR-016 decision 2 says, and as on main): with
// nothing at the name for a look the file is held no more. Put back it goes out,
// and nobody asked for it. A name that stays held would take more: an agreed
// file that is given the name later, and edited, would wait there while the
// removal of its old name goes out, and the other PCs would lose it. Here the
// two go together, however it is done.
func TestAHeldFileThatWasAwayIsANewFile(t *testing.T) {
	t.Parallel()
	base := map[string]string{"q.md": "agreed\n", "z.md": "z\n"}
	edited := with(base, "q.md", "", "w.md", "agreed, edited\n")
	for name, c := range map[string]struct {
		put  func(e *env, at, away string) error
		sent map[string]string
	}{
		"put back": {func(_ *env, at, away string) error {
			return os.Rename(away, at)
		}, with(base, "w.md", "mine\n")},
		"an agreed file renamed to it and edited, the Worker being off": {func(e *env, at, _ string) error {
			e.restart()
			return errors.Join(os.Rename(e.path("personal/q.md"), at), os.WriteFile(at, []byte("agreed, edited\n"), 0o644))
		}, edited},
		"an agreed file saved under it, and removed some looks later": {func(e *env, at, _ string) error {
			err := os.WriteFile(at, []byte("agreed, edited\n"), 0o644)
			e.looks(3)
			return errors.Join(err, os.Remove(e.path("personal/q.md")))
		}, edited},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			at, away := e.path("personal/w.md"), e.path("away")
			e.write("personal/w.md", "mine\n")
			e.plane.publish(e.personal, base)
			e.looks(2)
			if err := os.Rename(at, away); err != nil {
				t.Fatal(err)
			}
			e.looks(1)
			if held, why := e.heldNow(), e.unsynced(); len(held)+len(why) != 0 {
				t.Errorf("with nothing there held %v, the status says %v", held, why)
			}
			if err := c.put(e, at, away); err != nil {
				t.Fatal(err)
			}
			e.looks(4)
			if got := e.sentOf(); !maps.Equal(got, c.sent) || len(e.unsynced()) != 0 {
				t.Errorf("published %v, want %v; the status says %v", got, c.sent, e.unsynced())
			}
		})
	}
}

// And so it does where another PC has filled the name meanwhile: the file put
// back over that is an edit of it, also where that was removed again first, here
// or there. On main it is the same.
func TestAHeldFilePutBackWhereTheRevisionHadOne(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n"}
	for name, first := range map[string]func(e *env){
		"over it":                   func(*env) {},
		"it was removed here first": func(e *env) { e.remove("personal/w.md") },
		"it was removed there first": func(e *env) {
			e.plane.publish(e.personal, base)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			at, away := e.path("personal/w.md"), e.path("away")
			e.write("personal/w.md", "mine\n")
			e.plane.publish(e.personal, base)
			e.looks(2)
			if err := os.Rename(at, away); err != nil {
				t.Fatal(err)
			}
			e.looks(1)
			e.plane.publish(e.personal, with(base, "w.md", "theirs\n"))
			e.looks(2)
			if got := fileHoldsOrNone(e.path("personal"), "w.md"); got != "theirs\n" {
				t.Fatalf("w.md holds %q", got)
			}
			first(e)
			e.looks(3)
			if err := os.Rename(away, at); err != nil {
				t.Fatal(err)
			}
			e.looks(4)
			if got := e.sentOf()["w.md"]; got != "mine\n" {
				t.Errorf("published %q, held %v", got, e.heldNow())
			}
		})
	}
}

// The same limit where the file system has room for a name in two cases. The
// file that waited is away while W.md is there, and is back after that or beside
// it: it goes out. (On main too after a W.md of a revision. Beside a W.md that
// was made here main sends that one, and what waited stays for its name; here it
// is the other way round, for W.md may be what waited, in another case.)
func TestAHeldFileThatWasAwayWhileAnotherCaseOfItWasThere(t *testing.T) {
	t.Parallel()
	if caseBlind(t) {
		t.Skip("this file system takes the two names for one")
	}
	base := map[string]string{"z.md": "z\n"}
	for _, revision := range []bool{true, false} {
		t.Run(fmt.Sprintf("a revision's %v", revision), func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			at, away := e.path("personal/w.md"), e.path("away")
			e.write("personal/w.md", "mine\n")
			e.plane.publish(e.personal, base)
			e.looks(2)
			if err := os.Rename(at, away); err != nil {
				t.Fatal(err)
			}
			want := map[string]string{}
			if revision {
				e.plane.publish(e.personal, with(base, "W.md", "theirs\n"))
				e.looks(2)
				e.plane.publish(e.personal, base)
			} else {
				e.write("personal/W.md", "new\n")
				want["W.md"] = whyHeld
			}
			e.looks(2)
			if err := os.Rename(away, at); err != nil {
				t.Fatal(err)
			}
			e.looks(4)
			if got := e.sentOf(); !maps.Equal(got, with(base, "w.md", "mine\n")) || !maps.Equal(e.unsynced(), want) {
				t.Errorf("published %v, the status says %v, want %v", got, e.unsynced(), want)
			}
		})
	}
}
