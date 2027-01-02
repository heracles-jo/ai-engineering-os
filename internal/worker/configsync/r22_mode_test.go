//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The modes a file has when the Worker comes to it, and the modes the user
// gives it while it is exchanged: each of the first with each of the second.
var modesR22 = []fs.FileMode{0o600, 0o640, 0o644, 0o666, 0o755}

// closing is one directory with a file for each pair of modesR22, once with one
// name and once with a second one outside of the directory, where nothing the
// Worker does may open it either.
type closing struct {
	*env
	was, to map[string]fs.FileMode
}

func newClosing(t *testing.T, pairs func(was, to fs.FileMode) bool) (*closing, map[string]string) {
	c, files := &closing{newEnv(t), map[string]fs.FileMode{}, map[string]fs.FileMode{}}, map[string]string{"z.md": "z\n", "zz/a.md": "a\n"}
	c.plane.scopes = []*Scope{c.personal}
	for _, was := range modesR22 {
		for _, to := range modesR22 {
			for _, name := range []string{"one", "linked"} {
				if p := fmt.Sprintf("%o-%o-%s.md", was, to, name); pairs(was, to) {
					c.was[p], c.to[p] = was, to
					files[p] = p + "\ntwo\nthree\nfour\n"
				}
			}
		}
	}
	return c, files
}

// modes gives each file the mode it has before the exchange, and some their
// second name.
func (c *closing) modes() {
	c.t.Helper()
	for p, was := range c.was {
		err := os.Chmod(c.path("personal/"+p), was)
		if strings.Contains(p, "linked") {
			err = errors.Join(err, os.Link(c.path("personal/"+p), filepath.Join(c.outsideDir(), p)))
		}
		if err != nil {
			c.t.Fatal(err)
		}
	}
}

func (c *closing) perm(at string) fs.FileMode {
	c.t.Helper()
	info, err := os.Lstat(at)
	if err != nil {
		c.t.Fatal(err)
	}
	return info.Mode().Perm()
}

// The Worker's moves only ever take permission bits away (owner decision 31,
// 4-가: access is not widened): whatever the file at the path was closed to
// before the exchange, in the instant of it, or after it, the one that takes
// its place is closed to as well, forward, back, after a stop, merged and by
// 'config resolve --theirs'; and no other name of a file that was there is
// opened. The price is that what the user opens in that same instant, or while
// the Worker's file is there that it takes back again, is closed again.
func TestR22AMoveOnlyTakesPermissionsAway(t *testing.T) {
	t.Parallel()
	all := func(_, _ fs.FileMode) bool { return true }
	for _, way := range []string{"forward", "merged", "resolved", "undone"} {
		// The nth exchange at a path (an undoing makes a second one), and
		// whether the user comes right before it, right after, or once it was
		// judged.
		for _, when := range []struct {
			nth  int
			step string
		}{{0, ""}, {1, "rename"}, {1, "after"}, {1, "held"}, {2, "rename"}, {2, "after"}} {
			if when.nth == 2 && way != "undone" {
				continue
			}
			t.Run(fmt.Sprintf("%s, exchange %d, %s", way, when.nth, when.step), func(t *testing.T) {
				t.Parallel()
				c, base := newClosing(t, all)
				c.plane.publish(c.personal, base)
				c.looks(2)
				next, want := with(base), map[string]string{}
				for p := range c.was {
					next[p] = p + "\ntwo\nthree\nFOUR\n"
					switch want[p] = next[p]; way {
					case "merged":
						c.write("personal/"+p, "ONE\ntwo\nthree\nfour\n")
						want[p] = "ONE\ntwo\nthree\nFOUR\n"
					case "resolved":
						c.write("personal/"+p, p+"\ntwo\nthree\nMINE\n")
					case "undone":
						want[p] = base[p]
					}
				}
				c.modes()
				n, hits := map[string]int{}, 0
				fault := func(step, p string) error {
					if step == "rename" && c.was[p] != 0 {
						n[p]++
					}
					if c.was[p] == 0 || step != when.step || n[p] != when.nth {
						return nil
					}
					hits++
					return os.Chmod(c.path("personal/"+p), c.to[p])
				}
				if way == "undone" {
					c.failing("personal")
					next["zz/new.md"] = "n\n"
				}
				if way != "resolved" {
					c.syncer.fault = fault
				}
				c.plane.publish(c.personal, next)
				_ = c.once()
				if way == "resolved" {
					for p := range c.was {
						c.conflicting(c.personal, p)
						d := c.deskOf("user")
						d.t.fault = fault
						_, err := d.resolve(context.Background(), p, false, true, false)
						if d.close(); err != nil {
							t.Fatal(err)
						}
					}
				}
				if when.nth > 0 && hits != len(c.was) {
					t.Fatalf("%d of %d files had their mode changed: the test does not run what it names", hits, len(c.was))
				}
				for p, was := range c.was {
					c.holds("personal/"+p, want[p])
					to := was
					if when.nth > 0 {
						to = c.to[p]
					}
					mode := was & to
					if when.step == "held" && way != "undone" {
						mode = to // no exchange comes after that
					}
					if got := c.perm(c.path("personal/" + p)); got != mode {
						t.Errorf("%s has the mode %o, want %o", p, got, mode)
					}
					if !strings.Contains(p, "linked") {
						continue
					}
					if way != "undone" {
						// The file that was there is the outside's alone.
						if mode = was; when.step == "rename" {
							mode = to
						}
					}
					if got := c.perm(filepath.Join(c.outsideDir(), p)); got != mode {
						t.Errorf("the other name of %s has the mode %o, want %o", p, got, mode)
					}
				}
			})
		}
	}
}

// And after a stop right at the exchange, before anything was made of it: the
// next start closes the file before it does anything else with it.
func TestR22AStopAtTheExchangeOpensNothing(t *testing.T) {
	t.Parallel()
	for _, undone := range []bool{false, true} {
		for _, step := range []string{"rename", "after"} {
			for _, was := range modesR22 {
				for _, to := range modesR22 {
					t.Run(fmt.Sprintf("undone %v, %s, %o to %o", undone, step, was, to), func(t *testing.T) {
						t.Parallel()
						c, base := newClosing(t, func(a, b fs.FileMode) bool { return a == was && b == to })
						p := fmt.Sprintf("%o-%o-linked.md", was, to)
						c.plane.publish(c.personal, base)
						c.looks(2)
						c.modes()
						next, end := with(base, p, "new\n"), func() {}
						if undone {
							end = c.failing("personal")
							next["zz/new.md"] = "n\n"
						}
						c.plane.publish(c.personal, next)
						n := 0
						if !c.stopAt(func(s, at string) error {
							if at != p {
								return nil
							}
							if s == "rename" {
								n++
							}
							if nth := map[bool]int{false: 1, true: 2}[undone]; n != nth {
								return nil
							}
							if s == step {
								if err := os.Chmod(c.path("personal/"+p), to); err != nil {
									return err
								}
							}
							if s == "after" {
								panic(crash{})
							}
							return nil
						}) {
							t.Fatal("not stopped: the test does not run what it names")
						}
						c.restart()
						asked := false
						c.syncer.fault = func(s, at string) error {
							// (note: the record of what the start judged.)
							if at == p && s != "note" && s != "journal" && !asked {
								asked = true
								if got := c.perm(c.path("personal/" + p)); got&^(was&to) != 0 {
									t.Errorf("at the first step after the stop (%s) it has the mode %o", s, got)
								}
							}
							return nil
						}
						_ = c.once()
						c.syncer.fault = nil
						end()
						c.someLooks(2)
						c.holds("personal/"+p, "new\n")
						if got := c.perm(c.path("personal/" + p)); got != was&to {
							t.Errorf("it has the mode %o, want %o", got, was&to)
						}
						if got := c.perm(filepath.Join(c.outsideDir(), p)); got&^(was|to) != 0 || step == "after" && !undone && got&^was != 0 {
							t.Errorf("its other name has the mode %o", got)
						}
					})
				}
			}
		}
	}
}

// A save that came out goes back over the Worker's file in the same way: where
// the user closed that in between, the save is closed too, whatever mode the
// editor gave it.
func TestR22ASaveThatGoesBackIsNotOpened(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "z.md": "z\n"})
	e.looks(2)
	e.plane.publish(e.personal, map[string]string{"a.md": "B\n", "z.md": "z\n"})
	at, exchanges := e.path("personal/a.md"), 0
	e.syncer.fault = func(step, p string) error {
		switch {
		case p != "a.md":
		case step == "rename":
			if exchanges++; exchanges == 1 {
				saveByRename(t, at, "saved\n")
				return os.Chmod(at, 0o666)
			}
		case step == "after" && exchanges == 1:
			return os.Chmod(at, 0o600)
		}
		return nil
	}
	_ = e.once()
	if exchanges != 2 {
		t.Fatalf("%d exchanges: the test does not run what it names", exchanges)
	}
	e.holds("personal/a.md", "saved\n")
	if info, err := os.Lstat(at); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("the save has the mode %v, %v", info.Mode(), err)
	}
}

// Whatever the save was given, it goes back with no bit the Worker's file had not,
// also at another name outside. Where the file was closed already, as a key is, a
// chmod that closes it again right after the exchange changes nothing anybody
// could see: 'mv tmp key && chmod 600 key' would leave the key open. So a save
// that nobody closed loses bits too (ADR-037, limit 31), and it is one rule, after
// a stop as well.
func TestR24ASaveThatGoesBackIsClosedAsTheWorkersFileIs(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"nobody closes it", "the user closes it", "a stop", "the user closes it, a stop"} {
		for _, had := range modesR22 {
			for _, has := range modesR22 {
				t.Run(fmt.Sprintf("%o, saved as %o, %s", had, has, how), func(t *testing.T) {
					t.Parallel()
					e := newEnv(t)
					e.plane.scopes = []*Scope{e.personal}
					e.plane.publish(e.personal, map[string]string{"run.sh": "echo 1\n", "z.md": "z\n"})
					e.looks(2)
					at, out, exchanges := e.path("personal/run.sh"), filepath.Join(e.outsideDir(), "run.sh"), 0
					if err := os.Chmod(at, had); err != nil {
						t.Fatal(err)
					}
					e.plane.publish(e.personal, map[string]string{"run.sh": "echo 2\n", "z.md": "z\n"})
					want := has & had
					stopped := e.stopAt(func(step, p string) error {
						switch {
						case p != "run.sh":
						case step == "rename":
							if exchanges++; exchanges == 1 {
								return errors.Join(os.WriteFile(out, []byte("echo mine\n"), 0o600), os.Chmod(out, has),
									os.Link(out, out+".x"), os.Rename(out+".x", at))
							}
						case step == "after" && exchanges == 1:
							if strings.HasPrefix(how, "the user") {
								want &= 0o600
								if err := os.Chmod(at, 0o600); err != nil {
									return err
								}
							}
							if strings.HasSuffix(how, "a stop") {
								panic(crash{})
							}
						}
						return nil
					})
					e.syncer.fault = nil
					if stopped {
						e.restart()
					}
					e.someLooks(2)
					if stopped != strings.HasSuffix(how, "a stop") || exchanges != 2 && !stopped {
						t.Fatal("the test does not run what it names")
					}
					e.holds("personal/run.sh", "echo mine\n")
					for _, name := range []string{at, out} {
						if got := (&closing{env: e}).perm(name); got != want {
							t.Errorf("%s has the mode %o, want %o", name, got, want)
						}
					}
				})
			}
		}
	}
}
