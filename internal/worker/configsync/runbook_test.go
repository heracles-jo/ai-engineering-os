package configsync

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// The Control Plane's log says which file was not scanned by its number in
// the order of the paths, and no path. The Worker's record says which it
// is: the files of the revision with the changes that were sent, by the
// command of docs/runbooks/RECOVERY.md.
func TestTheRunbookFindsAFileByItsNumber(t *testing.T) {
	t.Parallel()
	runbook, err := os.ReadFile("../../../docs/runbooks/RECOVERY.md")
	if err != nil {
		t.Fatal(err)
	}
	_, program, _ := strings.Cut(string(runbook), "jq -r --argjson n 1 '")
	program, _, found := strings.Cut(program, "'")
	if !found {
		t.Fatal("the runbook has no such command")
	}
	jq, err := exec.LookPath("jq")
	if err != nil {
		t.Skip("jq is not here")
	}
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n", "gone.md": "g\n", "same.md": "s\n"})
	e.looks(2)
	// Nothing is on its way, so no number is that of a file of it.
	if out, err := exec.Command(jq, "-r", "--argjson", "n", "1", program, filepath.Join(e.stateDir, ledgerDir, e.personal.ID, ledgerFile)).Output(); err == nil || len(out) > 0 {
		t.Errorf("without a proposal the command says %q", out)
	}
	e.write("personal/notes.md", "v2\n")
	e.write("personal/a/new.md", "n\n")
	e.write("personal/a-new.md", "n\n")
	if err := os.Remove(e.path("personal/gone.md")); err != nil {
		t.Fatal(err)
	}
	e.plane.publishErr = errors.New("not now")
	e.looks(2)
	if e.personal.Head.Seq != 1 {
		t.Fatalf("the head is %d", e.personal.Head.Seq)
	}
	// What is no number of a file finds none, and the last least of all.
	for _, n := range []string{"0", "-1"} {
		if out, err := exec.Command(jq, "-r", "--argjson", "n", n, program, filepath.Join(e.stateDir, ledgerDir, e.personal.ID, ledgerFile)).Output(); err == nil || len(out) > 0 {
			t.Errorf("number %s is said to be %q", n, out)
		}
	}
	for n, want := range []string{configspec.ManifestPath, "a-new.md", "a/new.md", "notes.md", "same.md", "null"} {
		out, err := exec.Command(jq, "-r", "--argjson", "n", strconv.Itoa(n+1), program, filepath.Join(e.stateDir, ledgerDir, e.personal.ID, ledgerFile)).Output()
		if err != nil || string(out) != want+"\n" {
			t.Errorf("file %d is said to be %q (%v), want %s", n+1, out, err, want)
		}
	}
}

// The same for a commit that a person sent, in their own repository.
func TestTheRunbookFindsAFileOfACommit(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("a command for sh")
	}
	runbook, err := os.ReadFile("../../../docs/runbooks/RECOVERY.md")
	if err != nil {
		t.Fatal(err)
	}
	_, command, found := strings.Cut(string(runbook), "  n=1; ")
	command, _, _ = strings.Cut(command, "\n")
	if !found || !strings.Contains(command, "<commit>") {
		t.Fatalf("the runbook has no such command: %q", command)
	}
	dir := t.TempDir()
	for _, name := range []string{"a/file.md", "a-file.md", "z.md", ".aeos/manifest.json"} {
		if err := errors.Join(os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o700), os.WriteFile(filepath.Join(dir, name), []byte("x\n"), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	run := func(within, n string) (string, error) {
		cmd := exec.Command("sh", "-c", "n="+n+"; "+strings.ReplaceAll(command, "<commit>", "HEAD"))
		cmd.Dir = filepath.Join(dir, within)
		out, err := cmd.Output()
		return string(out), err
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "x"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v, %s", args, err, out)
		}
	}
	for n, want := range map[string]string{"1": ".aeos/manifest.json\n", "2": "a-file.md\n", "3": "a/file.md\n", "4": "z.md\n"} {
		// The numbers are those of the whole commit, wherever it is asked.
		for _, within := range []string{".", "a"} {
			if out, err := run(within, n); err != nil || out != want {
				t.Errorf("in %s file %s is said to be %q (%v), want %q", within, n, out, err, want)
			}
		}
	}
	if out, err := run(".", "0"); err == nil || out != "" {
		t.Errorf("number 0 is said to be %q", out)
	}
}
