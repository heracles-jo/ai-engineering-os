//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Owner decision 31 (2026-12-27), boundary 3: a directory put in a file's place
// in the instant of the Worker's move may be moved, where all of this holds:
// nothing in it is lost, nothing is overwritten or deleted, nothing wrong is
// published, the user can see where it was and where it is, also after a stop
// and a new start, and what does not go back by itself is said. The status
// reads the directory each time, so there is nothing a stop could lose.

// saysOf is what the status says of what is not at its path in the scope.
func (e *env) saysOf(sc *Scope) ([]KeptItem, Taken) {
	e.t.Helper()
	scopes, err := ReadStatus(e.stateDir)
	if err != nil {
		e.t.Fatal(err)
	}
	if scopes, err = AskFileSystems(context.Background(), e.stateDir, scopes); err != nil {
		e.t.Fatal(err)
	}
	for _, st := range scopes {
		if st.Name == kindDirs[sc.Kind] {
			return st.Kept, st.Taken
		}
	}
	return nil, Taken{}
}

// saidWhole says that items tell of the directory with one.md and two.md in it, which
// was at the path at, that it is at is: as a directory where it waits in the staging
// one, else with each file in it, at the path it had.
func saidWhole(items []KeptItem, at, is string) bool {
	return slices.ContainsFunc(items, func(k KeptItem) bool { return k.Waits && k.Dir && k.Path == at && k.At == is }) ||
		!slices.ContainsFunc([]string{"one.md", "two.md"}, func(name string) bool {
			return !slices.ContainsFunc(items, func(k KeptItem) bool {
				return !k.Waits && !k.Dir && k.Path == at+"/"+name && k.At == filepath.Join(is, name) && strings.HasPrefix(k.At, k.In+"/")
			})
		})
}

// A directory takes the path right before the move, and another file takes it
// right after, so that the directory cannot go back. Each way the Worker
// moves something × whether it dies at each step after × the kind of scope.
func TestD31ADirectoryMovedInTheInstantIsSaid(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n", "d/k.md": "K\n", "zz/a.md": "a\n"}
	for _, what := range []string{"replaced", "removed", "taken back"} {
		for _, kind := range []string{"personal", "shared"} {
			t.Run(what+"/"+kind, func(t *testing.T) {
				t.Parallel()
				if stops := eachStop(t, kind, func(t *testing.T, stop func(e *env)) {
					e := newEnv(t)
					sc := e.scopeOf(kind)
					e.plane.scopes = []*Scope{sc}
					e.plane.publish(sc, base)
					e.looks(2)
					at, next := "d/k.md", with(base, "d/k.md", "K2\n")
					switch what {
					case "removed":
						next = with(base, "d/k.md", "")
					case "taken back":
						at, next = "d/n.md", with(base, "d/n.md", "N\n", "zz/new.md", "n\n")
						e.failing(kind)
					}
					full := e.path(kind + "/" + at)
					moves, put := 0, false
					fault := func(step, p string) error {
						if put {
							stop(e)
						}
						if step == "rename" && p == at {
							if moves++; moves == map[string]int{"replaced": 1, "removed": 1, "taken back": 2}[what] {
								// The file goes, a directory with content comes.
								if err := errors.Join(os.Rename(full, filepath.Join(t.TempDir(), "x")), os.Mkdir(full, 0o755), os.WriteFile(filepath.Join(full, "one.md"), []byte("one\n"), 0o644), os.WriteFile(filepath.Join(full, "two.md"), []byte("two\n"), 0o644)); err != nil {
									t.Fatal(err)
								}
								put = true
							}
						}
						if step == "after" && p == at && put {
							if _, err := os.Lstat(full); errors.Is(err, fs.ErrNotExist) {
								_ = os.WriteFile(full, []byte("later\n"), 0o644)
							}
						}
						return nil
					}
					e.plane.publish(sc, next)
					e.stopAt(fault)
					if !put {
						t.Fatal("the move was not reached: the test does not run what it names")
					}
					where := func() string {
						at := ""
						_ = filepath.WalkDir(e.path(kind), func(p string, d fs.DirEntry, err error) error {
							if err == nil && d.IsDir() && fileHoldsOrNone(p, "one.md") == "one\n" && fileHoldsOrNone(p, "two.md") == "two\n" {
								at = p
							}
							return nil
						})
						return at
					}
					said := func(when string) {
						t.Helper()
						is := where()
						if is == "" {
							t.Fatalf("%s: the directory is gone, or not whole", when)
						}
						items, _ := e.saysOf(sc)
						if is == full {
							return
						}
						if !saidWhole(items, at, is) {
							t.Errorf("%s: the directory that was at %s is at %s, and the status says %+v", when, at, is, items)
						}
					}
					said("at once")
					e.restart()
					e.someLooks(3)
					said("started again")
					e.restart()
					_ = e.once()
					said("and again")
					for i := range e.plane.published {
						for p := range e.plane.sentFiles(t, i) {
							if strings.HasPrefix(p, at+"/") && where() != full {
								t.Errorf("%s is published", p)
							}
						}
					}
				}); stops < 5 {
					t.Errorf("%d stops: the test does not run what it names", stops)
				}
			})
		}
	}
}

// What stands at the name of the Worker's mark is no path that could be
// marked: the kept directory is where it is found, and said. So is what is put
// there in the instant the Worker makes its mark, and moved, also where the
// Worker stops at any step after that, or something else takes the name before
// it could go back (Codex R9-H2 in round 16).
func TestD31WhatWasAtTheNameOfTheMarkIsSaid(t *testing.T) {
	t.Parallel()
	dir := func(e *env, content string) error {
		at := e.path("personal/" + markFile)
		return errors.Join(os.RemoveAll(at), os.Mkdir(at, 0o755), os.WriteFile(filepath.Join(at, "one.md"), []byte(content), 0o644), os.WriteFile(filepath.Join(at, "two.md"), []byte("two\n"), 0o644))
	}
	t.Run("a file", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
		e.write("personal/"+markFile, "a note of mine\n")
		e.someLooks(3)
		e.restart()
		items, _ := e.saysOf(e.personal)
		if len(items) != 1 || items[0].Path != markFile || items[0].Dir || fileHolds(t, items[0].At) != "a note of mine\n" {
			t.Errorf("the status says %+v; the directory holds %v", items, everything(t, e.path("personal")))
		}
	})
	for _, again := range []bool{false, true} {
		t.Run(fmt.Sprintf("a directory in the instant/another after it %v", again), func(t *testing.T) {
			t.Parallel()
			if stops := eachStop(t, "personal", func(t *testing.T, stop func(e *env)) {
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
				e.write("personal/"+markFile, "no mark\n")
				put, second := false, false
				e.stopAt(func(step, p string) error {
					at := e.path("personal/" + markFile)
					if !put && step == "rename" && strings.HasPrefix(p, asideDir+"/") && filepath.Base(p) == markFile {
						put = true
						return dir(e, "one\n")
					}
					if put {
						if _, err := os.Lstat(at); again && !second && errors.Is(err, fs.ErrNotExist) {
							second = true
							if err := dir(e, "another\n"); err != nil {
								t.Fatal(err)
							}
						}
						stop(e)
					}
					return nil
				})
				if !put {
					t.Fatal("the mark was not made: the test does not run what it names")
				}
				e.restart()
				e.someLooks(3)
				is := ""
				_ = filepath.WalkDir(e.path("personal"), func(p string, d fs.DirEntry, err error) error {
					if err == nil && d.IsDir() && fileHoldsOrNone(p, "one.md") == "one\n" && fileHoldsOrNone(p, "two.md") == "two\n" {
						is = p
					}
					return nil
				})
				if is == "" {
					t.Fatalf("the directory is gone, or not whole: %v", everything(t, e.path("personal")))
				}
				st := e.asked(e.personal)
				if is == e.path("personal/"+markFile) {
					// It went back, and the Worker says it uses no scope with it.
					if st.Waiting == "" && st.NoDirectory == "" && st.MarkUnread == "" && st.Unsupported == nil {
						t.Errorf("it is at the name of the mark, and the status says %+v", st)
					}
					return
				}
				if !saidWhole(st.Kept, markFile, is) {
					t.Errorf("it is at %s, and the status says %+v", is, st)
				}
			}); stops < 1 {
				t.Errorf("%d stops: the test does not run what it names", stops)
			}
		})
	}
}

// What the Worker took away is one line, however much it is: only a file that
// was written since is named. And what the user deletes is not said any more.
func TestD31WhatWasTakenAwayIsCounted(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.scopeOf(kind)
			e.plane.scopes = []*Scope{sc}
			files := map[string]string{"z.md": "z\n"}
			for i := range 30 {
				files[fmt.Sprintf("d%d/f.md", i)] = "four"
			}
			e.plane.publish(sc, files)
			e.looks(2)
			f := appending(t, e.path(kind+"/d7/f.md"))
			// (A clock that ticks slowly: the writing before and the move are
			// not of one tick.)
			time.Sleep(20 * time.Millisecond)
			e.plane.publish(sc, map[string]string{"z.md": "z\n"})
			e.looks(2)
			items, taken := e.saysOf(sc)
			if len(items) != 0 || taken.Files != 30 || taken.Bytes != 120 || len(taken.Dirs) != 1 || taken.Dirs[0] != filepath.Join(e.path(kind), ".aeos-kept", "removed") {
				t.Errorf("the status says %+v, %+v", items, taken)
			}
			time.Sleep(20 * time.Millisecond)
			if _, err := f.WriteString("late"); err != nil {
				t.Fatal(err)
			}
			e.restart()
			items, taken = e.saysOf(sc)
			if len(items) != 1 || items[0].Path != "d7/f.md" || !items[0].Late || fileHolds(t, items[0].At) != "fourlate" || taken.Files != 30 {
				t.Errorf("written since: the status says %+v, %+v", items, taken)
			}
			if err := os.Rename(e.path(kind+"/.aeos-kept"), filepath.Join(t.TempDir(), "x")); err != nil {
				t.Fatal(err)
			}
			if items, taken = e.saysOf(sc); len(items) != 0 || taken.Files != 0 {
				t.Errorf("cleared: the status says %+v, %+v", items, taken)
			}
			e.looks(2)
		})
	}
}

// Where the Worker cannot end an application as the directory is, the status
// says what a person has to do; when that is done it says nothing.
func TestD31WhatKeepsAnApplicationFromEndingIsSaid(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root writes everywhere, and lists every directory")
	}
	base := map[string]string{"z.md": "z\n", "k.md": "K\n", "zz/a.md": "a\n"}
	for _, c := range []struct {
		what string
		// before is done before the revision comes, at right after n.md was put.
		before, at, undo func(e *env) error
		undone           bool
		want             string
	}{
		{what: "a file", want: "no directory the Worker can use",
			before: func(e *env) error { return os.WriteFile(e.path("personal/.aeos-kept"), []byte("mine\n"), 0o644) },
			undo:   func(e *env) error { return os.Rename(e.path("personal/.aeos-kept"), e.path("personal/note.md")) }},
		{what: "not writable", want: "may not write into",
			before: func(e *env) error { return os.Mkdir(e.path("personal/.aeos-kept"), 0o500) },
			undo:   func(e *env) error { return os.Chmod(e.path("personal/.aeos-kept"), 0o700) }},
		{what: "a directory that cannot be listed", want: "shut cannot be listed", undone: true,
			before: func(e *env) error { return os.Mkdir(e.path("personal/shut"), 0o755) },
			at: func(e *env) error {
				return errors.Join(renamed("n.md", "shut/mine.md")(e), os.Chmod(e.path("personal/shut"), 0))
			},
			undo: func(e *env) error { return os.Chmod(e.path("personal/shut"), 0o755) }},
	} {
		t.Run(c.what, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, base)
			e.looks(2)
			if err := c.before(e); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = c.undo(e) })
			next := with(base, "k.md", "")
			if c.undone {
				e.failing("personal")
				next = with(base, "n.md", "N\n", "zz/new.md", "n\n")
				done := false
				e.syncer.fault = func(step, p string) error {
					if step == "after" && p == "n.md" && !done {
						done = true
						return c.at(e)
					}
					return nil
				}
			}
			e.plane.publish(e.personal, next)
			e.someLooks(2)
			if got := e.asked(e.personal).Waiting; !strings.Contains(got, c.want) || !strings.Contains(got, e.path("personal")) {
				t.Errorf("the status says %q; want it to say %q", got, c.want)
			}
			if err := c.undo(e); err != nil {
				t.Fatal(err)
			}
			e.plane.publish(e.personal, base)
			e.someLooks(3)
			if got := e.asked(e.personal).Waiting; got != "" {
				t.Errorf("it is done, and the status says %q", got)
			}
		})
	}
}

// What is kept may be cleared at any time, also between the listing of a name and
// the question for what is at it: the status lists all else then, and not that.
// What cannot be asked for another reason is said, as ever (Codex R17-M1).
func TestR24WhatIsClearedWhileItIsReadIsNotListed(t *testing.T) {
	t.Parallel()
	files := []string{"a.md", "1-0/d/k.md", "1-0/d/l.md", "1-0/one/x.md", "1-0/s.md", "removed/2/r.md", "withdrawn/n.md"}
	all := []string{"a.md", "d/k.md", "d/l.md", "n.md", "one/x.md", "r.md", "s.md"}
	for _, c := range []struct {
		at    string   // what the user does it to, before the status asks for it
		lacks []string // of all, what is said no more
		shut  string   // what is said instead where it cannot be entered: "" for a file
	}{
		{"", all, asideDir},
		{"a.md", []string{"a.md"}, ""},
		{"1-0", []string{"d/k.md", "d/l.md", "one/x.md", "s.md"}, "1-0"},
		{"1-0/d", []string{"d/k.md", "d/l.md"}, "d"},
		{"1-0/one", []string{"one/x.md"}, "one"},
		{"1-0/one/x.md", []string{"one/x.md"}, ""},
		{"1-0/s.md", []string{"s.md"}, ""},
		{"removed", []string{"r.md"}, "removed"},
		{"withdrawn", []string{"n.md"}, "withdrawn"},
	} {
		for _, shut := range []bool{false, true} {
			if shut && (c.shut == "" || os.Geteuid() == 0) {
				continue // (root enters every directory)
			}
			t.Run(fmt.Sprintf("%s, shut %v", strings.ReplaceAll(c.at, "/", "|"), shut), func(t *testing.T) {
				t.Parallel()
				dir, asked := t.TempDir(), 0
				at := filepath.Join(dir, asideDir, c.at)
				for _, p := range files {
					p = filepath.Join(dir, asideDir, p)
					if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o755), os.WriteFile(p, []byte("x\n"), 0o644)); err != nil {
						t.Fatal(err)
					}
				}
				keptAsks.Store(dir, func(name string) {
					if name != at {
						return
					}
					asked++
					do := os.RemoveAll
					if shut {
						do = func(at string) error { return os.Chmod(at, 0) }
					}
					if err := do(at); err != nil {
						t.Error(err)
					}
				})
				t.Cleanup(func() { keptAsks.Delete(dir); _ = os.Chmod(at, 0o755) })
				items, _ := keptIn(dir)
				if asked != 1 {
					t.Fatalf("it was asked for %d times: the test does not run what it names", asked)
				}
				var got []string
				for _, k := range items {
					got = append(got, k.Path)
				}
				want := slices.DeleteFunc(slices.Clone(all), func(p string) bool { return slices.Contains(c.lacks, p) })
				if shut {
					want = append(want, c.shut)
				}
				if slices.Sort(got); !slices.Equal(got, slices.Sorted(slices.Values(want))) {
					t.Errorf("the status lists %q, want %q", got, want)
				}
			})
		}
	}
}

// Where the files a revision removed cannot be looked at, or the user clears
// them away in that instant, the status says the first and nothing of the second
// (Codex R17-M1: it ended with a panic).
func TestR22WhatWasRemovedCannotBeLookedAt(t *testing.T) {
	t.Parallel()
	t.Run("not to be entered", func(t *testing.T) {
		t.Parallel()
		if os.Geteuid() == 0 {
			t.Skip("root enters every directory")
		}
		dir := t.TempDir()
		at := filepath.Join(dir, removedDir)
		if err := errors.Join(os.MkdirAll(filepath.Join(at, "1798000000000000000"), 0o755), os.Chmod(at, 0o600)); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(at, 0o755) })
		items, taken := keptIn(dir)
		if want := filepath.Join(at, "1798000000000000000"); len(items) != 1 || items[0].At != want || taken.Files != 0 {
			t.Errorf("the status says %+v, %+v; want %s", items, taken, want)
		}
	})
	t.Run("cleared away meanwhile", func(t *testing.T) {
		t.Parallel()
		for range 5 {
			dir := t.TempDir()
			for i := range 400 {
				if err := os.MkdirAll(filepath.Join(dir, removedDir, fmt.Sprint(1798000000000000000+i)), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			done := make(chan error)
			go func() { done <- os.RemoveAll(filepath.Join(dir, removedDir)) }()
			items, _ := keptIn(dir)
			if err := <-done; err != nil || len(items) != 0 {
				t.Errorf("the status says %+v (%v)", items, err)
			}
		}
	})
}

// What is kept is said by the path it had, the same whether it was a file that was
// moved, or a directory above it with that in it: below the directory of one keeping
// everything is where it was in the scope (Codex R9-H2). So a person puts back all of
// it, and loses nothing by not knowing which it was.
func TestR25WhatWasKeptTogetherIsSaidFileByFile(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ files, empty []string }{
		"a file":                                {files: []string{"k.md"}},
		"a file in directories":                 {files: []string{"a/b/k.md"}},
		"a directory with one":                  {files: []string{"d/k.md"}},
		"a directory with two":                  {files: []string{"d/k.md", "d/l.md"}},
		"a directory with directories":          {files: []string{"d/e/k.md", "d/f/l.md", "d/m.md"}, empty: []string{"d/none"}},
		"a directory with nothing in it":        {empty: []string{"d"}},
		"a directory with one and an empty one": {files: []string{"d/k.md"}, empty: []string{"d/none"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			in := filepath.Join(dir, asideDir, "1798000000000000000-0")
			want := map[string]bool{}
			for _, p := range c.files {
				at := filepath.Join(in, p)
				if err := errors.Join(os.MkdirAll(filepath.Dir(at), 0o755), os.WriteFile(at, []byte("x\n"), 0o644)); err != nil {
					t.Fatal(err)
				}
				want[p] = false
			}
			for _, p := range c.empty {
				if err := os.MkdirAll(filepath.Join(in, p), 0o755); err != nil {
					t.Fatal(err)
				}
				want[p] = true
			}
			items, _ := keptIn(dir)
			got := map[string]bool{}
			for _, k := range items {
				got[k.Path] = k.Dir
				if k.In != in || k.At != filepath.Join(in, k.Path) {
					t.Errorf("%+v is not at the path it had, below %s", k, in)
				}
			}
			if !maps.Equal(got, want) {
				t.Errorf("the status says %v, want %v", got, want)
			}
		})
	}
}
