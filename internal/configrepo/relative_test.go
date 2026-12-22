package configrepo

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// The store takes its directory as the server was given it, which may be
// relative to where the server was started, and means what the operating
// system reads at it (P1-003D). git and gitleaks are run from elsewhere:
// the store makes the directory absolute before anything is set up in it.
// The real gitleaks is used, as the server does: the scanner's own files
// are set up under the directory too.
func TestTheStoreTakesARelativeDirectory(t *testing.T) {
	base := t.TempDir()
	// The working directory is reached through a link; "../store" from
	// it is base/real/store. A decoy is at base/store, where "alias/../store"
	// points once cleaned.
	real := filepath.Join(base, "real")
	root, decoy := filepath.Join(real, "store"), filepath.Join(base, "store")
	for _, dir := range []string{filepath.Join(real, "child"), root, decoy} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(real, "child"), filepath.Join(base, "alias")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(base, "alias"))
	ctx := context.Background()
	s, err := Open(ctx, "../store")
	if err != nil {
		t.Fatalf("open with the relative directory: %v", err)
	}
	c := newClient(t)
	c.revision(basic)
	first := publish(t, s, c, "")
	if !inRepo(t, s, first.Commit) {
		t.Fatal("the published commit is not in the repository")
	}
	// The store is where the path leads, and is found there again by its
	// absolute name; the decoy got nothing.
	again, err := Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if head, err := again.Head(ctx, testKey); err != nil || head != first.Commit {
		t.Fatalf("head by the absolute name = %q, %v", head, err)
	}
	if entries, err := os.ReadDir(decoy); err != nil || len(entries) != 0 {
		t.Fatalf("the directory where cleaning the text points was used: %v, %v", entries, err)
	}
}

// A plain relative directory, with no link on the way, through the public
// entry point with the real scanner (review M2: the scanner's files were
// set up under the relative name and then named to gitleaks, which is run
// from elsewhere).
func TestTheStoreTakesAPlainRelativeDirectory(t *testing.T) {
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, "plain"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(base)
	ctx := context.Background()
	s, err := Open(ctx, "plain")
	if err != nil {
		t.Fatalf("open with a plain relative directory: %v", err)
	}
	c := newClient(t)
	c.revision(basic)
	if staged := publish(t, s, c, ""); !inRepo(t, s, staged.Commit) {
		t.Fatal("the published commit is not in the repository")
	}
}
