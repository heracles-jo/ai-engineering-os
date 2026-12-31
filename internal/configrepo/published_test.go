package configrepo

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// losesObject takes one of its objects from the repository of the test scope,
// and gives a way to bring it back.
func losesObject(t *testing.T, s *Store, id string) (back func()) {
	t.Helper()
	return s.loses(t, testKey, id)
}

func (s *Store) loses(t *testing.T, k RepoKey, id string) (back func()) {
	t.Helper()
	ctx, repo, away := context.Background(), view{gitDir: s.repoDir(k)}, filepath.Join(t.TempDir(), "away")
	packs := filepath.Join(repo.gitDir, "objects", "pack")
	if err := os.CopyFS(away, os.DirFS(packs)); err != nil {
		t.Fatal(err)
	}
	// Each object gets a file of its own.
	if err := os.RemoveAll(packs); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(away, "*.pack"))
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.git.run(ctx, repo, bytes.NewReader(raw), "unpack-objects", "-q"); err != nil {
			t.Fatal(err)
		}
	}
	at, kept := filepath.Join(repo.gitDir, "objects", id[:2], id[2:]), filepath.Join(away, id)
	if err := os.Rename(at, kept); err != nil {
		t.Fatal(err)
	}
	return func() {
		t.Helper()
		if err := os.Rename(kept, at); err != nil {
			t.Error(err)
		}
	}
}

// damages writes something else in the place of an object.
func damages(t *testing.T, s *Store, id string) (back func()) {
	t.Helper()
	back = losesObject(t, s, id)
	if err := os.WriteFile(filepath.Join(s.repoDir(testKey), "objects", id[:2], id[2:]), []byte("not an object"), 0o600); err != nil {
		t.Fatal(err)
	}
	return back
}

// damagedInItsPack changes a letter of an object where it is stored: that it is
// there, and of what kind and size, can still be read.
func damagedInItsPack(t *testing.T, s *Store, id string) (back func()) {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(s.repoDir(testKey), "objects", "pack", "*.idx"))
	for _, index := range files {
		raw, err := os.ReadFile(index)
		if err != nil {
			t.Fatal(err)
		}
		out, err := s.git.run(context.Background(), view{}, bytes.NewReader(raw), "show-index", "--object-format=sha1")
		if err != nil {
			t.Fatal(err)
		}
		for line := range strings.Lines(string(out)) {
			var at int
			if f := strings.Fields(line); len(f) < 2 || f[1] != id {
				continue
			} else if at, err = strconv.Atoi(f[0]); err != nil {
				t.Fatal(err)
			}
			pack := strings.TrimSuffix(index, ".idx") + ".pack"
			was, err := os.ReadFile(pack)
			if err != nil {
				t.Fatal(err)
			}
			write := func(raw []byte) {
				if err := errors.Join(os.Chmod(pack, 0o600), os.WriteFile(pack, raw, 0o600)); err != nil {
					t.Error(err)
				}
			}
			is := bytes.Clone(was)
			is[at+8] ^= 0xff
			write(is)
			return func() { write(was) }
		}
	}
	t.Fatalf("%s is in no pack", id)
	return nil
}

// A publication leaves out what the repository has. When that is gone, or is
// damaged, the revision is not published, whenever it was lost, and what waits
// goes on waiting: when the object is back it can be published.
func TestAPublicationReadsTheWholeRevision(t *testing.T) {
	t.Parallel()
	for name, lose := range map[string]func(*testing.T, *Store, string) func(){
		"it is lost": losesObject, "it is damaged": damages, "it is damaged in its pack": damagedInItsPack,
	} {
		for _, how := range []string{"a promotion", "a promotion, lost while it is placed", "a promotion, lost while it is published", "a rollback"} {
			t.Run(how+", "+name, func(t *testing.T) {
				t.Parallel()
				ctx, s, c := context.Background(), newStore(t), newClient(t)
				files := map[string]string{"sub/a.md": "kept\n", "b.md": "first\n"}
				c.revision(files)
				first := publish(t, s, c, "")
				kept := c.git("rev-parse", first.Commit+":sub/a.md")
				files["b.md"] = "second\n"
				c.revision(files)
				head := publish(t, s, c, first.Commit)

				back := func() {}
				lost := func(string) { back = lose(t, s, kept) }
				var promote func() error
				if how == "a rollback" {
					made, err := s.Restore(ctx, testKey, head.Commit, first.Commit, restoredFirst)
					if err != nil {
						t.Fatal(err)
					}
					defer s.Drop(made)
					promote = func() error { return s.PromoteRestored(ctx, testKey, made) }
				} else {
					files["b.md"] = "third\n"
					c.revision(files)
					if how == "a promotion, lost while it is placed" {
						when(t, s, "place", "", lost)
					}
					st, err := s.Receive(ctx, testKey, head.Commit, bytes.NewReader(c.bundle(head.Commit)))
					if err != nil {
						t.Fatal(err)
					}
					still(s).step = func(string, string) {}
					promote = func() error { return s.Promote(ctx, testKey, st) }
					defer func() {
						if _, err := s.Staged(testKey, st.Commit); err != nil {
							t.Errorf("it does not wait any more: %v", err)
						}
					}()
				}
				switch how {
				case "a promotion, lost while it is placed":
				case "a promotion, lost while it is published":
					when(t, s, "have", "", lost)
				default:
					lost("")
				}
				for range 2 {
					if got := ends(promote()); got != unread {
						t.Errorf("published: %q", got)
					}
					still(s).step = func(string, string) {}
				}
				back()
				if err := promote(); err != nil {
					t.Errorf("the object is back: %v", err)
				}
			})
		}
	}
}

// Another commit on the same head that does not need what was lost can be
// published, and a Worker gets it.
func TestAPublicationThatDoesNotNeedWhatWasLost(t *testing.T) {
	t.Parallel()
	ctx, s, c := context.Background(), newStore(t), newClient(t)
	c.revision(map[string]string{"sub/a.md": "kept\n", "b.md": "first\n"})
	first := publish(t, s, c, "")
	losesObject(t, s, c.git("rev-parse", first.Commit+":sub/a.md"))
	c.git("rm", "-q", "-r", "sub")
	c.revision(map[string]string{"b.md": "first\n"})
	st := publish(t, s, c, first.Commit)
	if _, err := s.Pack(ctx, testKey, st.Commit); err != nil {
		t.Error(err)
	}
}
