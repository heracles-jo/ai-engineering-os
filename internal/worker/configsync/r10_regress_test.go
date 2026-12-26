//go:build darwin || linux

package configsync

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

// What the two reviews of the tenth round found no test to tell: each of
// these fails where the check it names is taken out.

// clearWays removes a directory only if it is the one whose removal it
// told. Where the step knows the ways of its path that is proven by the
// way as well (TestADirectoryMadeAnewBetweenTheLookAndTheRemovalStays);
// where it knows none (a step that never went through them), the identity
// told is all there is, and where the file system says when a directory
// was made, that beside it: the directory somebody made at the name while
// the removal was being told stays, with the one moved aside or removed
// (Codex R10-M3 in the eleventh review: without a time of making only the
// identity holds it).
func TestR10ARemovalIsOfTheDirectoryThatWasTold(t *testing.T) {
	t.Parallel()
	for _, times := range []string{"told", "not told"} {
		t.Run("times "+times, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			if times == "not told" {
				bornOther.Store(dir, func(string) string { return "" })
				t.Cleanup(func() { bornOther.Delete(dir) })
			}
			d := filepath.Join(dir, "d")
			if err := os.Mkdir(d, 0o755); err != nil {
				t.Fatal(err)
			}
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			var there uint64
			tr := tree{root: root, unsynced: true, fault: func(step, p string) error {
				if step != "note" || p != "d" || there != 0 {
					return nil
				}
				// The first stays, aside: another number on every system.
				if err := errors.Join(os.Rename(d, filepath.Join(dir, "aside")), os.Mkdir(d, 0o755)); err != nil {
					t.Error(err)
				}
				there = dirIno(t, d)
				return nil
			}}
			st := &step{}
			pl := &placer{t: tr, j: &journal{Changes: []change{{Path: "d/x.md"}}, Steps: map[string]*step{"d/x.md": st}}, log: &memLog{}, last: map[string]string{}}
			defer pl.close()
			if _, err := pl.clearWays([]clearing{{"d/x.md", st}}, false); err != nil {
				t.Fatal(err)
			}
			if there == 0 {
				t.Fatal("the removal was not told: the test does not run what it names")
			}
			if got := dirIno(t, d); got != there {
				t.Errorf("the directory made while the removal was told is gone or another (inode %d, was %d)", got, there)
			}
		})
	}
}

// The files the removals are moved onto are on the disk before the record
// names them: spotted flushes them, before it reads them, and says so
// where it cannot (Claude N2 in the eleventh review).
func TestR11TheWorkersOwnFilesAreFlushedBeforeTheyAreNamed(t *testing.T) {
	t.Parallel()
	f, err := os.Create(filepath.Join(t.TempDir(), "held"))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	p := &placer{}
	if err := p.spotted([]*prepared{{spot: f}}); err == nil || !strings.Contains(err.Error(), "flush the Worker's own files") {
		t.Errorf("a file that cannot be flushed: %v", err)
	}
}

// emptyDirAt is what says that the directory at the name right after a
// making is the one that was made: only an empty directory, itself and no
// link to one, is.
func TestR10OnlyAnEmptyDirectoryIsTheOneMade(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	tr := tree{root: root, unsynced: true}
	if err := errors.Join(
		os.Mkdir(filepath.Join(dir, "empty"), 0o755),
		os.Mkdir(filepath.Join(dir, "full"), 0o755),
		os.WriteFile(filepath.Join(dir, "full", "f.md"), []byte("f\n"), 0o644),
		os.Symlink("empty", filepath.Join(dir, "link")),
		os.WriteFile(filepath.Join(dir, "file"), nil, 0o644)); err != nil {
		t.Fatal(err)
	}
	fd, err := unix.Open(dir, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(fd)
	if id, _, err := tr.emptyDirAt(fd, "empty"); err != nil || id != trueID(t, filepath.Join(dir, "empty")) {
		t.Errorf("an empty directory: %q, %v; want its identity", id, err)
	}
	for _, name := range []string{"full", "link", "file", "none"} {
		if id, _, err := tr.emptyDirAt(fd, name); !errors.Is(err, fs.ErrExist) || id != "" {
			t.Errorf("%s: %q, %v; want no identity and fs.ErrExist", name, id, err)
		}
	}
}

// Every group of directories is flushed before the ending goes on, the
// last as the first: each is told right after its flush (the seam
// "flushed"), and one that fails keeps the journal, which the next look
// takes up and ends.
func TestR10EveryGroupOfTheEndingIsFlushedAndItsFailureIsHeard(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	var paths []string
	for i := range 2*flushGroup + 3 {
		d := string(rune('a'+i%26)) + string(rune('a'+i/26))
		if err := os.Mkdir(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, d+"/f.md")
	}
	for failing := range 4 {
		groups := 0
		said := errors.New("the disk said no")
		tr := tree{root: root, fault: func(step, _ string) error {
			if step != "flushed" {
				return nil
			}
			if groups++; groups == failing {
				return said
			}
			return nil
		}}
		err := tr.flushDirs(paths)
		switch {
		case failing == 0 && (err != nil || groups != 3):
			t.Errorf("%d groups were flushed, %v; want three", groups, err)
		case failing != 0 && (!errors.Is(err, said) || groups != failing):
			t.Errorf("the flush of group %d failed: %v after %d groups; want the failure, and none flushed after it", failing, err, groups)
		}
	}
}

// The question to the file system answers "no" only where a rename was
// refused or did nothing. Where somebody changed its directory while it
// was asked, so that a name holds neither of its two files, there is no
// answer: an error, not a refusal, which would keep the scope from being
// followed until the Worker is started again.
func TestR10AQuestionThatWasDisturbedIsNoRefusal(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	disturbed := false
	probeSteps.Store(dir, func(step string) error {
		if step != "exchange" {
			return nil
		}
		found, err := filepath.Glob(filepath.Join(dir, probePrefix+"*", "b"))
		if err != nil || len(found) != 1 {
			t.Errorf("the question's second file: %v, %v", found, err)
			return nil
		}
		// (Another object on every system: made before the first goes.)
		fresh := filepath.Join(dir, "fresh")
		if err := errors.Join(os.WriteFile(fresh, []byte("somebody's\n"), 0o644), os.Remove(found[0]), os.Rename(fresh, found[0])); err != nil {
			t.Error(err)
		}
		disturbed = true
		return nil
	})
	t.Cleanup(func() { probeSteps.Delete(dir) })
	err = tree{root: root}.probe()
	if !disturbed {
		t.Fatal("the question came to no exchange: the test does not run what it names")
	}
	if err == nil || errors.Is(err, errNoSwap) {
		t.Errorf("the question answered %v; want an error that is no refusal", err)
	}
}
