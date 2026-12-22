package configsync

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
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
