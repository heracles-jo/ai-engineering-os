//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Owner decision 31 (2026-12-27), boundary 5: a hard link to a file of an
// application that is undone afterwards shares the file, and is no new file of
// the user's. What it holds came from a revision that was not applied, and is
// not published. An independent copy is an ordinary new file. A link the user
// makes between files of their own waits for nothing.

type nameCase struct {
	what string
	// do is done once, right after the Worker put the file at.
	at string
	do func(e *env, at string) error
	// name is the path that has the file then; held, marked and sent are what
	// is to become of it.
	name               string
	held, marked, sent bool
	// back is what the user does after the look, before the next ones.
	back func(e *env) error
}

func nameCases() []nameCase {
	rename := func(from, to string) func(e *env) error {
		return func(e *env) error { return os.Rename(e.path("personal/"+from), e.path("personal/"+to)) }
	}
	to := func(name string, how func(from, to string) error) func(e *env, at string) error {
		return func(e *env, at string) error { return how(e.path("personal/"+at), e.path("personal/"+name)) }
	}
	link := func(name string) func(e *env, at string) error { return to(name, os.Link) }
	move := func(name string) func(e *env, at string) error { return to(name, os.Rename) }
	return []nameCase{
		{what: "a hard link of a new file", at: "d/n.md", do: link("mine.md"), name: "mine.md", held: true},
		{what: "a hard link of a new content", at: "k.md", do: link("d/mine.md"), name: "d/mine.md", held: true},
		{what: "a rename", at: "d/n.md", do: move("mine.md"), name: "mine.md", held: true},
		{what: "a rename over a file of the configuration", at: "d/n.md", do: move("z.md"), name: "z.md", marked: true},
		{what: "a hard link in the place of a file of the configuration", at: "d/n.md", do: func(e *env, at string) error {
			return errors.Join(os.Remove(e.path("personal/z.md")), link("z.md")(e, at))
		}, name: "z.md", marked: true},
		{what: "the directory above it renamed", at: "d/n.md", do: func(e *env, at string) error {
			return rename("d", "e")(e)
		}, name: "e/n.md", held: true, back: rename("e", "d")},
		{what: "a hard link of the staged file", at: "d/n.md", do: func(e *env, at string) error {
			for p, c := range everything(e.t, e.path("personal/.aeos-tmp")) {
				if c == "n\n" { // zz/new.md, which is never put
					return os.Link(e.path("personal/.aeos-tmp/"+p), e.path("personal/mine.md"))
				}
			}
			return errors.New("no staged file")
		}, name: "mine.md", held: true},
		{what: "a copy", at: "d/n.md", do: to("mine.md", func(from, to string) error {
			raw, err := os.ReadFile(from)
			if err == nil {
				err = os.WriteFile(to, raw, 0o644)
			}
			return err
		}), name: "mine.md", sent: true},
		{what: "a hard link of a file of the user's", at: "d/n.md", do: func(e *env, at string) error {
			return os.Link(e.path("personal/z.md"), e.path("personal/mine.md"))
		}, name: "mine.md", sent: true},
	}
}

func (c nameCase) check(e *env, when string) {
	e.t.Helper()
	l := e.ledger(e.personal)
	_, marked := l.Uncertain[c.name]
	if l.Held[c.name] != c.held || marked != c.marked {
		e.t.Errorf("%s: %s is held %v, marked %v; want %v, %v", when, c.name, l.Held[c.name], marked, c.held, c.marked)
	}
	if c.held || c.marked {
		e.neverPublished(c.name, "N\n")
		e.neverPublished(c.name, "n\n")
	}
}

// addOwn has 'config add' publish the file at the path p of the personal scope, of
// which another name waits: it is made a file of its own, and the answer says so.
func (e *env) addOwn(p string) {
	e.t.Helper()
	at := e.path("personal/" + p)
	was, err := os.Stat(at)
	if err != nil {
		e.t.Fatal(err)
	}
	holds := fileHolds(e.t, at)
	added, err := Add(context.Background(), e.stateDir, []string{p}, false)
	if err != nil || !slices.Equal(added.Paths, []string{p}) || !slices.Equal(added.Own, []string{p}) {
		e.t.Fatalf("added %+v, %v", added, err)
	}
	now, err := os.Stat(at)
	if err != nil {
		e.t.Fatal(err)
	}
	if os.SameFile(was, now) || namesOf(now) != 1 || now.Mode() != was.Mode() || fileHolds(e.t, at) != holds {
		e.t.Errorf("%s is no file of its own as it was: %v, %d names, %v", p, os.SameFile(was, now), namesOf(now), now.Mode())
	}
}

func TestD31AnotherNameOfAFileThatWasTakenBack(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n", "k.md": "K\n", "d/a.md": "a\n", "zz/a.md": "a\n"}
	next := with(base, "k.md", "N\n", "d/n.md", "N\n", "zz/new.md", "n\n")
	for _, c := range nameCases() {
		for _, stopped := range []bool{false, true} {
			if stopped && c.what == "a hard link of the staged file" {
				continue // the stop is after all were put
			}
			t.Run(fmt.Sprintf("%s/stopped %v", c.what, stopped), func(t *testing.T) {
				t.Parallel()
				c := c
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.plane.publish(e.personal, base)
				e.looks(2)
				end, done := func() {}, false
				do := func() {
					done = true
					if err := c.do(e, c.at); err != nil {
						t.Fatal(err)
					}
				}
				if stopped {
					// Codex R15-H5: the user does it while no Worker runs, and the
					// revision is taken back before one runs again.
					e.plane.publish(e.personal, next)
					if !e.crashAt("record", "") {
						t.Fatal("no stop before the revision was recorded")
					}
					do()
					e.plane.publish(e.personal, base)
					e.restart()
				} else {
					end = e.failing("personal")
					e.syncer.fault = func(step, p string) error {
						if step == "after" && p == c.at && !done {
							do()
						}
						return nil
					}
					e.plane.publish(e.personal, next)
				}
				_ = e.once()
				if !done {
					t.Fatal("the file was not put: the test does not run what it names")
				}
				if c.back == nil {
					c.check(e, "after the look")
				} else {
					e.neverPublished(c.name, "N\n")
					if err := c.back(e); err != nil {
						t.Fatal(err)
					}
					c.name, c.held = c.at, false
				}
				// The revision is taken back before it was ever applied.
				e.plane.publish(e.personal, base)
				e.someLooks(2)
				e.restart()
				e.someLooks(4)
				if c.back != nil {
					e.nothingPublished()
					return
				}
				c.check(e, "in the end")
				if c.sent {
					if n := len(e.plane.published); n == 0 {
						t.Fatal("it was not published")
					} else if _, ok := e.plane.sentFiles(t, n-1)[c.name]; !ok {
						t.Errorf("published without %s: %v", c.name, e.plane.sentFiles(t, n-1))
					}
					return
				}
				e.nothingPublished()
				// The user may have it published all the same.
				end()
				if c.held {
					e.addOwn(c.name)
				} else if err := Resolve(context.Background(), e.stateDir, c.name, true); err != nil {
					t.Fatal(err)
				}
				e.someLooks(4)
				if n := len(e.plane.published); n == 0 || e.plane.sentFiles(t, n-1)[c.name] == "" {
					t.Errorf("asked for, it is not published (%d publications)", n)
				}
			})
		}
	}
}

// A write through the other name is in the file it shares: it is not lost, and
// not published before the user asks for it.
func TestD31AWriteThroughAnotherName(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n", "zz/a.md": "a\n"}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, base)
	e.looks(2)
	e.failing("personal")
	done := false
	e.syncer.fault = func(step, p string) error {
		if step == "after" && p == "n.md" && !done {
			done = true
			if err := os.Link(e.path("personal/n.md"), e.path("personal/mine.md")); err != nil {
				t.Fatal(err)
			}
		}
		return nil
	}
	e.plane.publish(e.personal, with(base, "n.md", "N\n", "zz/new.md", "n\n"))
	_ = e.once()
	if _, err := appending(t, e.path("personal/mine.md")).WriteString("more\n"); err != nil || !done {
		t.Fatal(err, done)
	}
	e.someLooks(8)
	e.holds("personal/mine.md", "N\nmore\n")
	if !e.ledger(e.personal).Held["mine.md"] {
		t.Error("it is not held")
	}
	e.nothingPublished()
	e.addOwn("mine.md")
	e.plane.publish(e.personal, base)
	e.someLooks(4)
	if n := len(e.plane.published); n == 0 || e.plane.sentFiles(t, n-1)["mine.md"] != "N\nmore\n" {
		t.Errorf("asked for, it is not published (%d publications)", n)
	}
}

// Where the revision is applied, its content is the configuration's, and a
// link to its file is the user's new file, as it always was.
func TestD31ALinkToAFileThatStaysIsAnOrdinaryFile(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
	e.looks(2)
	done := false
	e.syncer.fault = func(step, p string) error {
		if step == "after" && p == "n.md" && !done {
			done = true
			return os.Link(e.path("personal/n.md"), e.path("personal/mine.md"))
		}
		return nil
	}
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n", "n.md": "N\n"})
	e.looks(4)
	if l := e.ledger(e.personal); !done || len(l.Held)+len(l.Uncertain) != 0 {
		t.Errorf("done %v, held %v, marked %v", done, l.Held, l.Uncertain)
	}
	if n := len(e.plane.published); n == 0 || e.plane.sentFiles(t, n-1)["mine.md"] != "N\n" {
		t.Errorf("it is not published (%d publications)", n)
	}
}

// A stop at every step after the link was made: it is never published.
func TestD31AStopAfterTheLinkWasMade(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n", "zz/a.md": "a\n"}
	if stops := eachStop(t, "personal", func(t *testing.T, stop func(e *env)) {
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		e.plane.publish(e.personal, base)
		e.looks(2)
		e.failing("personal")
		e.plane.publish(e.personal, with(base, "n.md", "N\n", "zz/new.md", "n\n"))
		linked := false
		e.stopAt(func(step, p string) error {
			if linked {
				stop(e)
			}
			if step == "after" && p == "n.md" && !linked {
				linked = true
				return os.Link(e.path("personal/n.md"), e.path("personal/mine.md"))
			}
			return nil
		})
		e.restart()
		e.plane.publish(e.personal, base)
		e.someLooks(5)
		if !linked || !e.ledger(e.personal).Held["mine.md"] {
			t.Errorf("linked %v, held %v", linked, e.ledger(e.personal).Held)
		}
		e.nothingPublished()
	}); stops < 8 {
		t.Errorf("%d stops: the test does not run what it names", stops)
	}
}

// A directory nobody may list says nothing of a name in it. It stops no application
// that is undone, but one of which a file is nowhere, for as long as it cannot be
// listed: the file may be in there. Where the Worker has the file, a name of it in
// there is held once it is seen.
func TestD31ADirectoryThatCannotBeListed(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root lists every directory")
	}
	base := map[string]string{"z.md": "z\n", "zz/a.md": "a\n"}
	for _, c := range []struct {
		what string
		do   func(e *env) error
		wait bool
	}{
		{"no other name", func(e *env) error { return nil }, false},
		{"a name that is found", func(e *env) error {
			return os.Link(e.path("personal/n.md"), e.path("personal/mine.md"))
		}, false},
		{"a name in it", func(e *env) error {
			return errors.Join(os.Chmod(e.path("personal/shut"), 0o755),
				os.Link(e.path("personal/n.md"), e.path("personal/shut/mine.md")),
				os.Chmod(e.path("personal/shut"), 0))
		}, false},
		{"the file is in it", func(e *env) error {
			return errors.Join(os.Chmod(e.path("personal/shut"), 0o755), renamed("n.md", "shut/mine.md")(e),
				os.Chmod(e.path("personal/shut"), 0))
		}, true},
	} {
		t.Run(c.what, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, base)
			e.looks(2)
			shut := e.path("personal/shut")
			if err := errors.Join(os.Mkdir(shut, 0o755), os.Chmod(shut, 0)); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(shut, 0o755) })
			e.failing("personal")
			done := false
			e.syncer.fault = func(step, p string) error {
				if step == "after" && p == "n.md" && !done {
					done = true
					return c.do(e)
				}
				return nil
			}
			e.plane.publish(e.personal, with(base, "n.md", "N\n", "zz/new.md", "n\n"))
			_ = e.once()
			if !done || e.journalLeft(e.personal) != c.wait {
				t.Fatalf("done %v, the journal is left: %v", done, e.journalLeft(e.personal))
			}
			e.plane.publish(e.personal, base)
			_ = e.once()
			e.nothingPublished()
			if e.journalLeft(e.personal) != c.wait {
				t.Errorf("a look later the journal is left: %v", e.journalLeft(e.personal))
			}
			if err := os.Chmod(shut, 0o755); err != nil {
				t.Fatal(err)
			}
			e.someLooks(4)
			if e.journalLeft(e.personal) {
				t.Error("it can be listed, and the journal is left")
			}
			held := e.ledger(e.personal).Held
			want := map[string]string{"a name that is found": "mine.md", "a name in it": "shut/mine.md", "the file is in it": "shut/mine.md"}[c.what]
			if len(held) != 0 && want == "" || want != "" && (len(held) != 1 || !held[want]) {
				t.Errorf("held: %v, want %q", held, want)
			}
			e.nothingPublished()
		})
	}
}

// A hard link to a file that waits is held with it, and is not sent under its
// new name before anybody decided: to one that is held, in conflict,
// uncertain, or kept because an application was undone. One to an agreed file is
// an ordinary new file, as is one to a file a revision removed, and one of which
// the other name is outside the scope (a backup made of links).
func TestD31ANewNameOfWhatWaits(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n", "k.md": "K\n"}
	for _, c := range []struct {
		what string
		// wait has a file wait, and says where it is.
		wait func(e *env) string
		held bool
	}{
		{"held", func(e *env) string { return "h.md" }, true},
		{"in conflict", func(e *env) string {
			e.write("personal/k.md", "mine\n")
			e.plane.publish(e.personal, with(base, "k.md", "theirs\n"))
			_ = e.once()
			if _, ok := e.ledger(e.personal).Conflicts["k.md"]; !ok {
				e.t.Fatal("no conflict")
			}
			return "k.md"
		}, true},
		{"uncertain", func(e *env) string {
			l := e.ledger(e.personal)
			l.Uncertain = map[string]conflict{"k.md": {Base: l.Files["k.md"], Mine: l.Files["k.md"], Theirs: sha256Hex([]byte("K2\n"))}}
			if err := l.save(e.recordDirs()[1]); err != nil {
				e.t.Fatal(err)
			}
			return "k.md"
		}, true},
		{"taken back", func(e *env) string {
			at := e.path("personal/" + withdrawnDir + "/n.md")
			if err := errors.Join(os.MkdirAll(filepath.Dir(at), 0o700), os.WriteFile(at, []byte("N\n"), 0o644)); err != nil {
				e.t.Fatal(err)
			}
			return withdrawnDir + "/n.md"
		}, true},
		{"removed by a revision", func(e *env) string {
			e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
			e.looks(1)
			for p, held := range everything(e.t, e.path("personal/.aeos-kept")) {
				if held == "K\n" {
					return ".aeos-kept/" + p
				}
			}
			e.t.Fatal("nothing is kept")
			return ""
		}, false},
		{"agreed", func(e *env) string { return "z.md" }, false},
		{"outside the scope", func(e *env) string {
			if err := os.WriteFile(e.path("backup.md"), []byte("new\n"), 0o644); err != nil {
				e.t.Fatal(err)
			}
			return "../backup.md"
		}, false},
	} {
		t.Run(c.what, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, base)
			e.write("personal/h.md", "was here before\n")
			e.looks(2)
			from := e.path("personal/" + c.wait(e))
			sent := len(e.plane.published)
			if err := errors.Join(os.MkdirAll(e.path("personal/d"), 0o755), os.Link(from, e.path("personal/d/new.md"))); err != nil {
				t.Fatal(err)
			}
			e.someLooks(3)
			e.restart()
			e.someLooks(2)
			if held := e.ledger(e.personal).Held["d/new.md"]; held != c.held {
				t.Errorf("held %v, want %v", held, c.held)
			}
			var got string
			if n := len(e.plane.published); n > sent {
				got = e.plane.sentFiles(t, n-1)["d/new.md"]
			}
			if (got != "") == c.held {
				t.Errorf("published as %q, held %v", got, c.held)
			}
			if !c.held {
				return
			}
			if c.what == "held" {
				if err := Resolve(context.Background(), e.stateDir, "d/new.md", true); err == nil || !strings.Contains(err.Error(), "'config add' publishes it") {
					t.Errorf("resolve --mine of what is held: %v", err)
				}
				// Both at once is a decision of both.
				if added, err := Add(context.Background(), e.stateDir, nil, true); err != nil || len(added.Paths) != 2 || len(added.Own) != 0 {
					t.Fatalf("add of everything: %v, %v", added, err)
				}
			} else {
				// Asked for, it is a file of its own, and the other waits on.
				e.addOwn("d/new.md")
				if w := e.ledger(e.personal); c.what != "taken back" && len(w.Conflicts)+len(w.Uncertain) != 1 {
					t.Errorf("in conflict %v, uncertain %v", w.Conflicts, w.Uncertain)
				}
			}
			e.someLooks(3)
			if n := len(e.plane.published); n == sent || e.plane.sentFiles(t, n-1)["d/new.md"] == "" {
				t.Errorf("asked for, it is not published")
			}
		})
	}
}
