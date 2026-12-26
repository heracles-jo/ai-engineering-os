//go:build darwin || linux

package configsync

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The boundaries that wait for the owner's decision (ADR-037, "제안: 소유자가
// 정할 경계 셋"), as they are: what each leaves, and that the way back the
// runbook gives leads back. A test here that fails because a boundary is
// gone is good news: the ADR and the runbook say it then.

// Boundary 1 (Codex R10-H1, TestZZTail/link). A revision removes b.md; the
// machine stops right after the move and the end of the log is lost;
// somebody puts the Worker's own file back at its name in the staging
// directory. That reads as "the move was not made": the removal is
// published as the user's. The content is in .aeos-kept, and copied to its
// path it is published again.
func TestR11LimitAPlaceholderPutBackReadsAsAPathNotComeTo(t *testing.T) {
	t.Parallel()
	three := map[string]string{"a.md": "A\n", "b.md": "B\n", "c.md": "C\n"}
	e, _, _ := atFirstOwn(t, three, map[string]string{"c.md": "C\n"})
	staging := e.path("personal/" + tmpDir)
	beside := filepath.Join(t.TempDir(), "beside")
	lose := e.flushedLog(e.personal)
	spot := ""
	if !e.stopAt(func(step, p string) error {
		// The file the Worker makes for b.md to be moved onto, from when it
		// is there: another name for it, before the Worker reads it.
		if names, _ := filepath.Glob(filepath.Join(staging, "held-1-*")); spot == "" && len(names) != 0 {
			spot = names[len(names)-1]
			if err := os.Link(spot, beside); err != nil {
				t.Fatal(err)
			}
			t.Logf("linked at %s %s", step, p)
		}
		if step == justMoved && p == "b.md" {
			panic(crash{})
		}
		return nil
	}) || spot == "" {
		t.Fatal("the Worker did not stop after its move of b.md: the test does not run what it names")
	}
	if lose() == 0 {
		t.Fatal("the log was all on the disk: nothing is lost, and the test does not run what it names")
	}
	if got := fileHolds(t, spot); got != "B\n" {
		t.Fatalf("the name in the staging directory holds %q, not what was taken out of b.md", got)
	}
	if err := os.Rename(spot, filepath.Join(staging, "other")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(beside, spot); err != nil {
		t.Fatal(err)
	}
	e.plane.publish(e.personal, three)
	sent := len(e.plane.published)
	e.restart()
	e.someLooks(5)
	if len(e.plane.published) == sent {
		t.Fatal("no removal is published: the boundary is gone, or the test does not run what it names")
	}
	if _, there := e.plane.sentFiles(t, len(e.plane.published)-1)["b.md"]; there {
		t.Fatal("b.md is still in the scope")
	}
	// The way back.
	at := ""
	for _, k := range e.keptOf("personal") {
		if k.content == "B\n" {
			at = k.path
		}
	}
	if at == "" {
		t.Fatalf("what was taken out of b.md is not kept: %v", everything(t, e.path("personal")))
	}
	e.write("personal/b.md", "B\n")
	e.someLooks(5)
	if got := e.plane.sentFiles(t, len(e.plane.published)-1)["b.md"]; got != "B\n" {
		t.Errorf("after b.md was copied back the scope holds %q for it", got)
	}
}

// Boundary 2 (Codex R9-H2, TestZZDir/occupied). In the instant a file is
// replaced somebody puts a directory with content at its path, and right
// after the exchange another file: the directory's place is taken. It is
// in .aeos-kept, whole, and the path waits. Moved out of there under
// another name, and the path resolved, all of it is in the scope.
func TestR11LimitADirectoryWhosePlaceIsTakenIsKept(t *testing.T) {
	t.Parallel()
	const users, later = "the user's\n", "saved later\n"
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b1\n"})
	at := e.path("personal/a.md")
	var ino uint64
	taken := false
	e.stopAt(func(step, p string) error {
		switch {
		case p == "a.md" && step == "rename" && ino == 0:
			if err := os.Remove(at); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(at, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(at, "child.md"), []byte(users), 0o644); err != nil {
				t.Fatal(err)
			}
			ino = dirIno(t, at)
		case p == "a.md" && step == justMoved && !taken:
			taken = true
			saveByRename(t, at, later)
		}
		return nil
	})
	if !taken {
		t.Fatal("the place was not taken: the test does not run what it names")
	}
	e.syncer.fault = nil
	e.someLooks(3)
	got := holdsUnder(t, e.path("personal"), users)
	if len(got) != 1 || !strings.HasPrefix(got[0], ".aeos-kept/") || !strings.HasSuffix(got[0], "/a.md/child.md") {
		t.Fatalf("the user's file is at %v: the boundary is another than the one written down", got)
	}
	kept := e.path("personal/" + filepath.Dir(got[0]))
	if now := dirIno(t, kept); now != ino {
		t.Errorf("the directory kept is another (inode %d, was %d)", now, ino)
	}
	e.holds("personal/a.md", later)
	e.waits(e.personal, "a.md")
	e.nonePublishedUnder("a.md")
	// The way back.
	if err := os.Rename(kept, e.path("personal/a-directory")); err != nil {
		t.Fatal(err)
	}
	if err := Resolve(context.Background(), e.stateDir, "a.md", true); err != nil {
		t.Fatal(err)
	}
	e.someLooks(5)
	head := e.plane.sentFiles(t, len(e.plane.published)-1)
	if head["a.md"] != later || head["a-directory/child.md"] != users {
		t.Errorf("after the way back the scope holds %v", head)
	}
}
