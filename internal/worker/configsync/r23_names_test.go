//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// 'config add' and 'config resolve --mine' change the record last. Whatever fails
// before that, or where they are stopped, everything they named waits as it did, under
// whatever name the user gives it then and however it is saved; and given again, the
// command does it (Codex R18-H2). A command that fails has given back every file by
// then, with its other name; what a stop leaves the next look gives back. Once the
// record says it, the command has done what it was asked, whatever fails after that.
func TestR25ACommandThatFailsChangesNoHold(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root writes into every directory")
	}
	base := map[string]string{"z.md": "z\n", "zz/a.md": "a\n"}
	ways := map[string][]string{"add one": {"m1.md"}, "add three": {"m1.md", "m2.md", "only-waits.md"}, "add --all": nil, "--mine": {"z.md"}}
	// Where a command cannot write: a directory, or a step of its writing.
	fails := map[string]func(e *env) string{
		"the record":            func(e *env) string { return e.recordsOf(e.personal) },
		"the directory":         func(e *env) string { return e.path("personal") },
		"the last of the paths": nil,
		"stage":                 nil, "commit": nil, "exchange": nil, "rename": nil, "after": nil, "record": nil,
	}
	for way, names := range ways {
		for what, dirOf := range fails {
			for _, stopped := range []bool{false, true} {
				if stopped && dirOf != nil || what == "the last of the paths" && (way == "add one" || way == "--mine") {
					continue
				}
				for _, renames := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s, %s, stopped %v, renamed then %v", way, what, stopped, renames), func(t *testing.T) {
						t.Parallel()
						e, mine := newEnv(t), way == "--mine"
						e.plane.scopes = []*Scope{e.personal}
						e.write("personal/only-waits.md", "waits\n")
						e.plane.publish(e.personal, base)
						e.looks(2)
						e.plane.publish(e.personal, with(base, "n1.md", "taken back 1\n", "sub/n2.md", "taken back 2\n"))
						if !e.crashAt("record", "") {
							t.Fatal("not stopped")
						}
						first := map[bool]string{false: "m1.md", true: "z.md"}[mine]
						e.does(renamed("n1.md", first), renamed("sub/n2.md", "m2.md"))
						e.plane.publish(e.personal, base)
						e.restart()
						e.looks(2)
						was, asked := e.ledger(e.personal), names
						run := func(fault func(step, p string) error) (added Added, err error) {
							d, err := openDesk(context.Background(), e.stateDir)
							if err != nil {
								return Added{}, err
							}
							defer d.close()
							d.t.fault = fault
							if mine {
								_, err = d.resolve(context.Background(), "z.md", true, false, true)
								return Added{}, err
							}
							return d.add(asked, names == nil)
						}
						hits := 0
						fault := func(step, p string) error {
							if step == what || what == "the last of the paths" && step == "rename" && p == "m2.md" {
								if hits++; stopped {
									panic(crash{})
								}
								return errors.New("the disk said no")
							}
							return nil
						}
						if dirOf != nil {
							dir := dirOf(e)
							if err := os.Chmod(dir, 0o500); err != nil {
								t.Fatal(err)
							}
							t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
							added, err := run(nil)
							if err == nil || len(added.Paths) != 0 {
								t.Fatalf("it did %+v, and says %v", added, err)
							}
							if err := os.Chmod(dir, 0o700); err != nil {
								t.Fatal(err)
							}
						} else {
							func() {
								defer func() {
									if r := recover(); r != nil {
										if _, ours := r.(crash); !ours {
											panic(r)
										}
									}
								}()
								if added, err := run(fault); err == nil && hits > 0 || len(added.Paths) != 0 && hits > 0 {
									t.Fatalf("it did %+v, and says %v", added, err)
								}
							}()
							if hits == 0 {
								t.Fatalf("the step %q is not reached: the test does not run what it names", what)
							}
						}
						if l := e.ledger(e.personal); !maps.Equal(l.Held, was.Held) || !maps.Equal(keys(l.Uncertain), keys(was.Uncertain)) {
							t.Fatalf("held %v, marked %v; before %v, %v", l.Held, l.Uncertain, was.Held, was.Uncertain)
						}
						if info, err := os.Stat(e.path("personal/" + first)); !stopped && (err != nil || namesOf(info) != 2) {
							t.Errorf("%s is not the file it was: %d names, %v", first, namesOf(info), err)
						}
						// Saved as an editor does it, with what it held, before any look; or
						// given another name.
						for _, p := range []string{first, "m2.md"} {
							if renames {
								e.does(renamed(p, "other-"+p))
							} else {
								saveByRename(t, e.path("personal/"+p), fileHolds(t, e.path("personal/"+p)))
							}
						}
						e.restart()
						e.looks(4)
						e.nothingPublished()
						if renames {
							for _, p := range []string{first, "m2.md"} {
								if !e.ledger(e.personal).Held["other-"+p] {
									t.Errorf("other-%s is not held: %v", p, e.unsynced())
								}
								e.does(renamed("other-"+p, p))
							}
							e.looks(2)
							e.nothingPublished()
						}
						// (Stopped right after the exchange, the save was made before the
						// Worker saw what came of it: marked, as ever: owner decision 28. One
						// that was away meanwhile has no other word: that is the decision.)
						for _, p := range e.unsure(e.personal) {
							if p != "z.md" {
								if err := Resolve(context.Background(), e.stateDir, p, true); err != nil {
									t.Fatal(err)
								}
								if !e.ledger(e.personal).Held[p] {
									asked = slices.DeleteFunc(slices.Clone(asked), func(name string) bool { return name == p })
								}
							}
						}
						if _, err := run(nil); err != nil && (names == nil || len(asked) > 0) {
							t.Fatalf("given again: %v", err)
						}
						e.looks(3)
						want := with(base)
						switch {
						case mine:
							want["z.md"] = "taken back 1\n"
						case names == nil || len(names) > 1:
							want["m2.md"], want["only-waits.md"] = "taken back 2\n", "waits\n"
							fallthrough
						default:
							want["m1.md"] = "taken back 1\n"
						}
						if got := e.sentOf(); !maps.Equal(got, want) {
							t.Errorf("given again, it published %q, want %q", got, want)
						}
					})
				}
			}
		}
	}
}

// does has the user do each.
func (e *env) does(each ...func(e *env) error) {
	e.t.Helper()
	for _, do := range each {
		if err := do(e); err != nil {
			e.t.Fatal(err)
		}
	}
}

// A file the Worker took back becomes a file of the revision: the other PC gave
// it the name the user gave it here, or published it again and the user put it
// back at its name. The Worker's name for it stays, for no look lets go of one: the
// file may have a second name nobody added. So what is written into it waits,
// marked, though main sends it (ADR-037, limit 38), and 'config resolve --mine'
// ends that for good. (Written before the Worker had the revision, it is in
// conflict with it.) Saved by a rename it is another file, and goes out as any.
func TestR24AFileThatWasAgreedWaitsForItsUser(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n", "k.md": "K\n", "zz/a.md": "a\n"}
	for _, at := range []string{"mine.md", "n.md"} {
		for _, how := range []string{"in place", "by a rename", "in place, before a look"} {
			for _, start := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s, %s, a start %v", at, how, start), func(t *testing.T) {
					t.Parallel()
					e := takenBack(t, false, renamed("n.md", "mine.md"))
					e.looks(2)
					if at == "n.md" {
						e.does(renamed("mine.md", "n.md"))
						e.looks(1)
					}
					e.nothingPublished()
					e.plane.publish(e.personal, with(base, at, "taken back\n"))
					if !strings.Contains(how, "before") {
						e.looks(1)
					}
					if start {
						e.restart()
					}
					const text = "taken back\nand an edit\n"
					if how == "by a rename" {
						e.write("away.md", text)
						e.does(func(e *env) error { return os.Rename(e.path("away.md"), e.path("personal/"+at)) })
						e.looks(4)
						if got := e.sentOf()[at]; got != text {
							t.Errorf("published %q", got)
						}
						return
					}
					e.write("personal/"+at, text)
					e.looks(4)
					e.nothingPublished()
					e.endedByMine(at, text)
				})
			}
		}
	}
}

// endedByMine has 'config resolve --mine' end that the edit text of the file at p
// waits, uncertain or in conflict, and the next edit go out as any does.
func (e *env) endedByMine(p, text string) {
	e.t.Helper()
	l := e.ledger(e.personal)
	if _, conflicting := l.Conflicts[p]; !conflicting && !l.waits(p) {
		e.t.Fatalf("%s is not marked", p)
	}
	if err := Resolve(context.Background(), e.stateDir, p, true); err != nil {
		e.t.Fatal(err)
	}
	for _, text := range []string{text, text + "and one more\n"} {
		e.write("personal/"+p, text)
		e.looks(4)
		if got := e.sentOf()[p]; got != text {
			e.t.Errorf("published %q, want %q", got, text)
		}
	}
}

// The same where the application failed more than once: its next file has the
// name in withdrawn, and the name of the one the user has is in a directory of
// its own in the kept one, where it holds back as much.
func TestR24AFileTakenBackBeforeTheLastWaitsToo(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n", "zz/a.md": "a\n"}
	e, done := newEnv(t), false
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, base)
	e.looks(2)
	end := e.failing("personal")
	e.syncer.fault = func(step, p string) error {
		if step == "after" && p == "n.md" && !done {
			done = true
			return linked("n.md", "mine.md")(e)
		}
		return nil
	}
	e.plane.publish(e.personal, with(base, "n.md", "taken back\n", "zz/new.md", "n\n"))
	e.someLooks(3)
	e.syncer.fault = nil
	end()
	if at := asideWith(t, e.path("personal"), "taken back\n"); !slices.ContainsFunc(at, func(p string) bool { return !strings.HasPrefix(p, "withdrawn/") }) {
		t.Fatalf("it is kept at %v: the test does not run what it names", at)
	}
	e.plane.publish(e.personal, with(base, "mine.md", "taken back\n"))
	e.looks(2)
	e.write("personal/mine.md", "taken back\nand an edit\n")
	e.looks(3)
	e.nothingPublished()
	e.endedByMine("mine.md", "taken back\nand an edit\n")
}

// A look lets go of nothing and takes nothing out of the kept directory, whatever
// is agreed by then. The file has a second name of the user's, held, which nobody
// added: it is held under its next name too. And a directory that is kept for the
// user, with a hard link of an agreed file in it, stays whole.
func TestR24NoLookLetsGo(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n", "k.md": "K\n", "zz/a.md": "a\n"}
	e := takenBack(t, false, func(e *env) error {
		return errors.Join(renamed("n.md", "mine.md")(e), linked("mine.md", "other.md")(e))
	})
	dir := e.path("personal/" + tmpDir + "/project")
	if err := errors.Join(os.MkdirAll(dir, 0o755), os.WriteFile(filepath.Join(dir, "a.md"), []byte("the user's\n"), 0o644), linked("z.md", tmpDir+"/project/z.md")(e)); err != nil {
		t.Fatal(err)
	}
	e.looks(2)
	e.plane.publish(e.personal, with(base, "mine.md", "taken back\n"))
	e.looks(3)
	if a, z := asideWith(t, e.path("personal"), "the user's\n"), asideWith(t, e.path("personal"), "z\n"); len(a) != 1 || len(z) != 1 || path.Dir(a[0]) != path.Dir(z[0]) {
		t.Errorf("the directory that was kept is not whole: %v, %v", a, z)
	}
	e.does(renamed("other.md", "next.md"))
	e.looks(4)
	e.nothingPublished()
	if !e.ledger(e.personal).Held["next.md"] {
		t.Errorf("next.md is not held: %v", e.unsynced())
	}
}

// The other name of a file the Worker took back may be outside of the directory
// alone: nothing waits then, and there is no path for a command. Moved in while the
// Worker's name for it is there, it is held; without that name it is a new file.
// Either is what 'config status' says.
func TestR24TheOtherNameIsOutside(t *testing.T) {
	t.Parallel()
	for _, deleted := range []bool{false, true} {
		e := takenBack(t, false, func(e *env) error { return os.Link(e.path("personal/n.md"), e.path("out.md")) })
		e.looks(2)
		st := e.asked(e.personal)
		if !slices.ContainsFunc(st.Kept, func(k KeptItem) bool { return k.Known }) || len(e.heldNow())+len(e.unsynced()) != 0 {
			t.Fatalf("the status says %+v; held %v, not sent %v", st.Kept, e.heldNow(), e.unsynced())
		}
		if deleted {
			e.remove("personal/" + withdrawnDir + "/n.md")
			e.looks(1)
		}
		e.does(func(e *env) error { return os.Rename(e.path("out.md"), e.path("personal/in.md")) })
		e.looks(4)
		if sent, held := e.sentOf()["in.md"] != "", slices.Contains(e.heldNow(), "in.md"); sent != deleted || held == deleted {
			t.Errorf("the Worker's name deleted %v: sent %v, held %v", deleted, sent, held)
		}
	}
}
