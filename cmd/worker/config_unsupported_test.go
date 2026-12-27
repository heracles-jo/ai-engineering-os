package main

import (
	"bytes"
	"testing"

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
			Code: configsync.UnsupportedFileSystem, Kind: "user", Dir: "/mnt/share/sync/personal", Journal: true,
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
