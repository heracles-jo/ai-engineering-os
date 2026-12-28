package configsync

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The commands take the state directory as a person wrote it on the command
// line, which may be relative to where the command is run (P1-003D: the
// first run of the gate on two Macs ran `config diff` with `--state-dir
// state`). git is run elsewhere, so a relative directory must be made
// absolute before it is handed to git or named in a path git gets.

// inConflict returns a PC with one conflict on poem.md, with the test's
// working directory moved to the parent of its state directory, and the
// state directory relative to it.
func inConflict(t *testing.T) (e, other *env, rel string) {
	t.Helper()
	e, other = twoPCs(t, map[string]string{"poem.md": poemBase, "x.md": "x\n"})
	other.write("personal/poem.md", poemTop)
	other.looks(2)
	e.write("personal/poem.md", poemOther)
	e.looks(3)
	if l := e.ledger(e.personal); len(l.Conflicts) != 1 {
		t.Fatalf("no conflict: %+v", l)
	}
	t.Chdir(filepath.Dir(e.stateDir))
	return e, other, filepath.Base(e.stateDir)
}

func TestTheCommandsTakeARelativeStateDirectory(t *testing.T) {
	ctx := context.Background()
	t.Run("diff", func(t *testing.T) {
		e, _, rel := inConflict(t)
		want, err := Diff(ctx, e.stateDir, "poem.md")
		if err != nil {
			t.Fatalf("with the absolute directory: %v", err)
		}
		got, err := Diff(ctx, rel, "poem.md")
		if err != nil {
			t.Fatalf("with the relative directory: %v", err)
		}
		if got != want || !strings.Contains(got, "-ONE\n+uno\n") {
			t.Fatalf("the difference read with the relative directory:\n%s\nwant:\n%s", got, want)
		}
		// The difference names neither copy, under neither spelling.
		if strings.Contains(got, e.stateDir) || strings.Contains(got, filepath.Join(rel, ledgerDir)) {
			t.Fatalf("the difference names the state directory:\n%s", got)
		}
		if got, err := Diff(ctx, rel, "x.md"); err != nil || got != "" {
			t.Fatalf("a file that does not differ: %q, %v", got, err)
		}
	})
	t.Run("diff of a file the scope removed", func(t *testing.T) {
		// The scope has nothing to read for the file: only the two copies
		// are handed to git, by their paths.
		e, other := twoPCs(t, map[string]string{"f.md": "v1\n"})
		other.remove("personal/f.md")
		other.looks(2)
		e.write("personal/f.md", "changed here\n")
		e.looks(3)
		t.Chdir(filepath.Dir(e.stateDir))
		got, err := Diff(ctx, filepath.Base(e.stateDir), "f.md")
		if err != nil || !strings.HasPrefix(got, "--- the scope has no such file\n+++ this PC: f.md\n") {
			t.Fatalf("diff: %v\n%s", err, got)
		}
	})
	t.Run("resolve --theirs", func(t *testing.T) {
		e, _, rel := inConflict(t)
		if err := Resolve(ctx, rel, "poem.md", false); err != nil {
			t.Fatalf("with the relative directory: %v", err)
		}
		e.wantFiles(map[string]string{"personal/poem.md": poemTop, "personal/x.md": "x\n"})
		if l := e.ledger(e.personal); len(l.Conflicts) != 0 {
			t.Fatalf("the conflict is still recorded: %+v", l.Conflicts)
		}
	})
	t.Run("resolve --mine", func(t *testing.T) {
		e, other, rel := inConflict(t)
		if err := Resolve(ctx, rel, "poem.md", true); err != nil {
			t.Fatalf("with the relative directory: %v", err)
		}
		e.looks(2)
		other.mustOnce()
		other.wantFiles(map[string]string{"personal/poem.md": poemOther, "personal/x.md": "x\n"})
	})
	t.Run("status", func(t *testing.T) {
		e, _, rel := inConflict(t)
		st, err := ReadStatus(rel)
		if err != nil || len(st) != 1 || len(st[0].Conflicts) != 1 || st[0].Conflicts[0].Path != "poem.md" {
			t.Fatalf("status with the relative directory: %+v, %v", st, err)
		}
		if want, _ := ReadStatus(e.stateDir); len(want) != 1 || want[0].Seq != st[0].Seq || want[0].Files != st[0].Files {
			t.Fatalf("status differs by the spelling of the directory:\n %+v\n %+v", st, want)
		}
	})
	t.Run("add", func(t *testing.T) {
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		e.write("personal/before.md", "was here\n")
		e.looks(3)
		t.Chdir(filepath.Dir(e.stateDir))
		rel := filepath.Base(e.stateDir)
		added, err := Add(ctx, rel, []string{"before.md"}, false)
		if err != nil || len(added.Paths) != 1 || added.Paths[0] != "before.md" {
			t.Fatalf("added %v, %v", added, err)
		}
		if l := e.ledger(e.personal); l.Held["before.md"] {
			t.Fatal("the file is still held")
		}
	})
	t.Run("no record", func(t *testing.T) {
		// A relative directory with no record in it is told as that, as an
		// absolute one is.
		t.Chdir(t.TempDir())
		if _, err := Add(ctx, "nowhere", nil, true); !errors.Is(err, ErrNoOwnScope) {
			t.Fatalf("with no record: %v", err)
		}
		if st, err := ReadStatus("nowhere"); err != nil || st != nil {
			t.Fatalf("status with no record: %+v, %v", st, err)
		}
	})
	t.Run("an absolute directory is taken as given", func(t *testing.T) {
		// Nothing is read at the path before it is used: an absolute
		// spelling with a missing element before ".." is folded where it
		// is joined, as it always was, and names the state.
		base := t.TempDir()
		e := conflictAt(t, filepath.Join(base, "state"), poemOther)
		sep := string(filepath.Separator)
		spelled := base + sep + "absent" + sep + ".." + sep + "state"
		if filepath.Clean(spelled) != e.stateDir {
			t.Fatal(spelled)
		}
		if st, err := ReadStatus(spelled); err != nil || len(st) != 1 || len(st[0].Conflicts) != 1 {
			t.Fatalf("status by the absolute spelling: %+v, %v", st, err)
		}
		if got, err := Diff(ctx, spelled, "poem.md"); err != nil || !strings.Contains(got, "-ONE\n+uno\n") {
			t.Fatalf("diff by the absolute spelling: %v\n%s", err, got)
		}
	})
}

// conflictAt returns a PC whose state is kept at stateDir, with one
// conflict on poem.md: the scope has poemTop, this PC has mine.
func conflictAt(t *testing.T, stateDir, mine string) *env {
	t.Helper()
	e := newEnv(t)
	e.stateDir = stateDir
	e.syncer = e.newSyncer()
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"poem.md": poemBase})
	e.mustOnce()
	other := e.peer()
	other.mustOnce()
	other.write("personal/poem.md", poemTop)
	other.looks(2)
	e.write("personal/poem.md", mine)
	e.looks(3)
	if l := e.ledger(e.personal); len(l.Conflicts) != 1 {
		t.Fatalf("no conflict at %s: %+v", stateDir, l)
	}
	return e
}

// unchanged fails the test when a PC's files or its record of the conflict
// are not as they were.
func (e *env) unchanged(was map[string]string) {
	e.t.Helper()
	if got := e.listing(); len(got) != len(was) || got["personal/poem.md"] != was["personal/poem.md"] {
		e.t.Errorf("the files at %s were changed:\n %v\nwas\n %v", e.stateDir, got, was)
	}
	if l := e.ledger(e.personal); len(l.Conflicts) != 1 {
		e.t.Errorf("the record at %s was changed: %+v", e.stateDir, l)
	}
}

// A relative state directory must be one directory: the one the system
// reads at the path as written, and the one its text names once ".." is
// folded (P1-003D, reviews H1, H2, H3, L4). The working directory is
// reached through a link: from there ".." leads to the link's real parent,
// while "alias/.." folded names the directory the link is in. When the two
// differ no state is read, locked or changed; when the path as written
// reads nothing, the commands answer as they do for a missing directory.
func TestARelativeStateDirectoryMustBeOneDirectory(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	if err := os.MkdirAll(filepath.Join(real, "child"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(real, "child"), filepath.Join(base, "alias")); err != nil {
		t.Fatal(err)
	}
	// A second link, inside real, for a path whose cleaned text reads
	// elsewhere: real/link2/.. is base for the system, and "link2/.."
	// vanishes when the text is cleaned.
	if err := os.Mkdir(filepath.Join(base, "zzz"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(base, "zzz"), filepath.Join(real, "link2")); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	// The folded reading: "../state" from the alias and "alias/../state"
	// from base both name base/state once folded.
	folded := conflictAt(t, filepath.Join(base, "state"), poemOther+"the folded one's line\n")
	foldedWas := folded.listing()

	// holding takes the lock of each given state, as a Worker that is
	// looking would, and returns what gives them back.
	holding := func(t *testing.T, states []*env) func() {
		t.Helper()
		var unlocks []func()
		for _, e := range states {
			unlock, err := lockDir(filepath.Join(e.stateDir, ledgerDir))
			if err != nil {
				t.Fatal(err)
			}
			unlocks = append(unlocks, unlock)
		}
		return func() {
			for _, unlock := range unlocks {
				unlock()
			}
		}
	}
	// held runs f with the lock of each given state held, and a deadline
	// well short of the wait for a lock: a command that went to one of
	// them would be told the deadline, not what f expects.
	held := func(t *testing.T, states []*env, f func(ctx context.Context)) {
		t.Helper()
		defer holding(t, states)()
		short, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		f(short)
	}

	t.Run("the path as written reads nothing", func(t *testing.T) {
		// Nothing is at base/real/state: as for any missing directory.
		t.Chdir(filepath.Join(base, "alias"))
		if st, err := ReadStatus("../state"); err != nil || st != nil {
			t.Errorf("status read another directory's record: %+v, %v", st, err)
		}
		held(t, []*env{folded}, func(ctx context.Context) {
			if diff, err := Diff(ctx, "../state", "poem.md"); !errors.Is(err, ErrNoOwnScope) {
				t.Errorf("diff: %v\n%s", err, diff)
			}
			if _, err := Add(ctx, "../state", nil, true); !errors.Is(err, ErrNoOwnScope) {
				t.Errorf("add: %v", err)
			}
			if err := Resolve(ctx, "../state", "poem.md", false); !errors.Is(err, ErrNoOwnScope) {
				t.Errorf("resolve: %v", err)
			}
		})
		folded.unchanged(foldedWas)
	})

	t.Run("a missing element before ..", func(t *testing.T) {
		// The system reads nothing at "missing/../state"; folded, it is
		// base/state, and main's commands folded it where the path was
		// joined and read it (review H3). As for any missing directory.
		t.Chdir(base)
		if st, err := ReadStatus("missing/../state"); err != nil || st != nil {
			t.Errorf("status read the folded directory's record: %+v, %v", st, err)
		}
		held(t, []*env{folded}, func(ctx context.Context) {
			if diff, err := Diff(ctx, "missing/../state", "poem.md"); !errors.Is(err, ErrNoOwnScope) {
				t.Errorf("diff: %v\n%s", err, diff)
			}
			if err := Resolve(ctx, "missing/../state", "poem.md", false); !errors.Is(err, ErrNoOwnScope) {
				t.Errorf("resolve: %v", err)
			}
		})
		folded.unchanged(foldedWas)
	})

	// From here both readings exist and differ: base/real/state is what
	// the system reads, base/state what the text names once folded.
	read := conflictAt(t, filepath.Join(real, "state"), poemOther)
	readWas := read.listing()
	both := []*env{folded, read}
	refused := func(t *testing.T, rel string) {
		t.Helper()
		if st, err := ReadStatus(rel); !errors.Is(err, errOtherReading) {
			t.Errorf("status %q: %+v, %v", rel, st, err)
		}
		held(t, both, func(ctx context.Context) {
			if diff, err := Diff(ctx, rel, "poem.md"); !errors.Is(err, errOtherReading) {
				t.Errorf("diff %q: %v\n%s", rel, err, diff)
			}
			if _, err := Add(ctx, rel, nil, true); !errors.Is(err, errOtherReading) {
				t.Errorf("add %q: %v", rel, err)
			}
			if err := Resolve(ctx, rel, "poem.md", false); !errors.Is(err, errOtherReading) {
				t.Errorf("resolve --theirs %q: %v", rel, err)
			}
			if err := Resolve(ctx, rel, "poem.md", true); !errors.Is(err, errOtherReading) {
				t.Errorf("resolve --mine %q: %v", rel, err)
			}
		})
		folded.unchanged(foldedWas)
		read.unchanged(readWas)
	}
	t.Run("a link in the path", func(t *testing.T) {
		// From base, the physical directory (review L4: main's ReadStatus
		// and main's commands joined the text, which folds "alias/..", and
		// read and locked base/state, the folded one).
		t.Chdir(base)
		refused(t, "alias/../state")
	})
	t.Run("a link in the working directory", func(t *testing.T) {
		t.Chdir(filepath.Join(base, "alias"))
		refused(t, "../state")
	})
	t.Run("a cleaned text that reads elsewhere", func(t *testing.T) {
		// "../link2/../state" from the alias: the system reads
		// real/child/../link2/.. = base, so base/state; folded, it is
		// base/state too. But the text cleaned is "../state", which the
		// Worker's enrollment reads by joining it (worker.LoadState), and
		// that is real/state: a command that accepted the directory would
		// work with one Worker's record under another's enrollment
		// (round three's review, M1).
		t.Chdir(filepath.Join(base, "alias"))
		sep := string(filepath.Separator)
		refused(t, ".."+sep+"link2"+sep+".."+sep+"state")
	})
	t.Run("the same directory both ways", func(t *testing.T) {
		// A directory below the linked working directory: "state" read by
		// the system, folded and cleaned is base/real/child/state each
		// way. The call works, with git and all, so it is not held to the
		// short deadline of the refusals (the package's other tests bound
		// a working command by the test's own deadline): one that went to
		// a locked decoy would still fail, told ErrBusy after lockWait.
		below := conflictAt(t, filepath.Join(real, "child", "state"), poemOther+"the lower one's line\n")
		t.Chdir(filepath.Join(base, "alias"))
		if st, err := ReadStatus("state"); err != nil || len(st) != 1 || len(st[0].Conflicts) != 1 || st[0].Conflicts[0].Mine != hashOf(poemOther+"the lower one's line\n") {
			t.Fatalf("status: %+v, %v", st, err)
		}
		unlock := holding(t, both)
		err := Resolve(ctx, "state", "poem.md", false)
		unlock()
		if err != nil {
			t.Fatalf("resolve: %v", err)
		}
		below.wantFiles(map[string]string{"personal/poem.md": poemTop})
		folded.unchanged(foldedWas)
		read.unchanged(readWas)
	})
}

// A second or third reading that cannot be made at all (the folded or the
// cleaned text runs through a file, here) is told apart from one that
// names another directory: the refusal says the directory could not be
// read that way and carries the cause, not a path (round four's review,
// L7). The commands pass the refusal on.
func TestARelativeStateDirectoryThatCannotBeReadTheOtherWay(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	for _, dir := range []string{filepath.Join(real, "child"), filepath.Join(real, "file", "state"), filepath.Join(base, "zzz"), filepath.Join(base, "file2", "state")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(real, "child"), filepath.Join(base, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(base, "zzz"), filepath.Join(real, "link2")); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{filepath.Join(base, "file"), filepath.Join(real, "file2")} {
		if err := os.WriteFile(f, []byte("not a directory\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	sep := string(filepath.Separator)
	for _, c := range []struct{ wd, rel string }{
		// As written: base/real/file/state. Folded: base/file/state, and
		// base/file is a file.
		{base, "link" + sep + ".." + sep + "file" + sep + "state"},
		// As written and folded: base/file2/state. Cleaned: "../file2/state"
		// from base/real/child, and base/real/file2 is a file.
		{filepath.Join(base, "link"), ".." + sep + "link2" + sep + ".." + sep + "file2" + sep + "state"},
	} {
		t.Chdir(c.wd)
		_, err := absStateDir(c.rel)
		if err == nil || errors.Is(err, errOtherReading) || errors.Is(err, errNoStateDir) || !errors.Is(err, syscall.ENOTDIR) {
			t.Fatalf("%q: %v", c.rel, err)
		}
		if strings.Contains(err.Error(), base) || strings.Contains(err.Error(), c.rel) {
			t.Fatalf("%q: the refusal names a path: %v", c.rel, err)
		}
		if st, err := ReadStatus(c.rel); err == nil || !errors.Is(err, syscall.ENOTDIR) {
			t.Fatalf("status %q: %+v, %v", c.rel, st, err)
		}
		if _, err := Add(context.Background(), c.rel, nil, true); err == nil || !errors.Is(err, syscall.ENOTDIR) {
			t.Fatalf("add %q: %v", c.rel, err)
		}
	}
}
