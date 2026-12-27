package configsync

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// These are the cases a review of ADR-016 found: a file that is not in
// the directory is published as removed only when it was there and
// somebody removed it.

// insensitive reports whether the file system of the test takes "A" for
// "a" (macOS, by default).
func insensitive(t *testing.T) bool {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "CaseProbe"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := os.Stat(filepath.Join(dir, "caseprobe"))
	return err == nil
}

func (e *env) unsynced() map[string]string {
	e.t.Helper()
	st, err := ReadStatus(e.stateDir)
	if err != nil {
		e.t.Fatal(err)
	}
	for _, s := range st {
		if s.Name == "personal" {
			return s.Unsynced
		}
	}
	e.t.Fatal("no status of the owner's own scope")
	return nil
}

func (e *env) nothingPublished() {
	e.t.Helper()
	if n := len(e.plane.published); n != 0 {
		e.t.Fatalf("the Worker published %d times: %s", n, e.commitText(e.plane.published[0].commit))
	}
}

// The record is of one directory. In another one, or in the same made
// anew, no file was removed: the files of the revision are written, a
// file that differs conflicts, and what else is there is held.
func TestADirectoryThatIsNotTheOneOfTheRecord(t *testing.T) {
	t.Parallel()
	files := map[string]string{"a.md": "a\n", "d/b.md": "b\n"}
	want := map[string]string{"personal/a.md": "a\n", "personal/d/b.md": "b\n"}

	t.Run("another directory is given", func(t *testing.T) {
		e, other := twoPCs(t, files)
		e.syncDir = filepath.Join(t.TempDir(), "elsewhere")
		e.syncer = e.newSyncer()
		e.looks(4)
		e.nothingPublished()
		e.wantFiles(want)
		e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
		other.looks(2)
		other.wantFiles(want)
		// From here it is a directory like any other.
		e.remove("personal/a.md")
		e.looks(2)
		other.mustOnce()
		other.wantFiles(map[string]string{"personal/d/b.md": "b\n"})
	})

	t.Run("the directory is made anew", func(t *testing.T) {
		e, other := twoPCs(t, files)
		if err := os.RemoveAll(e.path("personal")); err != nil {
			t.Fatal(err)
		}
		e.looks(4)
		e.nothingPublished()
		e.wantFiles(want)
		other.looks(2)
		other.wantFiles(want)
	})

	t.Run("the directory is empty for a while", func(t *testing.T) {
		// A volume that is not mounted: the directory is there, and
		// nothing is in it. Then the files are back, with the mark.
		e, other := twoPCs(t, files)
		aside := filepath.Join(t.TempDir(), "aside")
		if err := os.Rename(e.path("personal"), aside); err != nil {
			t.Fatal(err)
		}
		e.looks(3)
		e.nothingPublished()
		if err := os.RemoveAll(e.path("personal")); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(aside, e.path("personal")); err != nil {
			t.Fatal(err)
		}
		e.looks(3)
		e.nothingPublished()
		e.wantFilesButKept(want)
		// The record is of the empty directory by now: the mark that
		// came back is not the one it names.
		if kept := e.keptOf("personal"); len(kept) != 1 || kept[0].path != markFile {
			t.Errorf("kept aside: %v, want the mark that came back", kept)
		}
		e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
		other.looks(2)
		other.wantFiles(want)
	})

	t.Run("the directory holds something else", func(t *testing.T) {
		e, other := twoPCs(t, files)
		if err := os.RemoveAll(e.path("personal")); err != nil {
			t.Fatal(err)
		}
		e.write("personal/a.md", "an older one\n")
		e.write("personal/extra.md", "extra\n")
		// The commands do not act on a directory the Worker has not
		// looked at.
		if _, err := Add(context.Background(), e.stateDir, nil, true); err != ErrOtherDirectory {
			t.Fatalf("add: %v", err)
		}
		if err := Resolve(context.Background(), e.stateDir, "a.md", false); err != ErrOtherDirectory {
			t.Fatalf("resolve: %v", err)
		}
		e.looks(4)
		e.nothingPublished()
		e.wantFiles(map[string]string{"personal/a.md": "an older one\n", "personal/d/b.md": "b\n", "personal/extra.md": "extra\n"})
		l := e.ledger(e.personal)
		if c := l.Conflicts["a.md"]; c != (conflict{Mine: hashOf("an older one\n"), Theirs: hashOf("a\n")}) || len(l.Conflicts) != 1 {
			t.Fatalf("conflicts: %+v", l.Conflicts)
		}
		if !reflect.DeepEqual(l.Held, map[string]bool{"extra.md": true}) || len(l.Unplaced) != 0 {
			t.Fatalf("held %+v, not placed %+v", l.Held, l.Unplaced)
		}
		if err := Resolve(context.Background(), e.stateDir, "a.md", false); err != nil {
			t.Fatal(err)
		}
		e.looks(3)
		e.nothingPublished()
		other.looks(2)
		other.wantFiles(want)
	})

	t.Run("and the scope has moved on", func(t *testing.T) {
		// Another PC removed a file. This PC comes back with a
		// directory that is not the one of its record and still holds
		// that file, in an older form: the record and the head change
		// at the same look. The file is not the platform's, and nobody
		// asked for it to be published: it would bring back what was
		// removed.
		e, other := twoPCs(t, files)
		other.remove("personal/a.md")
		other.looks(2)
		published := len(e.plane.published)
		if err := os.RemoveAll(e.path("personal")); err != nil {
			t.Fatal(err)
		}
		e.write("personal/a.md", "an older one\n")
		e.looks(4)
		if n := len(e.plane.published); n != published {
			t.Fatalf("published %d times more: %s", n-published, e.commitText(e.plane.published[n-1].commit))
		}
		e.wantFiles(map[string]string{"personal/a.md": "an older one\n", "personal/d/b.md": "b\n"})
		if l := e.ledger(e.personal); !reflect.DeepEqual(l.Held, map[string]bool{"a.md": true}) || len(l.Unplaced) != 0 || len(l.Conflicts) != 0 {
			t.Fatalf("held %+v, not placed %+v, conflicts %+v", l.Held, l.Unplaced, l.Conflicts)
		}
		other.looks(2)
		other.wantFiles(map[string]string{"personal/d/b.md": "b\n"})
	})

	t.Run("the directory was empty at the first look", func(t *testing.T) {
		// What comes to be in it later, without the mark, was there
		// before: it is held, not published.
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		e.mustOnce()
		if err := os.RemoveAll(e.path("personal")); err != nil {
			t.Fatal(err)
		}
		e.write("personal/x.md", "was on the volume\n")
		e.looks(3)
		e.nothingPublished()
		if got := e.unsynced(); !reflect.DeepEqual(got, map[string]string{"x.md": whyHeld}) {
			t.Fatalf("not sent: %+v", got)
		}
	})

	t.Run("the mark is a link", func(t *testing.T) {
		// To a file that says what the mark said: a link is not what
		// the Worker wrote. It is not the Worker's to delete either
		// (Codex R9-H6): it is kept, as the link it is, and the mark
		// is written anew.
		e, _ := twoPCs(t, files)
		mark := e.path("personal/" + markFile)
		said, err := os.ReadFile(mark)
		if err != nil {
			t.Fatal(err)
		}
		e.remove("personal/" + markFile)
		e.write("personal/.copy", string(said))
		if err := os.Symlink(".copy", mark); err != nil {
			t.Fatal(err)
		}
		e.remove("personal/a.md")
		e.looks(3)
		e.nothingPublished()
		e.wantFilesButKept(map[string]string{"personal/a.md": "a\n", "personal/d/b.md": "b\n", "personal/.copy": string(said)})
		if info, err := os.Lstat(mark); err != nil || !info.Mode().IsRegular() {
			t.Fatalf("the mark after: %v, %v", info, err)
		}
		kept, _ := filepath.Glob(e.path("personal/" + asideDir + "/*/" + markFile))
		if len(kept) != 1 {
			t.Fatalf("the link that stood at the mark's name is kept at %v", kept)
		}
		if to, err := os.Readlink(kept[0]); err != nil || to != ".copy" {
			t.Fatalf("what is kept is not the link: %q, %v", to, err)
		}
	})

	t.Run("and the files cannot be written yet", func(t *testing.T) {
		// Writing fails (a full disk): the files stay missing, and
		// missing is still not removed.
		e, other := twoPCs(t, files)
		if err := os.RemoveAll(e.path("personal")); err != nil {
			t.Fatal(err)
		}
		e.syncer.fault = func(step, _ string) error {
			if step == "stage" {
				return os.ErrDeadlineExceeded
			}
			return nil
		}
		e.looks(4)
		e.nothingPublished()
		e.wantFiles(map[string]string{})
		if l := e.ledger(e.personal); len(l.Unplaced) != 2 {
			t.Fatalf("not placed: %+v", l.Unplaced)
		}
		// The writing failed like an application: reported as such.
		head := e.personal.Head.ID
		e.wantReport(e.personal, Report{AppliedRevisionID: head, Failed: true, FailedRevisionID: head, Reason: "apply.failed", Drift: 2})
		e.syncer.fault = nil
		e.looks(2)
		e.nothingPublished()
		e.wantFiles(want)
		other.looks(2)
		other.wantFiles(want)
	})
}

// A revision that renames a file to another spelling of its name, on a
// file system that takes one for the other, removes one and writes the
// other: the file is not lost, and its absence is not published.
func TestAFileRenamedToAnotherSpelling(t *testing.T) {
	t.Parallel()
	before := map[string]string{"Foo.txt": "foo\n", "k.md": "k\n"}
	after := map[string]string{"foo.txt": "foo\n", "k.md": "k\n"}
	want := map[string]string{"personal/foo.txt": "foo\n", "personal/k.md": "k\n"}

	t.Run("by a revision", func(t *testing.T) {
		e, _ := twoPCs(t, before)
		e.plane.publish(e.personal, after)
		e.looks(4)
		e.nothingPublished()
		e.wantFiles(want)
		e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
	})

	t.Run("and back", func(t *testing.T) {
		e, _ := twoPCs(t, after)
		e.plane.publish(e.personal, before)
		e.looks(4)
		e.nothingPublished()
		e.wantFiles(map[string]string{"personal/Foo.txt": "foo\n", "personal/k.md": "k\n"})
	})

	t.Run("of a directory", func(t *testing.T) {
		e, _ := twoPCs(t, map[string]string{"Dir/x.md": "x\n", "Dir/y.md": "y\n"})
		e.plane.publish(e.personal, map[string]string{"dir/x.md": "x\n", "dir/y.md": "y2\n"})
		e.looks(4)
		e.nothingPublished()
		e.wantFiles(map[string]string{"personal/dir/x.md": "x\n", "personal/dir/y.md": "y2\n"})
	})

	t.Run("by a revision, of a file changed here", func(t *testing.T) {
		e, other := twoPCs(t, before)
		e.write("personal/Foo.txt", "mine\n")
		e.plane.publish(e.personal, after)
		e.looks(4)
		e.nothingPublished()
		l := e.ledger(e.personal)
		if c, ok := l.Conflicts["Foo.txt"]; !ok || c.Mine != hashOf("mine\n") || c.Theirs != "" {
			t.Fatalf("conflicts: %+v", l.Conflicts)
		}
		if got := e.listing()["personal/Foo.txt"]; got != "mine\n" {
			t.Fatalf("the file changed here holds %q", got)
		}
		if insensitive(t) {
			// The new name cannot be written while the old one is there.
			if !l.Unplaced["foo.txt"] || e.unsynced()["foo.txt"] != whyUnsafe {
				t.Fatalf("not placed %+v, not sent %+v", l.Unplaced, e.unsynced())
			}
		}
		if err := Resolve(context.Background(), e.stateDir, "Foo.txt", false); err != nil {
			t.Fatal(err)
		}
		e.looks(3)
		e.nothingPublished()
		e.wantFiles(want)
		other.looks(2)
		other.wantFiles(want)
	})

	t.Run("here", func(t *testing.T) {
		e, other := twoPCs(t, before)
		if err := os.Rename(e.path("personal/Foo.txt"), e.path("personal/foo.txt")); err != nil {
			t.Fatal(err)
		}
		e.looks(3)
		if len(e.plane.published) != 1 || len(e.unsynced()) != 0 {
			t.Fatalf("published %d times, not sent %+v", len(e.plane.published), e.unsynced())
		}
		e.wantFiles(want)
		other.mustOnce()
		other.wantFiles(want)
	})
}

// A directory that is there under another spelling of its name is not the
// directory of the revision: nothing is written through it, and so
// nothing of the revision is taken for a file under another name, or for
// one that was removed.
func TestADirectoryUnderAnotherSpelling(t *testing.T) {
	t.Parallel()
	if !insensitive(t) {
		t.Skip("the file system tells one spelling from another: the two are two directories")
	}
	settle := func(t *testing.T, e *env, from, to string) {
		t.Helper()
		if err := os.Rename(e.path(from), e.path(to)); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("of the user's, before the revision", func(t *testing.T) {
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		e.write("personal/Claude/b.json", "mine\n")
		e.plane.publish(e.personal, map[string]string{"claude/a.json": "a\n", "claude/b.json": "b\n", "k.md": "k\n"})
		e.looks(4)
		e.nothingPublished()
		e.wantFiles(map[string]string{"personal/Claude/b.json": "mine\n", "personal/k.md": "k\n"})
		l := e.ledger(e.personal)
		if !reflect.DeepEqual(l.Unplaced, map[string]bool{"claude/a.json": true, "claude/b.json": true}) {
			t.Fatalf("not placed: %+v", l.Unplaced)
		}
		if not := e.unsynced(); not["claude/a.json"] != whyUnsafe || not["claude/b.json"] != whyUnsafe {
			t.Fatalf("not sent: %+v", not)
		}
		// The commands do not write through it either.
		if err := Resolve(context.Background(), e.stateDir, "claude/a.json", false); err == nil {
			t.Fatal("resolve wrote a file under another spelling of its directory")
		}
		if err := Resolve(context.Background(), e.stateDir, "claude/b.json", false); err == nil {
			t.Fatal("resolve replaced a file under another spelling")
		}
		e.wantFiles(map[string]string{"personal/Claude/b.json": "mine\n", "personal/k.md": "k\n"})
		// Its owner gives the directory the name the revision has.
		settle(t, e, "personal/Claude", "personal/claude")
		e.looks(4)
		e.nothingPublished()
		e.wantFiles(map[string]string{"personal/claude/a.json": "a\n", "personal/claude/b.json": "mine\n", "personal/k.md": "k\n"})
		l = e.ledger(e.personal)
		if c := l.Conflicts["claude/b.json"]; c != (conflict{Mine: hashOf("mine\n"), Theirs: hashOf("b\n")}) || len(l.Unplaced) != 0 {
			t.Fatalf("conflicts %+v, not placed %+v", l.Conflicts, l.Unplaced)
		}
	})

	t.Run("renamed by a revision while a file of the user's is in it", func(t *testing.T) {
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		e.write("personal/Dir/keep.md", "the user's\n")
		e.plane.publish(e.personal, map[string]string{"Dir/x.md": "x\n"})
		e.looks(2)
		e.plane.publish(e.personal, map[string]string{"dir/x.md": "x\n"})
		e.looks(3)
		// A later revision adds a file there.
		e.plane.publish(e.personal, map[string]string{"dir/x.md": "x\n", "dir/new.md": "new\n"})
		e.looks(4)
		e.nothingPublished()
		e.wantFiles(map[string]string{"personal/Dir/keep.md": "the user's\n"})
		if l := e.ledger(e.personal); !reflect.DeepEqual(l.Unplaced, map[string]bool{"dir/x.md": true, "dir/new.md": true}) {
			t.Fatalf("not placed: %+v", l.Unplaced)
		}
		settle(t, e, "personal/Dir", "personal/dir")
		e.looks(4)
		e.nothingPublished()
		e.wantFiles(map[string]string{"personal/dir/keep.md": "the user's\n", "personal/dir/x.md": "x\n", "personal/dir/new.md": "new\n"})
		if l := e.ledger(e.personal); len(l.Unplaced) != 0 || !l.Held["dir/keep.md"] {
			t.Fatalf("not placed %+v, held %+v", l.Unplaced, l.Held)
		}
	})
}

// A revision that has a directory where the one before had a file, or a
// file where it had a directory.
func TestARevisionMakesAFileADirectory(t *testing.T) {
	t.Parallel()
	file := map[string]string{"a": "a file\n", "k.md": "k\n"}
	dir := map[string]string{"a/b.md": "b\n", "a/c/d.md": "d\n", "k.md": "k\n"}

	for _, tc := range []struct {
		name         string
		before, then map[string]string
	}{
		{"a file becomes a directory", file, dir},
		{"a directory becomes a file", dir, file},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, _ := twoPCs(t, tc.before)
			e.plane.publish(e.personal, tc.then)
			e.looks(4)
			e.nothingPublished()
			want := map[string]string{}
			for p, content := range tc.then {
				want["personal/"+p] = content
			}
			e.wantFiles(want)
			e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
		})
		t.Run(tc.name+", and the application fails", func(t *testing.T) {
			e, _ := twoPCs(t, tc.before)
			e.plane.publish(e.personal, tc.then)
			e.syncer.fault = func(step, _ string) error {
				if step == "record" {
					return os.ErrDeadlineExceeded
				}
				return nil
			}
			e.mustOnce()
			want := map[string]string{}
			for p, content := range tc.before {
				want["personal/"+p] = content
			}
			e.wantFiles(want)
			e.nothingPublished()
		})
	}

	t.Run("with a file of the user's in the directory", func(t *testing.T) {
		e, other := twoPCs(t, dir)
		e.write("personal/a/mine.md", "mine\n")
		e.plane.publish(e.personal, file)
		e.looks(4)
		e.nothingPublished()
		e.wantFiles(map[string]string{"personal/a/mine.md": "mine\n", "personal/k.md": "k\n"})
		if got := e.unsynced(); !reflect.DeepEqual(got, map[string]string{"a": whyUnsafe, "a/mine.md": "path.case_conflict"}) {
			t.Fatalf("not sent: %+v", got)
		}
		if l := e.ledger(e.personal); !l.Unplaced["a"] {
			t.Fatalf("not placed: %+v", l.Unplaced)
		}
		// The user moves the file and removes the directory. The file of
		// the revision was never there: it is written, not removed.
		if err := os.Rename(e.path("personal/a/mine.md"), e.path("personal/mine.md")); err != nil {
			t.Fatal(err)
		}
		e.remove("personal/a")
		e.looks(3)
		want := map[string]string{"personal/a": "a file\n", "personal/k.md": "k\n", "personal/mine.md": "mine\n"}
		e.wantFiles(want)
		other.mustOnce()
		other.wantFiles(want)
		if l := e.ledger(e.personal); len(l.Unplaced) != 0 || len(e.unsynced()) != 0 {
			t.Fatalf("not placed %+v, not sent %+v", l.Unplaced, e.unsynced())
		}
	})
}

// A new file whose path cannot be in one revision with a file the
// revision has is left out by itself: the other changes are published.
func TestANewFileInTheWayOfAFileOfTheRevision(t *testing.T) {
	t.Parallel()
	t.Run("a file where the revision has a directory", func(t *testing.T) {
		e, other := twoPCs(t, map[string]string{"a/b.md": "b\n", "k.md": "k\n"})
		e.remove("personal/a/b.md")
		e.remove("personal/a")
		e.write("personal/a", "a file now\n")
		e.write("personal/other.md", "other\n")
		e.looks(3)
		if got := e.unsynced(); !reflect.DeepEqual(got, map[string]string{"a": "path.case_conflict", "a/b.md": whyUnsafe}) {
			t.Fatalf("not sent: %+v", got)
		}
		if len(e.plane.published) != 1 {
			t.Fatalf("published %d times", len(e.plane.published))
		}
		other.mustOnce()
		other.wantFiles(map[string]string{"personal/a/b.md": "b\n", "personal/k.md": "k\n", "personal/other.md": "other\n"})
	})

	t.Run("another spelling of a name of the revision", func(t *testing.T) {
		if insensitive(t) {
			t.Skip("this file system does not hold both names")
		}
		e, other := twoPCs(t, map[string]string{"readme.md": "r\n", "docs/x.md": "x\n"})
		e.write("personal/README.md", "R\n")
		e.write("personal/Docs/y.md", "y\n")
		e.write("personal/other.md", "other\n")
		e.looks(3)
		if got := e.unsynced(); !reflect.DeepEqual(got, map[string]string{"README.md": "path.case_conflict", "Docs/y.md": "path.case_conflict"}) {
			t.Fatalf("not sent: %+v", got)
		}
		if len(e.plane.published) != 1 {
			t.Fatalf("published %d times", len(e.plane.published))
		}
		other.mustOnce()
		other.wantFiles(map[string]string{"personal/readme.md": "r\n", "personal/docs/x.md": "x\n", "personal/other.md": "other\n"})
	})
}

func TestCollisions(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		names []string
		fresh string // the new ones, by space
		want  []string
	}{
		{"nothing collides", []string{"a/b", "a/c", "d"}, "a/c d", nil},
		{"another case of a file of the revision", []string{"README.md", "readme.md"}, "README.md", []string{"README.md"}},
		{"the same, the revision's sorting first", []string{"Readme.md", "readme.md"}, "readme.md", []string{"readme.md"}},
		{"a file where the revision has a directory", []string{"a", "a/b"}, "a", []string{"a"}},
		{"a directory where the revision has a file", []string{"a", "a/b", "a/c/d"}, "a/b a/c/d", []string{"a/b", "a/c/d"}},
		{"another case of a directory", []string{"Dir/x", "dir/y", "dir/z"}, "Dir/x dir/z", []string{"Dir/x"}},
		{"deeper", []string{"p/Q/r", "p/q/s"}, "p/q/s", []string{"p/q/s"}},
		{"both new: the first stays", []string{"Foo", "foo", "k"}, "Foo foo", []string{"foo"}},
		{"both new, a file and a directory: the file stays", []string{"n", "n/m"}, "n n/m", []string{"n/m"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fresh := map[string]bool{}
			for _, p := range strings.Fields(tc.fresh) {
				fresh[p] = true
			}
			if got := collisions(tc.names, func(p string) bool { return fresh[p] }); !reflect.DeepEqual(got, tc.want) && (len(got) != 0 || len(tc.want) != 0) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// The other side of a conflict is what the revision has now, also when
// the file could not be looked at while the revision moved.
func TestAConflictFollowsTheRevision(t *testing.T) {
	t.Parallel()
	e, other := twoPCs(t, map[string]string{"f.md": "base\n"})
	other.write("personal/f.md", "theirs, first\n")
	other.looks(2)
	e.write("personal/f.md", "mine\n")
	e.mustOnce()
	if l := e.ledger(e.personal); l.Conflicts["f.md"] != (conflict{Base: hashOf("base\n"), Mine: hashOf("mine\n"), Theirs: hashOf("theirs, first\n")}) {
		t.Fatalf("conflicts: %+v", l.Conflicts)
	}
	e.remove("personal/f.md")
	if err := os.Symlink("elsewhere", e.path("personal/f.md")); err != nil {
		t.Fatal(err)
	}
	e.mustOnce()
	other.write("personal/f.md", "theirs, second\n")
	other.looks(2)
	e.mustOnce()
	// This side is still the file that was there last: a link is none.
	if c := e.ledger(e.personal).Conflicts["f.md"]; c.Theirs != hashOf("theirs, second\n") || c.Mine != hashOf("mine\n") {
		t.Fatalf("the conflict after the revision moved: %+v", c)
	}
	// The file comes back as what the revision had before.
	e.remove("personal/f.md")
	e.write("personal/f.md", "theirs, first\n")
	e.mustOnce()
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID, Drift: 1, Conflicts: []Conflict{
		{Path: "f.md", Base: hashOf("base\n"), Mine: hashOf("theirs, first\n"), Theirs: hashOf("theirs, second\n")},
	}})
	// And as what it has now: no conflict is left, and none was ever
	// reported with the same content on both sides.
	e.write("personal/f.md", "theirs, second\n")
	e.mustOnce()
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
	for _, r := range e.plane.reports {
		for _, c := range r.Conflicts {
			if c.Mine == c.Theirs {
				t.Fatalf("a conflict of a file that is the same on both sides was reported: %+v", c)
			}
		}
	}
	e.nothingPublished()
}

// Changes wait for one look, not for the scope to stand still: another PC
// that publishes all the time does not keep this one from publishing.
func TestAScopeThatMovesDoesNotKeepAPCFromPublishing(t *testing.T) {
	t.Parallel()
	e, other := twoPCs(t, map[string]string{"a.md": "a\n", "b.md": "b\n"})
	e.write("personal/mine.md", "mine\n")
	e.mustOnce()
	other.write("personal/b.md", "b, changed\n")
	other.looks(2)
	e.mustOnce()
	if len(e.plane.published) != 1 {
		t.Fatalf("published %d times", len(e.plane.published))
	}
	other.mustOnce()
	other.wantFiles(map[string]string{"personal/a.md": "a\n", "personal/b.md": "b, changed\n", "personal/mine.md": "mine\n"})
}

// A scope that is shown without a head though a revision of it is applied
// is not published to.
func TestAScopeShownWithoutItsHead(t *testing.T) {
	t.Parallel()
	e, _ := twoPCs(t, map[string]string{"a.md": "a\n"})
	head := e.personal.Head
	e.write("personal/mine.md", "mine\n")
	e.personal.Head = nil
	e.looks(3)
	e.nothingPublished()
	e.wantFiles(map[string]string{"personal/a.md": "a\n", "personal/mine.md": "mine\n"})
	e.personal.Head = head
	e.looks(2)
	if len(e.plane.published) != 1 {
		t.Fatalf("published %d times", len(e.plane.published))
	}
}
