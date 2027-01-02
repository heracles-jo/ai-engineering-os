//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"syscall"
	"testing"
)

// Owner decision 31 (2026-12-27), boundary 1: a file that a revision removes,
// or that an undone application had put, is not deleted. A program that has it
// open goes on writing into a file that is there to be found. The limit of
// decision 27 stays for a file that is replaced
// (TestAWriteThroughADescriptorOpenedBeforeIsLost).

// aside is every file under the kept directory of the scope's directory dir, by
// its path there, with what it holds.
func aside(t *testing.T, dir string) map[string]string {
	t.Helper()
	top, out := filepath.Join(dir, ".aeos-kept"), map[string]string{}
	err := filepath.WalkDir(top, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		rel, _ := filepath.Rel(top, p)
		raw, err := os.ReadFile(p)
		out[filepath.ToSlash(rel)] = string(raw)
		return err
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return out
}

// asideWith are the paths there of the files that hold content.
func asideWith(t *testing.T, dir, content string) []string {
	t.Helper()
	var out []string
	for p, c := range aside(t, dir) {
		if strings.Contains(c, content) {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

func appending(t *testing.T, name string) *os.File {
	t.Helper()
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

// failing has every application of the scope's directory dir that puts a file
// into zz fail, for as long as the test does not give zz its mode back.
func (e *env) failing(dir string) (end func()) {
	e.t.Helper()
	if os.Geteuid() == 0 {
		e.t.Skip("root writes into every directory")
	}
	at := e.path(dir + "/zz")
	if err := os.Chmod(at, 0o555); err != nil {
		e.t.Fatal(err)
	}
	end = func() { _ = os.Chmod(at, 0o755) }
	e.t.Cleanup(end)
	return end
}

// with is files and more, a file "" being taken out.
func with(files map[string]string, more ...string) map[string]string {
	out := map[string]string{}
	for p, c := range files {
		out[p] = c
	}
	for i := 0; i < len(more); i += 2 {
		if out[more[i]] = more[i+1]; more[i+1] == "" {
			delete(out, more[i])
		}
	}
	return out
}

func TestD31ALateWriteIsFound(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n", "d/k.md": "K\n", "zz/a.md": "a\n"}
	for _, kind := range []string{"personal", "shared"} {
		for _, what := range []string{"removed", "taken back", "a new content taken back", "a removal undone beside a new file", "a save of the instant put back"} {
			t.Run(kind+"/"+what, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				sc := map[string]*Scope{"personal": e.personal, "shared": e.shared}[kind]
				e.plane.scopes = []*Scope{sc}
				e.plane.publish(sc, base)
				e.looks(2)
				var f *os.File
				open := func(at string) func(step, p string) error {
					return func(step, p string) error {
						if step == "after" && p == at && f == nil {
							f = appending(t, e.path(kind+"/"+at))
						}
						return nil
					}
				}
				at := "d/k.md"
				switch what {
				case "removed":
					f = appending(t, e.path(kind+"/d/k.md"))
					e.plane.publish(sc, with(base, "d/k.md", ""))
				case "taken back":
					at = "d/n.md"
					e.failing(kind)
					e.syncer.fault = open(at)
					e.plane.publish(sc, with(base, at, "N\n", "zz/new.md", "n\n"))
				case "a new content taken back":
					e.failing(kind)
					e.syncer.fault = open(at)
					e.plane.publish(sc, with(base, at, "K2\n", "zz/new.md", "n\n"))
				case "a removal undone beside a new file":
					// Taken out, and somebody puts a file there before
					// the undoing: that one stays, and the one taken out
					// goes back nowhere.
					f = appending(t, e.path(kind+"/d/k.md"))
					e.failing(kind)
					saved := false
					e.syncer.fault = func(step, p string) error {
						if step == "undo" && p == at && !saved {
							saved = true
							e.write(kind+"/"+at, "mine\n")
						}
						return nil
					}
					e.plane.publish(sc, with(base, "d/k.md", "", "zz/new.md", "n\n"))
				}
				if what == "a save of the instant put back" {
					// The Worker's file is at the path from the exchange until
					// the save that came out goes back.
					saved := false
					opened := open(at)
					e.syncer.fault = func(step, p string) error {
						if step == "rename" && p == at && !saved {
							saved = true
							e.saved("rename", kind+"/"+at, "mine\n")
						}
						return opened(step, p)
					}
					e.plane.publish(sc, with(base, at, "K2\n"))
				}
				_ = e.once()
				if f == nil {
					t.Fatal("the file was never there: the test does not run what it names")
				}
				if _, err := f.WriteString("late\n"); err != nil {
					t.Fatal(err)
				}
				e.syncer.fault = nil
				if got := asideWith(t, e.path(kind), "late"); len(got) != 1 || !strings.HasSuffix(got[0], "/"+at) {
					t.Fatalf("what was written late is in %v of the kept directory (%v)", got, aside(t, e.path(kind)))
				}
				e.someLooks(4)
				if got := asideWith(t, e.path(kind), "late"); len(got) != 1 {
					t.Errorf("looks later it is in %v", got)
				}
				if what != "a removal undone beside a new file" {
					e.nothingPublished()
				}
				e.neverPublished(at, "K\nlate\n")
			})
		}
	}
}

// 'config resolve --theirs' where the configuration has no file removes one as
// a revision does.
func TestD31WhatResolveRemovesIsKept(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n", "k.md": "K\n"})
	e.looks(2)
	e.write("personal/k.md", "mine\n")
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
	e.mustOnce()
	e.conflicting(e.personal, "k.md")
	f := appending(t, e.path("personal/k.md"))
	if err := Resolve(context.Background(), e.stateDir, "k.md", false); err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("late\n"); err != nil {
		t.Fatal(err)
	}
	if got := asideWith(t, e.path("personal"), "mine\nlate\n"); len(got) != 1 {
		t.Errorf("it is in %v", got)
	}
	e.looks(3)
	e.nothingPublished()
}

// An application that fails at every look leaves one file for a path, however
// long that lasts. Only what somebody does adds one, once each: a write into a
// file that was taken back, a second name for it, another content in the
// revision, a file where the revision had a directory.
func TestD31ALastingFailureDoesNotFillTheDisk(t *testing.T) {
	t.Parallel()
	const files = 5
	base := map[string]string{"z.md": "z\n", "zz/a.md": "a\n", "r.md": "R\n"}
	next := with(base, "zz/new.md", "n\n", "r.md", "R2\n")
	for i := range files {
		next[fmt.Sprintf("d%d/n.md", i)] = "N\n"
	}
	// (r.md as the revision has it is taken back too.)
	const each = files + 1
	withdrawn := func(at string) string { return ".aeos-kept/withdrawn/" + at }
	for _, c := range []struct {
		what string
		do   func(e *env, dir string, look int) (head map[string]string)
		more int
	}{
		{"nothing", func(*env, string, int) map[string]string { return nil }, 0},
		{"one write", func(e *env, dir string, look int) map[string]string {
			if look == 5 {
				e.write(dir+"/"+withdrawn("d1/n.md"), "N\nlate\n")
			}
			return nil
		}, 1},
		{"a write at three looks", func(e *env, dir string, look int) map[string]string {
			if look < 3 {
				e.write(dir+"/"+withdrawn("d1/n.md"), fmt.Sprintf("late %d\n", look))
			}
			return nil
		}, 3},
		{"a second name", func(e *env, dir string, look int) map[string]string {
			if look == 5 {
				if err := os.Link(e.path(dir+"/"+withdrawn("d1/n.md")), e.path(dir+"/other.md")); err != nil {
					e.t.Fatal(err)
				}
			}
			return nil
		}, 1},
		{"it may not be read", func(e *env, dir string, look int) map[string]string {
			if look == 5 {
				if err := os.Chmod(e.path(dir+"/"+withdrawn("d1/n.md")), 0); err != nil {
					e.t.Fatal(err)
				}
				e.t.Cleanup(func() {
					_ = filepath.WalkDir(e.path(dir), func(p string, d fs.DirEntry, err error) error {
						if err == nil && d.Type().IsRegular() {
							_ = os.Chmod(p, 0o644)
						}
						return nil
					})
				})
			}
			return nil
		}, 1},
		{"the revision has other content", func(e *env, dir string, look int) map[string]string {
			if look == 5 {
				return with(next, "d1/n.md", "N3\n")
			}
			return nil
		}, 1},
		{"a file where it had a directory", func(e *env, dir string, look int) map[string]string {
			if look == 5 {
				return with(next, "d1/n.md", "", "d1", "D\n")
			}
			return nil
		}, 1},
		{"a directory where it had a file", func(e *env, dir string, look int) map[string]string {
			switch look {
			case 3:
				return with(next, "d1/n.md", "", "d1", "D\n")
			case 6:
				return next
			}
			return nil
		}, 2},
		{"a file at the name of the folder", func(e *env, dir string, look int) map[string]string {
			if look == 5 {
				if err := os.Rename(e.path(dir+"/"+".aeos-kept/withdrawn"), e.path(dir+"/.aeos-kept/mine")); err != nil {
					e.t.Fatal(err)
				}
				e.write(dir+"/.aeos-kept/withdrawn", "mine\n")
			}
			return nil
		}, files + 2},
		{"the user clears it", func(e *env, dir string, look int) map[string]string {
			if look%4 == 3 {
				if err := os.Rename(e.path(dir+"/.aeos-kept"), filepath.Join(e.t.TempDir(), "x")); err != nil {
					e.t.Fatal(err)
				}
			}
			return nil
		}, 0},
	} {
		for _, dir := range []string{"personal", "shared"} {
			if dir == "shared" && c.what != "nothing" && c.what != "one write" {
				continue // what is done in the kept directory asks for no scope
			}
			t.Run(c.what+"/"+dir, func(t *testing.T) {
				t.Parallel()
				if c.what == "it may not be read" && os.Geteuid() == 0 {
					t.Skip("root reads every file")
				}
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.scopeOf(dir)}
				e.plane.publish(e.scopeOf(dir), base)
				e.looks(2)
				end := e.failing(dir)
				e.plane.publish(e.scopeOf(dir), next)
				_ = e.once()
				if got := aside(t, e.path(dir)); len(got) != each {
					t.Fatalf("after one look %d files are kept, want %d: %v", len(got), each, got)
				}
				// (The two that are asked for are long: whether it grows, all of
				// them show.)
				looks := 8
				if c.what == "nothing" || c.what == "one write" {
					looks = 20
				}
				head := next
				for look := range looks {
					if other := c.do(e, dir, look); other != nil {
						head = other
						e.plane.publish(e.scopeOf(dir), head)
					}
					_ = e.once()
				}
				got := e.countAside(dir)
				if want := each + c.more; got > want || got < each {
					t.Errorf("after %d looks %d files are kept, want %d to %d: %v", looks, got, each, want, aside(t, e.path(dir)))
				}
				if c.what == "one write" {
					if got := asideWith(t, e.path(dir), "late"); len(got) != 1 || strings.HasPrefix(got[0], "withdrawn/") || strings.HasPrefix(got[0], "removed/") {
						t.Errorf("what was written is in %v", got)
					}
				}
				// It ends: the revision is applied, and what is at its
				// paths is what was taken back.
				if c.what == "it may not be read" {
					return
				}
				end()
				e.someLooks(3)
				for p, want := range head {
					if got := fileHoldsOrNone(e.path(dir), p); got != want {
						t.Errorf("at the end %s holds %q, want %q", p, got, want)
					}
				}
				if len(e.ledger(e.scopeOf(dir)).Uncertain) != 0 {
					t.Errorf("marked: %v", e.ledger(e.scopeOf(dir)).Uncertain)
				}
			})
		}
	}
}

// eachStop runs cell once for every call of the seam at which a stop finds
// something else on the disk than a stop at the call before it did: in the
// directory dir of a scope, or in the scope's records. stop is told at each
// call; it ends the run where the cell is to end. The first run of cell, which
// is not stopped, gives the calls. It returns how many were stopped. Where
// that run skips itself (as root) the test does, and is not one that stops
// nowhere.
func eachStop(t *testing.T, dir string, cell func(t *testing.T, stop func(e *env))) int {
	t.Helper()
	var at []int
	n, last, skipped := 0, "", false
	t.Run("not stopped", func(t *testing.T) {
		defer func() { skipped = t.Skipped() }()
		cell(t, func(e *env) {
			now := fmt.Sprint(everything(t, e.path(dir)), everything(t, e.recordsOf(e.scopeOf(dir))))
			if now != last {
				at, last = append(at, n), now
			}
			n++
		})
	})
	if skipped {
		t.Skip("the cell skips itself here")
	}
	for _, stop := range at {
		t.Run(fmt.Sprint("stop ", stop), func(t *testing.T) {
			t.Parallel()
			n := 0
			cell(t, func(*env) {
				if n++; n > stop {
					panic(crash{})
				}
			})
		})
	}
	return len(at)
}

func (e *env) scopeOf(dir string) *Scope {
	return map[string]*Scope{"personal": e.personal, "shared": e.shared}[dir]
}

// countAside is how many files the kept directory holds, read or not.
func (e *env) countAside(dir string) int {
	n := 0
	_ = filepath.WalkDir(e.path(dir+"/.aeos-kept"), func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			n++
		}
		return nil
	})
	return n
}

// A stop at every step of an application that is undone and of the ones after
// it, which take their files from the kept directory again: nothing is lost,
// nothing is kept twice, and the journal ends.
func TestD31AStopWhileFilesAreTakenAgain(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n", "zz/a.md": "a\n", "r.md": "R\n", "g.md": "G\n"}
	next := with(base, "zz/new.md", "n\n", "r.md", "R2\n", "d/n.md", "N\n", "g.md", "")
	if stops := eachStop(t, "personal", func(t *testing.T, stop func(e *env)) {
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		e.plane.publish(e.personal, base)
		e.looks(2)
		end := e.failing("personal")
		e.plane.publish(e.personal, next)
		_ = e.once()
		f := appending(t, e.path("personal/.aeos-kept/withdrawn/d/n.md"))
		e.stopAt(func(string, string) error {
			stop(e)
			return nil
		})
		e.restart()
		_ = e.once()
		_ = e.once()
		if got := e.countAside("personal"); got > 3 {
			t.Errorf("%d files are kept: %v", got, aside(t, e.path("personal")))
		}
		e.holds("personal/r.md", "R\n")
		e.holds("personal/g.md", "G\n")
		if _, err := f.WriteString("late\n"); err != nil {
			t.Fatal(err)
		}
		if got := asideWith(t, e.path("personal"), "N\nlate"); len(got) != 1 {
			t.Errorf("what was written into the file taken back is in %v of %v", got, aside(t, e.path("personal")))
		}
		end()
		e.someLooks(3)
		if e.journalLeft(e.personal) || len(e.unsure(e.personal)) != 0 {
			t.Errorf("journal %v, marked %v", e.journalLeft(e.personal), e.unsure(e.personal))
		}
		e.holds("personal/r.md", "R2\n")
		e.holds("personal/d/n.md", "N\n")
		e.nothingPublished()
	}); stops < 30 {
		t.Errorf("%d stops: the test does not run what it names", stops)
	}
}

// The user may clear the kept directory whenever they like, also while the
// Worker is keeping something there; and what they cleared stays cleared.
func TestD31TheKeptDirectoryIsClearedMeanwhile(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n", "a/k.md": "K\n", "b/k.md": "K\n", "c/k.md": "K\n"}
	steps := 0
	for stop := 0; ; stop++ {
		reached := false
		t.Run(fmt.Sprint("at ", stop), func(t *testing.T) {
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, base)
			e.looks(2)
			away, n := t.TempDir(), 0
			e.syncer.fault = func(step, p string) error {
				if !strings.HasPrefix(p, ".aeos-kept") {
					return nil
				}
				if n++; n == stop+1 {
					reached = true
					if err := os.Rename(e.path("personal/.aeos-kept"), filepath.Join(away, "x")); err != nil && !errors.Is(err, fs.ErrNotExist) {
						t.Fatal(err)
					}
				}
				return nil
			}
			e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
			e.someLooks(3)
			if e.journalLeft(e.personal) {
				t.Error("the journal is left")
			}
			for p := range base {
				if _, err := os.Lstat(e.path("personal/" + p)); (err == nil) != (p == "z.md") {
					t.Errorf("%s: %v", p, err)
				}
			}
			kept := len(aside(t, e.path("personal")))
			_ = filepath.WalkDir(away, func(p string, d fs.DirEntry, err error) error {
				if err == nil && d.Type().IsRegular() {
					kept++
				}
				return nil
			})
			if kept != 3 {
				t.Errorf("%d of the 3 files removed are in the kept directory, or were cleared with it", kept)
			}
			e.nothingPublished()
		})
		if !reached {
			break
		}
		steps++
	}
	if steps < 6 {
		t.Errorf("%d steps: the test does not run what it names", steps)
	}
}

// Where nothing can be kept, what was removed is not deleted instead: it waits
// in the staging directory, and goes to its place when it can.
func TestD31WhereNothingCanBeKeptNothingIsDeleted(t *testing.T) {
	t.Parallel()
	for _, what := range []string{"a file", "a link", "it may not be written", "the disk is full", "the folder may not be written"} {
		for _, undone := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/undone %v", what, undone), func(t *testing.T) {
				t.Parallel()
				if strings.Contains(what, "may not") && os.Geteuid() == 0 {
					t.Skip("root writes everywhere")
				}
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				base := map[string]string{"z.md": "z\n", "d/k.md": "K\n", "zz/a.md": "a\n"}
				e.plane.publish(e.personal, base)
				e.looks(2)
				top, else_ := e.path("personal/.aeos-kept"), t.TempDir()
				var undo func()
				switch what {
				case "a file":
					e.write("personal/.aeos-kept", "mine\n")
					undo = func() { _ = os.Rename(top, filepath.Join(else_, "x")) }
				case "a link":
					if err := os.Symlink(else_, top); err != nil {
						t.Fatal(err)
					}
					undo = func() { _ = os.Rename(top, filepath.Join(else_, "x")) }
				case "it may not be written", "the folder may not be written":
					dir := top
					if what == "the folder may not be written" {
						dir = filepath.Join(top, map[bool]string{false: "removed", true: "withdrawn"}[undone])
					}
					if err := errors.Join(os.MkdirAll(dir, 0o700), os.Chmod(dir, 0o500)); err != nil {
						t.Fatal(err)
					}
					undo = func() { _ = os.Chmod(dir, 0o700) }
					t.Cleanup(undo)
				case "the disk is full":
					e.syncer.fault = func(step, p string) error {
						if step == "rename" && strings.HasPrefix(p, ".aeos-kept") {
							return syscall.ENOSPC
						}
						return nil
					}
					undo = func() { e.syncer.fault = nil }
				}
				at, content, next := "d/k.md", "K\n", with(base, "d/k.md", "")
				if undone {
					at, content, next = "d/n.md", "N\n", with(base, "d/n.md", "N\n", "zz/new.md", "n\n")
					defer e.failing("personal")()
				}
				e.plane.publish(e.personal, next)
				for range 3 {
					_ = e.once()
					if n := len(holdsUnder(t, e.path("personal"), content)); n != 1 {
						t.Fatalf("%s is there %d times: %v", at, n, everything(t, e.path("personal")))
					}
				}
				if !e.journalLeft(e.personal) {
					t.Error("the journal is gone, and what it tells of is not kept")
				}
				if entries, _ := os.ReadDir(else_); len(entries) != 0 {
					t.Errorf("something was written through the link: %v", entries)
				}
				undo()
				e.someLooks(3)
				if e.journalLeft(e.personal) && !undone {
					t.Error("the journal is left")
				}
				if got := asideWith(t, e.path("personal"), content); len(got) != 1 || !strings.HasSuffix(got[0], "/"+at) {
					t.Errorf("in the end it is in %v", got)
				}
				e.nothingPublished()
			})
		}
	}
}

// What stood at a path is gone from the staging directory and is made again from the revision, and the file system
// gives the new file the number of the one that is gone: it is a new file all the same, and gets the permission bits
// that the one before had, not those it was made with (run on Linux 2027-01-01: "put back anew" below was red once).
//
// Not in parallel with the other tests: they would take the number.
func TestAFileMadeAgainUnderTheSameNumberHasItsMode(t *testing.T) {
	base := map[string]string{"z.md": "z\n", "k.md": "one\ntwo\n", "zz/a.md": "a\n"}
	for _, perm := range []fs.FileMode{0o600, 0o400, 0o644, 0o666, 0o755} {
		t.Run(perm.String(), func(t *testing.T) {
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, base)
			e.looks(2)
			here := e.path("personal/k.md")
			if err := os.Chmod(here, perm); err != nil {
				t.Fatal(err)
			}
			e.failing("personal")
			e.plane.publish(e.personal, with(base, "k.md", "ONE\ntwo\n", "zz/new.md", "n\n"))
			var gone uint64
			e.syncer.fault = func(step, p string) error {
				if step != "undo" || p != "k.md" || gone != 0 {
					return nil
				}
				staging := e.path("personal/.aeos-tmp")
				for _, f := range holdsUnder(t, staging, base["k.md"]) {
					gone = dirIno(t, filepath.Join(staging, f))
					if err := os.Remove(filepath.Join(staging, f)); err != nil {
						t.Fatal(err)
					}
				}
				return nil
			}
			_ = e.once()
			if gone == 0 {
				t.Fatal("what stood there was not in the staging directory: the test does not run what it names")
			}
			if dirIno(t, here) != gone {
				t.Skip("this file system did not give the number again")
			}
			e.holds("personal/k.md", base["k.md"])
			if info, err := os.Lstat(here); err != nil || info.Mode().Perm() != perm {
				t.Errorf("its mode is %v, %v; it was %v", info.Mode(), err, perm)
			}
		})
	}
}

// A file only its owner may read stays one when another PC changes it, and
// every other permission stays with it. What is kept, nobody else may reach.
func TestD31AFileKeepsItsPermissions(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n", "k.md": "one\ntwo\nthree\nfour\n", "zz/a.md": "a\n"}
	const theirs, mine = "one\ntwo\nthree\nFOUR\n", "ONE\ntwo\nthree\nfour\n"
	mode := func(e *env, p string) fs.FileMode {
		info, err := os.Lstat(e.path(p))
		if err != nil {
			e.t.Fatal(err)
		}
		return info.Mode()
	}
	for _, perm := range []fs.FileMode{0o600, 0o400, 0o666, 0o755 | fs.ModeSetuid} {
		for _, how := range []string{"changed elsewhere", "changed here and there", "resolved", "taken back", "taken back from under one that was opened", "put back anew"} {
			t.Run(fmt.Sprintf("%v/%s", perm, how), func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.plane.publish(e.personal, base)
				e.looks(2)
				here, want := "personal/k.md", theirs
				if how == "changed here and there" {
					e.write(here, mine)
					want = "ONE\ntwo\nthree\nFOUR\n"
				}
				if how == "resolved" {
					e.write(here, "one\ntwo\nthree\nMINE\n")
				}
				if err := os.Chmod(e.path(here), perm); err != nil {
					t.Fatal(err)
				}
				if got := mode(e, here); got != perm {
					// A sandbox may take the bit away at once.
					t.Skipf("the file has the mode %v right after it was given %v", got, perm)
				}
				switch how {
				case "resolved":
					e.plane.publish(e.personal, with(base, "k.md", theirs))
					e.mustOnce()
					e.conflicting(e.personal, "k.md")
					if err := Resolve(context.Background(), e.stateDir, "k.md", false); err != nil {
						t.Fatal(err)
					}
				case "taken back", "taken back from under one that was opened", "put back anew":
					want = base["k.md"]
					e.failing("personal")
					e.syncer.fault = func(step, p string) error {
						if strings.HasSuffix(how, "opened") && step == "undo" && p == "k.md" {
							return os.Chmod(e.path(here), 0o777)
						}
						if how == "put back anew" && step == "undo" && p == "k.md" {
							// What stood there is gone from the staging
							// directory: it is made again.
							for _, f := range holdsUnder(t, e.path("personal/.aeos-tmp"), want) {
								if err := os.Remove(filepath.Join(e.path("personal/.aeos-tmp"), f)); err != nil {
									t.Fatal(err)
								}
							}
						}
						return nil
					}
					e.plane.publish(e.personal, with(base, "k.md", theirs, "zz/new.md", "n\n"))
					_ = e.once()
				default:
					e.plane.publish(e.personal, with(base, "k.md", theirs))
					e.mustOnce()
				}
				e.holds(here, want)
				wantMode := perm.Perm()
				if strings.HasPrefix(how, "taken back") {
					wantMode = perm // the file that was there
				}
				if got := mode(e, here); got != wantMode {
					t.Errorf("its mode is %v; it was %v", got, perm)
				}
				_ = filepath.WalkDir(e.path("personal/.aeos-kept"), func(p string, d fs.DirEntry, err error) error {
					if err == nil && d.IsDir() {
						if info, _ := d.Info(); info.Mode().Perm() != 0o700 {
							t.Errorf("%s has the mode %v", p, info.Mode())
						}
					}
					return nil
				})
			})
		}
	}
	// Closed to others while the Worker's file was at the path: what goes back
	// is not opened to them again, and neither is the file that was there, nor
	// a new one when it comes again.
	for _, c := range [][2]string{{"k.md", "narrowed"}, {"k.md", "made again"}, {"n.md", "narrowed"}, {"n.md", "made again"}} {
		at, how := c[0], c[1]
		t.Run("closed meanwhile/"+at+" "+how, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, base)
			e.looks(2)
			end, hit := e.failing("personal"), false
			e.syncer.fault = func(step, p string) error {
				if step == "after" && p == at && !hit {
					hit = true
					if how == "made again" {
						return errors.Join(os.WriteFile(e.path("x"), []byte("N\n"), 0o600), os.Rename(e.path("x"), e.path("personal/"+at)))
					}
					return os.Chmod(e.path("personal/"+at), 0o600)
				}
				return nil
			}
			e.plane.publish(e.personal, with(base, at, "N\n", "zz/new.md", "n\n"))
			_ = e.once()
			if !hit {
				t.Fatal("the file was not put: the test does not run what it names")
			}
			_ = filepath.WalkDir(e.path("personal"), func(p string, d fs.DirEntry, err error) error {
				if err == nil && filepath.Base(p) == at {
					if info, _ := d.Info(); info.Mode().Perm() != 0o600 {
						t.Errorf("undone, %s has the mode %v", p, info.Mode())
					}
				}
				return nil
			})
			end()
			e.someLooks(3)
			e.holds("personal/"+at, "N\n")
			if got := mode(e, "personal/"+at); got != 0o600 {
				t.Errorf("applied, its mode is %v", got)
			}
		})
	}
	// A directory the revision empties, and the undoing makes again: with the
	// mode it had, or, after a stop, when nothing tells that, for its owner only.
	for _, c := range []struct {
		was  fs.FileMode
		stop bool
		want fs.FileMode
	}{{0o700, false, 0o700}, {0o700, true, 0o700}, {0o755, false, 0o755}, {0o755, true, 0o700}} {
		stop := c.stop
		t.Run(fmt.Sprintf("a directory made again/%v, stopped %v", c.was, stop), func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, with(base, "d/s.md", "s\n"))
			e.looks(2)
			if err := os.Chmod(e.path("personal/d"), c.was); err != nil {
				t.Fatal(err)
			}
			e.failing("personal")
			gone := false
			e.syncer.fault = func(step, p string) error {
				if _, err := os.Lstat(e.path("personal/d")); errors.Is(err, fs.ErrNotExist) {
					gone = true
					if stop {
						panic(crash{})
					}
				}
				return nil
			}
			e.plane.publish(e.personal, with(base, "zz/new.md", "n\n"))
			e.stopAt(e.syncer.fault)
			if !gone {
				t.Fatal("the directory was not removed: the test does not run what it names")
			}
			if stop {
				e.restart()
				_ = e.once()
			}
			e.holds("personal/d/s.md", "s\n")
			if got := mode(e, "personal/d"); got.Perm() != c.want {
				t.Errorf("the directory has the mode %v, want %v", got, c.want)
			}
		})
	}
	// The kept directory holds files of directories others may not enter: one
	// that others may enter is closed to them before anything goes there.
	t.Run("the kept directory", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		e.plane.publish(e.personal, base)
		e.looks(2)
		if err := errors.Join(os.Mkdir(e.path("personal/.aeos-kept"), 0o755), os.Chmod(e.path("personal/.aeos-kept"), 0o755)); err != nil {
			t.Fatal(err)
		}
		e.plane.publish(e.personal, with(base, "k.md", ""))
		e.looks(1)
		if got := mode(e, "personal/.aeos-kept"); got.Perm() != 0o700 {
			t.Errorf("it has the mode %v", got)
		}
	})
	// The shared directory is received the same way.
	for _, undone := range []bool{false, true} {
		t.Run(fmt.Sprintf("shared/taken back %v", undone), func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.shared}
			e.plane.publish(e.shared, base)
			e.looks(2)
			if err := os.Chmod(e.path("shared/k.md"), 0o600); err != nil {
				t.Fatal(err)
			}
			want := theirs
			if undone {
				want = base["k.md"]
				e.failing("shared")
			}
			put := false
			e.syncer.fault = func(step, p string) error {
				if step == "after" && p == "k.md" {
					put = true
					if got := mode(e, "shared/k.md"); got != 0o600 {
						t.Errorf("at its path the new file has the mode %v", got)
					}
				}
				return nil
			}
			e.plane.publish(e.shared, with(base, "k.md", theirs, "zz/new.md", "n\n"))
			_ = e.once()
			e.holds("shared/k.md", want)
			if got := mode(e, "shared/k.md"); got != 0o600 || !put {
				t.Errorf("its mode is %v, put %v", got, put)
			}
		})
	}
	t.Run("a new file", func(t *testing.T) {
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		e.plane.publish(e.personal, base)
		e.looks(2)
		// What a file made in the test gets is what a new one is to have.
		e.write("other.md", "o\n")
		if got, want := mode(e, "personal/k.md"), mode(e, "other.md"); got != want {
			t.Errorf("its mode is %v, want %v", got, want)
		}
	})
}

// A mode changed in the instant between the Worker's reading of it and the
// exchange is a change of the file: the revision waits, and the next look sees
// the new mode.
func TestD31AModeChangedRightBeforeTheExchange(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n", "k.md": "K\n"})
	e.looks(2)
	hit := false
	e.syncer.fault = func(step, p string) error {
		if step == "exchange" && p == "k.md" && !hit {
			hit = true
			return os.Chmod(e.path("personal/k.md"), 0o600)
		}
		return nil
	}
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n", "k.md": "K2\n"})
	for range 4 {
		_ = e.once()
	}
	if !hit {
		t.Fatal("the exchange was not reached")
	}
	info, err := os.Stat(e.path("personal/k.md"))
	if err != nil || info.Mode().Perm() != 0o600 || fileHolds(t, e.path("personal/k.md")) != "K2\n" {
		t.Errorf("%v, %v", info, err)
	}
	if slices.Contains(e.unsure(e.personal), "k.md") {
		t.Error("the path is marked")
	}
}

// What a look put at a path is gone when the Worker starts again after a stop, and the user's new file there got its
// number: it has the permission bits its user gave it (R25-L1: it was taken for the one that was put there, which is
// closed to whom the file before it was closed). The other rows are what was put there, and that is closed, also where the
// journal does not say when it was made, for the system did not say so then.
func TestD31AFileOfItsUserWithTheNumberOfTheOneThatWasPutThere(t *testing.T) {
	for _, what := range []string{"another file, with its number", "another file", "what was put there, and its bits opened", "the same, and the journal does not say when it was made"} {
		t.Run(what, func(t *testing.T) { // (not in parallel: others would take the number)
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.peer("p.md", "P\n")
			r.looks(2)
			p := r.path("personal/p.md")
			must23(t, os.Chmod(p, 0o600))
			r.peer("p.md", "P 2\n")
			hit := false
			r.syncer.fault = func(step, at string) error {
				if at == "p.md" && fileHolds(t, p) == "P 2\n" { // the first step after the exchange
					hit = true
					panic(crash{})
				}
				return nil
			}
			if r.stoppable(func() { _ = r.once() }); !hit || fileHolds(t, p) != "P 2\n" {
				t.Fatalf("it was not put there: %q", fileHolds(t, p))
			}
			info, err := os.Lstat(p)
			must23(t, err)
			bits, want, text := fs.FileMode(0o755), fs.FileMode(0o755), "its user's\n"
			switch what {
			case "another file, with its number":
				r.rm("p.md")
				if !r.withNumber("p.md", fileID(info), text) {
					t.Skip("this file system does not give a number again")
				}
			case "another file":
				r.wr("other", text)
				r.mv("other", "p.md")
			case "the same, and the journal does not say when it was made":
				log := filepath.Join(r.recordsOf(r.personal), logFile)
				raw, err := os.ReadFile(log)
				must23(t, err)
				without := regexp.MustCompile(`,"born":"[^"]*"`).ReplaceAll(raw, nil)
				if len(without) == len(raw) {
					t.Fatalf("the journal says it nowhere: %s", raw)
				}
				must23(t, os.WriteFile(log, without, 0o600))
				fallthrough
			default:
				want, text = 0o600, "P 2\n"
			}
			must23(t, os.Chmod(p, bits))
			r.looks(1)
			if info, err = os.Lstat(p); err != nil || info.Mode().Perm() != want || fileHolds(t, p) != text {
				t.Errorf("it holds %q with %v, not %q with %v; %v; %s", fileHolds(t, p), info.Mode(), text, want, err, r.statusLines())
			}
		})
	}
}
