package gitexec

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// OK answers for git, and git answers only when it has a repository. A
// command is run from a directory of its own, so a GIT_DIR relative to the
// caller's working directory names nothing there: git dies with 128, which
// is no "no" (P1-003D: a Worker command with a relative --state-dir took
// that for a missing object).
func TestOKTellsNoFromNoRepository(t *testing.T) {
	g, err := Find()
	if err != nil {
		t.Skip("git is not installed")
	}
	ctx := context.Background()
	dir := t.TempDir()
	if _, err := g.Run(ctx, View{}, nil, "init", "--bare", "--quiet", dir); err != nil {
		t.Fatal(err)
	}
	const missing = "0123456789abcdef0123456789abcdef01234567"
	// A missing object is "no", as before.
	if ok, err := g.OK(ctx, View{GitDir: dir}, "cat-file", "-e", missing); ok || err != nil {
		t.Fatalf("a missing object: %v, %v", ok, err)
	}
	// An object that is there is "yes".
	if ok, err := g.OK(ctx, View{GitDir: dir}, "cat-file", "-e", "HEAD"); !ok || err != nil {
		// A bare repository has no commit yet: the empty tree is in every
		// repository.
		if ok, err = g.OK(ctx, View{GitDir: dir}, "cat-file", "-e", "4b825dc642cb6eb9a060e54bf8d69288fbee4904"); !ok || err != nil {
			t.Fatalf("an object that is there: %v, %v", ok, err)
		}
	}
	// The same repository by a path relative to the test's working
	// directory: git finds no repository and says so, and OK does not call
	// that "no".
	t.Chdir(filepath.Dir(dir))
	ok, err := g.OK(ctx, View{GitDir: filepath.Base(dir)}, "cat-file", "-e", missing)
	var failed *Error
	var exit *exec.ExitError
	if ok || !errors.As(err, &failed) || !errors.As(err, &exit) || exit.ExitCode() != 128 || !strings.Contains(err.Error(), "cat-file") {
		t.Fatalf("no repository at GIT_DIR: %v, %v", ok, err)
	}
	// Likewise for a directory that is not there at all.
	if ok, err := g.OK(ctx, View{GitDir: filepath.Join(t.TempDir(), "none")}, "cat-file", "-e", missing); ok || err == nil {
		t.Fatalf("no directory at GIT_DIR: %v, %v", ok, err)
	}
}
