//go:build unix

package configsync

import (
	"os"
	"path/filepath"
	"testing"
)

// The reproductions of the fourth review of P1-003J that need a directory
// nobody may open (not run by the superuser, who may open anything).

// r4Closed makes the directory d of dir one that cannot be opened, until
// the test ends.
func r4Closed(t *testing.T, dir string) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("the superuser opens every directory")
	}
	d := filepath.Join(dir, "d")
	if err := os.Chmod(d, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(d, 0o755) })
}

// Codex R4, "Durability". A directory whose names are to be made durable
// cannot be opened, and it is not gone: that is an error, not a directory
// to pass over. One that is gone has nothing of the Worker's in it.
func TestR4ADirectoryThatCannotBeFlushedIsAnError(t *testing.T) {
	t.Parallel()
	tr, dir, _ := r4Tree(t, nil)
	if err := os.MkdirAll(filepath.Join(dir, "d"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := tr.flushDirs([]string{"gone/a.md"}); err != nil {
		t.Fatalf("a directory that is gone: %v", err)
	}
	r4Closed(t, dir)
	if err := tr.flushDirs([]string{"d/a.md"}); err == nil {
		t.Fatal("a directory that could not be opened was passed over")
	}
}
