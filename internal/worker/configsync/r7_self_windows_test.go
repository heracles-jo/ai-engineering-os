package configsync

import (
	"os"
	"path/filepath"
	"testing"
)

// The identity of the scope's directory is read from the root the Worker
// holds (ADR-037 J8): with the directory moved aside and another made at
// its name, self() of the held root is still the first directory's, and
// not the new one's. Read by the root's name, it was the new one's.
func TestR7WindowsSelfFromTheHeldHandle(t *testing.T) {
	t.Parallel()
	top := t.TempDir()
	at := filepath.Join(top, "shared")
	if err := os.Mkdir(at, 0o755); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(at)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	held := tree{root: root}
	first, err := held.self()
	if err != nil || first == "" {
		t.Fatalf("no identity: %q, %v", first, err)
	}
	if err := os.Rename(at, filepath.Join(top, "shared-before")); err != nil {
		// The system keeps a directory with an open handle from being
		// moved where the handle does not share deletion: then no other
		// directory can be at its name while it is held.
		t.Skipf("the held directory cannot be moved here: %v", err)
	}
	if err := os.Mkdir(at, 0o755); err != nil {
		t.Fatal(err)
	}
	other, err := os.OpenRoot(at)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	second, err := tree{root: other}.self()
	if err != nil || second == "" || second == first {
		t.Fatalf("the directory made anew: %q, %v (the first was %q)", second, err, first)
	}
	if now, err := held.self(); err != nil || now != first {
		t.Fatalf("self of the held root is %q, %v after the move: want %q, the directory held", now, err, first)
	}
}
