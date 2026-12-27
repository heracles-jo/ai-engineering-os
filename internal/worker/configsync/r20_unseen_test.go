//go:build darwin || linux

package configsync

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Three places more where a look that failed was the answer "there is none":
// whether a new file is one that is kept, and what the status says is kept
// and what waits in the staging directory.
func TestR20WhatIsKeptAndCannotBeLookedAtIsSaid(t *testing.T) {
	t.Parallel()
	setup := func(t *testing.T, dirs ...string) (string, tree) {
		dir := t.TempDir()
		for _, d := range dirs {
			if err := os.MkdirAll(filepath.Join(dir, d), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		root, err := os.OpenRoot(dir)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { root.Close() })
		return dir, tree{root: root}
	}
	// shut lets nobody look at what is in dir, which can still be listed.
	shut := func(t *testing.T, dir string) {
		if os.Geteuid() == 0 {
			t.Skip("as root every file can be looked at")
		}
		if err := os.Chmod(dir, 0o400); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	}
	t.Run("another name of what is kept", func(t *testing.T) {
		t.Parallel()
		dir, tr := setup(t, asideDir+"/1-0")
		kept := filepath.Join(dir, asideDir, "1-0", "m.md")
		if err := errors.Join(os.WriteFile(kept, []byte("M\n"), 0o600), os.Link(kept, filepath.Join(dir, "n.md"))); err != nil {
			t.Fatal(err)
		}
		if with, err := tr.sharing(&ledger{}, "n.md", nil); err != nil || with != asideDir+"/1-0/m.md" {
			t.Fatalf("shares %q, %v", with, err)
		}
		// The new file can be looked at, and then the kept one cannot.
		n := 0
		bornOther.Store(dir, func(born string) (string, error) {
			if n++; n > 1 {
				return "", errors.New("no answer")
			}
			return born, nil
		})
		defer bornOther.Delete(dir)
		if with, err := tr.sharing(&ledger{}, "n.md", nil); err == nil || n < 2 {
			t.Errorf("shares %q and no error, after %d questions: the new file would be published", with, n)
		}
	})
	t.Run("what was taken away", func(t *testing.T) {
		t.Parallel()
		dir, _ := setup(t, withdrawnDir+"/d")
		if err := os.WriteFile(filepath.Join(dir, withdrawnDir, "d", "m.md"), []byte("M\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		shut(t, filepath.Join(dir, withdrawnDir, "d"))
		if items, taken := keptIn(dir); len(items) != 1 || items[0].Path != "d/m.md" {
			t.Errorf("the status says %v, %v; want the file that cannot be looked at", items, taken)
		}
	})
	t.Run("what waits", func(t *testing.T) {
		t.Parallel()
		dir, tr := setup(t, tmpDir)
		if err := os.WriteFile(filepath.Join(dir, tmpDir, "keep"), []byte("M\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		shut(t, filepath.Join(dir, tmpDir))
		j := &journal{Steps: map[string]*step{"m.md": {Kept: []object{{Name: "keep"}}}}}
		if items := tr.waitingItems(j); len(items) != 1 || items[0].Path != "m.md" {
			t.Errorf("the status says %v; want the file that cannot be looked at", items)
		}
	})
}
