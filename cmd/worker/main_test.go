package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	"github.com/heracles-jo/ai-engineering-os/internal/worker"
	"github.com/heracles-jo/ai-engineering-os/internal/worker/configsync"
)

func TestVersion(t *testing.T) {
	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetArgs([]string{"version"})
	cmd.SetOut(&out)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("version: %v", err)
	}
	if !strings.HasPrefix(out.String(), binary+" ") {
		t.Fatalf("output = %q, want prefix %q", out.String(), binary)
	}
}

func TestMain(m *testing.M) {
	// Never the keychain of whoever runs the tests.
	keyring.MockInit()
	os.Exit(m.Run())
}

// run executes the command line with stdin and returns what it printed.
func run(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

const testCode = "aaaa-bbbb-cccc-dddd-eeee-ffff-gggg-hhhh"

// ADR-013: the code never comes from a flag, and nothing is made on this
// machine until there is a server and a code.
func TestEnrollArguments(t *testing.T) {
	t.Setenv(envEnrollmentCode, "")
	dir := filepath.Join(t.TempDir(), "state")
	t.Setenv(envStateDir, dir)

	if out, err := run(t, "", "enroll", "--server", "127.0.0.1:1", "--code", testCode); err == nil || !strings.Contains(out, "unknown flag") {
		t.Fatalf("enroll took the code from a flag: %v\n%s", err, out)
	}
	for name, tt := range map[string]struct {
		stdin string
		args  []string
		want  string
	}{
		"no server":               {testCode + "\n", []string{"enroll"}, "--server is required"},
		"no code":                 {"", []string{"enroll", "--server", "127.0.0.1:1"}, envEnrollmentCode},
		"an empty line":           {"  \n", []string{"enroll", "--server", "127.0.0.1:1"}, envEnrollmentCode},
		"a server with no port":   {testCode, []string{"enroll", "--server", "localhost"}, "host:port"},
		"a malformed fingerprint": {testCode, []string{"enroll", "--server", "127.0.0.1:1", "--server-fingerprint", "abc"}, "64 hex digits"},
		"an unknown key storage": {testCode, []string{"enroll", "--server", "127.0.0.1:1", "--key-storage", "cloud",
			"--server-fingerprint", "sha256:" + strings.Repeat("ab", 32)}, "key storage"},
	} {
		out, err := run(t, tt.stdin, tt.args...)
		if err == nil || !strings.Contains(out, tt.want) {
			t.Errorf("%s: %v, want an error about %q\n%s", name, err, tt.want, out)
		}
		if strings.Contains(out, testCode) {
			t.Errorf("%s: the output repeats the code:\n%s", name, out)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Errorf("%s: left %d files in the state directory", name, len(entries))
		}
	}

	// The code is read from standard input, or from the environment first.
	// Nothing listens on port 1: the attempt fails after the code was read.
	pin := "sha256:" + strings.Repeat("ab", 32)
	for name, env := range map[string]string{"from standard input": "", "from the environment": testCode} {
		t.Setenv(envEnrollmentCode, env)
		stdin := testCode + "\nmore\n"
		if env != "" {
			stdin = ""
		}
		out, err := run(t, stdin, "enroll", "--server", "127.0.0.1:1", "--server-fingerprint", pin, "--key-storage", "file")
		if err == nil || !strings.Contains(out, "could not be reached") || strings.Contains(out, testCode) {
			t.Errorf("%s: %v\n%s", name, err, out)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Errorf("%s: a failed enrollment left %d files", name, len(entries))
		}
	}
}

func TestTransportFlag(t *testing.T) {
	t.Setenv(envStateDir, filepath.Join(t.TempDir(), "state"))
	for _, args := range [][]string{{"run"}, {"config", "history"}, {"config", "rollback", "--to", "1"}} {
		for _, mode := range []string{"auto", "grpc", "wss"} {
			if _, err := run(t, "", append(args, "--transport", mode)...); !errors.Is(err, worker.ErrNotEnrolled) {
				t.Errorf("%v %s: %v", args, mode, err)
			}
		}
		if _, err := run(t, "", append(args, "--transport", "ws")...); err == nil || !strings.Contains(err.Error(), "--transport") {
			t.Errorf("%v accepted invalid transport: %v", args, err)
		}
	}
}

func TestCommandsNeedAnEnrollment(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	t.Setenv(envStateDir, dir)
	for _, args := range [][]string{
		{"run"}, {"status"}, {"trust-server", "--fingerprint", "sha256:" + strings.Repeat("ab", 32)}, {"trust-server", "--system-roots"},
		{"run", "--state-dir", filepath.Join(t.TempDir(), "elsewhere")},
	} {
		if _, err := run(t, "", args...); !errors.Is(err, worker.ErrNotEnrolled) {
			t.Errorf("%v: %v, want ErrNotEnrolled", args, err)
		}
	}
	for _, args := range [][]string{
		{"trust-server"}, {"trust-server", "--system-roots", "--fingerprint", "sha256:" + strings.Repeat("ab", 32)},
	} {
		if out, err := run(t, "", args...); err == nil || !strings.Contains(out, "either --fingerprint or --system-roots") {
			t.Errorf("%v: %v\n%s", args, err, out)
		}
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a command that needs an enrollment made the state directory: %v", err)
	}
}

func TestStateDirDefault(t *testing.T) {
	t.Setenv(envStateDir, "/somewhere/else")
	if got := defaultStateDir(); got != "/somewhere/else" {
		t.Errorf("with %s set: %q", envStateDir, got)
	}
	t.Setenv(envStateDir, "")
	if got := defaultStateDir(); filepath.Base(got) != binary || !filepath.IsAbs(got) {
		t.Errorf("default state directory = %q", got)
	}
}

// ADR-015: configuration is followed only when a directory is named, and
// nothing is made there before the Worker is enrolled.
func TestSyncDirFlag(t *testing.T) {
	t.Setenv(envStateDir, filepath.Join(t.TempDir(), "state"))
	t.Setenv(envSyncDir, "")
	sync := filepath.Join(t.TempDir(), "sync")
	if _, err := run(t, "", "run", "--sync-dir", sync); !errors.Is(err, worker.ErrNotEnrolled) {
		t.Fatalf("run --sync-dir without an enrollment: %v", err)
	}
	if _, err := os.Stat(sync); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the directory was made before the Worker was enrolled: %v", err)
	}
	help, err := run(t, "", "run", "--help")
	if err != nil || !strings.Contains(help, "--sync-dir") || !strings.Contains(help, envSyncDir) ||
		!strings.Contains(help, "configuration is not followed") || !strings.Contains(help, "git in PATH") {
		t.Fatalf("run --help: %v\n%s", err, help)
	}
	// The directory may come from the environment; there is no default.
	if flag := newRunCmd(new(string), func() error { return nil }).Flags().Lookup("sync-dir"); flag.DefValue != "" {
		t.Fatalf("--sync-dir defaults to %q", flag.DefValue)
	}
	t.Setenv(envSyncDir, sync)
	if flag := newRunCmd(new(string), func() error { return nil }).Flags().Lookup("sync-dir"); flag.DefValue != sync {
		t.Fatalf("with %s set, --sync-dir defaults to %q", envSyncDir, flag.DefValue)
	}
}

func TestDescribeConfig(t *testing.T) {
	var out bytes.Buffer
	describeConfig(&out, nil)
	if !strings.Contains(out.String(), "nothing applied yet") {
		t.Fatalf("with no record: %q", out.String())
	}
	out.Reset()
	scopes := []configsync.ScopeStatus{
		{Name: "personal", Seq: 4, Files: 12, Drift: 3, Pending: 2, ProposalRefused: "publish.too_large",
			Conflicts: []configsync.Conflict{
				{Path: "a.md", Base: "b", Mine: "m", Theirs: "t"},
				{Path: "gone.md", Base: "b", Mine: "m"},
				{Path: "new.md", Mine: "m", Theirs: "t"},
				{Path: "unchanged.md", Base: "b", Mine: "b", Theirs: "t"},
				{Path: "unread.md", Base: "b", Theirs: "t"},
			},
			Unsynced: map[string]string{"old.md": configsync.Held, "big.bin": "file.binary", "unread.md": "file.unsafe"}},
		{Name: "shared", Seq: 1, Files: 3, Drift: 2, RefusedReason: "signature.invalid"},
		{Name: "shared", RefusedReason: "manifest.missing"},
	}
	describeConfig(&out, scopes)
	// In the personal scope what differs is said as what becomes of it;
	// in the shared scope it is left alone.
	want := "Configuration, personal scope: revision 4 (12 files), 2 changes waiting to be published, 5 in conflict, 3 not sent; the changes were refused (publish.too_large)\n" +
		"Configuration, shared scope: revision 1 (3 files), 2 changed here and left alone; the newest revision was refused (signature.invalid)\n" +
		"Configuration, shared scope: nothing applied; the newest revision was refused (manifest.missing)\n"
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
	out.Reset()
	describeChanges(&out, scopes)
	want = "  conflict: a.md (this PC changed it, the configuration changed it)\n" +
		"  conflict: gone.md (this PC changed it, the configuration removed it)\n" +
		"  conflict: new.md (this PC added it, the configuration added it)\n" +
		"  conflict: unchanged.md (this PC has not changed it, the configuration changed it)\n" +
		"  conflict: unread.md (what stands here is no plain file or cannot be read, the configuration changed it)\n" +
		"  not sent: big.bin (file.binary)\n" +
		"  not sent: old.md (held back; 'config add' publishes it)\n" +
		"  Settle a conflict with 'config diff <path>' and 'config resolve --mine|--theirs <path>'.\n" + theirsReplaces + "\n"
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}

// A file of the configuration that is not put here for a name that waits: the status says which.
func TestStatusNamesWhatKeepsAFileOut(t *testing.T) {
	var out bytes.Buffer
	describeChanges(&out, []configsync.ScopeStatus{{Name: configsync.ScopePersonal,
		Conflicts: []configsync.Conflict{{Path: "H.md", Base: "b", Theirs: "t"}},
		Unsynced:  map[string]string{"H.md": "file.unsafe", "h.md": configsync.Held, "K.md": "file.unsafe", "k.md": configsync.Held},
		NotPut:    map[string]string{"H.md": "h.md", "K.md": "k.md"}}})
	want := "  conflict: H.md (nothing is put here while h.md waits; what is here, if anything, is no plain file or cannot be read, the configuration changed it)\n" +
		"  not sent: K.md (file.unsafe; the configuration's file is not put here while k.md waits)\n" +
		"  not sent: h.md (held back; 'config add' publishes it)\n" +
		"  not sent: k.md (held back; 'config add' publishes it)\n" +
		"  Settle a conflict with 'config diff <path>' and 'config resolve --mine|--theirs <path>'.\n" + theirsReplaces + "\n"
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}

// ADR-017: the commands that ask the Control Plane name what they need
// before they ask, and ask nothing on a PC that is not enrolled.
func TestConfigHistoryAndRollbackArguments(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	t.Setenv(envStateDir, dir)
	for _, args := range [][]string{
		{"config", "history"}, {"config", "history", "--shared", "--limit", "5"}, {"config", "rollback", "--to", "3"},
	} {
		if _, err := run(t, "", args...); !errors.Is(err, worker.ErrNotEnrolled) {
			t.Errorf("%v: %v, want ErrNotEnrolled", args, err)
		}
	}
	for _, args := range [][]string{
		{"config", "rollback"}, {"config", "rollback", "--to", "0"}, {"config", "rollback", "--to", "-2"},
	} {
		if _, err := run(t, "", args...); err == nil || !strings.Contains(err.Error(), "--to") || errors.Is(err, worker.ErrNotEnrolled) {
			t.Errorf("%v: %v", args, err)
		}
	}
	// A revision is named by --to and by nothing else: not by a word, and
	// not by the shared scope, which a person rolls back.
	for _, args := range [][]string{
		{"config", "rollback", "3"}, {"config", "rollback", "--to", "latest"}, {"config", "rollback", "--to", "3", "--shared"},
		{"config", "history", "3"},
	} {
		if _, err := run(t, "", args...); err == nil || errors.Is(err, worker.ErrNotEnrolled) {
			t.Errorf("%v: %v, want the arguments refused", args, err)
		}
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a command that needs an enrollment made the state directory: %v", err)
	}
	help, err := run(t, "", "config", "rollback", "--help")
	if err != nil || !strings.Contains(help, "Nothing of the history is removed") || !strings.Contains(help, "is not undone") ||
		!strings.Contains(help, "by the rules of today") {
		t.Fatalf("the help of rollback: %v\n%s", err, help)
	}
}

func TestDescribeHistory(t *testing.T) {
	var out bytes.Buffer
	describeHistory(&out, worker.ConfigHistory{Kind: "user"}, 0)
	if out.String() != "No revision of the owner's own configuration yet.\n" {
		t.Fatalf("with no revision: %q", out.String())
	}
	out.Reset()
	// The times are said in UTC, whatever the PC's zone is.
	at := time.Date(2026, 12, 20, 18, 30, 0, 0, time.FixedZone("KST", 9*3600))
	describeHistory(&out, worker.ConfigHistory{Kind: "user", More: true, Revisions: []worker.ConfigRevisionInfo{
		{Seq: 12, CreatedAt: at, RestoresSeq: 9},
		{Seq: 11, CreatedAt: at.Add(-time.Hour)},
		{Seq: 10, CreatedAt: at.Add(-2 * time.Hour), RestoresSeq: 3},
	}}, 10)
	want := "Revisions of the owner's own configuration, newest first:\n" +
		"    12  2026-12-20T09:30:00Z  restores revision 9\n" +
		"    11  2026-12-20T08:30:00Z\n" +
		"    10  2026-12-20T07:30:00Z  restores revision 3  (this PC follows it)\n" +
		"  Older revisions are not listed; --limit lists up to 100.\n"
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
	out.Reset()
	describeHistory(&out, worker.ConfigHistory{Kind: "tenant", Revisions: []worker.ConfigRevisionInfo{{Seq: 1, CreatedAt: at}}}, 0)
	want = "Revisions of the shared configuration, newest first:\n" +
		"     1  2026-12-20T09:30:00Z\n"
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}

// What 'config rollback' says of each answer. A rollback that made nothing
// for a reason the user must act on is an error of the command; one that
// had nothing to make is not.
func TestDescribeRollback(t *testing.T) {
	state := t.TempDir() // no record: nothing of this PC to speak of
	var out bytes.Buffer
	err := describeRollback(&out, state, 3, worker.ConfigRollbackResult{Revision: &worker.ConfigRevisionInfo{Seq: 9}})
	want := "Revision 9 now holds what revision 3 held.\n" +
		"This PC and the owner's other PCs receive it at their Workers' next look.\n"
	if err != nil || out.String() != want {
		t.Fatalf("a rollback that was made: %v\n%s", err, out.String())
	}
	out.Reset()
	if err := describeRollback(&out, state, 3, worker.ConfigRollbackResult{NothingToRestore: true}); err != nil ||
		out.String() != "Nothing to do: the configuration already holds what revision 3 holds.\n" {
		t.Fatalf("nothing to restore: %v\n%s", err, out.String())
	}
	out.Reset()
	if err := describeRollback(&out, state, 3, worker.ConfigRollbackResult{HeadMoved: true}); err == nil ||
		!strings.Contains(err.Error(), "nothing was changed") || out.Len() != 0 {
		t.Fatalf("a head that moved: %v\n%s", err, out.String())
	}
	out.Reset()
	err = describeRollback(&out, state, 3, worker.ConfigRollbackResult{Violations: []configsync.Violation{
		{Rule: "secret.detected", Path: "claude/settings.json"}, {Rule: "commit.header"},
	}})
	if err == nil || !strings.Contains(err.Error(), "revision 3 cannot be restored") ||
		out.String() != "  claude/settings.json: secret.detected\n  commit.header\n" {
		t.Fatalf("a revision the rules refuse: %v\n%s", err, out.String())
	}

	// What waits on this PC is said after a rollback, and only of the
	// owner's own scope: the rollback does not undo it.
	out.Reset()
	describeWaiting(&out, []configsync.ScopeStatus{
		{Name: "shared", Pending: 4},
		{Name: "personal"},
	})
	if out.Len() != 0 {
		t.Fatalf("with nothing waiting: %s", out.String())
	}
	describeWaiting(&out, []configsync.ScopeStatus{
		{Name: "personal", Pending: 2, Conflicts: []configsync.Conflict{{Path: "claude/settings.json"}}},
	})
	want = "On this PC 2 change(s) wait to be published and 1 file(s) are in conflict.\n" +
		"They are not undone: they are joined with the restored revision. See 'config status'.\n"
	if out.String() != want {
		t.Fatalf("with changes waiting:\n%s", out.String())
	}
}

func TestDescribeKept(t *testing.T) {
	var many []configsync.KeptItem
	for i := range 23 {
		many = append(many, configsync.KeptItem{Path: fmt.Sprintf("d/f%02d.md", i), At: fmt.Sprintf("/s/shared/.aeos-kept/1-0/d/f%02d.md", i), In: "/s/shared/.aeos-kept/1-0"})
	}
	// Each keeping is named, however much was kept in another.
	many = append(many, configsync.KeptItem{Path: "k.md", At: "/s/shared/.aeos-kept/2-0/k.md", In: "/s/shared/.aeos-kept/2-0"})
	scopes := []configsync.ScopeStatus{
		{Name: "personal", Seq: 2, Files: 3, Kept: []configsync.KeptItem{
			{Path: "a.md", At: "/s/personal/.aeos-tmp/held-0-1", Dir: true, Waits: true},
			{Path: "d/k.md", At: "/s/personal/.aeos-kept/7-0/d/k.md", In: "/s/personal/.aeos-kept/7-0", Dir: true},
			{Path: "n.md", At: "/s/personal/.aeos-kept/removed/8/n.md", Late: true},
			{Path: "s.md", At: "/s/personal/.aeos-kept/9-0/s.md", In: "/s/personal/.aeos-kept/9-0", Same: true},
		}, Taken: configsync.Taken{Files: 2, Bytes: 70, Dirs: []string{"/s/personal/.aeos-kept/removed", "/s/personal/.aeos-kept/withdrawn"}}},
		{Name: "shared", Seq: 1, Files: 1, Kept: many},
	}
	var out bytes.Buffer
	describeConfig(&out, scopes)
	want := "Configuration, personal scope: revision 2 (3 files), 4 kept aside ('config status' says where)\n" +
		"Configuration, shared scope: revision 1 (1 files), 24 kept aside ('config status' says where)\n"
	if out.String() != want {
		t.Errorf("status:\n%s\nwant:\n%s", out.String(), want)
	}
	out.Reset()
	describeChanges(&out, scopes[:1])
	want = "  not put back yet, of personal: a.md is at /s/personal/.aeos-tmp/held-0-1 (a directory)\n" +
		"  written, it seems, after it was taken away, of personal: n.md is at /s/personal/.aeos-kept/removed/8/n.md\n" +
		"  kept aside, of personal: d/k.md is at /s/personal/.aeos-kept/7-0/d/k.md (a directory)\n" +
		"  kept aside, but no copy (the same file has another name, and what is written there is here too), of personal: s.md is at /s/personal/.aeos-kept/9-0/s.md\n" +
		"  An application did not end. When the Worker looks next it puts back what is not put back yet, or keeps it aside.\n" +
		"  By the name of what is no copy the Worker knows that file, and does not publish it unasked under another name. Before you delete the name in .aeos-kept, publish the file's other name ('config add', 'config resolve --mine') or move it out of the directory: a name you give it after that is a new file's.\n" +
		"  What is kept aside is yours: the Worker neither puts it back nor deletes it. Below a directory of .aeos-kept that is named by a time, everything is at the path it had. Copy back what you want, then delete it there.\n" +
		"  2 file(s) (70 bytes) that were removed or taken back are still in /s/personal/.aeos-kept/removed and /s/personal/.aeos-kept/withdrawn. The Worker does not delete them; delete them when you do not need them.\n"
	if out.String() != want {
		t.Errorf("config status:\n%s\nwant:\n%s", out.String(), want)
	}
	// Nothing in it to copy back, but what deleting the name means is said (Codex R12-M1).
	out.Reset()
	describeKept(&out, configsync.ScopeStatus{Name: "personal", Kept: []configsync.KeptItem{{Path: "d/s.md", At: "/s", Same: true}}})
	if n := strings.Count(out.String(), "\n"); n != 2 || !strings.Contains(out.String(), "Before you delete the name") {
		t.Errorf("of a file with another name:\n%s", out.String())
	}
	// The Worker's own name for a file: what it is for, and what deleting it means.
	out.Reset()
	describeKept(&out, configsync.ScopeStatus{Name: "personal", Kept: []configsync.KeptItem{{Path: "n.md", At: "/s/n.md", Same: true, Known: true}}})
	want = "  no copy, but the name by which the Worker knows a file it took back, of personal: n.md is at /s/n.md\n" +
		"  A file the Worker took back has another name too. Under a name in the directory it is not published by itself, nor is what is written into it: 'config add <path>' publishes it where it is held back, 'config resolve --mine <path>' where it is uncertain, and makes it a file of its own. Do not delete the Worker's name while such a path waits: without it the file is published once you rename it. If its other name is outside the directory, nothing waits here and the Worker's name may be deleted: the file is a new one then, if you move it in.\n"
	if out.String() != want {
		t.Errorf("of the Worker's name for a file:\n%s\nwant:\n%s", out.String(), want)
	}
	// What a stopped question left, by its names: that it looks like that, and that
	// somebody has to look at it before it is deleted.
	out.Reset()
	describeKept(&out, configsync.ScopeStatus{Name: "personal", Taken: configsync.Taken{Asked: []string{"/s/.aeos-probe-1-2"}}})
	want = "  /s/.aeos-probe-1-2 looks, by its name and the names in it, like what a question to the file system left that was stopped. Look at what is in its files, and delete it if you want nothing of that: the Worker goes by names here, and leaves it.\n"
	if out.String() != want {
		t.Errorf("of what a stopped question left:\n%s\nwant:\n%s", out.String(), want)
	}
	out.Reset()
	describeChanges(&out, scopes[1:])
	if n := strings.Count(out.String(), "kept aside, of shared"); n != 21 || !strings.Contains(out.String(), "\n  and 3 more, below /s/shared/.aeos-kept/1-0\n") || !strings.Contains(out.String(), "k.md is at /s/shared/.aeos-kept/2-0/k.md\n") {
		t.Errorf("%d of 24 are listed:\n%s", n, out.String())
	}
}
