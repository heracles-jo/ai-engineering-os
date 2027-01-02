package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/heracles-jo/ai-engineering-os/internal/worker"
	"github.com/heracles-jo/ai-engineering-os/internal/worker/configsync"
)

// A scope the Worker refuses because the file system of its directory
// exchanges no files (owner decision 29, item 4) is said in the status,
// after the scope's own line: the directory, the reason, that nothing is
// done there, and what to do. The text is the one RECOVERY.md quotes.
func TestDescribeConfigSaysARefusedScope(t *testing.T) {
	var out bytes.Buffer
	describeConfig(&out, []configsync.ScopeStatus{
		{Name: "personal", Seq: 4, Files: 12, Unsupported: &configsync.Unsupported{
			Code: configsync.UnsupportedFileSystem, Kind: "user", Dir: "/mnt/share/sync/personal", Journal: true, Staged: true,
		}},
		{Name: "shared", Seq: 1, Files: 3},
	})
	want := "Configuration, personal scope: revision 4 (12 files)\n" +
		"Configuration, personal scope: NOT SYNCED. /mnt/share/sync/personal is not synced (scope.unsupported_filesystem): the file system there cannot exchange two files in one step or rename a file without replacing another, or part of the directory is on another volume. Without that the Worker cannot keep a file that is saved at the moment it puts another in its place, so it does nothing in this directory: nothing is applied, published or removed, and everything in it is left as it is. What an earlier run left there (an application that did not end, files in .aeos-tmp) is left untouched as well. To sync it, put the Worker's sync directory (--sync-dir) on a local volume whose file system does both (for example APFS on macOS, ext4 on Linux) and start the Worker again.\n" +
		"Configuration, shared scope: revision 1 (3 files)\n"
	if out.String() != want {
		t.Fatalf("the status says:\n%s\nwant:\n%s", out.String(), want)
	}
}

// A scope whose file system could not be asked (no answer: an error of
// the disk, a directory that takes no new name) is said too: no answer is
// no permission, and the status does not pass it over in silence.
func TestDescribeConfigSaysAScopeThatCouldNotBeAsked(t *testing.T) {
	var out bytes.Buffer
	describeConfig(&out, []configsync.ScopeStatus{{Name: "shared", Seq: 1, Files: 3, Unasked: true}, {Name: "personal", Seq: 2, Files: 1, Unasked: true, UnaskedTime: true}})
	want := "Configuration, shared scope: revision 1 (3 files)\n" +
		"Configuration, shared scope: the file system of its directory could not be asked whether it can be synced. Until it answers, the Worker and the commands do nothing there: nothing is applied, published or removed. Run the command again; if it stays so, see the Worker's log (the directory may not be writable, or the disk fails).\n" +
		"Configuration, personal scope: revision 2 (1 files)\n" +
		"Configuration, personal scope: the file system of its directory could not be asked whether it can be synced. What failed is asking when a file was made (its birth time); that is not a file system that has none. Until it answers, the Worker and the commands do nothing there: nothing is applied, published or removed. Run the command again; if it stays so, see the Worker's log (the directory may not be writable, or the disk fails).\n"
	if out.String() != want {
		t.Fatalf("the status says:\n%s\nwant:\n%s", out.String(), want)
	}
}

// A scope whose mark could not be read waits, and the status says so.
func TestDescribeConfigSaysThatAMarkCouldNotBeRead(t *testing.T) {
	var out bytes.Buffer
	describeConfig(&out, []configsync.ScopeStatus{{Name: "personal", Seq: 2, Files: 3, MarkUnread: "configsync: the mark could not be read"}})
	want := "Configuration, personal scope: revision 2 (3 files)\n" +
		"Configuration, personal scope: WAITS. the mark could not be read\n"
	if out.String() != want {
		t.Fatalf("the status says:\n%s\nwant:\n%s", out.String(), want)
	}
}

// A scope in which an application that did not end waits for a person is
// said after the scope's own line, with what the Worker gave as the
// reason and the place of the way out.
func TestDescribeConfigSaysThatARecoveryWaits(t *testing.T) {
	var out bytes.Buffer
	describeConfig(&out, []configsync.ScopeStatus{{Name: "shared", Seq: 2, Files: 3, Waiting: "configsync: an application that did not end waits at d/a.md: see docs/runbooks/RECOVERY.md"}})
	want := "Configuration, shared scope: revision 2 (3 files)\n" +
		"Configuration, shared scope: RECOVERY WAITS. an application that did not end waits at d/a.md: see docs/runbooks/RECOVERY.md\n"
	if out.String() != want {
		t.Fatalf("the status says:\n%s\nwant:\n%s", out.String(), want)
	}
}

// Where the Worker cannot have the directory it works in, the status says which that
// is and what to do, beside that nothing is done in the scope until then.
func TestTheStatusSaysWhatStandsInTheWorkersPlace(t *testing.T) {
	var out bytes.Buffer
	describeConfig(&out, []configsync.ScopeStatus{{Name: "personal", Seq: 2, Files: 3, Unasked: true, NoWorkspace: "the Worker needs a directory of its own at /s/personal/.aeos-tmp"}})
	got := out.String()
	for _, want := range []string{"personal scope: the file system of its directory could not be asked", " The Worker needs a directory of its own at /s/personal/.aeos-tmp. Until it answers", "nothing is applied, published or removed"} {
		if !strings.Contains(got, want) {
			t.Errorf("the status says %q, without %q", got, want)
		}
	}
}

// The question to the file systems that failed is said as what it is: that
// the Worker is at work only where it is (its lock), and else that the
// status could not be read, with the error (it goes to the person's own
// terminal, not to a log).
func TestTheStatusSaysWhyTheFileSystemsWereNotAsked(t *testing.T) {
	state := t.TempDir()
	at := filepath.Join(state, "config")
	if err := os.Mkdir(at, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(at, "where.json"), []byte("not what the Worker writes"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&out)
	cmd.SetContext(context.Background())
	askFileSystems(cmd, state, nil)
	if got := out.String(); strings.Contains(got, "at work") || !strings.Contains(got, "could not be read") || !strings.Contains(got, "where.json") {
		t.Errorf("a file that cannot be read: %q", got)
	}
	out.Reset()
	fmt.Fprint(&out, notAsked(configsync.ErrBusy))
	if got := out.String(); !strings.Contains(got, "the Worker is at work") {
		t.Errorf("a Worker at work: %q", got)
	}
}

// A record of this PC that cannot be read keeps nothing of what the Control
// Plane said from being said, and is not passed over: without it the history
// marks no revision as the one followed, and after a rollback nothing is said
// of what waits here.
func TestTheHistoryAndTheRollbackSayThatTheRecordCouldNotBeRead(t *testing.T) {
	state := t.TempDir()
	at := filepath.Join(state, "config", "73000000-0000-7000-8000-000000000001")
	if err := os.MkdirAll(at, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(at, "state.json"), []byte("not a record"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if seq := appliedHere(&out, state, false); seq != 0 || !strings.Contains(out.String(), "could not be read") {
		t.Errorf("the history: %d, %q", seq, out.String())
	}
	out.Reset()
	err := describeRollback(&out, state, 2, worker.ConfigRollbackResult{Revision: &worker.ConfigRevisionInfo{Seq: 5}})
	if err != nil || !strings.Contains(out.String(), "Revision 5 now holds what revision 2 held.") || !strings.Contains(out.String(), "could not be read") {
		t.Errorf("the rollback: %v, %q", err, out.String())
	}
}
