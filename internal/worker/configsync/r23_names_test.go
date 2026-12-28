//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// 'config add' and 'config resolve --mine' let go of the name by which the
// Worker knows a file it took back. A command that failed, or was stopped, has
// what it named wait as before, all of it: nobody is told that a command failed
// and finds the file published under its next name. Repeated, it does what was
// asked.
func TestR23ACommandThatFailsLetsGoOfNothing(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root writes into every directory")
	}
	base := map[string]string{"z.md": "z\n", "zz/a.md": "a\n"}
	for _, names := range [][]string{{"m1.md"}, {"m1.md", "m2.md", "only-waits.md"}, nil, {"z.md"}} {
		for _, fails := range []string{"the record is not saved", "a name is not let go of", "it is stopped in between"} {
			way := "add " + strings.Join(names, " ")
			mine := slices.Contains(names, "z.md")
			if mine {
				way = "resolve --mine"
			}
			t.Run(way+", "+fails, func(t *testing.T) {
				t.Parallel()
				names := names
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.write("personal/only-waits.md", "waits\n")
				e.plane.publish(e.personal, base)
				e.looks(2)
				e.plane.publish(e.personal, with(base, "n1.md", "taken back 1\n", "sub/n2.md", "taken back 2\n"))
				if !e.crashAt("record", "") {
					t.Fatal("not stopped")
				}
				first := "m1.md"
				if mine {
					first = "z.md"
				}
				e.does(renamed("n1.md", first), renamed("sub/n2.md", "m2.md"))
				e.plane.publish(e.personal, base)
				e.restart()
				e.looks(2)
				if mine && !e.ledger(e.personal).waits("z.md") {
					t.Fatal("z.md does not wait")
				}
				run := func() (err error) {
					if mine {
						return Resolve(context.Background(), e.stateDir, "z.md", true)
					}
					_, err = Add(context.Background(), e.stateDir, names, names == nil)
					return err
				}
				// The names are let go of in their order: with several the first
				// one is when the second is refused.
				dir := e.recordsOf(e.personal)
				if fails != "the record is not saved" {
					if dir = e.path("personal/" + withdrawnDir); len(names) != 1 {
						dir += "/sub"
					}
				}
				if err := os.Chmod(dir, 0o500); err != nil {
					t.Fatal(err)
				}
				open := func() { _ = os.Chmod(dir, 0o700) }
				t.Cleanup(open)
				if fails == "it is stopped in between" {
					// What the disk has then: the record as it will be, and every
					// name where it was.
					l := e.ledger(e.personal)
					if l.settled("z.md"); !mine {
						l.Held = nil
					}
					if err := l.save(e.recordsOf(e.personal)); err != nil {
						t.Fatal(err)
					}
				} else if err := run(); err == nil {
					t.Fatal("it did not fail")
				}
				open()
				e.does(renamed(first, "other.md"))
				e.looks(4)
				for i := range e.plane.published {
					for p, text := range e.plane.sentFiles(t, i) {
						if strings.Contains(text, "taken back") || text == "waits\n" && fails != "it is stopped in between" {
							t.Errorf("published, though it failed: %s, %q", p, text)
						}
					}
				}
				e.does(renamed("other.md", first))
				e.looks(3)
				if fails == "it is stopped in between" && len(names) > 1 {
					names = names[:2] // the third is added
				}
				if err := run(); err != nil {
					t.Fatalf("repeated: %v", err)
				}
				e.looks(3)
				if got := e.sentOf()[first]; got != "taken back 1\n" {
					t.Errorf("repeated, it published %q", e.sentOf())
				}
			})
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
