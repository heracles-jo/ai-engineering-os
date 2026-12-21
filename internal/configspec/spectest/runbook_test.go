package spectest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// git runs git in dir without the configuration of the user or the system.
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.test", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.test"}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// aRepository is a bare repository whose one commit is in one pack, as
// the server's are, and the name of that pack.
func aRepository(t *testing.T) (repo, commit, pack string) {
	t.Helper()
	work := filepath.Join(t.TempDir(), "work")
	git(t, filepath.Dir(work), "init", "-q", "--object-format=sha1", work)
	for name, content := range map[string]string{"a.md": "# a\n", "b/c.md": "# c\n"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(work, name)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(work, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git(t, work, "add", ".")
	git(t, work, "commit", "-q", "-m", "one")
	commit = git(t, work, "rev-parse", "HEAD")
	repo = filepath.Join(t.TempDir(), "server.git")
	git(t, filepath.Dir(repo), "clone", "-q", "--bare", "--no-local", work, repo)
	git(t, repo, "repack", "-q", "-a", "-d")
	found, err := filepath.Glob(filepath.Join(repo, "objects", "pack", "pack-*.pack"))
	if err != nil || len(found) != 1 {
		t.Fatalf("the repository has the packs %v, %v; want one", found, err)
	}
	pack = strings.TrimSuffix(strings.TrimPrefix(filepath.Base(found[0]), "pack-"), ".pack")
	return repo, commit, pack
}

// The fifth review's L-19: a step of the runbook's commands that fails
// stops the command, which ends with that step's status. As pipelines in
// /bin/sh they ended with the status of their last command: a commit that
// is not there gave an empty pack and status 0, and an index that cannot
// be read gave part of a list, or none, and status 0, after which the
// runbook moved the index.
func TestTheRunbooksCommandsStopAtTheStepThatFailed(t *testing.T) {
	repo, commit, pack := aRepository(t)

	// A commit that is not in the repository is not taken out.
	missing := strings.Repeat("0", 40)
	sh := runner(t, true, []string{"<repo.git>", quoted(repo), "<git_commit>", missing}, RunbookTakeOut)
	if out, err := sh.try(RunbookTakeOut); err == nil {
		t.Fatalf("taking out a commit that is not there ended well:\n%s", out)
	}
	// One that is, is (and the test above is of the commit, not of the
	// command).
	runner(t, true, []string{"<repo.git>", quoted(repo), "<git_commit>", commit}, RunbookTakeOut).run(RunbookTakeOut)

	// An index that cannot be read whole is not listed.
	idx := filepath.Join(repo, "objects", "pack", "pack-"+pack+".idx")
	whole, err := os.ReadFile(idx)
	if err != nil {
		t.Fatal(err)
	}
	for name, damaged := range map[string][]byte{
		"cut short":      whole[:len(whole)/2],
		"another header": append([]byte("not an index"), whole[12:]...),
		"that is empty":  {},
	} {
		other := strings.Repeat("f", 40)
		if err := os.WriteFile(filepath.Join(repo, "objects", "pack", "pack-"+other+".idx"), damaged, 0o600); err != nil {
			t.Fatal(err)
		}
		aside := filepath.Join(t.TempDir(), "aside")
		sh := runner(t, true, []string{"repos/<tenant>/<scope>.git", quoted(repo), "<hash>", other, "<aside>", quoted(aside)}, RunbookWhatItHeld)
		if out, err := sh.try(RunbookWhatItHeld); err == nil {
			t.Errorf("an index %s was listed, and the command ended well:\n%s", name, out)
		}
	}
	if err := os.Remove(filepath.Join(repo, "objects", "pack", "pack-"+strings.Repeat("f", 40)+".idx")); err != nil {
		t.Fatal(err)
	}
	// The index that is whole is listed whole.
	aside := filepath.Join(t.TempDir(), "aside")
	listed := runner(t, true, []string{"repos/<tenant>/<scope>.git", quoted(repo), "<hash>", pack, "<aside>", quoted(aside)}, RunbookWhatItHeld).run(RunbookWhatItHeld)
	if n := len(strings.Split(listed, "\n")); n != 5 { // a commit, two trees, two files
		t.Fatalf("the whole index was listed as %d lines, want 5:\n%s", n, listed)
	}
	if info, err := os.Stat(aside); err != nil || info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("the directory aside: %v, mode %v; want one only its owner enters", err, info.Mode().Perm())
	}
}

// The fifth review's M-9, the command by itself: the index is moved aside
// only while its pack is not there.
func TestAnIndexIsSetAsideOnlyWithoutItsPack(t *testing.T) {
	repo, _, pack := aRepository(t)
	packFile := filepath.Join(repo, "objects", "pack", "pack-"+pack)
	aside := filepath.Join(t.TempDir(), "aside")
	if err := os.Mkdir(aside, 0o700); err != nil {
		t.Fatal(err)
	}
	places := []string{"repos/<tenant>/<scope>.git", quoted(repo), "<hash>", pack, "<aside>", quoted(aside)}

	// The pack is there: the index is its pair and stays.
	runner(t, true, places, RunbookSetAside).run(RunbookSetAside)
	if _, err := os.Stat(packFile + ".idx"); err != nil {
		t.Fatalf("the index of a pack that is there was moved: %v", err)
	}
	// The pack is not: the index goes aside.
	if err := os.Remove(packFile + ".pack"); err != nil {
		t.Fatal(err)
	}
	runner(t, true, places, RunbookSetAside).run(RunbookSetAside)
	if _, err := os.Stat(filepath.Join(aside, "pack-"+pack+".idx")); err != nil {
		t.Fatalf("the index of a pack that is not there was not moved aside: %v", err)
	}
	if _, err := os.Stat(packFile + ".idx"); !os.IsNotExist(err) {
		t.Fatalf("the index is still in the repository: %v", err)
	}
}
