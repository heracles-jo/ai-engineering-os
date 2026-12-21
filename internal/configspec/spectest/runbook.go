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

// The shell the runbook says to type its commands in: one that has
// inherited nothing but PATH (the fourth review's L-16). git takes its
// repository, its objects, its configuration, its templates and its hash
// from the environment when they are there (GIT_DIR, GIT_OBJECT_DIRECTORY,
// GIT_CONFIG_COUNT, GIT_TEMPLATE_DIR, GIT_DEFAULT_HASH and more), and a
// command typed where one of them is set goes to another repository or
// makes another kind of one. The shell has no HOME either: git reads no
// configuration of the user in it.
const RunbookCleanShell = `env -i PATH="$PATH" /bin/sh`

// The command the runbook gives for a scope that has no repository to put
// the commit into: the backup is from before the scope's first revision.
// It makes what the server makes for a scope (configrepo's ensureRepo): a
// bare repository of SHA-1 objects whose HEAD names refs/heads/main, made
// without the user's and the system's git configuration, that only its
// owner enters.
const RunbookMakeRepo = "(umask 077 && GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null git init --bare --initial-branch=main --object-format=sha1 repos/<tenant>/<scope>.git)"

// The commands the runbook gives for a pack and an index that are no
// longer a pair ("errorClass가 store.unreadable이다"). A pack without its
// index, as a publication that was cut off leaves it, gets its index made
// again from the pack. An index without its pack has nothing to be made
// from: once what could be brought back is in the repository under other
// names, the runbook says to list what the index held and whether each is
// there now, and to move the index out of the repository. <hash> is the
// name of that pack, <aside> a directory that is not in the repository.
const (
	RunbookIndexAgain = "git -C repos/<tenant>/<scope>.git index-pack objects/pack/pack-<hash>.pack"
	RunbookWhatItHeld = "git show-index --object-format=sha1 < repos/<tenant>/<scope>.git/objects/pack/pack-<hash>.idx | cut -d' ' -f2 | git -C repos/<tenant>/<scope>.git cat-file --batch-check"
	RunbookSetAside   = "mv repos/<tenant>/<scope>.git/objects/pack/pack-<hash>.idx <aside>/"
)

// Recover does what the runbook says: it takes commit out of the
// repository from (a PC's) and puts it into the repository to (the Control
// Plane's), and then checks it as the runbook says to. It returns what the
// last check printed: the commit and what it holds.
func Recover(t testing.TB, from, to, commit string) string {
	t.Helper()
	run := runner(t, true, []string{"<repo.git>", quoted(from), "repos/<tenant>/<scope>.git", quoted(to), "<git_commit>", commit},
		RunbookTakeOut, RunbookPutIn, RunbookIsThere, RunbookIsWhole)
	run(RunbookTakeOut)
	run(RunbookPutIn)
	if kind := run(RunbookIsThere); kind != "commit" {
		t.Fatalf("after the runbook's commands %s is %q in %s, not a commit", commit, kind, to)
	}
	return run(RunbookIsWhole)
}

// MakeRepository does what the runbook says for a scope without a
// repository: it makes one at to (the Control Plane's), for Recover to put
// a commit into. The command is typed in the runbook's shell, by someone
// whose own shell has inherited what would make another kind of
// repository, somewhere else.
func MakeRepository(t testing.TB, to string) {
	t.Helper()
	runner(t, true, []string{"repos/<tenant>/<scope>.git", quoted(to)}, RunbookMakeRepo)(RunbookMakeRepo)
}

// MakeRepositoryInTheUsersShell types the same command where the runbook
// does not say to: in the shell of a user whose own git configuration and
// whose GIT_DEFAULT_HASH would make another kind of repository. The
// command itself leaves those out; what else a shell may have inherited,
// only the runbook's shell does.
func MakeRepositoryInTheUsersShell(t testing.TB, to string) {
	t.Helper()
	runner(t, false, []string{"repos/<tenant>/<scope>.git", quoted(to)}, RunbookMakeRepo)(RunbookMakeRepo)
}

// IndexAgain does what the runbook says for a pack of the repository to
// that has no index: it makes the index from the pack. pack is the name of
// the pack without "pack-" and ".pack".
func IndexAgain(t testing.TB, to, pack string) {
	t.Helper()
	runner(t, true, []string{"repos/<tenant>/<scope>.git", quoted(to), "<hash>", pack}, RunbookIndexAgain)(RunbookIndexAgain)
}

// SetAside does what the runbook says for an index of the repository to
// that has no pack: it lists the objects the index held, each with what
// the repository says of it now, and moves the index to the directory
// aside. It returns the list, a line for an object: "<id> <type> <size>"
// for one that is in the repository, "<id> missing" for one that is not.
func SetAside(t testing.TB, to, pack, aside string) []string {
	t.Helper()
	run := runner(t, true, []string{"repos/<tenant>/<scope>.git", quoted(to), "<hash>", pack, "<aside>", quoted(aside)}, RunbookWhatItHeld, RunbookSetAside)
	held := run(RunbookWhatItHeld)
	run(RunbookSetAside)
	return strings.Split(held, "\n")
}

// runner returns what types one of the runbook's commands as it is
// written, with the places of this test for the ones the runbook leaves
// open (places: what is written, what is typed for it, and so on). It
// fails when the runbook does not hold each of the commands word for word.
//
// The one who types has a shell that inherited a good deal: a git
// configuration of the user and environment variables of git, each of
// which would send a command elsewhere or make another kind of repository.
// With clean the command is typed as the runbook says, in the shell it
// gives; without, in the user's own, where only the configuration and
// GIT_DEFAULT_HASH are in the way.
func runner(t testing.TB, clean bool, places []string, commands ...string) func(command string) string {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("where this file is cannot be told")
	}
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(here), "..", "..", "..", "docs", "runbooks", "RECOVERY.md"))
	if err != nil {
		t.Fatal(err)
	}
	if clean {
		commands = append(commands, RunbookCleanShell)
	}
	for _, command := range commands {
		if !strings.Contains(string(raw), "`"+command+"`") {
			t.Fatalf("the runbook does not give the command this test runs: %s", command)
		}
	}
	dir := t.TempDir()
	home, template := filepath.Join(dir, "home"), filepath.Join(dir, "template")
	for _, made := range []string{home, filepath.Join(template, "hooks")} {
		if err := os.MkdirAll(made, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(template, "hooks", "planted"), []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	users := "[core]\n\tsharedRepository = world\n[init]\n\tdefaultBranch = other\n\tdefaultObjectFormat = sha256\n\ttemplateDir = " + template + "\n"
	if err := os.WriteFile(filepath.Join(home, ".gitconfig"), []byte(users), 0o600); err != nil {
		t.Fatal(err)
	}
	env := []string{"PATH=" + os.Getenv("PATH"), "HOME=" + home, "GIT_DEFAULT_HASH=sha256"}
	if clean {
		env = append(env,
			"GIT_DIR="+filepath.Join(dir, "elsewhere.git"),
			"GIT_OBJECT_DIRECTORY="+filepath.Join(dir, "elsewhere-objects"),
			"GIT_TEMPLATE_DIR="+template,
			"GIT_CONFIG_COUNT=2",
			"GIT_CONFIG_KEY_0=core.sharedRepository", "GIT_CONFIG_VALUE_0=world",
			"GIT_CONFIG_KEY_1=init.defaultBranch", "GIT_CONFIG_VALUE_1=other",
		)
	}
	return func(command string) string {
		t.Helper()
		line := strings.NewReplacer(places...).Replace(command)
		if clean {
			line = RunbookCleanShell + " -c " + quoted(line)
		}
		cmd := exec.Command("/bin/sh", "-c", line)
		cmd.Dir = dir // revision.pack is written and read here
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("the runbook's command failed: %s\n%v\n%s", command, err, out)
		}
		return strings.TrimSpace(string(out))
	}
}

func quoted(path string) string { return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'" }
