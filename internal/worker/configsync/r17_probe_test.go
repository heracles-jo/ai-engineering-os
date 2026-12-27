//go:build darwin || linux

package configsync

import (
	"errors"
	"os"
	"path/filepath"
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
		found, err := filepath.Glob(filepath.Join(dir, probePrefix+"*"))
		if err != nil || len(found) != 1 {
			t.Errorf("the directory of the question: %v, %v", found, err)
			return nil
		}
		if err := do(filepath.Join(found[0], "a"), filepath.Join(found[0], "b")); err != nil {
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
// a rename that replaced (a is gone, b is the file a was), and another
// identity of the file, for there it goes by where its entry lies.
func replaced(a, b string) error { return errors.Join(os.Remove(a), anew(b)) }

// A file system that says yes to the exchange and does something else (X17-2).
// Only one finding proves that it replaced one file by the other: b holds what
// the question wrote into a, and a is gone. That is "no". Anything else is
// somebody's doing or not known, and no answer. The question takes away what
// it made in either case, though the file system calls it by another identity,
// and nothing else.
func TestR17AFileSystemThatSaysYesAndReplacesIsRefused(t *testing.T) {
	t.Parallel()
	const theirs = "somebody's\n"
	for name, c := range map[string]struct {
		do      func(a, b string) error
		refused bool
		stays   int // the files of somebody else that stay
	}{
		"replaced":                             {replaced, true, 0},
		"replaced, the identity is the file's": {func(a, _ string) error { return os.Remove(a) }, true, 0},
		"b holds something else":               {func(a, b string) error { return errors.Join(os.Remove(a), os.WriteFile(b, []byte(theirs), 0o644)) }, false, 1},
		"b is gone":                            {func(_, b string) error { return os.Remove(b) }, false, 0},
		"both are gone":                        {func(a, b string) error { return errors.Join(os.Remove(a), os.Remove(b)) }, false, 0},
		"exchanged, and both have other identities": {func(a, b string) error { return errors.Join(anew(a), anew(b)) }, false, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			asked := after(t, dir, c.do)
			err = tree{root: root}.probe()
			if *asked != 1 {
				t.Fatalf("the exchange was asked %d times", *asked)
			}
			if err == nil || errors.Is(err, errNoSwap) != c.refused {
				t.Errorf("the question answered %v; want a refusal: %v, and never yes", err, c.refused)
			}
			if got := holdsUnder(t, dir, theirs); len(got) != c.stays {
				t.Errorf("somebody's files: %v, want %d", got, c.stays)
			}
			if left, _ := filepath.Glob(filepath.Join(dir, "*", "*")); len(left) != c.stays {
				t.Errorf("left of the question: %v", left)
			}
			if left, _ := os.ReadDir(dir); len(left) != c.stays {
				t.Errorf("left in the directory: %v", left)
			}
		})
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
// to be written) is known by its identity, as before, and taken away.
func TestR17AnEmptyFileOfTheQuestionIsTakenAway(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	after(t, dir, func(a, b string) error { return errors.Join(os.Truncate(a, 0), os.Truncate(b, 0)) })
	if err := (tree{root: root}).probe(); err != nil {
		t.Errorf("the question: %v, want yes: the files were exchanged", err)
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("left in the directory: %v", left)
	}
}
