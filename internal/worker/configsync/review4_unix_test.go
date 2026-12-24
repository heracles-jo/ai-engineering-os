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

// Codex R4, "Version-1 journals". A journal an older Worker wrote, and a
// path of it that cannot be read now: what that Worker did there is not
// known. The recovery fails and the journal stays, until the path can be
// looked at.
func TestR4AVersionOneJournalWhosePathCannotBeReadStays(t *testing.T) {
	t.Parallel()
	tr, dir, state := r4Tree(t, nil)
	if err := os.MkdirAll(filepath.Join(dir, "d"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "d", "a.md"), []byte("B\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	head := journal{Version: 1, FromCommit: "from", ToCommit: "to", Changes: []change{
		{Path: "d/a.md", Before: sha256Hex([]byte("A\n")), After: sha256Hex([]byte("B\n"))},
	}}
	if err := head.save(state); err != nil {
		t.Fatal(err)
	}
	l := ledger{Version: ledgerVersion, ScopeID: "s", Kind: "user", GitCommit: "from"}
	if err := l.save(state); err != nil {
		t.Fatal(err)
	}
	r4Closed(t, dir)
	j, err := loadJournal(state)
	if err != nil || j == nil {
		t.Fatalf("%+v, %v", j, err)
	}
	a := application{dir: state, l: &l, undo: func(p *placer) error { return p.undo() }, warn: func(string, error) {}}
	if err := tr.recover(a, j, false); err == nil {
		t.Error("the recovery ended as done")
	}
	if left, err := loadJournal(state); err != nil || left == nil {
		t.Fatalf("the journal is gone (%v): nothing says the path is not known", err)
	}
}
