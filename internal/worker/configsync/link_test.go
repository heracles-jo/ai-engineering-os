package configsync

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// outside makes a directory that is not under the directory configuration
// is applied to, with one file in it.
func outside(t *testing.T) (dir, file string) {
	t.Helper()
	dir = t.TempDir()
	file = filepath.Join(dir, "target.md")
	if err := os.WriteFile(file, []byte("outside\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, file
}

func link(t *testing.T, target, at string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, at); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
}

func wantOutside(t *testing.T, dir string, want map[string]string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(want) {
		t.Fatalf("the directory outside holds %d entries, want %d", len(entries), len(want))
	}
	for name, content := range want {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(raw) != content {
			t.Fatalf("%s outside: %q, %v", name, raw, err)
		}
	}
}

// Nothing is written, replaced or removed through a link, wherever it
// points: what is behind a link is not the platform's.
func TestNothingIsDoneThroughALink(t *testing.T) {
	t.Parallel()
	t.Run("a link where a file goes", func(t *testing.T) {
		e := newEnv(t)
		dir, file := outside(t)
		link(t, file, e.path("personal/notes.md"))
		head := e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n", "other.md": "v1\n"})
		e.mustOnce()
		wantOutside(t, dir, map[string]string{"target.md": "outside\n"})
		e.wantFiles(map[string]string{"personal/notes.md": "-> " + file, "personal/other.md": "v1\n"})
		// A link is not read either: it is not sent.
		e.wantReport(e.personal, Report{AppliedRevisionID: head.ID, Drift: 1, Unsynced: 1})
	})
	t.Run("a link where a directory goes", func(t *testing.T) {
		for name, inside := range map[string]bool{"to outside": false, "to another directory of the scope": true} {
			t.Run(name, func(t *testing.T) {
				e := newEnv(t)
				dir, _ := outside(t)
				if inside {
					dir = e.path("personal/elsewhere")
					if err := os.MkdirAll(dir, 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(dir, "target.md"), []byte("outside\n"), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				link(t, dir, e.path("personal/claude"))
				head := e.plane.publish(e.personal, map[string]string{"claude/settings.json": "{}\n", "claude/deep/more.md": "x\n", "other.md": "v1\n"})
				e.mustOnce()
				wantOutside(t, dir, map[string]string{"target.md": "outside\n"})
				// Not sent: the link, the two files of the revision
				// behind it and, inside the scope, the file that was
				// there before.
				unsynced := 3
				if inside {
					unsynced = 4
				}
				e.wantReport(e.personal, Report{AppliedRevisionID: head.ID, Drift: 2, Unsynced: unsynced})
			})
		}
	})
	t.Run("a directory of the revision replaced by a link", func(t *testing.T) {
		e := newEnv(t)
		e.plane.publish(e.personal, map[string]string{"claude/settings.json": "v1\n", "claude/gone.md": "v1\n"})
		e.mustOnce()
		// The directory outside holds the same files, byte for byte: by
		// content alone they would pass for the platform's.
		dir := t.TempDir()
		for name, content := range map[string]string{"settings.json": "v1\n", "gone.md": "v1\n"} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.RemoveAll(e.path("personal/claude")); err != nil {
			t.Fatal(err)
		}
		link(t, dir, e.path("personal/claude"))
		head := e.plane.publish(e.personal, map[string]string{"claude/settings.json": "v2\n"})
		e.mustOnce()
		wantOutside(t, dir, map[string]string{"settings.json": "v1\n", "gone.md": "v1\n"})
		// Neither read as changed nor as removed: nothing is published. Not
		// sent, and said so: the link, the file of the revision behind it, and
		// the one the revision removed, which may come back from behind the
		// link and is held (X18-2; until then it was not counted: 2).
		e.wantReport(e.personal, Report{AppliedRevisionID: head.ID, Drift: 1, Unsynced: 3})
		if len(e.plane.published) != 0 {
			t.Fatal("what is behind a link was published")
		}
	})
	t.Run("a file of the revision replaced by a link to its own content", func(t *testing.T) {
		e := newEnv(t)
		e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n", "gone.md": "outside\n"})
		e.mustOnce()
		dir, file := outside(t)
		e.remove("personal/gone.md")
		link(t, file, e.path("personal/gone.md"))
		head := e.plane.publish(e.personal, map[string]string{"notes.md": "v2\n"})
		e.mustOnce()
		wantOutside(t, dir, map[string]string{"target.md": "outside\n"})
		e.wantFiles(map[string]string{"personal/notes.md": "v2\n", "personal/gone.md": "-> " + file})
		e.wantReport(e.personal, Report{AppliedRevisionID: head.ID, Unsynced: 1})
	})
	t.Run("the staging directory is a link", func(t *testing.T) {
		e := newEnv(t)
		dir, _ := outside(t)
		link(t, dir, e.path("personal/"+tmpDir))
		head := e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
		at := e.path("personal/" + tmpDir)
		// The link is not followed, and not moved: the Worker works there and
		// nowhere else, so it does nothing, and the error says what is in its way.
		for range 2 {
			if err := e.once(); !noRoom(err, at) {
				t.Fatalf("the look says %v", err)
			}
		}
		wantOutside(t, dir, map[string]string{"target.md": "outside\n"})
		e.wantFiles(map[string]string{"personal/" + tmpDir: "-> " + dir})
		if err := os.Remove(at); err != nil {
			t.Fatal(err)
		}
		e.mustOnce()
		wantOutside(t, dir, map[string]string{"target.md": "outside\n"})
		e.wantFiles(map[string]string{"personal/notes.md": "v1\n"})
		e.wantReport(e.personal, Report{AppliedRevisionID: head.ID})
	})
	t.Run("the directory of the scope is a link", func(t *testing.T) {
		e := newEnv(t)
		dir, _ := outside(t)
		link(t, dir, e.path("personal"))
		e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
		shared := e.plane.publish(e.shared, map[string]string{"ours.md": "v1\n"})
		if err := e.once(); err == nil {
			t.Fatal("a scope whose directory is a link was followed")
		}
		wantOutside(t, dir, map[string]string{"target.md": "outside\n"})
		// The other scope is followed all the same.
		e.wantReport(e.shared, Report{AppliedRevisionID: shared.ID})
		if l := e.ledger(e.personal); l.RevisionID != "" {
			t.Fatal("the record says a revision was applied")
		}
	})
}

// What is in the way of a file and is no file is left as it is.
// noRoom says that err is that the Worker cannot have its staging directory at at.
func noRoom(err error, at string) bool {
	var no *noWorkspace
	return errors.As(err, &no) && no.at == at && strings.Contains(err.Error(), at)
}

// Undoing after a stop writes through the staging directory too. A link
// put in its place, to a directory of the scope, is not followed: what
// that directory holds is the user's.
func TestUndoingDoesNotGoThroughALinkedStagingDirectory(t *testing.T) {
	t.Parallel()
	e, first, _ := atFirst(t)
	if !e.crashAt("record", "") {
		t.Fatal("the application did not stop where the test stops it")
	}
	if err := os.RemoveAll(e.path("shared/" + tmpDir)); err != nil {
		t.Fatal(err)
	}
	e.write("shared/mine/undo", "the user's own file\n")
	e.write("shared/mine/0", "another\n")
	link(t, "mine", e.path("shared/"+tmpDir))
	e.syncer = e.newSyncer()
	e.shared.Head = first
	// Nothing is done while it is there; the undoing goes on once it is gone, and
	// makes again what went with the staging directory.
	if err := e.once(); !noRoom(err, e.path("shared/"+tmpDir)) || !e.journalLeft(e.shared) {
		t.Fatalf("the look says %v", err)
	}
	e.holds("shared/mine/undo", "the user's own file\n")
	if err := os.Remove(e.path("shared/" + tmpDir)); err != nil {
		t.Fatal(err)
	}
	e.mustOnce()
	want := map[string]string{"shared/mine/undo": "the user's own file\n", "shared/mine/0": "another\n"}
	for path, content := range withFirst {
		want[path] = content
	}
	e.wantFilesButKept(want)
}

// A file the Worker may not read is somebody's own: it is left, counted,
// and the rest of the revision is applied.
func TestAFileThatCannotBeReadIsLeft(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root reads what it is not allowed to")
	}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n", "other.md": "v1\n", "d/in.md": "v1\n"})
	e.mustOnce()
	for _, p := range []string{"personal/notes.md", "personal/d"} {
		if err := os.Chmod(e.path(p), 0); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { _ = os.Chmod(e.path("personal/notes.md"), 0o644); _ = os.Chmod(e.path("personal/d"), 0o755) })
	second := e.plane.publish(e.personal, map[string]string{"notes.md": "v2\n", "other.md": "v2\n", "d/in.md": "v2\n"})
	e.mustOnce()
	// Not sent: the file, the directory and the file in it.
	e.wantReport(e.personal, Report{AppliedRevisionID: second.ID, Drift: 2, Unsynced: 3})
	if len(e.plane.published) != 0 {
		t.Fatal("a file that cannot be read was published as removed")
	}
	if err := os.Chmod(e.path("personal/notes.md"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(e.path("personal/d"), 0o755); err != nil {
		t.Fatal(err)
	}
	e.wantFiles(map[string]string{"personal/notes.md": "v1\n", "personal/other.md": "v2\n", "personal/d/in.md": "v1\n"})
}

func TestADirectoryWhereAFileGoes(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.write("personal/notes.md/inner.md", "mine\n")
	e.write("personal/dir", "a file where a directory goes\n")
	head := e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n", "dir/file.md": "v1\n", "ok.md": "v1\n"})
	e.mustOnce()
	e.wantFiles(map[string]string{
		"personal/notes.md/inner.md": "mine\n", "personal/dir": "a file where a directory goes\n", "personal/ok.md": "v1\n",
	})
	// Not sent: the two that are in the way, the file under one of them
	// and the file of the revision under the other.
	e.wantReport(e.personal, Report{AppliedRevisionID: head.ID, Drift: 2, Unsynced: 4})
}
