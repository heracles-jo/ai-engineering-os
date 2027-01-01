//go:build darwin || linux

package configsync

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
	"github.com/heracles-jo/ai-engineering-os/internal/testprogram"
)

// Codex R9 (found under load, cause J): the publication of many new files
// wrote each file as an object of its own, all with one git command,
// under the one deadline every git command has. On a busy PC that command
// met its deadline at every look, and the changes were never published.
//
// The files are written with one command into one pack (repo.store, git
// fast-import), whose cost grows with the bytes and hardly with the
// number of files; the tests need no load: git is run through a script
// that tells what it is run for, and that makes the command that writes
// the files fail in the ways named.

// tellingGit is a git that passes every command on, writes down the
// command of each call (its first word that is no option) in calls, and
// does with the command that writes the files of a proposal (fast-import)
// what the file how says when it is run:
//
//   - "pass", or no such file: nothing else;
//   - "killed": the real command writes everything, and then this one
//     does not end: it is killed at the deadline, as a command that is
//     too slow is, with its objects written;
//   - "early": the real command writes everything, and of the names it
//     gave only the first two are left: as a command that ended, without
//     an error, before it had written every file;
//   - "crash": the real command is given the beginning of its input only,
//     and dies of it: git leaves a report of that in the repository
//     (fast_import_crash_<pid>).
func tellingGit(t *testing.T, s *Syncer, deadline time.Duration) (how, calls string) {
	t.Helper()
	dir := t.TempDir()
	how, calls = filepath.Join(dir, "how"), filepath.Join(dir, "calls")
	script := `#!/bin/sh
real='` + s.git.Path + `'
marks=
import=
for a in "$@"; do
	case "$a" in
	--export-marks=*) marks=${a#--export-marks=} ;;
	fast-import) import=1 ;;
	esac
done
skip=
for a in "$@"; do
	if [ -n "$skip" ]; then skip=; continue; fi
	case "$a" in
	-c) skip=1 ;;
	-*) ;;
	*) printf '%s\n' "$a" >> '` + calls + `'; break ;;
	esac
done
mode=pass
[ -n "$import" ] && [ -f '` + how + `' ] && mode=$(cat '` + how + `')
case "$mode" in
pass) exec "$real" "$@" ;;
crash) head -c 40 | "$real" "$@"; exit $? ;;
esac
"$real" "$@" || exit 1
case "$mode" in
killed) exec sleep 60 ;;
early) head -n 2 "$marks" > "$marks.part" && mv "$marks.part" "$marks" ;;
esac
`
	path := filepath.Join(dir, "git")
	testprogram.Write(t, path, script)
	s.git = gitexec.Git{Path: path, Timeout: deadline}
	return how, calls
}

// everyFile is every file under dir with its size, by its path in dir.
func everyFile(t *testing.T, dir string) map[string]int64 {
	t.Helper()
	out := map[string]int64{}
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		out[rel] = info.Size()
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return out
}

// packed are the objects in the pack of a bundle.
func packed(t *testing.T, bundle []byte) map[string]bool {
	t.Helper()
	_, pack, found := bytes.Cut(bundle, []byte("\n\n"))
	if !found {
		t.Fatal("a bundle without a header")
	}
	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", "--bare", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	unpack := exec.Command("git", "--git-dir", dir, "unpack-objects", "-q")
	unpack.Stdin = bytes.NewReader(pack)
	if out, err := unpack.CombinedOutput(); err != nil {
		t.Fatalf("git unpack-objects: %v: %s", err, out)
	}
	list, err := exec.Command("git", "--git-dir", dir, "cat-file", "--batch-all-objects", "--batch-check=%(objectname)").Output()
	if err != nil {
		t.Fatalf("git cat-file: %v", err)
	}
	out := map[string]bool{}
	for _, id := range strings.Fields(string(list)) {
		out[id] = true
	}
	return out
}

// blobID is the name git gives content.
func blobID(t *testing.T, content string) string {
	t.Helper()
	cmd := exec.Command("git", "hash-object", "--stdin")
	cmd.Stdin = strings.NewReader(content)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git hash-object: %v", err)
	}
	return strings.TrimSpace(string(out))
}

// The git commands of a proposal are as many for seven hundred new files
// as for seven: none is run for each file or for each so many files, and
// each has the deadline every git command has. What one command has to
// do is bounded by what a revision may hold (configspec.MaxFiles,
// MaxTotalBytes), not by a number of commands that grows.
func TestR9TheCommandsOfAProposalDoNotGrowWithItsFiles(t *testing.T) {
	t.Parallel()
	count := func(files int) (map[string]int, *env) {
		e, other := twoPCs(t, map[string]string{"a.md": "a\n", "keep/k.md": "k\n"})
		_, calls := tellingGit(t, e.syncer, 20*time.Second)
		want := map[string]string{"personal/a.md": "a\n", "personal/keep/k.md": "k\n"}
		for i := range files {
			rel := fmt.Sprintf("personal/n/%04d.md", i)
			e.write(rel, fmt.Sprintf("%d\n", i))
			want[rel] = fmt.Sprintf("%d\n", i)
		}
		// The look that finds the files.
		e.mustOnce()
		if err := os.Remove(calls); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		// The look that publishes them.
		e.mustOnce()
		if n := len(e.plane.published); n != 1 {
			t.Fatalf("%d files: published %d times", files, n)
		}
		ran := map[string]int{}
		for _, c := range strings.Fields(fileHolds(t, calls)) {
			ran[c]++
		}
		if ran["fast-import"] != 1 || ran["pack-objects"] != 1 {
			t.Errorf("%d files: the commands of the look that published them: %v; want the files written by one command and packed by one", files, ran)
		}
		if left := everyFile(t, filepath.Join(e.stateDir, ledgerDir, e.personal.ID, outgoingDir)); len(left) != 0 {
			t.Errorf("%d files: %d files are left where the proposal was built", files, len(left))
		}
		// What is sent is what is new: the files, the manifest, the
		// directories that changed (the top, n, and those of the
		// manifest) and the commit. The file and the directory that
		// stayed are the Control Plane's already.
		sent := packed(t, e.plane.published[0].bundle)
		if wantN := files + 1 + 2 + strings.Count(configspec.ManifestPath, "/") + 1; len(sent) != wantN || sent[blobID(t, "k\n")] || sent[blobID(t, "a\n")] {
			t.Errorf("%d files: the bundle holds %d objects, want %d; the file that stayed among them: %v", files, len(sent), wantN, sent[blobID(t, "k\n")] || sent[blobID(t, "a\n")])
		}
		other.mustOnce()
		other.wantFiles(want)
		return ran, e
	}
	few, _ := count(7)
	many, _ := count(700)
	if fmt.Sprint(few) != fmt.Sprint(many) {
		t.Errorf("the git commands of a publication of 7 files: %v; of 700 files: %v; want the same", few, many)
	}
}

// A proposal holds nothing but what its own look read. The command that
// writes the files is killed at its deadline after it wrote them, ends
// early with part of them named, or dies (a full disk does that at every
// look): nothing is published by that look, and
// nothing is left of what it wrote (not in the directory the proposal is
// built in, and not in the Worker's repository, which holds what it was
// sent and nothing it made). A file is saved again before the next look:
// the publication that is then made holds it as that look read it, and
// the object of its earlier content, which the failed command had
// written, is in no bundle.
func TestR9AProposalHoldsOnlyWhatItsLookRead(t *testing.T) {
	t.Parallel()
	for _, fault := range []string{"killed", "early", "crash"} {
		t.Run(fault, func(t *testing.T) {
			t.Parallel()
			const files = 40
			const before, after = "as the first look read it\n", "as it was saved after\n"
			e, other := twoPCs(t, map[string]string{"a.md": "a\n"})
			how, calls := tellingGit(t, e.syncer, 3*time.Second)
			state := filepath.Join(e.stateDir, ledgerDir, e.personal.ID)
			want := map[string]string{"personal/a.md": "a\n", "personal/n/0000.md": after}
			e.write("personal/n/0000.md", before)
			for i := 1; i < files; i++ {
				rel := fmt.Sprintf("personal/n/%04d.md", i)
				e.write(rel, fmt.Sprintf("%d\n", i))
				want[rel] = fmt.Sprintf("%d\n", i)
			}
			// The look that finds the files; then the one that would
			// publish them, with the command that fails.
			e.mustOnce()
			repoWas := everyFile(t, filepath.Join(state, repoDir))
			if err := os.WriteFile(how, []byte(fault), 0o600); err != nil {
				t.Fatal(err)
			}
			err := e.once()
			if !strings.Contains(fileHolds(t, calls), "fast-import") {
				t.Fatal("the command that writes the files was not run: the test does not run what it names")
			}
			if len(e.plane.published) != 0 {
				t.Fatalf("published %d times by a look whose command %s (the look: %v)", len(e.plane.published), fault, err)
			}
			if left := everyFile(t, filepath.Join(state, outgoingDir)); len(left) != 0 {
				t.Errorf("%d files are left where the proposal was built: %v", len(left), left)
			}
			if now := everyFile(t, filepath.Join(state, repoDir)); fmt.Sprint(now) != fmt.Sprint(repoWas) {
				t.Errorf("the Worker's repository changed by a proposal that was not made: %d files, were %d", len(now), len(repoWas))
			}
			// Saved again; the command works again.
			e.write("personal/n/0000.md", after)
			if err := os.WriteFile(how, []byte("pass"), 0o600); err != nil {
				t.Fatal(err)
			}
			for looks := 0; len(e.plane.published) == 0 || e.plane.sentFiles(t, len(e.plane.published)-1)["n/0000.md"] != after; looks++ {
				if looks == 6 {
					t.Fatalf("after %d more looks: published %d times", looks, len(e.plane.published))
				}
				_ = e.once()
			}
			for i, p := range e.plane.published {
				if packed(t, p.bundle)[blobID(t, before)] {
					t.Errorf("publication %d holds the object of content no look of its own read: the first file as it was before it was saved again", i)
				}
			}
			if left := everyFile(t, filepath.Join(state, outgoingDir)); len(left) != 0 {
				t.Errorf("%d files are left where the proposal was built", len(left))
			}
			other.looks(2)
			other.wantFiles(want)
		})
	}
}

// The names of the objects written are git's own, each for the content it
// was handed, in the order handed; and a command that ended with part of
// them named is an error of the writing itself, not one git makes of what
// it is handed next.
func TestR9TheFilesOfAProposalAreNamedByGitOrNotAtAll(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	how, _ := tellingGit(t, e.syncer, 20*time.Second)
	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", "--bare", filepath.Join(dir, "r.git")).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	r := repo{git: e.syncer.git, dir: filepath.Join(dir, "r.git")}
	contents := [][]byte{[]byte("one\n"), []byte(""), []byte("three\nlines\nwith no end"), []byte("one\n"), {0, 1, 2, '\n', 255}}
	write := func(name string) ([]string, error) {
		work := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Join(work, "objects"), 0o700); err != nil {
			t.Fatal(err)
		}
		return r.store(t.Context(), gitexec.View{GitDir: r.dir, Quarantine: filepath.Join(work, "objects")}, work, contents)
	}
	ids, err := write("whole")
	if err != nil || len(ids) != len(contents) {
		t.Fatalf("the files written: %v, %v", ids, err)
	}
	for i, data := range contents {
		if want := blobID(t, string(data)); ids[i] != want {
			t.Errorf("content %d is named %s, want %s", i, ids[i], want)
		}
	}
	if err := os.WriteFile(how, []byte("early"), 0o600); err != nil {
		t.Fatal(err)
	}
	if ids, err := write("part"); err == nil || !strings.Contains(err.Error(), "did not write every file") {
		t.Errorf("a command that named part of the files: %v, %v; want the error that says so", ids, err)
	}
}

// What a command that died left of itself in the Worker's repository goes,
// and nothing else does: neither in a directory beside it that the path of
// the repository names when it is read as a pattern (Codex R11-H3: a file
// of another scope's was deleted), nor what has not the exact name git
// gives its report, or is no ordinary file.
func TestR11OnlyGitsOwnReportOfItsEndIsRemoved(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	how, _ := tellingGit(t, e.syncer, 20*time.Second)
	dir := t.TempDir()
	mine, beside := filepath.Join(dir, "state[1]", "r.git"), filepath.Join(dir, "state1", "r.git")
	for _, d := range []string{mine, beside} {
		if out, err := exec.Command("git", "init", "-q", "--bare", d).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v: %s", err, out)
		}
	}
	var stays []string
	for _, p := range []string{
		filepath.Join(beside, "fast_import_crash_77"), filepath.Join(beside, "fast_import_crash_notes"),
		filepath.Join(mine, "fast_import_crash_notes"), filepath.Join(mine, "fast_import_crash_"),
		filepath.Join(mine, "fast_import_crash_7.md"), filepath.Join(mine, "my_fast_import_crash_7"),
	} {
		if err := os.WriteFile(p, []byte("somebody's\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		stays = append(stays, p)
	}
	if err := os.Symlink(stays[0], filepath.Join(mine, "fast_import_crash_8")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(mine, "fast_import_crash_9"), 0o700); err != nil {
		t.Fatal(err)
	}
	stays = append(stays, filepath.Join(mine, "fast_import_crash_8"), filepath.Join(mine, "fast_import_crash_9"))
	was := everyFile(t, mine)
	if err := os.WriteFile(how, []byte("crash"), 0o600); err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(dir, "work")
	if err := os.MkdirAll(filepath.Join(work, "objects"), 0o700); err != nil {
		t.Fatal(err)
	}
	r := repo{git: e.syncer.git, dir: mine}
	if _, err := r.store(t.Context(), gitexec.View{GitDir: r.dir, Quarantine: filepath.Join(work, "objects")}, work, [][]byte{[]byte("one\n"), []byte("two\n")}); err == nil {
		t.Fatal("the command did not fail: the test does not run what it names")
	}
	for _, p := range stays {
		if _, err := os.Lstat(p); err != nil {
			t.Errorf("%s is gone: %v", p, err)
		}
	}
	if now := everyFile(t, mine); fmt.Sprint(now) != fmt.Sprint(was) {
		t.Errorf("the repository holds %v after the command died, want %v", now, was)
	}
}
