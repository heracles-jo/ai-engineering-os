package spectest

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The commands docs/runbooks/RECOVERY.md gives for putting a revision's
// commit back into the Control Plane's repository from a PC that holds it
// ("DB는 복원했는데 저장소가 더 옛것이다"). They are here word for word, so
// that a test runs what the operator is told to type: Recover fails when the
// runbook does not hold each of them as it is written here.
//
// A Worker's repo.git holds the commits of the revisions it took and what
// they hold, not their parents, and has no branch: `git bundle` needs a
// named ref and walks the parents, and cannot take a commit out of it.
// These do not walk.
const (
	RunbookTakeOut = "git -C <repo.git> rev-list --objects --no-walk <git_commit> | git -C <repo.git> pack-objects --stdout > revision.pack"
	RunbookPutIn   = "git -C repos/<tenant>/<scope>.git index-pack --stdin --fsck-objects < revision.pack"
	RunbookIsThere = "git -C repos/<tenant>/<scope>.git cat-file -t <git_commit>"
	RunbookIsWhole = "git -C repos/<tenant>/<scope>.git rev-list --objects --no-walk <git_commit>"
)

// The command the runbook gives for a scope that has no repository to put
// the commit into: the backup is from before the scope's first revision.
// It makes what the server makes for a scope (configrepo's ensureRepo): a
// bare repository whose HEAD names refs/heads/main, made without the
// user's and the system's git configuration, that only its owner enters.
const RunbookMakeRepo = "(umask 077 && GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null git init --bare --initial-branch=main repos/<tenant>/<scope>.git)"

// Recover does what the runbook says: it takes commit out of the
// repository from (a PC's) and puts it into the repository to (the Control
// Plane's), and then checks it as the runbook says to. It returns what the
// last check printed: the commit and what it holds.
func Recover(t testing.TB, from, to, commit string) string {
	t.Helper()
	run := runner(t, from, to, commit, "", RunbookTakeOut, RunbookPutIn, RunbookIsThere, RunbookIsWhole)
	run(RunbookTakeOut)
	run(RunbookPutIn)
	if kind := run(RunbookIsThere); kind != "commit" {
		t.Fatalf("after the runbook's commands %s is %q in %s, not a commit", commit, kind, to)
	}
	return run(RunbookIsWhole)
}

// MakeRepository does what the runbook says for a scope without a
// repository: it makes one at to (the Control Plane's), for Recover to put
// a commit into. It is run as a user whose own git configuration would
// make another kind of repository: the command is to leave that out.
func MakeRepository(t testing.TB, to string) {
	t.Helper()
	const users = "[core]\n\tsharedRepository = world\n[init]\n\tdefaultBranch = other\n"
	runner(t, "", to, "", users, RunbookMakeRepo)(RunbookMakeRepo)
}

// runner returns what runs one of the runbook's commands as it is written,
// with the places of this test for the ones the runbook leaves open. It
// fails when the runbook does not hold each of the commands word for word.
// config is the git configuration of the user who types them ("" for none).
func runner(t testing.TB, from, to, commit, config string, commands ...string) func(command string) string {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("where this file is cannot be told")
	}
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(here), "..", "..", "..", "docs", "runbooks", "RECOVERY.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if !strings.Contains(string(raw), "`"+command+"`") {
			t.Fatalf("the runbook does not give the command this test runs: %s", command)
		}
	}
	dir := t.TempDir()
	global := os.DevNull
	if config != "" {
		global = filepath.Join(dir, "gitconfig")
		if err := os.WriteFile(global, []byte(config), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return func(command string) string {
		t.Helper()
		line := strings.NewReplacer(
			"<repo.git>", quoted(from), "repos/<tenant>/<scope>.git", quoted(to), "<git_commit>", commit,
		).Replace(command)
		cmd := exec.Command("/bin/sh", "-c", line)
		cmd.Dir = dir // revision.pack is written and read here
		cmd.Env = []string{
			"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "LC_ALL=C",
			"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + global,
		}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("the runbook's command failed: %s\n%v\n%s", command, err, out)
		}
		return strings.TrimSpace(string(out))
	}
}

func quoted(path string) string { return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'" }
