package main

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/worker/configsync"
)

// The fifth correction of P1-003J (Codex R4-H5, R4-M1; Claude R4-M1,
// R4-M2): the list of what waits says which scope each path is of, and
// 'config resolve' is told the scope.
func TestDescribeChangesNamesTheScopeOfWhatIsUncertain(t *testing.T) {
	sum := func(c string) string { return strings.Repeat(c, 64) }
	scopes := []configsync.ScopeStatus{
		{Name: "personal", Seq: 4, Files: 3,
			Conflicts: []configsync.Conflict{
				{Path: "a.md", Base: sum("b"), Mine: sum("m"), Theirs: sum("t")},
				{Path: "dir.md", Base: sum("b"), Theirs: sum("t")},
				{Path: "same.md", Base: sum("b"), Mine: sum("t"), Theirs: sum("t")},
				{Path: "z.md", Base: sum("b"), Mine: sum("m"), Theirs: sum("t")},
			},
			Uncertain: []configsync.UncertainPath{{Path: "dir.md", NoFile: true}, {Path: "same.md"}, {Path: "z.md"}}},
		{Name: "shared", Seq: 1, Files: 3,
			Conflicts: []configsync.Conflict{
				{Path: "a.md", Base: sum("b"), Mine: sum("m"), Theirs: sum("t")},
				{Path: "gone.md", Base: sum("b"), Theirs: sum("t")},
				{Path: "new.md", Mine: sum("m")},
			},
			Uncertain: []configsync.UncertainPath{{Path: "a.md"}, {Path: "gone.md"}, {Path: "new.md"}}},
	}
	var out bytes.Buffer
	describeChanges(&out, scopes)
	want := "  conflict: a.md (this PC changed it, the configuration changed it)\n" +
		"  uncertain, in personal: dir.md (what stands there is no plain file)\n" +
		"  uncertain, in personal: same.md (this PC holds what the configuration has)\n" +
		"  uncertain, in personal: z.md (this PC holds something else than the configuration has)\n" +
		"  Settle a conflict with 'config diff <path>' and 'config resolve --mine|--theirs <path>'.\n" +
		"  What is uncertain is neither published nor written over. Say which stays with 'config resolve --personal --mine|--theirs <path>'.\n" +
		"  uncertain, in shared: a.md (this PC holds something else than the configuration has)\n" +
		"  uncertain, in shared: gone.md (no file here, the configuration has one)\n" +
		"  uncertain, in shared: new.md (a file here, the configuration has none)\n" +
		"  What is uncertain is neither published nor written over. Say which stays with 'config resolve --shared --mine|--theirs <path>'.\n"
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}

func TestResolveSaysWhichScopeItResolvedIn(t *testing.T) {
	for _, c := range []struct {
		scope string
		mine  bool
		want  string
	}{
		// Codex round 6 §9: a file the Worker holds (there before it kept
		// a record) is not published by --mine; the answer says so.
		{configsync.ScopePersonal, true, "a.md: what this PC has stays, and is published at the Worker's next look (with no file here, as the removal of it) unless 'config status' says of it \"held back; 'config add' publishes it\": such a file is published only after 'config add a.md'."},
		{configsync.ScopePersonal, false, "a.md: now as the configuration has it."},
		{configsync.ScopeShared, true, "shared/a.md: this PC's file stays as it is. The shared configuration is only received: nothing is published."},
		{configsync.ScopeShared, false, "shared/a.md: now as the shared configuration has it."},
	} {
		if got := resolved(c.scope, "a.md", c.mine); got != c.want {
			t.Errorf("%s, mine=%v: %q", c.scope, c.mine, got)
		}
	}
}

// The scope is one of two, and a command that names both changes nothing:
// it is refused before the state directory is read.
func TestConfigResolveScopeFlags(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	run := func(args ...string) error {
		cmd := newConfigCmd(&dir, func() error { return nil })
		cmd.SetArgs(append([]string{"resolve"}, args...))
		cmd.SetOut(new(bytes.Buffer))
		cmd.SetErr(new(bytes.Buffer))
		cmd.SilenceUsage, cmd.SilenceErrors = true, true
		return cmd.Execute()
	}
	if err := run("--theirs", "--personal", "--shared", "a.md"); err == nil || !strings.Contains(err.Error(), "--personal and --shared") {
		t.Fatalf("both scopes named: %v", err)
	}
	if err := run("--shared", "a.md"); err == nil || !strings.Contains(err.Error(), "--mine and --theirs") {
		t.Fatalf("no side chosen: %v", err)
	}
	// Nothing was followed here: with either scope named, the command
	// says so and does not look for another.
	for _, scope := range []string{"--personal", "--shared"} {
		if err := run("--theirs", scope, "a.md"); !errors.Is(err, configsync.ErrNoOwnScope) {
			t.Fatalf("%s on a PC that follows nothing: %v", scope, err)
		}
	}
	help := new(bytes.Buffer)
	cmd := newConfigCmd(&dir, func() error { return nil })
	cmd.SetArgs([]string{"resolve", "--help"})
	cmd.SetOut(help)
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	for _, word := range []string{"--personal", "--shared", "uncertain"} {
		if !strings.Contains(help.String(), word) {
			t.Fatalf("the help of resolve does not say %q:\n%s", word, help.String())
		}
	}
}
