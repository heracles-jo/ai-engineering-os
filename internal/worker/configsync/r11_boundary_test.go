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
