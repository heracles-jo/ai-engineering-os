//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The question to the file system of a scope's directory (tree.probe),
// as the ninth review found it (Codex R9-H4, R9-H5).

// answering makes the exchange of the question asked in dir answer err
// (nil: as the file system does), and runs checked after the question's
// last check, before its own files are removed; until the test ends.
func answering(t *testing.T, dir string, err error, checked func()) {
	t.Helper()
	probeSteps.Store(dir, func(step string) error {
		switch step {
		case "exchange":
			return err
		case "checked":
			if checked != nil {
				checked()
			}
		}
		return nil
	})
	t.Cleanup(func() { probeSteps.Delete(dir) })
}

// R9-H4: a file system that renames without replacing and exchanges
// nothing, and a file where the staging directory goes. The question was
// not asked to its end there (the staging directory could not be used),
// which the look took for no refusal: the file was moved to the kept
// directory, the record written, and the revision applied, in a scope
// the status then called refused, with nothing done in it. The question
// needs no staging directory now, and the scope is refused before
// anything is done.
func TestR9AFileSystemThatExchangesNothingIsRefusedBeforeAnythingIsDone(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.shared}
	e.plane.publish(e.shared, map[string]string{"new.md": "N\n"})
	if err := os.MkdirAll(e.path("shared"), 0o755); err != nil {
		t.Fatal(err)
	}
	e.write("shared/"+tmpDir, "somebody's\n")
	answering(t, e.path("shared"), errNoSwap, nil)
	was := everything(t, e.path("shared"))
	// The file at the Worker's own name is said first, and is as it was.
	if err := e.once(); !noRoom(err, e.path("shared/"+tmpDir)) {
		t.Errorf("the look says %v", err)
	}
	if diff := sameEverything(was, everything(t, e.path("shared"))); diff != "" {
		t.Errorf("the look changed the directory: %s", diff)
	}
	if err := os.Remove(e.path("shared/" + tmpDir)); err != nil {
		t.Fatal(err)
	}
	was = everything(t, e.path("shared"))
	e.looks(3)
	if diff := sameEverything(was, everything(t, e.path("shared"))); diff != "" {
		t.Errorf("the look changed a directory whose file system exchanges nothing: %s", diff)
	}
	if st := e.asked(e.shared); st.Unsupported == nil || st.Seq != 0 {
		t.Errorf("the status: %+v; want the scope refused, and nothing applied", st)
	}
	if diff := sameEverything(was, everything(t, e.path("shared"))); diff != "" {
		t.Errorf("the status changed the directory: %s", diff)
	}
}

// R9-H4: a question that got no answer is no permission. The Worker's
// look fails and does nothing in the scope; a command refuses, and says
// that the file system could not be asked; the status says so too.
func TestR9NothingIsDoneWhereTheFileSystemCouldNotBeAsked(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.looks(2)
	e.write("personal/a.md", "mine\n")
	e.plane.publish(e.personal, map[string]string{"a.md": "A2\n"})
	e.someLooks(3)
	e.conflicting(e.personal, "a.md")
	ctx := context.Background()
	d, err := openDesk(ctx, e.stateDir)
	if err != nil {
		t.Fatal(err)
	}
	target := rootName(d.t.root)
	d.close()
	answering(t, target, errors.New("the disk said no"), nil)
	was, record := everything(t, e.path("personal")), e.stateBytes(e.personal)
	for name, run := range map[string]func() error{
		"config resolve --theirs": func() error { return Resolve(ctx, e.stateDir, "a.md", false) },
		"config resolve --mine":   func() error { return Resolve(ctx, e.stateDir, "a.md", true) },
		"config add":              func() error { _, err := Add(ctx, e.stateDir, []string{"a.md"}, false); return err },
	} {
		if err := run(); err == nil || !strings.Contains(err.Error(), "could not be asked") {
			t.Errorf("%s: %v; want that the file system could not be asked", name, err)
		}
	}
	if diff := sameEverything(was, everything(t, e.path("personal"))); diff != "" {
		t.Errorf("a command changed the directory: %s", diff)
	}
	if got := e.stateBytes(e.personal); string(got) != string(record) {
		t.Error("a command rewrote the record")
	}
	if st := e.asked(e.personal); !st.Unasked || st.Unsupported != nil {
		t.Errorf("the status: unasked %v, refused %v; want that it could not be asked, and no refusal", st.Unasked, st.Unsupported != nil)
	}
	// The Worker, started anew (it asks once for a directory): its look
	// fails, and does nothing there.
	e.restart()
	e.plane.publish(e.personal, map[string]string{"a.md": "A2\n", "b.md": "B\n"})
	for range 2 {
		if err := e.once(); err == nil {
			t.Error("the look did not fail")
		}
	}
	if diff := sameEverything(was, everything(t, e.path("personal"))); diff != "" {
		t.Errorf("a look changed the directory: %s", diff)
	}
}

// R9-H5: the question removes its own files when it is done. Content
// written into one of them through its name, after the last check, was
// removed with it: the file was known by its identity only. A file of
// the question is removed while it is the empty file made; anything else
// stays, in the question's own directory, which no look reads as part of
// the scope.
func TestR9WhatIsWrittenIntoAFileOfTheQuestionIsNotDeleted(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	if err := os.MkdirAll(e.path("personal"), 0o755); err != nil {
		t.Fatal(err)
	}
	wrote := 0
	answering(t, e.path("personal"), nil, func() {
		if wrote > 0 {
			return
		}
		_ = filepath.WalkDir(e.path("personal"), func(p string, d fs.DirEntry, err error) error {
			if err == nil && d.Type().IsRegular() && strings.Contains(p, "probe-") {
				if os.WriteFile(p, []byte("unknown\n"), 0o644) == nil {
					wrote++
				}
			}
			return nil
		})
	})
	e.looks(3)
	if wrote == 0 {
		t.Fatal("no file of the question was found: the test does not run what it names")
	}
	if got := holdsUnder(t, e.path("personal"), "unknown\n"); len(got) != wrote {
		t.Errorf("content was written into %d files of the question, and is in %v now", wrote, got)
	}
	// What is left of the question is no part of the scope.
	e.holds("personal/a.md", "A\n")
	e.nothingPublished()
	if got := e.unsynced(); len(got) != 0 {
		t.Errorf("not sent: %v; what is left of the question is counted", got)
	}
	st := e.asked(e.personal)
	if st.Unsupported != nil || st.Unasked || len(st.Unsynced) != 0 || st.Pending != 0 {
		t.Errorf("the status: %+v", st)
	}
	for _, p := range holdsUnder(t, e.path("personal"), "unknown\n") {
		if strings.HasPrefix(p, tmpDir+"/") || strings.HasPrefix(p, asideDir+"/") {
			continue
		}
		if !ownName(strings.SplitN(p, "/", 2)[0]) {
			t.Errorf("what is left of the question is at %s, which a look reads as a file of the scope", p)
		}
	}
}

// Where the top of the directory takes no new name (it is not to be
// written), the question is asked inside a staging directory that is
// there, and leaves it as it was; with none there is no answer, which is
// no refusal either.
func TestR9TheQuestionWhereTheTopTakesNoNewName(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root writes anywhere")
	}
	for _, staging := range []bool{true, false} {
		dir := t.TempDir()
		if staging {
			if err := os.Mkdir(filepath.Join(dir, tmpDir), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, tmpDir, "held-0-1"), []byte("left by a stop\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
		was := everything(t, dir)
		root, err := os.OpenRoot(dir)
		if err != nil {
			t.Fatal(err)
		}
		err = (tree{root: root}).probe()
		root.Close()
		switch {
		case staging && err != nil:
			t.Errorf("with a staging directory: %v, want an answer", err)
		case !staging && (err == nil || errors.Is(err, errNoSwap)):
			t.Errorf("with no staging directory: %v, want no answer", err)
		}
		if diff := sameEverything(was, everything(t, dir)); diff != "" {
			t.Errorf("staging directory there=%v: the question changed the directory: %s", staging, diff)
		}
	}
}
