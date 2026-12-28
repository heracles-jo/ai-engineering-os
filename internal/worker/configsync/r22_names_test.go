//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

// takenBack is a scope with z.md and k.md, in which a revision with n.md was
// taken back after do was done with n.md at its path: while the Worker's
// application fails at another file (live), or while no Worker runs, after a
// stop.
func takenBack(t *testing.T, live bool, do func(e *env) error) *env {
	t.Helper()
	base := map[string]string{"z.md": "z\n", "k.md": "K\n", "zz/a.md": "a\n"}
	e, done := newEnv(t), false
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, base)
	e.looks(2)
	next := with(base, "n.md", "taken back\n", "zz/new.md", "n\n")
	if live {
		end := e.failing("personal")
		e.syncer.fault = func(step, p string) error {
			if step == "after" && p == "n.md" && !done {
				done = true
				return do(e)
			}
			return nil
		}
		e.plane.publish(e.personal, next)
		_ = e.once()
		e.syncer.fault = nil
		end()
	} else {
		e.plane.publish(e.personal, next)
		if done = e.crashAt("record", ""); done {
			if err := do(e); err != nil {
				t.Fatal(err)
			}
		}
		e.restart()
	}
	if !done {
		t.Fatal("n.md was not put: the test does not run what it names")
	}
	e.plane.publish(e.personal, base)
	return e
}

func renamed(from, to string) func(e *env) error {
	return func(e *env) error { return os.Rename(e.path("personal/"+from), e.path("personal/"+to)) }
}

func linked(from, to string) func(e *env) error {
	return func(e *env) error {
		return errors.Join(os.Link(e.path("personal/"+from), e.path("x")), os.Rename(e.path("x"), e.path("personal/"+to)))
	}
}

// The file of a revision that was taken back is known under whatever name the
// user gives it, and gives it again after the Worker let go of the application:
// it is never published by itself, as a new file or as the content of an agreed
// one (owner decision 31, boundary 5; Codex R15-H5). Asked for, it is.
func TestR22ATakenBackFileIsKnownUnderEveryName(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		before, after func(e *env) error
		at            string
		marked        bool // at is a path of the revision
	}{
		"renamed":       {renamed("n.md", "mine.md"), nil, "mine.md", false},
		"renamed twice": {renamed("n.md", "mine.md"), renamed("mine.md", "other.md"), "other.md", false},
		"renamed, then written": {renamed("n.md", "mine.md"), func(e *env) error {
			e.write("personal/mine.md", "taken back\nmore\n")
			return renamed("mine.md", "other.md")(e)
		}, "other.md", false},
		"renamed, then over an agreed": {renamed("n.md", "mine.md"), renamed("mine.md", "z.md"), "z.md", true},
		"linked":                       {linked("n.md", "mine.md"), nil, "mine.md", false},
		"linked, and that renamed":     {linked("n.md", "mine.md"), renamed("mine.md", "other.md"), "other.md", false},
		"linked, then over an agreed":  {linked("n.md", "mine.md"), renamed("mine.md", "z.md"), "z.md", true},
		"linked, and an agreed is too": {linked("n.md", "mine.md"), linked("mine.md", "z.md"), "z.md", true},
		"renamed, and two names of it": {func(e *env) error { return errors.Join(renamed("n.md", "mine.md")(e), linked("mine.md", "too.md")(e)) }, func(e *env) error {
			return errors.Join(os.Remove(e.path("personal/too.md")), renamed("mine.md", "other.md")(e))
		}, "other.md", false},
		"renamed, and at n.md a new one": {func(e *env) error {
			return errors.Join(renamed("n.md", "mine.md")(e), os.WriteFile(e.path("personal/n.md"), []byte("the user's\n"), 0o644))
		}, renamed("mine.md", "other.md"), "other.md", false},
	} {
		for _, live := range []bool{true, false} {
			for _, asked := range []string{"add or --mine", "--theirs"} {
				if asked == "--theirs" && !c.marked {
					continue
				}
				t.Run(name+map[bool]string{true: ", live, ", false: ", stopped, "}[live]+asked, func(t *testing.T) {
					t.Parallel()
					e := takenBack(t, live, c.before)
					e.someLooks(2)
					if c.after != nil {
						if err := c.after(e); err != nil {
							t.Fatal(err)
						}
					}
					e.someLooks(3)
					e.restart()
					e.someLooks(3)
					for i := range e.plane.published {
						for p, holds := range e.plane.sentFiles(t, i) {
							if strings.Contains(holds, "taken back") {
								t.Errorf("published at %s, and nobody asked for it", p)
							}
						}
					}
					l := e.ledger(e.personal)
					if _, marked := l.Uncertain[c.at]; marked != c.marked || l.Held[c.at] == c.marked {
						t.Fatalf("held %v, marked %v", l.Held, l.Uncertain)
					}
					here := fileHolds(t, e.path("personal/"+c.at))
					var err error
					if !c.marked {
						_, err = Add(context.Background(), e.stateDir, []string{c.at}, false)
					} else {
						err = Resolve(context.Background(), e.stateDir, c.at, asked != "--theirs")
					}
					if err != nil {
						t.Fatal(err)
					}
					e.someLooks(4)
					if asked != "--theirs" {
						e.publishedLast(c.at, here)
						return
					}
					e.holds("personal/"+c.at, "z\n")
					e.neverPublished(c.at, here)
				})
			}
		}
	}
}

// Where the Worker can have no name of its own on such a file (a file system
// without hard links; a directory of another volume mounted there), the file
// would be a new one after the next renaming. So the application is not let go
// of: nothing is sent, and the status names the file and says what to do.
func TestR22WhereNoNameCanBeKeptNothingIsSent(t *testing.T) {
	t.Parallel()
	for _, no := range []error{syscall.EPERM, syscall.EXDEV, syscall.ENOTSUP} {
		for _, moved := range []bool{true, false} {
			t.Run(no.Error()+map[bool]string{true: ", moved out", false: ", then it can"}[moved], func(t *testing.T) {
				t.Parallel()
				e := takenBack(t, false, renamed("n.md", "mine.md"))
				asked := 0
				refuse := func(step, _ string) error {
					if step != "link" {
						return nil
					}
					asked++
					return no
				}
				for _, at := range []string{"mine.md", "other.md", "again.md"} {
					e.syncer.fault = refuse
					for range 3 {
						if err := e.once(); err == nil {
							t.Error("the look did not fail")
						}
					}
					if st := e.asked(e.personal); !strings.Contains(st.Waiting, e.path("personal/"+at)) || !strings.Contains(st.Waiting, "move the file out") {
						t.Errorf("at %s the status says %q", at, st.Waiting)
					}
					e.nothingPublished()
					e.holds("personal/"+at, "taken back\n")
					if next := map[string]string{"mine.md": "other.md", "other.md": "again.md"}[at]; next != "" {
						if err := renamed(at, next)(e); err != nil {
							t.Fatal(err)
						}
						e.restart()
					}
				}
				if asked == 0 {
					t.Fatal("no link was asked for: the test does not run what it names")
				}
				if moved {
					if err := os.Rename(e.path("personal/again.md"), filepath.Join(e.outsideDir(), "again.md")); err != nil {
						t.Fatal(err)
					}
				} else {
					e.syncer.fault = nil
				}
				e.write("personal/new.md", "ordinary\n")
				e.someLooks(4)
				if st := e.asked(e.personal); st.Waiting != "" || e.ledger(e.personal).Held["again.md"] == moved {
					t.Errorf("in the end the status says %q, held %v", st.Waiting, e.ledger(e.personal).Held)
				}
				e.publishedLast("new.md", "ordinary\n")
				e.neverPublished("again.md", "taken back\n")
			})
		}
	}
}

// What the Worker has a name on is the user's file still: it is written, and
// the status says of the other name that it is no copy, and what it is for. It
// does not count it among what may be deleted, until the file is added.
func TestR22TheOtherNameIsNoCopy(t *testing.T) {
	t.Parallel()
	e := takenBack(t, false, renamed("n.md", "mine.md"))
	e.someLooks(3)
	for _, text := range []string{"taken back\n", "taken back\nand written\n"} {
		e.write("personal/mine.md", text)
		e.someLooks(2)
		st := e.asked(e.personal)
		if len(st.Kept) != 1 || !st.Kept[0].Same || !st.Kept[0].Known || st.Kept[0].Path != "n.md" || fileHolds(t, st.Kept[0].At) != text {
			t.Errorf("the status says of what is kept: %+v", st.Kept)
		}
		if st.Taken.Files != 1 || st.Taken.Bytes != int64(len("n\n")) { // zz/new.md, taken back too
			t.Errorf("it may be deleted, the status says: %+v", st.Taken)
		}
	}
	e.nothingPublished()
	if _, err := Add(context.Background(), e.stateDir, []string{"mine.md"}, false); err != nil {
		t.Fatal(err)
	}
	if st := e.asked(e.personal); st.Taken.Files != 2 || slices.ContainsFunc(st.Kept, func(k KeptItem) bool { return k.Known }) {
		t.Errorf("added: the status says %+v, %+v", st.Kept, st.Taken)
	}
}

// A stop at every step after the user renamed it: the next start has the name
// made, or finds it, and the file is known under the next one.
func TestR22AStopWhileTheNameIsKept(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n", "zz/a.md": "a\n"}
	if stops := eachStop(t, "personal", func(t *testing.T, stop func(e *env)) {
		e, moved := newEnv(t), false
		e.plane.scopes = []*Scope{e.personal}
		e.plane.publish(e.personal, base)
		e.looks(2)
		end := e.failing("personal")
		e.plane.publish(e.personal, with(base, "n.md", "taken back\n", "zz/new.md", "n\n"))
		e.stopAt(func(step, p string) error {
			if moved {
				stop(e)
			}
			if step == "after" && p == "n.md" && !moved {
				moved = true
				return renamed("n.md", "mine.md")(e)
			}
			return nil
		})
		e.restart()
		end()
		e.plane.publish(e.personal, base)
		e.someLooks(2)
		if err := renamed("mine.md", "other.md")(e); err != nil || !moved {
			t.Fatal(err, moved)
		}
		e.someLooks(4)
		e.nothingPublished()
		if l := e.ledger(e.personal); !l.Held["other.md"] || e.journalLeft(e.personal) {
			t.Errorf("held %v, a journal left %v", l.Held, e.journalLeft(e.personal))
		}
	}); stops < 6 {
		t.Errorf("%d stops: the test does not run what it names", stops)
	}
}
