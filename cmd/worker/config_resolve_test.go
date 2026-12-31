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
				{Path: "never.md", Theirs: sum("t")},
				{Path: "new.md", Mine: sum("m")},
			},
			Uncertain: []configsync.UncertainPath{{Path: "a.md"}, {Path: "gone.md"}, {Path: "never.md"}, {Path: "new.md"}}},
	}
	var out bytes.Buffer
	describeChanges(&out, scopes)
	want := "  conflict: a.md (this PC changed it, the configuration changed it)\n" +
		"  uncertain, in personal: dir.md (what stands here is no plain file or cannot be read)\n" +
		"  uncertain, in personal: same.md (this PC holds what the configuration has)\n" +
		"  uncertain, in personal: z.md (this PC holds something else than the configuration has, and that is not the file that was here before: the configuration changed it)\n" +
		"  Settle a conflict with 'config diff <path>' and 'config resolve --mine|--theirs <path>'.\n" +
		"  What is uncertain is neither published nor written over. Say which stays with 'config resolve --personal --mine|--theirs <path>'.\n" +
		"  uncertain, in shared: a.md (this PC holds something else than the configuration has, and that is not the file that was here before: the configuration changed it)\n" +
		"  uncertain, in shared: gone.md (no file here, the configuration has one, and that is not the file that was here before: the configuration changed it)\n" +
		"  uncertain, in shared: never.md (no file here, the configuration has one)\n" +
		"  uncertain, in shared: new.md (a file here, the configuration has none)\n" +
		"  What is uncertain is neither published nor written over. Say which stays with 'config resolve --shared --mine|--theirs <path>'.\n"
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}

func TestResolveSaysWhichScopeItResolvedIn(t *testing.T) {
	for _, c := range []struct {
		scope  string
		mine   bool
		beside string
		want   string
	}{
		// Codex round 6 §9: a file the Worker holds (there before it kept
		// a record) is not published by --mine; the answer says so.
		{configsync.ScopePersonal, true, "", "a.md: what this PC has stays (with no file here, the removal of it). The Worker publishes it when it can be read, has not been changed for some seconds, and passes the rules for configuration; until then 'config status' says why not. One of which it says \"held back; 'config add' publishes it\" is published only after 'config add a.md'."},
		{configsync.ScopePersonal, true, "A.md waits", "a.md: what this PC has stays, and is held back, not published: A.md waits."},
		{configsync.ScopePersonal, false, "", "a.md: now as the configuration has it."},
		{configsync.ScopeShared, true, "", "shared/a.md: this PC's file stays as it is. The shared configuration is only received: nothing is published."},
		{configsync.ScopeShared, false, "", "shared/a.md: now as the shared configuration has it."},
	} {
		if got := resolved(configsync.Resolved{Scope: c.scope, Beside: c.beside}, "a.md", c.mine); got != c.want {
			t.Errorf("%s, mine=%v: %q", c.scope, c.mine, got)
		}
		// The configuration's file is not the one that was here, and goes from the other PCs.
		if c.scope == configsync.ScopePersonal && c.mine && c.beside == "" {
			c.want += " The configuration changed this file since it was here, and what it has now goes from the other PCs with that. To have it here instead, run 'config resolve --theirs a.md' before the Worker has published."
		}
		if got := resolved(configsync.Resolved{Scope: c.scope, Beside: c.beside, Changed: true}, "a.md", c.mine); got != c.want {
			t.Errorf("%s, mine=%v, changed: %q", c.scope, c.mine, got)
		}
	}
}

// What 'config add' answers: of a directory, that everything in it goes; and
// no time at which it is published, for that hangs on more than the next look.
func TestDescribeAdded(t *testing.T) {
	var out bytes.Buffer
	describeAdded(&out, configsync.Added{Paths: []string{"a.md", "d/"}, Own: []string{"a.md"}})
	want := "added a.md\n" +
		"added d/ (a directory: everything that is in it is published)\n" +
		"a.md was another name (a hard link) of a file that still waits. It is a file of its own now, with the same content and the same permission bits: what is written into it is in no other file any more. Its access control list, extended attributes, owner and group did not come with it.\n" +
		"The Worker publishes each file when it can be read, has not been changed for some seconds, and passes the rules for configuration; until then 'config status' says why not.\n"
	if out.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", out.String(), want)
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

// Of a file that left its name while one that waits looks like it the status says which
// that is, whatever is at the name now; and of one that is marked and not here, what
// each command does with it. It does not say that the file was moved: on a file system
// that gives the number of a deleted file to the next one, a new file looks the same.
// A path that a look asks about says so too where the record names no reason: a new file
// is at the name, and waits with it.
func TestTheStatusOfAFileThatIsGone(t *testing.T) {
	var out bytes.Buffer
	const q = "5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a"
	gone := configsync.Conflict{Path: "q.md", Base: q, Theirs: q}
	here := configsync.Conflict{Path: "r.md", Base: q, Mine: strings.Repeat("b", 64), Theirs: q}
	describeChanges(&out, []configsync.ScopeStatus{{Name: configsync.ScopePersonal, Unsynced: map[string]string{
		"h/q.md": configsync.Held, "p.md": "file.moved:h/q.md", "q.md": "file.moved:h/q.md",
	}, Conflicts: []configsync.Conflict{gone, here}, Uncertain: []configsync.UncertainPath{{Path: "q.md", Asked: true}, {Path: "r.md", Asked: true}}},
		{Name: configsync.ScopeShared, Conflicts: []configsync.Conflict{gone}, Uncertain: []configsync.UncertainPath{{Path: "q.md"}}}})
	want := "  uncertain, in personal: q.md (no file here, the configuration has one)\n" +
		"  uncertain, in personal: r.md (this PC holds something else than the configuration has)\n" +
		"  not sent: h/q.md (held back; 'config add' publishes it)\n" +
		"  not sent: p.md (the file that was at this name may now be at or in h/q.md, which waits or cannot be listed: it is removed on the other PCs only together with a new file that holds the same, or when you say so. If something is here now, it is sent as ever, where the rules take it)\n" +
		"  not sent: q.md (the file that was at this name may now be at or in h/q.md, which waits or cannot be listed: it is removed on the other PCs only together with a new file that holds the same, or when you say so. What is put here now waits for that word too)\n" +
		"  not sent: r.md (you are asked because the file that was here may be at another name, or be another name of a file, that waits or cannot be listed)\n" +
		"  What is uncertain is neither published nor written over. Say which stays with 'config resolve --personal --mine|--theirs <path>'.\n" +
		"  Of one that is not here, --mine removes it on the other PCs too, and --theirs writes here what the configuration has. If you moved it to a name that is held back, that name is published only by 'config add'.\n" +
		"  uncertain, in shared: q.md (no file here, the configuration has one)\n" +
		"  What is uncertain is neither published nor written over. Say which stays with 'config resolve --shared --mine|--theirs <path>'.\n"
	if out.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}
