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

	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
)

// Codex R9 (found under load, cause J): the publication of many new files
// wrote all of them with one git command, under the one deadline every
// git command has. On a busy PC that command met its deadline at every
// look, nothing of it was kept, and the changes were never published.
//
// The tests need no load: git is run through a script that makes the
// command that writes the files slow in a way that depends only on what
// it is handed.

// slowGit is a git that passes every command on but the one that writes
// the files of a proposal as objects (hash-object -w --stdin-paths).
// That one, by how:
//
//   - "many": handed more than limit files, it does not end;
//   - "few": it writes the files until limit of them were new (an
//     object that is there already costs it nothing), and does not end
//     when files are left. So is a command that is slow: what it wrote
//     before it was killed is written.
//
// A command that does not end is killed at the deadline, which the test
// makes short.
func slowGit(t *testing.T, s *Syncer, how string, limit int, deadline time.Duration) {
	t.Helper()
	dir := t.TempDir()
	script := `#!/bin/sh
real='` + s.git.Path + `'
case " $* " in
*" hash-object -w --no-filters --stdin-paths "*) ;;
*) exec "$real" "$@" ;;
esac
in='` + dir + `'/in.$$
cat > "$in"
if [ ` + how + ` = many ]; then
	if [ "$(wc -l < "$in")" -gt ` + fmt.Sprint(limit) + ` ]; then
		exec sleep 60
	fi
	exec "$real" "$@" < "$in"
fi
ids="$in.ids"
do="$in.do"
"$real" hash-object --no-filters --stdin-paths < "$in" > "$ids" || exit 1
: > "$do"
new=0
left=0
exec 3< "$ids"
while IFS= read -r path; do
	IFS= read -r id <&3
	rest=${id#??}
	fan=${id%"$rest"}
	if [ ! -e "$GIT_OBJECT_DIRECTORY/$fan/$rest" ]; then
		new=$((new+1))
		if [ "$new" -gt ` + fmt.Sprint(limit) + ` ]; then
			left=1
			break
		fi
	fi
	printf '%s\n' "$path" >> "$do"
done < "$in"
"$real" "$@" < "$do" || exit 1
if [ "$left" = 1 ]; then
	exec sleep 60
fi
`
	path := filepath.Join(dir, "git")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	s.git = gitexec.Git{Path: path, Timeout: deadline}
}

// looseIn are the objects that are in the directory a proposal is built
// in, for the scope directory state.
func looseIn(t *testing.T, state string) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	objects := filepath.Join(state, outgoingDir, "objects")
	fans, _ := os.ReadDir(objects)
	for _, fan := range fans {
		names, _ := os.ReadDir(filepath.Join(objects, fan.Name()))
		for _, n := range names {
			if id := fan.Name() + n.Name(); gitexec.IsObjectID(id) {
				out[id] = true
			}
		}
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

// A command that is handed more files than it can write before its
// deadline never ends: the files of a publication are handed to git in
// groups, each to a command with a deadline of its own, and the
// publication is made.
func TestR9APublicationOfManyFilesIsWrittenInGroups(t *testing.T) {
	t.Parallel()
	const files = 700
	e, other := twoPCs(t, map[string]string{"a.md": "a\n"})
	slowGit(t, e.syncer, "many", 2*proposeGroup, 5*time.Second)
	want := map[string]string{"personal/a.md": "a\n"}
	for i := range files {
		rel := fmt.Sprintf("personal/n/%04d.md", i)
		e.write(rel, fmt.Sprintf("%d\n", i))
		want[rel] = fmt.Sprintf("%d\n", i)
	}
	for range 3 {
		_ = e.once()
	}
	if n := len(e.plane.published); n != 1 {
		t.Fatalf("published %d times: a command handed more than %d files does not end, and %d are to be written", n, 2*proposeGroup, files)
	}
	if got := looseIn(t, filepath.Join(e.stateDir, ledgerDir, e.personal.ID)); len(got) != 0 {
		t.Errorf("%d objects are left where the proposal was built", len(got))
	}
	other.mustOnce()
	other.wantFiles(want)
}

// Looks that are each too slow to write everything end all the same: a
// command that met its deadline leaves what it wrote, the next look goes
// on from there, and the publication is made. A file changed between two
// such looks is sent as the last look read it: the object of its earlier
// content, which is still where the proposal is built, is in no bundle.
func TestR9ASlowPublicationGoesOnFromWhatIsWritten(t *testing.T) {
	t.Parallel()
	const files, each = 300, 120
	const before, after = "as the first look read it\n", "as it was saved after\n"
	e, other := twoPCs(t, map[string]string{"a.md": "a\n"})
	slowGit(t, e.syncer, "few", each, 3*time.Second)
	want := map[string]string{"personal/a.md": "a\n", "personal/n/0000.md": after}
	e.write("personal/n/0000.md", before)
	for i := 1; i < files; i++ {
		rel := fmt.Sprintf("personal/n/%04d.md", i)
		e.write(rel, fmt.Sprintf("%d\n", i))
		want[rel] = fmt.Sprintf("%d\n", i)
	}
	// The look that finds the files, and the first that writes them.
	_ = e.once()
	_ = e.once()
	first := looseIn(t, filepath.Join(e.stateDir, ledgerDir, e.personal.ID))
	if len(e.plane.published) != 0 || len(first) != each || !first[blobID(t, before)] {
		t.Fatalf("after the first slow look: published %d times, %d objects are written (want %d), the first file's among them: %v", len(e.plane.published), len(first), each, first[blobID(t, before)])
	}
	e.write("personal/n/0000.md", after)
	grew := 0
	for looks := 0; len(e.plane.published) == 0 || e.plane.sentFiles(t, len(e.plane.published)-1)["n/0000.md"] != after; looks++ {
		if looks == 8 {
			t.Fatalf("after %d more looks: published %d times, %d objects are written", looks, len(e.plane.published), len(looseIn(t, filepath.Join(e.stateDir, ledgerDir, e.personal.ID))))
		}
		was := len(looseIn(t, filepath.Join(e.stateDir, ledgerDir, e.personal.ID)))
		_ = e.once()
		if now := len(looseIn(t, filepath.Join(e.stateDir, ledgerDir, e.personal.ID))); now > was {
			grew++
		}
	}
	if grew == 0 {
		t.Errorf("no look went on from what the one before had written")
	}
	for i, p := range e.plane.published {
		if packed(t, p.bundle)[blobID(t, before)] {
			t.Errorf("publication %d holds the object of content no look read for it: the first file as it was before it was saved again", i)
		}
	}
	if got := looseIn(t, filepath.Join(e.stateDir, ledgerDir, e.personal.ID)); len(got) != 0 {
		t.Errorf("%d objects are left where the proposal was built", len(got))
	}
	other.looks(2)
	other.wantFiles(want)
}
