//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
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
		for _, add := range []string{"w.md/first.md", "w.md", "w.md w.md/first.md", "all"} {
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
				names, all := strings.Fields(add), add == "all"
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
				if want := []string{"w.md/", "w.md/first.md", "w.md/sub/second.md"}; !slices.Equal(added, want) {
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

// The same with nothing in the place, as a branch without the file leaves it: a
// file that waits is gone for some looks, and something is at its name again.
// What has its content or its identity is the file that waited, and waits. A
// file with neither is a new one and goes out, as it did. Where it cannot be
// known what waited (it was never read, or the Worker started while it was
// gone) anything waits: 'config add' ends that. While nothing is there the
// status says nothing of it, and there is nothing to add. (On main a held file
// that was gone for one look goes out when it is back.)
func TestAHeldFileComesBack(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	base := map[string]string{"z.md": "z\n"}
	backs := map[string]struct {
		put   func(e *env, at, away string) error
		holds string
		fresh bool // told from the file that waited
	}{
		"moved back": {func(_ *env, at, away string) error { return os.Rename(away, at) }, "mine\n", false},
		"written again, the same": {func(_ *env, at, _ string) error {
			return os.WriteFile(at, []byte("mine\n"), 0o644)
		}, "mine\n", false},
		"edited where it was, and moved back": {func(_ *env, at, away string) error {
			return errors.Join(os.WriteFile(away, []byte("mine, edited\n"), 0o644), os.Rename(away, at))
		}, "mine, edited\n", false},
		"another file": {func(_ *env, at, _ string) error {
			return os.WriteFile(at, []byte("new\n"), 0o644)
		}, "new\n", true},
	}
	for _, unread := range []bool{false, true} {
		for back, b := range backs {
			for _, looks := range []int{1, 5} {
				for _, start := range []bool{false, true} {
					t.Run(fmt.Sprintf("never read %v; %s; gone for %d looks; a start %v", unread, back, looks, start), func(t *testing.T) {
						t.Parallel()
						e := newEnv(t)
						e.plane.scopes = []*Scope{e.personal}
						at, away := e.path("personal/w.md"), e.path("away")
						e.write("personal/w.md", "mine\n")
						if unread {
							_ = os.Chmod(at, 0)
						}
						e.plane.publish(e.personal, base)
						e.looks(2)
						_ = os.Chmod(at, 0o644)
						if err := os.Rename(at, away); err != nil {
							t.Fatal(err)
						}
						e.looks(looks)
						if got := e.unsynced(); len(got) != 0 {
							t.Errorf("with nothing there the status says %v", got)
						}
						if _, err := Add(context.Background(), e.stateDir, []string{"w.md"}, false); err == nil {
							t.Error("with nothing there 'config add' did something")
						}
						if added, err := Add(context.Background(), e.stateDir, nil, true); err != nil || len(added) != 0 {
							t.Errorf("with nothing there 'config add --all' added %v, %v", added, err)
						}
						if start {
							e.restart()
							e.looks(1)
						}
						if err := b.put(e, at, away); err != nil {
							t.Fatal(err)
						}
						e.looks(4)
						if b.fresh && !unread && !start {
							if got := e.sentOf()["w.md"]; got != b.holds || len(e.heldNow()) != 0 {
								t.Errorf("published %q, held %v", got, e.heldNow())
							}
							return
						}
						e.nothingPublished()
						if why := e.unsynced()["w.md"]; why != whyHeld {
							t.Errorf("the status says %q", why)
						}
						if _, err := Add(context.Background(), e.stateDir, []string{"w.md"}, false); err != nil {
							t.Fatal(err)
						}
						e.looks(3)
						if got := e.sentOf()["w.md"]; got != b.holds {
							t.Errorf("after 'config add' published %q", got)
						}
					})
				}
			}
		}
	}
}

// What waited is a directory: one whose files were held each by its name, or one
// that could not be listed, held by its own. It is moved away and back, and all
// that is in it waits.
func TestAHeldDirectoryComesBack(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every directory can be listed")
	}
	for _, listed := range []bool{true, false} {
		for _, looks := range []int{1, 5} {
			for _, start := range []bool{false, true} {
				t.Run(fmt.Sprintf("listed %v; gone for %d looks; a start %v", listed, looks, start), func(t *testing.T) {
					t.Parallel()
					e := newEnv(t)
					e.plane.scopes = []*Scope{e.personal}
					at, away := e.path("personal/d"), e.path("away")
					e.write("personal/d/a.md", "1\n")
					e.write("personal/d/sub/b.md", "2\n")
					if !listed {
						_ = os.Chmod(at, 0)
					}
					e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
					e.looks(2)
					_ = os.Chmod(at, 0o755)
					if err := os.Rename(at, away); err != nil {
						t.Fatal(err)
					}
					e.looks(looks)
					if start {
						e.restart()
						e.looks(1)
					}
					if err := os.Rename(away, at); err != nil {
						t.Fatal(err)
					}
					e.looks(4)
					e.nothingPublished()
					if why := e.unsynced(); why["d/a.md"] != whyHeld || why["d/sub/b.md"] != whyHeld {
						t.Errorf("the status says %v", why)
					}
				})
			}
		}
	}
}

// Two empty files are the same file as far as anybody can tell: an empty file
// that waited and was deleted, and an empty one made there later, which waits.
// One that is written after that is an edit of what waits, and waits too.
func TestAnEmptyFileAtAHeldName(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/w.md", "")
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
	e.looks(2)
	e.remove("personal/w.md")
	e.looks(2)
	e.write("personal/w.md", "")
	e.looks(3)
	e.write("personal/w.md", "words\n")
	e.looks(3)
	e.nothingPublished()
	if why := e.unsynced()["w.md"]; why != whyHeld {
		t.Errorf("the status says %q", why)
	}
}

// And in another case of its name: what is found there is told from the file that
// waited in the same way, on every volume. A link that stands there for a while
// is nothing that can be told.
func TestAHeldFileComesBackInAnotherCase(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		put  func(e *env, at, away string) error
		goes bool
	}{
		"moved back":              {func(_ *env, at, away string) error { return os.Rename(away, at) }, false},
		"written again, the same": {func(_ *env, at, _ string) error { return os.WriteFile(at, []byte("mine\n"), 0o644) }, false},
		"another file":            {func(_ *env, at, _ string) error { return os.WriteFile(at, []byte("new\n"), 0o644) }, true},
		"a link first, then moved back": {func(e *env, at, away string) error {
			err := os.Symlink("elsewhere", at)
			e.looks(2)
			return errors.Join(err, os.Remove(at), os.Rename(away, at))
		}, false},
		"a link first, then another file": {func(e *env, at, _ string) error {
			err := os.Symlink("elsewhere", at)
			e.looks(2)
			return errors.Join(err, os.Remove(at), os.WriteFile(at, []byte("new\n"), 0o644))
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			away := e.path("away")
			e.write("personal/w.md", "mine\n")
			e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
			e.looks(2)
			if err := os.Rename(e.path("personal/w.md"), away); err != nil {
				t.Fatal(err)
			}
			e.looks(2)
			if err := c.put(e, e.path("personal/W.md"), away); err != nil {
				t.Fatal(err)
			}
			e.looks(4)
			if _, sent := e.sentOf()["W.md"]; sent != c.goes {
				t.Errorf("published %v, held %v, the status says %v", e.sentOf(), e.heldNow(), e.unsynced())
			}
			want := map[string]string{"W.md": whyHeld}
			if c.goes {
				want = map[string]string{}
			}
			if got := e.unsynced(); !maps.Equal(got, want) {
				t.Errorf("the status says %v, want %v", got, want)
			}
		})
	}
}

// The limit of that (ADR-037): while the file is away another PC adds one of
// its name, which is put there. The name is the revision's then, and holds what
// it has. The file that waited, put back over it, is an edit of it, and goes out
// as one; and so it does where that file was removed again first, here or there.
// On main it is the same.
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

// What tells a new file from the one that waited. An empty identity is none: two
// files are not the same for the system naming none of either.
func TestWhatIsFreshAtAHeldName(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name        string
		was         sighting
		now, id     string
		fresh, none bool // none: also where the system names no identity
	}{
		{"other content, another file", sighting{sum: "a", gone: true}, "b", "2", true, true},
		{"other content, the same file", sighting{sum: "a", gone: true}, "b", "1", false, true},
		{"the same content, another file", sighting{sum: "a", gone: true}, "a", "2", false, false},
		{"it cannot be read", sighting{sum: "a", gone: true}, unsafe, "2", false, false},
		{"no look saw it gone", sighting{sum: "a"}, "b", "2", false, false},
		{"what waited was never read", sighting{gone: true}, "b", "2", false, false},
		{"gone since before the start", sighting{}, "b", "2", false, false},
	} {
		c.was.id = "1"
		with := tree{last: map[string]sighting{"w.md": c.was}, ids: map[string]string{"w.md": c.id}}
		if got := with.fresh("w.md", "w.md", c.now); got != c.fresh {
			t.Errorf("%s: fresh is %v", c.name, got)
		}
		c.was.id = ""
		without := tree{last: map[string]sighting{"w.md": c.was}, ids: map[string]string{}}
		if got := without.fresh("w.md", "w.md", c.now); got != c.none {
			t.Errorf("%s, no identity: fresh is %v", c.name, got)
		}
	}
}

// What stood at the name in between. A directory says that the file was not
// there, and what comes after it is told in the same way. After a link, or a
// file that came where nobody knew what waited, that is not known: all waits.
func TestWhatStoodAtAHeldNameInBetween(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		stood func(e *env, at string) error
		known bool
	}{
		"a directory": {func(e *env, at string) error {
			err := os.Mkdir(at, 0o755)
			e.looks(2)
			return errors.Join(err, os.Remove(at))
		}, true},
		"a directory, then nothing": {func(e *env, at string) error {
			err := os.Mkdir(at, 0o755)
			e.looks(2)
			err = errors.Join(err, os.Remove(at))
			e.looks(2)
			return err
		}, true},
		"nothing, then a link": {func(e *env, at string) error {
			e.looks(2)
			err := os.Symlink("elsewhere", at)
			e.looks(2)
			return errors.Join(err, os.Remove(at))
		}, false},
		"nothing at a start, a file, nothing": {func(e *env, at string) error {
			e.restart()
			e.looks(2)
			err := os.WriteFile(at, []byte("one\n"), 0o644)
			e.looks(2)
			err = errors.Join(err, os.Remove(at))
			e.looks(2)
			return err
		}, false},
	} {
		for _, back := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s; moved back %v", name, back), func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				at, away := e.path("personal/w.md"), e.path("away")
				e.write("personal/w.md", "mine\n")
				e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
				e.looks(2)
				if err := errors.Join(os.Rename(at, away), c.stood(e, at)); err != nil {
					t.Fatal(err)
				}
				put := func() error { return os.WriteFile(at, []byte("new\n"), 0o644) }
				if back {
					put = func() error { return os.Rename(away, at) }
				}
				if err := put(); err != nil {
					t.Fatal(err)
				}
				e.looks(4)
				goes, want := c.known && !back, map[string]string{"w.md": whyHeld}
				if goes {
					want = map[string]string{}
				}
				if _, sent := e.sentOf()["w.md"]; sent != goes || !maps.Equal(e.unsynced(), want) {
					t.Errorf("published %v, the status says %v", e.sentOf(), e.unsynced())
				}
			})
		}
	}
}

// 'config add' of a directory at a held name names what is in it, and not what
// waited there and is gone.
func TestADirectoryIsAddedWithWhatIsInIt(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/w.md", "mine\n")
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
	e.looks(2)
	e.remove("personal/w.md")
	e.write("personal/w.md/first.md", "1\n")
	e.write("personal/w.md/gone.md", "2\n")
	e.looks(2)
	e.remove("personal/w.md/gone.md")
	e.looks(2)
	added, err := Add(context.Background(), e.stateDir, []string{"w.md"}, false)
	if want := []string{"w.md/", "w.md/first.md"}; err != nil || !slices.Equal(added, want) {
		t.Errorf("added %v, %v; want %v", added, err, want)
	}
}
