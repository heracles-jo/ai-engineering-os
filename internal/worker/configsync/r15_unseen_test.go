//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
)

// A failed look at a name says nothing of what is there. In each history one
// look of the Worker is run once for every time it asks the scope's directory
// what a name is (tree.observe), and that one question fails, once, with an
// error of the disk. Whatever the look makes of that, nothing is done on it:
// the next look, and those after what the user does then, come to the files, the record and the revision they come
// to where nothing failed.
func TestR15AFailedLookIsNoAnswer(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	type asked struct {
		call, p string
		n       int
	}
	for _, c := range []struct {
		name string
		// before leaves the scope as the look finds it; after is what the
		// user does once it ran.
		before, after func(e *env, sc *Scope, dir string)
	}{
		{
			// Codex R15-H3: taken for no file that cannot be read, a file
			// the revision removed was published again.
			"a file nobody may read goes with the revision",
			func(e *env, sc *Scope, dir string) {
				e.plane.publish(sc, map[string]string{"a.md": "A\n", "b.md": "B\n"})
				e.looks(2)
				_ = os.Chmod(e.path(dir+"/a.md"), 0)
				e.plane.publish(sc, map[string]string{"b.md": "B\n"})
			},
			func(e *env, _ *Scope, dir string) { _ = os.Chmod(e.path(dir+"/a.md"), 0o644) },
		},
		{
			// Taken for no directory at the mark's name, the scope was taken
			// for a new one: the removed file came back.
			"a directory at the name of the mark",
			func(e *env, sc *Scope, dir string) {
				e.plane.publish(sc, map[string]string{"a.md": "A\n", "b.md": "B\n"})
				e.looks(2)
				if sc.Kind == "user" {
					_ = os.Rename(e.path(dir+"/"+markFile), e.path("mark"))
				}
				e.write(dir+"/"+markFile+"/u.md", "u\n")
				e.remove(dir + "/a.md")
				e.write(dir+"/b.md", "mine\n")
			},
			func(e *env, sc *Scope, dir string) {
				_ = os.Rename(e.path(dir+"/"+markFile), e.path("aside"))
				if sc.Kind == "user" {
					_ = os.Rename(e.path("mark"), e.path(dir+"/"+markFile))
				}
			},
		},
		{
			"a stopped application is undone",
			func(e *env, sc *Scope, dir string) {
				first := map[string]string{"d/k.md": "K\n", "e.md": "E\n"}
				e.plane.publish(sc, first)
				e.looks(2)
				e.plane.publish(sc, map[string]string{"d/k.md": "K2\n", "d/a.md": "A\n"})
				if !e.crashAt("record", "") {
					e.t.Fatal("no stop before the revision was recorded")
				}
				e.plane.publish(sc, first)
				e.restart()
			},
			func(*env, *Scope, string) {},
		},
	} {
		for _, dir := range []string{"personal", "shared"} {
			t.Run(c.name+", "+dir, func(t *testing.T) {
				t.Parallel()
				// run is the history, the question fail failing in its look;
				// it returns the questions asked and the end.
				run := func(fail *asked) ([]asked, map[string]string) {
					e := newEnv(t)
					sc := e.shared
					if dir == "personal" {
						sc = e.personal
					}
					e.plane.scopes = []*Scope{sc}
					c.before(e, sc, dir)
					e.syncer.fault = nil
					var all []asked
					seen := map[string]int{}
					e.syncer.observe = func(call, p string) error {
						a := asked{call, p, seen[call+" "+p]}
						seen[call+" "+p]++
						all = append(all, a)
						if fail != nil && a == *fail {
							return syscall.EIO
						}
						return nil
					}
					_ = e.once()
					e.syncer.observe = nil
					_ = e.once()
					c.after(e, sc, dir)
					e.someLooks(4)
					l := e.ledger(sc)
					end := map[string]string{
						"the record": fmt.Sprint(l.Files, l.Held, l.Unplaced, l.Conflicts, l.Uncertain),
						"published":  fmt.Sprint(len(e.plane.published) > 0),
						"journal":    fmt.Sprint(e.journalLeft(sc)),
						"kept":       fmt.Sprint(len(e.keptOf(dir))),
					}
					for _, p := range names(t, e.path(dir)) {
						end["file "+p] = fileHolds(t, e.path(dir+"/"+p))
					}
					return all, end
				}
				all, want := run(nil)
				if len(all) == 0 {
					t.Fatal("nothing was asked: the test does not run what it names")
				}
				var ran atomic.Int32
				t.Run("each", func(t *testing.T) {
					for _, a := range all {
						t.Run(fmt.Sprintf("%s %s %d", a.call, a.p, a.n), func(t *testing.T) {
							t.Parallel()
							ran.Add(1)
							if _, got := run(&a); !maps.Equal(got, want) {
								t.Errorf("ends as\n%v\nand without the failure as\n%v", got, want)
							}
						})
					}
				})
				t.Logf("%d questions", ran.Load())
			})
		}
	}
}

// Codex R14-H3 in round 15: the edit's only copy is the one the Worker wrote
// down, and that cannot be read when the journal is to end. It is not gone:
// the journal stays, and once it can be read the edit is kept.
func TestR15TheOnlyCopyOfAnEditIsReadBeforeItIsDropped(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	text := func(first, last string) string { return first + "\n2\n3\n4\n5\n6\n" + last + "\n" }
	mine := text("1", "SEVEN")
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"m.md": text("1", "7")})
	e.looks(2)
	e.write("personal/m.md", mine)
	e.plane.publish(e.personal, map[string]string{"m.md": text("ONE", "7")})
	copyOf := filepath.Join(e.recordsOf(e.personal), keptDir, sha256Hex([]byte(mine)))
	if !e.stopAt(func(step, p string) error {
		if step != "after" || p != "m.md" {
			return nil
		}
		x := filepath.Join(t.TempDir(), "x")
		if err := errors.Join(os.WriteFile(x, []byte("x"), 0o644), os.Rename(x, e.path("personal/"+tmpDir+"/0")), os.Chmod(copyOf, 0)); err != nil {
			t.Fatal(err)
		}
		panic(crash{})
	}) {
		t.Fatal("the merge was not put in place")
	}
	e.restart()
	e.someLooks(2)
	if err := os.Chmod(copyOf, 0o600); err != nil {
		t.Errorf("the copy nobody could read is gone: %v", err)
	}
	e.someLooks(3)
	if !slices.ContainsFunc(e.keptOf("personal"), func(k kept) bool { return k.path == "m.md" && k.content == mine }) {
		t.Errorf("the edit is kept nowhere: %v", e.keptOf("personal"))
	}
	if e.journalLeft(e.personal) {
		t.Error("the journal is left")
	}
}

// Codex R15-H1: the journal beside a record of a Worker of before cannot be
// read when the look asks for it first, and can be a moment later. The look
// goes on with no record of that version: what it leaves in one, that Worker
// would read and not know (ledgerVersion).
func TestR15ARecordOfBeforeIsNotGoneOnWith(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	for _, dir := range []string{"personal", "shared"} {
		t.Run(dir, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.shared
			if dir == "personal" {
				sc = e.personal
			}
			e.plane.scopes = []*Scope{sc}
			e.plane.publish(sc, map[string]string{"a.md": "A\n"})
			e.looks(2)
			head := e.ledger(sc).GitCommit
			e.editRecord(sc, func(m map[string]any) { m["version"] = 2 })
			// An application that ended, its journal left behind.
			journal := filepath.Join(e.recordsOf(sc), journalFile)
			if err := os.WriteFile(journal, fmt.Appendf(nil, `{"version":1,"fromCommit":%q,"toCommit":%q,"changes":[]}`, head, head), 0o600); err != nil {
				t.Fatal(err)
			}
			e.plane.publish(sc, map[string]string{"a.md": "A2\n"})
			e.restart()
			if err := os.Chmod(journal, 0); err != nil {
				t.Fatal(err)
			}
			read := false
			e.syncer.observe = func(_, p string) error {
				if p == tmpDir && !read {
					read = true
					return os.Chmod(journal, 0o600)
				}
				return nil
			}
			begun := 0
			e.syncer.fault = func(string, string) error {
				if begun++; e.versionOf(sc) != ledgerVersion {
					t.Error("a revision is being applied beside a record of version 2")
				}
				return nil
			}
			e.someLooks(4)
			if !read || begun == 0 {
				t.Fatal("the test does not run what it names")
			}
			if v := e.versionOf(sc); v != ledgerVersion {
				t.Errorf("the record is of version %d", v)
			}
			e.holds(dir+"/a.md", "A2\n")
		})
	}
}

// Codex R15-H8: whether an earlier run left a staging directory cannot be
// told. The file system is asked before anything is taken up, and where it
// refuses the scope nothing is moved and nothing stored of it goes.
func TestR15WhatCannotBeLookedAtIsNotTakenUpUnasked(t *testing.T) {
	t.Parallel()
	for _, left := range []string{"the staging directory", "a copy written down"} {
		for _, sc := range []string{"personal", "shared"} {
			t.Run(left+", "+sc, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				scope := e.shared
				if sc == "personal" {
					scope = e.personal
				}
				e.plane.scopes = []*Scope{scope}
				e.plane.publish(scope, map[string]string{"a.md": "A\n"})
				e.looks(2)
				if left == "the staging directory" {
					e.write(sc+"/"+tmpDir+"/extra", "x\n")
				} else {
					at := filepath.Join(e.recordsOf(scope), keptDir)
					if err := errors.Join(os.MkdirAll(at, 0o700), os.WriteFile(filepath.Join(at, "c"), []byte("c\n"), 0o600)); err != nil {
						t.Fatal(err)
					}
				}
				was, stored := everything(t, e.path(sc)), everything(t, e.recordsOf(scope))
				noExchange(t, e.path(sc))
				// (Not a new Worker: this one was told yes, and is not told
				// of the refusal by its beginning.)
				failed := false
				e.syncer.observe = func(_, p string) error {
					if p == tmpDir && !failed {
						failed = true
						return syscall.EIO
					}
					return nil
				}
				e.someLooks(2)
				if diff := sameEverything(was, everything(t, e.path(sc))); diff != "" {
					t.Errorf("the directory changed: %s", diff)
				}
				if diff := sameEverything(stored, everything(t, e.recordsOf(scope))); diff != "" {
					t.Errorf("what is stored changed: %s", diff)
				}
			})
		}
	}
}

// The staging directory goes right before the file of an application that is
// undone is to be moved into it. The move finds nothing there to move to,
// which is not that the file is gone: it is taken back at the next look, and
// never published.
func TestR15TheStagingDirectoryGoneIsNotTheFileGone(t *testing.T) {
	t.Parallel()
	for _, dir := range []string{"personal", "shared"} {
		t.Run(dir, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.shared
			if dir == "personal" {
				sc = e.personal
			}
			e.plane.scopes = []*Scope{sc}
			first := map[string]string{"d/k.md": "K\n"}
			e.plane.publish(sc, first)
			e.looks(2)
			e.plane.publish(sc, map[string]string{"d/k.md": "K\n", "d/a.md": "A\n"})
			if !e.crashAt("record", "") {
				t.Fatal("no stop before the revision was recorded")
			}
			e.plane.publish(sc, first)
			e.restart()
			gone := false
			e.syncer.fault = func(step, p string) error {
				if step == "rename" && p == "d/a.md" && !gone {
					gone = true
					if err := os.Remove(e.path(dir + "/" + tmpDir)); err != nil {
						t.Errorf("the staging directory is not empty: %v", err)
					}
				}
				return nil
			}
			e.someLooks(4)
			if !gone {
				t.Fatal("the test does not run what it names")
			}
			if got := fileHoldsOrNone(e.path(dir), "d/a.md"); got != "" {
				t.Errorf("the file of the unfinished revision is there: %q", got)
			}
			e.nothingPublished()
			if e.journalLeft(sc) {
				t.Error("the journal is left")
			}
		})
	}
}

// Whether a file read under another spelling of its name is the file an age
// is of cannot be told: the age ends, as where it is another.
func TestR15AnAgeEndsWhereItsFileCannotBeLookedAt(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := os.WriteFile(filepath.Join(dir, "Notes.md"), []byte("half\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := root.Lstat("Notes.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, fails := range []bool{false, true} {
		s := &Syncer{ages: map[string]map[string]pathAge{"s": {"Notes.md": {digest: "half", stamp: stampOf(info)}}}}
		tr := tree{root: root, observe: func(string, string) error {
			if fails {
				return syscall.EIO
			}
			return nil
		}}
		// Another file by its identity: it says nothing of Notes.md.
		s.saw(tr, "s", "notes.md", "done", fileStamp{written: "v", id: "2"})
		if _, stays := s.ages["s"]["Notes.md"]; stays == fails {
			t.Errorf("the look fails %v: the age stays %v", fails, stays)
		}
	}
}

// Codex R15-M1: nothing says any more, right before the move, when the
// directory above the path was made. The revision is refused for that, as
// where it is found so before, and not for a change somebody made.
func TestR15ADirectoryWithoutATimeOfMakingIsSaidToBeThat(t *testing.T) {
	t.Parallel()
	for _, dir := range []string{"personal", "shared"} {
		for name, after := range map[string]string{"replaced": "b2\n", "removed": ""} {
			t.Run(dir+", a file "+name, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				sc := e.shared
				if dir == "personal" {
					sc = e.personal
				}
				e.plane.scopes = []*Scope{sc}
				e.plane.publish(sc, map[string]string{"a.md": "A\n", "d/b.md": "b1\n", "d/c.md": "C\n"})
				e.looks(2)
				next := map[string]string{"a.md": "A\n", "d/c.md": "C\n"}
				if after != "" {
					next["d/b.md"] = after
				}
				e.plane.publish(sc, next)
				was := everything(t, e.path(dir))
				came := false
				e.syncer.fault = func(step, p string) error {
					if step == "rename" && p == "d/b.md" && !came {
						came = true
						e.untold(dir, e.path(dir+"/d"))
					}
					return nil
				}
				_ = e.once()
				if !came {
					t.Fatal("the test does not run what it names")
				}
				if r := e.last(sc); !r.Failed || r.Reason != "apply.no_birth_time" {
					t.Errorf("the report: %+v; want failed, apply.no_birth_time", r)
				}
				if diff := sameEverything(was, everything(t, e.path(dir))); diff != "" {
					t.Errorf("the directory changed: %s", diff)
				}
				if e.journalLeft(sc) || len(e.unsure(sc)) != 0 {
					t.Errorf("a journal is left %v, marked %v", e.journalLeft(sc), e.unsure(sc))
				}
			})
		}
	}
}

// Codex R12-M1 in round 15: the directory of a scope is gone, or something
// else stands there, and an application that did not end is left. The status
// says that it waits, for what, and the way out. Without such a journal
// nothing waits (what stands there is said in any case: TestR18).
func TestR15TheStatusOfAScopeWithoutItsDirectory(t *testing.T) {
	t.Parallel()
	for _, dir := range []string{"personal", "shared"} {
		for _, stands := range []string{"nothing", "a file"} {
			for _, waits := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s, %s there, a journal left %v", dir, stands, waits), func(t *testing.T) {
					t.Parallel()
					e := newEnv(t)
					sc := e.shared
					if dir == "personal" {
						sc = e.personal
					}
					e.plane.scopes = []*Scope{sc}
					e.plane.publish(sc, map[string]string{"a.md": "A\n"})
					e.looks(2)
					if waits {
						e.plane.publish(sc, map[string]string{"a.md": "A2\n"})
						if !e.crashAt("record", "") {
							t.Fatal("no stop before the revision was recorded")
						}
					}
					if err := os.Rename(e.path(dir), e.path("aside")); err != nil {
						t.Fatal(err)
					}
					if stands == "a file" {
						e.write(dir, "x\n")
					}
					got := e.asked(sc)
					if got.Unasked || got.Unsupported != nil {
						t.Errorf("the status: %+v", got)
					}
					if !waits {
						if got.Waiting != "" {
							t.Errorf("the status says %q", got.Waiting)
						}
						return
					}
					for _, want := range []string{e.path(dir), wayOut, map[string]string{"nothing": "is not there", "a file": "is no directory"}[stands]} {
						if strings.Count(got.Waiting, want) != 1 {
							t.Errorf("the status says %q, without %q or not once", got.Waiting, want)
						}
					}
				})
			}
		}
	}
}

// A revision removes a file where a link stands now, or whose directory gave
// way to a file or a link. Nobody can say what comes to light there: it may be
// the file that was removed (TestR19AFileRemovedElsewhereIsHeldWhateverHidesIt).
// So a file the user makes there later waits for a word of theirs too, and
// config add publishes it.
//
// This test asked for the opposite until X18-2: that a file made there is new
// and goes out at once. The Worker cannot tell that file from the removed one,
// and the removed one went out as well.
func TestR15WhatIsMadeWhereAnUnseenFileWasRemovedWaits(t *testing.T) {
	t.Parallel()
	for _, now := range []string{"a link", "a file above it", "a link above it"} {
		t.Run(now, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"d/a.md": "A\n", "z.md": "z\n"})
			e.looks(2)
			at := e.path("personal/d")
			if now == "a link" {
				at += "/a.md"
			}
			if err := os.RemoveAll(at); err != nil {
				t.Fatal(err)
			}
			if now == "a file above it" {
				e.write("personal/d", "D\n")
			} else if err := os.Symlink(t.TempDir(), at); err != nil {
				t.Fatal(err)
			}
			e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
			e.mustOnce()
			if l := e.ledger(e.personal); len(l.Held) != 1 || !l.Held["d/a.md"] {
				t.Errorf("held %v", l.Held)
			}
			if err := os.Remove(at); err != nil {
				t.Fatal(err)
			}
			e.write("personal/d/a.md", "new\n")
			e.looks(4)
			if l := e.ledger(e.personal); !l.Held["d/a.md"] || l.Why["d/a.md"] != reason(whyHeld) {
				t.Errorf("held %v, the status %v", l.Held, l.Why)
			}
			for i := range e.plane.published {
				if got, has := e.plane.sentFiles(t, i)["d/a.md"]; has {
					t.Errorf("sent as %q before anybody asked for it", got)
				}
			}
			if _, err := Add(context.Background(), e.stateDir, []string{"d/a.md"}, false); err != nil {
				t.Fatal(err)
			}
			e.looks(4)
			if got := e.plane.sentFiles(t, len(e.plane.published)-1); got["d/a.md"] != "new\n" {
				t.Errorf("sent %v", got)
			}
		})
	}
}

// What opening a file says when it fails (unopened): of a regular file that
// may not be read, that it is there, unread; of what is no regular file,
// unsafe; and any other error is one, of the reading and of nothing at the
// path.
func TestR15OnlyAFileThatMayNotBeReadIsUnread(t *testing.T) {
	t.Parallel()
	asked := fmt.Errorf("%w: %w", errBirthUnasked, syscall.EACCES)
	for _, c := range []struct {
		plain  bool
		err    error
		unread bool
		fails  bool
	}{
		{true, syscall.EACCES, true, false},
		{true, syscall.EIO, false, true},
		{true, syscall.EMFILE, false, true},
		{true, asked, false, true},
		{false, syscall.EIO, false, false},
		{false, syscall.EACCES, false, false},
	} {
		o, err := unopened(object{ID: "1", plain: c.plain}, c.err)
		if (err != nil) != c.fails || o.unread != c.unread || !c.fails && (o.ID != "1" || o.Sum != unsafe) {
			t.Errorf("plain %v, %v: %+v, %v", c.plain, c.err, o, err)
		}
	}
}

// A path that waits, whose file the revision does not change, was put here:
// it is not told to be one that never was (blocked, which the record keeps as
// Unplaced), in the owner's scope or the shared one, marked or in conflict.
func TestR15APathThatWaitsIsNotTakenForOneNeverPutHere(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	yes, no := func(string) bool { return true }, func(string) bool { return false }
	was := map[string]string{"a.md": "1"}
	for _, c := range []struct {
		name     string
		target   map[string]string
		unplaced map[string]bool
		marks    func(string) bool
		want     bool
	}{
		{"as it was", was, nil, no, false},
		{"changed", map[string]string{"a.md": "2"}, nil, no, true},
		{"changed, and marked", map[string]string{"a.md": "2"}, nil, yes, false},
		{"as it was, never put here", was, map[string]bool{"a.md": true}, no, true},
		{"removed", nil, nil, no, false},
	} {
		out, err := tree{root: root}.plan(was, c.target, true, c.unplaced, yes, c.marks, func(string) bool { return false })
		if err != nil || out.blocked["a.md"] != c.want || !out.kept["a.md"] || len(out.changes) != 0 {
			t.Errorf("%s: %+v, %v; want blocked %v", c.name, out, err, c.want)
		}
	}
}

// Codex R12-M1 in round 15, what a person reads of a refused scope where an
// earlier run left something: a staging directory alone is no application
// that did not end; and the journal of an application of the Worker of before
// that ended is taken up under any mark, so that nobody is told to look for a
// former one: renaming the directory is enough, and the Worker goes on.
func TestR15WhatIsSaidOfWhatWasLeft(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		staged, journal, ended bool
		want                   string
	}{
		{true, false, false, "(files in .aeos-tmp)"},
		{false, true, false, "(an application that did not end)"},
		{true, true, false, "(an application that did not end, files in .aeos-tmp)"},
		{true, true, true, "(the journal of an application that ended, files in .aeos-tmp)"},
	} {
		for _, code := range []string{UnsupportedFileSystem, NoBirthTime, MarkIsDirectory} {
			got := Unsupported{Code: code, Dir: "d", Journal: c.journal, Staged: c.staged, Ended: c.ended}.Error()
			if !strings.Contains(got, "What an earlier run left there "+c.want+" is left") {
				t.Errorf("%s, %+v: %s", code, c, got)
			}
			if needs := strings.Contains(got, "former mark"); needs != (code == MarkIsDirectory && c.journal && !c.ended) {
				t.Errorf("%s, %+v: the former mark is asked for %v: %s", code, c, needs, got)
			}
		}
	}

	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.looks(2)
	head := e.ledger(e.personal).GitCommit
	e.editRecord(e.personal, func(m map[string]any) { m["version"] = 2 })
	if err := os.WriteFile(filepath.Join(e.recordsOf(e.personal), journalFile), fmt.Appendf(nil, `{"version":1,"fromCommit":%q,"toCommit":%q,"changes":[]}`, head, head), 0o600); err != nil {
		t.Fatal(err)
	}
	e.remove("personal/" + markFile)
	e.write("personal/"+markFile+"/u.md", "the user's\n")
	e.restart()
	e.someLooks(1)
	st := e.asked(e.personal)
	if st.Unsupported == nil || strings.Contains(st.Unsupported.Error(), "former mark") {
		t.Fatalf("the status says %+v", st.Unsupported)
	}
	if err := os.Rename(e.path("personal/"+markFile), e.path("personal/mine")); err != nil {
		t.Fatal(err)
	}
	e.plane.publish(e.personal, map[string]string{"a.md": "A2\n"})
	e.someLooks(3)
	e.holds("personal/a.md", "A2\n")
	if e.journalLeft(e.personal) {
		t.Error("the journal is left")
	}
}
