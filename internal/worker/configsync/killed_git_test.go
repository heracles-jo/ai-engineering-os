package configsync

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
	"github.com/heracles-jo/ai-engineering-os/internal/testprogram"
)

// killedWhenAsked puts a git in the way that is killed when it is asked
// whether the repository has the applied revision, and says how often it was.
func killedWhenAsked(t *testing.T, git string) (path string, times func() int) {
	t.Helper()
	dir := t.TempDir()
	path, count := filepath.Join(dir, "git"), filepath.Join(dir, "count")
	script := "#!/bin/sh\ncase \"$*\" in *'cat-file -e'*) echo >> '" + count + "'; kill -9 $$;; esac\nexec '" + git + "' \"$@\"\n"
	testprogram.Write(t, path, script)
	if err := exec.Command(path, "version").Run(); err != nil {
		t.Skip("this system runs no script")
	}
	return path, func() int {
		raw, _ := os.ReadFile(count)
		return len(raw)
	}
}

// A git that is killed did not say that the applied revision is not here.
// Nothing is written or fetched for it, what is there stays, and a later look
// does what this one could not.
func TestAGitThatIsKilledDoesNotSayTheRevisionIsLost(t *testing.T) {
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.shared}
	first := e.plane.publish(e.shared, map[string]string{"a.md": "a\n", "b.md": "b\n"})
	e.mustOnce()
	e.remove("shared/a.md")
	fetched, git := len(e.plane.fetched), e.syncer.git.Path
	path, times := killedWhenAsked(t, git)
	e.syncer.git.Path = path
	e.mustOnce()
	if times() == 0 {
		t.Fatal("it was not asked")
	}
	e.wantFiles(map[string]string{"shared/b.md": "b\n"})
	if got := e.last(e.shared); !got.Failed || got.AppliedRevisionID != first.ID {
		t.Errorf("the report: %+v", got)
	}
	if l := e.ledger(e.shared); l.RevisionID != first.ID || l.Refused != nil {
		t.Errorf("the record: revision %s, refused %+v", l.RevisionID, l.Refused)
	}
	e.syncer.git.Path = git
	e.mustOnce()
	e.wantFiles(map[string]string{"shared/a.md": "a\n", "shared/b.md": "b\n"})
	e.wantReport(e.shared, Report{AppliedRevisionID: first.ID})
	if len(e.plane.fetched) != fetched {
		t.Errorf("fetched again: %v", e.plane.fetched[fetched:])
	}
}

// The same for a command that needs it: it fails and says that git did, not that
// the revision is not here, and the file and the conflict are as they were.
func TestAConflictStaysWhenGitIsKilled(t *testing.T) {
	e, other := twoPCs(t, map[string]string{"poem.md": poemBase})
	other.write("personal/poem.md", poemTop)
	other.looks(2)
	e.write("personal/poem.md", poemOther)
	e.looks(3)
	path, times := killedWhenAsked(t, e.syncer.git.Path)
	was := os.Getenv("PATH")
	t.Setenv("PATH", filepath.Dir(path)+string(os.PathListSeparator)+was)
	var killed *gitexec.Error
	if err := Resolve(context.Background(), e.stateDir, "poem.md", false); !errors.As(err, &killed) || times() == 0 {
		t.Errorf("answered %v, and git was asked %d times", err, times())
	}
	e.wantFiles(map[string]string{"personal/poem.md": poemOther})
	if l := e.ledger(e.personal); len(l.Conflicts) != 1 {
		t.Errorf("the conflicts: %+v", l.Conflicts)
	}
	t.Setenv("PATH", was)
	if err := Resolve(context.Background(), e.stateDir, "poem.md", false); err != nil {
		t.Fatal(err)
	}
	e.wantFiles(map[string]string{"personal/poem.md": poemTop})
}
