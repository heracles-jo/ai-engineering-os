package configrepo

import (
	"context"
	"path/filepath"
	"testing"
)

// The store takes its directory as the server was given it, which may be
// relative to where the server was started. git is run from elsewhere
// (P1-003D): the store keeps the directory absolute.
func TestTheStoreTakesARelativeDirectory(t *testing.T) {
	root := t.TempDir()
	g, err := findGit()
	if err != nil {
		t.Fatal(err)
	}
	if err := prepareRoot(root); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Dir(root))
	s, err := open(context.Background(), filepath.Base(root), g, &fakeScanner{})
	if err != nil {
		t.Fatal(err)
	}
	c := newClient(t)
	c.revision(basic)
	first := publish(t, s, c, "")
	if !inRepo(t, s, first.Commit) {
		t.Fatal("the published commit is not in the repository")
	}
	if head, err := s.Head(context.Background(), testKey); err != nil || head != first.Commit {
		t.Fatalf("head = %q, %v", head, err)
	}
	if !filepath.IsAbs(s.root) || s.root != root {
		t.Fatalf("the store's root is %q, want %q", s.root, root)
	}
}
