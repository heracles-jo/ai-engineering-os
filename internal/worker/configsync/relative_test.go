package configsync

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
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
		if err != nil || len(added) != 1 || added[0] != "before.md" {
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

// A relative directory means what the operating system reads at it, not
// what cleaning the text would say (P1-003D, review H1). The working
// directory is reached through a link: from there, ".." leads to the
// link's real parent, while "alias/.." cleaned lexically names the
// directory the link is in. A state kept there must be neither read, nor
// locked, nor changed.
func TestARelativeDirectoryIsReadAsTheSystemReadsIt(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	if err := os.MkdirAll(filepath.Join(real, "child"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(real, "child"), filepath.Join(base, "alias")); err != nil {
		t.Fatal(err)
	}
	// What "../state" names from the alias is base/real/state. The decoy
	// is at base/state, where "alias/../state" points once cleaned.
	decoy := conflictAt(t, filepath.Join(base, "state"), poemOther+"the decoy's line\n")
	untouched := decoy.listing()
	t.Chdir(filepath.Join(base, "alias"))
	ctx := context.Background()

	// Nothing is at base/real/state yet: the commands find no record.
	if st, err := ReadStatus("../state"); err != nil || st != nil {
		t.Errorf("status read another directory's record: %+v, %v", st, err)
	}
	if diff, err := Diff(ctx, "../state", "poem.md"); !errors.Is(err, ErrNoOwnScope) {
		t.Errorf("diff read another directory's record: %v\n%s", err, diff)
	}
	// With the decoy's lock held: a command that went there would wait.
	unlock, err := lockDir(filepath.Join(decoy.stateDir, ledgerDir))
	if err != nil {
		t.Fatal(err)
	}
	short, cancel := context.WithTimeout(ctx, 3*time.Second)
	if err := Resolve(short, "../state", "poem.md", false); !errors.Is(err, ErrNoOwnScope) {
		t.Errorf("resolve went to another directory: %v", err)
	}
	cancel()
	unlock()
	if got := decoy.listing(); len(got) != len(untouched) || got["personal/poem.md"] != untouched["personal/poem.md"] {
		t.Errorf("the decoy was changed:\n %v\nwas\n %v", got, untouched)
	}
	if l := decoy.ledger(decoy.personal); len(l.Conflicts) != 1 {
		t.Errorf("the decoy's record was changed: %+v", l)
	}
	if t.Failed() {
		t.FailNow()
	}

	// A state where the path leads: the commands work with that one, with
	// the decoy locked all the while.
	meant := conflictAt(t, filepath.Join(real, "state"), poemOther)
	unlock, err = lockDir(filepath.Join(decoy.stateDir, ledgerDir))
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	short, cancel = context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	want, err := Diff(short, meant.stateDir, "poem.md")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := Diff(short, "../state", "poem.md"); err != nil || got != want || strings.Contains(got, "decoy") {
		t.Fatalf("diff through the link: %v\n%s", err, got)
	}
	if st, err := ReadStatus("../state"); err != nil || len(st) != 1 || len(st[0].Conflicts) != 1 || st[0].Conflicts[0].Mine != hashOf(poemOther) {
		t.Fatalf("status through the link: %+v, %v", st, err)
	}
	if err := Resolve(short, "../state", "poem.md", false); err != nil {
		t.Fatalf("resolve through the link: %v", err)
	}
	meant.wantFiles(map[string]string{"personal/poem.md": poemTop})
	decoy.wantFiles(untouched)
	if l := decoy.ledger(decoy.personal); len(l.Conflicts) != 1 {
		t.Fatalf("the decoy's record was changed: %+v", l)
	}
}

// The Worker itself, given relative directories from a working directory
// reached through a link, keeps its record where the path leads and makes
// the directory to apply to there too: the same place the commands read
// (review H1 asked what New does; it did the same as the commands).
func TestTheWorkerReadsItsDirectoriesAsTheSystemDoes(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	for _, dir := range []string{filepath.Join(real, "child"), filepath.Join(real, "state"), filepath.Join(base, "state")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(real, "child"), filepath.Join(base, "alias")); err != nil {
		t.Fatal(err)
	}
	e := newEnv(t)
	t.Chdir(filepath.Join(base, "alias"))
	s, err := New(Options{StateDir: "../state", SyncDir: "../newsync", TenantID: e.plane.tenant, Source: e.plane})
	if err != nil {
		t.Fatal(err)
	}
	a, _ := os.Stat(s.o.StateDir)
	b, err := os.Stat(filepath.Join(real, "state"))
	if err != nil || !os.SameFile(a, b) {
		t.Fatalf("the Worker's state directory is %s, not the one the path leads to", s.o.StateDir)
	}
	if entries, err := os.ReadDir(filepath.Join(base, "state")); err != nil || len(entries) != 0 {
		t.Fatalf("the record went where cleaning the text points: %v, %v", entries, err)
	}
	if _, err := os.Stat(filepath.Join(real, "newsync")); err != nil {
		t.Fatalf("the directory to apply to was not made where the path leads: %v", err)
	}
	if _, err := os.Stat(filepath.Join(base, "newsync")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a directory was made where cleaning the text points: %v", err)
	}
}
