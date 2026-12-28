//go:build darwin || linux

package configsync

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// after runs do on the two names of the question asked in dir once the file
// system has said that it exchanged them, until the test ends; and returns
// how often it was asked.
func after(t *testing.T, dir string, do func(a, b string) error) *int {
	t.Helper()
	asked := new(int)
	probeSteps.Store(dir, func(step string) error {
		if step != "exchanged" {
			return nil
		}
		*asked++
		found, err := filepath.Glob(filepath.Join(dir, tmpDir, probePrefix+"*"))
		if err != nil || len(found) != 1 {
			t.Errorf("the directory of the question: %v, %v", found, err)
			return nil
		}
		names := [2]string{filepath.Join(found[0], "a"), filepath.Join(found[0], "b")}
		for _, p := range names {
			if info, err := os.Lstat(p); err != nil || info.Mode().Perm() != 0o600 {
				t.Errorf("a file of the question is not this account's alone: %v, %v", info, err)
			}
		}
		if err := do(names[0], names[1]); err != nil {
			t.Error(err)
		}
		return nil
	})
	t.Cleanup(func() { probeSteps.Delete(dir) })
	return asked
}

// anew makes the file at p another object with the same content.
func anew(p string) error {
	holds, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	fresh := filepath.Join(filepath.Dir(p), "fresh")
	return errors.Join(os.WriteFile(fresh, holds, 0o644), os.Rename(fresh, p))
}

// replaced leaves what FAT32 on macOS leaves of an exchange it says it made:
// a rename that replaced (a is gone, b is the file a was). The identity of a
// file there is where its content lies, so it is another once the file is
// written, and the handle held says the same one as the name (seen on an image
// of it).
func replaced(a, _ string) error { return os.Remove(a) }

// A file system that says yes to the exchange and does something else (X17-2),
// or somebody who is at the files of the question meanwhile (Codex R16-M1).
// Yes is said only where each name was seen to hold the file it is to hold,
// as it was written; no, only where the names were seen as a rename that was
// not made, or one that replaced, leaves them. Anything else is no answer: a
// name that cannot be looked at, another object though it holds the same, the
// file of the question with other content. The question takes away its own
// files as it wrote them, and nothing else.
func TestR17AFileSystemThatSaysYesAndReplacesIsRefused(t *testing.T) {
	t.Parallel()
	const theirs = "somebody's\n"
	write := func(p string) error { return os.WriteFile(p, []byte(theirs), 0o644) }
	for name, c := range map[string]struct {
		do      func(a, b string) error
		refused bool
		theirs  int    // the files that hold what somebody wrote
		stay    int    // the files that stay
		unseen  string // the name that cannot be looked at from then on
	}{
		"replaced": {do: replaced, refused: true},
		"not made": {do: func(a, b string) error {
			return errors.Join(os.Rename(a, a+"0"), os.Rename(b, a), os.Rename(a+"0", b))
		}, refused: true},
		"b holds something else":           {do: func(a, b string) error { return errors.Join(os.Remove(a), write(b)) }, theirs: 1, stay: 1},
		"b is gone":                        {do: func(_, b string) error { return os.Remove(b) }},
		"both are gone":                    {do: func(a, b string) error { return errors.Join(os.Remove(a), os.Remove(b)) }},
		"exchanged, and a written over":    {do: func(a, _ string) error { return write(a) }, theirs: 1, stay: 1},
		"exchanged, and b written over":    {do: func(_, b string) error { return write(b) }, theirs: 1, stay: 1},
		"exchanged, and both cut to none":  {do: func(a, b string) error { return errors.Join(os.Truncate(a, 0), os.Truncate(b, 0)) }, stay: 2},
		"exchanged, and both made again":   {do: func(a, b string) error { return errors.Join(anew(a), anew(b)) }, stay: 2},
		"replaced, and b made again":       {do: func(a, b string) error { return errors.Join(os.Remove(a), anew(b)) }, stay: 1},
		"exchanged, a cannot be looked at": {do: func(string, string) error { return nil }, unseen: "look a", stay: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			asked, err := askedAfter(t, dir, c.do, c.unseen)
			if asked != 1 {
				t.Fatalf("the exchange was asked %d times", asked)
			}
			if err == nil || errors.Is(err, errNoSwap) != c.refused {
				t.Errorf("the question answered %v; want a refusal: %v, and never yes", err, c.refused)
			}
			if got := holdsUnder(t, dir, theirs); len(got) != c.theirs {
				t.Errorf("somebody's files: %v, want %d", got, c.theirs)
			}
			if left, _ := filepath.Glob(filepath.Join(dir, tmpDir, "*", "*")); len(left) != c.stay {
				t.Errorf("left of the question: %v, want %d", left, c.stay)
			}
			if left, _ := os.ReadDir(dir); len(left) != min(c.stay, 1) {
				t.Errorf("left in the directory: %v", left)
			}
		})
	}
}

// askedAfter asks the question in dir, with do run on its two names once they
// were exchanged; looking at the name of unseen ("look a", ...) fails from then
// on, "" for none. It returns how often do was run, and the answer.
func askedAfter(t *testing.T, dir string, do func(a, b string) error, unseen string) (int, error) {
	t.Helper()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	asked := after(t, dir, do)
	inner, _ := probeSteps.Load(dir)
	probeSteps.Store(dir, func(step string) error {
		if step == unseen && *asked > 0 {
			return syscall.EIO
		}
		return inner.(func(string) error)(step)
	})
	err = tree{root: root}.probe()
	return *asked, err
}

// The rename to a free name left the file at the old name as well, and that
// name cannot be looked at (R16-M1): that it is gone was not seen.
func TestR20ANameThatCannotBeLookedAtIsNotGone(t *testing.T) {
	t.Parallel()
	for _, fails := range []bool{false, true} {
		dir := t.TempDir()
		root, err := os.OpenRoot(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()
		linked := false
		probeSteps.Store(dir, func(step string) error {
			moved, _ := filepath.Glob(filepath.Join(dir, tmpDir, probePrefix+"*", "c"))
			if len(moved) == 1 && !linked {
				linked = true
				if err := os.Link(moved[0], filepath.Join(filepath.Dir(moved[0]), "a")); err != nil {
					t.Error(err)
				}
			}
			if linked && fails && step == "look a" {
				return syscall.EIO
			}
			return nil
		})
		t.Cleanup(func() { probeSteps.Delete(dir) })
		if err := (tree{root: root}).probe(); err == nil || errors.Is(err, errNoSwap) || !linked {
			t.Errorf("the question answered %v (the looking fails: %v; the name was left: %v), want no answer", err, fails, linked)
		}
	}
}

// What the user sees of it is what every scope without an exchange shows: it
// is refused, it is asked once and not at every look, nothing is done in the
// directory, and nothing of the questions stays there, the status's included.
func TestR17AScopeOnSuchAFileSystemIsRefusedAsAnyOther(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.shared
			if kind == "personal" {
				sc = e.personal
			}
			e.plane.scopes = []*Scope{sc}
			e.plane.publish(sc, map[string]string{"m.md": "M\n"})
			e.write(kind+"/mine.md", "mine\n")
			dir := e.path(kind)
			asked := after(t, dir, replaced)
			was := everything(t, dir)
			e.looks(3)
			if *asked != 1 {
				t.Errorf("asked %d times in three looks, want once", *asked)
			}
			st := e.asked(sc)
			if st.Unsupported == nil || st.Unsupported.Code != UnsupportedFileSystem || st.Unasked || st.Seq != 0 {
				t.Errorf("the status: %+v; want the scope refused, and nothing applied", st)
			}
			if diff := sameEverything(was, everything(t, dir)); diff != "" {
				t.Errorf("the directory changed: %s", diff)
			}
			e.nothingPublished()
		})
	}
}

// A file of the question that holds nothing yet (the disk was full when it was
// to be written) is as the question wrote it, and is taken away.
func TestR17AnEmptyFileOfTheQuestionIsTakenAway(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	written := 0
	probeSteps.Store(dir, func(step string) error {
		if step == "write" {
			if written++; written == 2 {
				return syscall.ENOSPC
			}
		}
		return nil
	})
	t.Cleanup(func() { probeSteps.Delete(dir) })
	if err := (tree{root: root}).probe(); !errors.Is(err, syscall.ENOSPC) {
		t.Errorf("the question: %v, want that the disk is full", err)
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("left in the directory: %v", left)
	}
}

// The question is asked in the staging directory, where the owner excepted what
// somebody's own hand does in that instant (decision 31, boundary 2), and nowhere
// else: its files are removed by name, and nothing closes the instant before that
// (Codex R17-H5). One that is not there is made for it and goes with it, also under a
// journal whose own is gone, for which it does not stand: the recovery goes by the
// identity in the journal. Where nothing can be made at that name nothing is asked,
// and nothing is done in the scope; the status says what to do, and then it goes on.
func TestR22TheQuestionIsAskedInTheStagingDirectoryOrNotAtAll(t *testing.T) {
	t.Parallel()
	staging := func(e *env) string { return e.path("personal/" + tmpDir) }
	aside := func(e *env) error { return os.Rename(staging(e), filepath.Join(e.outsideDir(), "was")) }
	for name, c := range map[string]struct {
		journal, waits bool
		lost           bool // with the staging directory the file taken out is gone, and nobody can tell more
		do, undo       func(e *env) error
		root           bool // as root nothing is shut, and the row is none
	}{
		"none": {do: func(*env) error { return nil }},
		"one with something in it": {do: func(e *env) error {
			return errors.Join(os.Mkdir(staging(e), 0o700), os.WriteFile(filepath.Join(staging(e), "x"), []byte("x\n"), 0o644))
		}},
		"a file there":           {waits: true, do: func(e *env) error { return os.WriteFile(staging(e), []byte("x\n"), 0o644) }, undo: aside},
		"a link there":           {waits: true, do: func(e *env) error { return os.Symlink(e.outsideDir(), staging(e)) }, undo: func(e *env) error { return os.Remove(staging(e)) }},
		"one nobody writes into": {waits: true, root: true, do: func(e *env) error { return os.Mkdir(staging(e), 0o500) }, undo: func(e *env) error { return os.Chmod(staging(e), 0o700) }},
		"none, and none can be made": {waits: true, root: true, do: func(e *env) error { return os.Chmod(e.path("personal"), 0o500) },
			undo: func(e *env) error { return os.Chmod(e.path("personal"), 0o755) }},
		"under a journal":                       {journal: true, do: func(*env) error { return nil }},
		"gone, and the journal is":              {journal: true, lost: true, do: aside},
		"a file, and the journal is":            {journal: true, lost: true, waits: true, do: func(e *env) error { return errors.Join(aside(e), os.WriteFile(staging(e), []byte("x\n"), 0o644)) }, undo: func(e *env) error { return os.Remove(staging(e)) }},
		"shut for a while, and the journal is":  {journal: true, waits: true, root: true, do: func(e *env) error { return os.Chmod(staging(e), 0o500) }, undo: func(e *env) error { return os.Chmod(staging(e), 0o700) }},
		"another directory, and the journal is": {journal: true, lost: true, do: func(e *env) error { return errors.Join(aside(e), os.Mkdir(staging(e), 0o700)) }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if c.root && os.Geteuid() == 0 {
				t.Skip("root writes into every directory")
			}
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
			e.looks(2)
			e.plane.publish(e.personal, map[string]string{"a.md": "B\n"})
			if c.journal && !e.crashAt("after", "a.md") {
				t.Fatal("not stopped: the test does not run what it names")
			}
			if err := c.do(e); err != nil {
				t.Fatal(err)
			}
			dir, asked := e.path("personal"), 0
			probeSteps.Store(dir, func(step string) error {
				if step != "exchange" && step != "checked" {
					return nil
				}
				asked++
				in, _ := filepath.Glob(filepath.Join(staging(e), probePrefix+"*"))
				top, _ := filepath.Glob(filepath.Join(dir, probePrefix+"*"))
				if len(in) != 1 || len(top) != 0 {
					t.Errorf("the question is at %v and %v", in, top)
				}
				return nil
			})
			t.Cleanup(func() { probeSteps.Delete(dir) })
			e.restart()
			if c.waits {
				was := everything(t, dir)
				for range 2 {
					if err := e.once(); !noRoom(err, staging(e)) {
						t.Errorf("the look says %v", err)
					}
				}
				if diff := sameEverything(was, everything(t, dir)); diff != "" || asked != 0 {
					t.Errorf("the directory changed: %s; asked %d times", diff, asked)
				}
				if st := e.asked(e.personal); !st.Unasked || !strings.Contains(st.NoWorkspace, staging(e)) {
					t.Errorf("the status says %+v", st)
				}
				if err := c.undo(e); err != nil {
					t.Fatal(err)
				}
			}
			_ = e.once()
			if probeSteps.Delete(dir); asked == 0 {
				t.Fatal("nothing was asked: the test does not run what it names")
			}
			for _, left := range []string{staging(e), dir} {
				if got, _ := filepath.Glob(filepath.Join(left, probePrefix+"*")); len(got) != 0 {
					t.Errorf("left of the question: %v", got)
				}
			}
			e.someLooks(4)
			e.holds("personal/a.md", "B\n")
			if _, err := os.Lstat(staging(e)); !errors.Is(err, os.ErrNotExist) || e.journalLeft(e.personal) || (len(e.unsure(e.personal)) != 0) != c.lost {
				t.Errorf("in the end: a staging directory (%v), a journal %v, marked %v", err, e.journalLeft(e.personal), e.unsure(e.personal))
			}
		})
	}
}

// noRoom says that err is that the Worker cannot have its staging directory at at.
func noRoom(err error, at string) bool {
	var no *noWorkspace
	return errors.As(err, &no) && no.at == at && strings.Contains(err.Error(), at)
}

// outsideDir is a directory outside of every scope, on the same volume.
func (e *env) outsideDir() string {
	e.t.Helper()
	at := e.path("outside")
	if err := os.MkdirAll(at, 0o755); err != nil {
		e.t.Fatal(err)
	}
	return at
}
