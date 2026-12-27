//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// What owner decision 29 (2026-12-26) settled, as the Worker does it
// (ADR-037, "결함 모델", the addition of 2026-12-26 on rows 5, 12 and 14):
// item 1, what came out of a path and
// is not proven to be a save made there is neither published nor deleted;
// item 2, a name of the Worker's own directories is deleted only while it
// holds what the Worker's records identify; item 9, a directory of the
// user's with content is never removed and never moved. Item 3 (one
// correction and no more) is in the cases of review3_sync_test.go,
// review4_sync_test.go and placement_test.go, and in the cells of the
// matrix, and correction_test.go; item 4 (a scope on a file system without
// an exchange is refused), in refuse_test.go.

// everything is every entry under dir, with the content of the files: a
// directory is "/", a link "-> target". Nothing is followed. What the Worker
// took away (tookAway) is left out.
func everything(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		switch {
		case tookAway(rel):
		case d.Name() == asideDir && !keptElse(filepath.Dir(p)):
		case d.IsDir():
			out[rel] = "/"
		case d.Type()&fs.ModeSymlink != 0:
			to, _ := os.Readlink(p)
			out[rel] = "-> " + to
		default:
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			out[rel] = string(data)
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return out
}

// same says that the two listings are equal, and what differs if not.
func sameEverything(was, is map[string]string) string {
	var diff []string
	for p, c := range was {
		if got, ok := is[p]; !ok {
			diff = append(diff, "gone: "+p)
		} else if got != c {
			diff = append(diff, fmt.Sprintf("changed: %s (%q, was %q)", p, got, c))
		}
	}
	for p := range is {
		if _, ok := was[p]; !ok {
			diff = append(diff, "new: "+p)
		}
	}
	sort.Strings(diff)
	return strings.Join(diff, "; ")
}

// Item 1, Codex R4-H1 as the reviewer wrote it: right after the exchange,
// before the Worker read what came out of the path, another program puts
// a file of its own where that object is in the staging directory. The
// Worker never read that object at the path: nothing proves it a save. It
// is not deleted (it is put where a save by rename of that instant would
// belong, at the path), the path is marked, and neither this look nor a
// later revision publishes it. The same after a stop right there.
func TestD29WhatSomebodyPutInStagingAfterTheExchangeIsNeverPublished(t *testing.T) {
	t.Parallel()
	for _, stop := range []bool{false, true} {
		t.Run(fmt.Sprintf("stopped=%v", stop), func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b2\n"})
			hit := false
			stopped := e.stopAt(func(step, p string) error {
				if step == justMoved && p == "a.md" && !hit {
					if hit = e.replaceStaged("personal", "A\n", "foreign\n"); hit && stop {
						panic(crash{})
					}
				}
				return nil
			})
			if !hit || stopped != stop {
				t.Fatalf("substituted %v, stopped %v: the test does not run what it names", hit, stopped)
			}
			if stop {
				e.restart()
			}
			e.syncer.fault = nil
			// A later revision, which leaves a.md as it was.
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b3\n"})
			e.someLooks(6)
			e.neverPublished("a.md", "foreign\n")
			e.holds("personal/a.md", "foreign\n")
			e.waits(e.personal, "a.md")
			if _, ok := listed(e.statusOf(e.personal).Conflicts, "a.md"); !ok {
				t.Fatalf("config status does not name a.md: %+v", e.statusOf(e.personal).Conflicts)
			}
			if got := keptFiles(t, e.path("personal")); len(got) != 0 {
				t.Fatalf("kept %+v: nothing else was anybody's", got)
			}
		})
	}
}

// Item 2: the Worker deletes a name of its staging directory only while
// the name holds the object its records identify, read on a handle right
// before. A name that holds another object when the Worker comes to
// delete it (somebody renamed a file of theirs over it) is not deleted:
// that object is kept.
func TestD29ANameOfStagingThatHoldsAnotherObjectIsNotDeleted(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b2\n"})
	hit := ""
	e.syncer.fault = func(step, name string) error {
		if step == "unlink" && hit == "" {
			hit = name
			at := e.path("personal/" + tmpDir + "/" + name)
			if err := os.WriteFile(at+".x", []byte("somebody's\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(at+".x", at); err != nil {
				t.Fatal(err)
			}
		}
		return nil
	}
	_ = e.once()
	if hit == "" {
		t.Fatal("the Worker deleted nothing in its staging directory: the test does not run what it names")
	}
	e.syncer.fault = nil
	e.someLooks(4)
	found := false
	for p, c := range everything(t, e.path("personal")) {
		if c == "somebody's\n" {
			found = true
			if !strings.HasPrefix(p, asideDir+string(filepath.Separator)) {
				t.Errorf("somebody's file is at %s, not in %s", p, asideDir)
			}
		}
	}
	if !found {
		t.Fatalf("a file the Worker's records do not identify was deleted: %v", everything(t, e.path("personal")))
	}
}

// Item 9, the condition the owner kept: in a race at a directory the
// Worker is about to remove (it saw it empty) or to make, a directory of
// the user's that has content is never removed and never moved. The
// table: the instants of the removal (before its intent is written, and
// between the intent and the removal) and of the making × what somebody
// does in that instant × how the Worker meets every boundary after (it
// goes on; it dies there and starts again). At every boundary after, and
// at the end, each directory that somebody filled is the directory it was
// (its inode), at the name it was given, with its files in it, and none of
// those files is in the Worker's own directories. (What the owner accepted
// is the removal of an EMPTY directory put there in that instant: the row
// "another directory, empty" says nothing of that directory, and is in the
// table for what stands beside it.)
func TestD29AUsersDirectoryWithContentIsNeverRemovedOrMoved(t *testing.T) {
	t.Parallel()
	type filled struct {
		ino   uint64
		files map[string]string
	}
	removal := change{Path: "e/x.md", Before: waySum("A\n"), After: absent}
	making := change{Path: "e/x.md", Before: absent, After: waySum("B\n")}
	for _, row := range []struct {
		name    string
		instant string
		c       change
		files   map[string]string
		// do acts in the instant, and returns the directories somebody
		// filled: name (under the scope) to the files in it.
		do func(dir string) (map[string]map[string]string, error)
	}{
		{"removal, before the intent: a file saved into it", "note", removal, map[string]string{"e/x.md": "A\n"}, func(dir string) (map[string]map[string]string, error) {
			return map[string]map[string]string{"e": {"x.md": "U\n"}}, os.WriteFile(filepath.Join(dir, "e", "x.md"), []byte("U\n"), 0o644)
		}},
		{"removal, after the intent: a file saved into it", "rmdir", removal, map[string]string{"e/x.md": "A\n"}, func(dir string) (map[string]map[string]string, error) {
			return map[string]map[string]string{"e": {"x.md": "U\n"}}, os.WriteFile(filepath.Join(dir, "e", "x.md"), []byte("U\n"), 0o644)
		}},
		{"removal, before the intent: another file put into it", "note", removal, map[string]string{"e/x.md": "A\n"}, func(dir string) (map[string]map[string]string, error) {
			return map[string]map[string]string{"e": {"new.md": "N\n"}}, os.WriteFile(filepath.Join(dir, "e", "new.md"), []byte("N\n"), 0o644)
		}},
		{"removal, after the intent: another file put into it", "rmdir", removal, map[string]string{"e/x.md": "A\n"}, func(dir string) (map[string]map[string]string, error) {
			return map[string]map[string]string{"e": {"new.md": "N\n"}}, os.WriteFile(filepath.Join(dir, "e", "new.md"), []byte("N\n"), 0o644)
		}},
		{"removal, before the intent: another directory, with a file, in its place", "note", removal, map[string]string{"e/x.md": "A\n"}, func(dir string) (map[string]map[string]string, error) {
			e := filepath.Join(dir, "e")
			return map[string]map[string]string{"e": {"new.md": "N\n"}}, errors.Join(os.Rename(e, e+"-away"), os.Mkdir(e, 0o755), os.WriteFile(filepath.Join(e, "new.md"), []byte("N\n"), 0o644))
		}},
		{"removal, after the intent: another directory, with a file, in its place", "rmdir", removal, map[string]string{"e/x.md": "A\n"}, func(dir string) (map[string]map[string]string, error) {
			e := filepath.Join(dir, "e")
			return map[string]map[string]string{"e": {"new.md": "N\n"}}, errors.Join(os.Rename(e, e+"-away"), os.Mkdir(e, 0o755), os.WriteFile(filepath.Join(e, "new.md"), []byte("N\n"), 0o644))
		}},
		{"removal, after the intent: another directory, empty, in its place, beside one with a file", "rmdir", removal, map[string]string{"e/x.md": "A\n", "g/keep.md": "K\n"}, func(dir string) (map[string]map[string]string, error) {
			e := filepath.Join(dir, "e")
			return map[string]map[string]string{"g": {"keep.md": "K\n"}}, errors.Join(os.Rename(e, e+"-away"), os.Mkdir(e, 0o755))
		}},
		{"making: a directory with a file made at the name", "mkdir", making, map[string]string{}, func(dir string) (map[string]map[string]string, error) {
			e := filepath.Join(dir, "e")
			return map[string]map[string]string{"e": {"user.md": "u\n"}}, errors.Join(os.Mkdir(e, 0o755), os.WriteFile(filepath.Join(e, "user.md"), []byte("u\n"), 0o644))
		}},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			// run applies the change; in the instant somebody acts; the
			// Worker dies at the stop-th boundary after (-1: it goes on).
			run := func(stop int) (after int, reached bool) {
				files := map[string]string{"top.md": "t\n"}
				for p, content := range row.files {
					files[p] = content
				}
				c := wayOne(t, files, row.c)
				var users map[string]filled
				stands := func(when string) {
					t.Helper()
					for name, was := range users {
						if got := dirIno(t, filepath.Join(c.dir, name)); got != was.ino {
							t.Errorf("stop %d, %s: the directory %s somebody filled is removed, moved or another (inode %d, was %d): %v", stop, when, name, got, was.ino, everything(t, c.dir))
						}
						for f, content := range was.files {
							if got := fileHoldsOrNone(c.dir, name+"/"+f); got != content {
								t.Errorf("stop %d, %s: %s/%s holds %q; somebody put %q there", stop, when, name, f, got, content)
							}
							for _, hidden := range []string{tmpDir, asideDir} {
								if name == "e" && f == "x.md" {
									continue // the path of the change: what the Worker took out of it before is its own business
								}
								if holdsAnywhere(t, filepath.Join(c.dir, hidden), content) {
									t.Errorf("stop %d, %s: a file of the directory %s is in %s", stop, when, name, hidden)
								}
							}
						}
					}
				}
				_ = c.apply(func(step, p string) error {
					switch {
					case !reached && step == row.instant && p == "e":
						reached = true
						made, err := row.do(c.dir)
						if err != nil {
							t.Fatalf("the action of the instant: %v", err)
						}
						users = map[string]filled{}
						for name, in := range made {
							users[name] = filled{dirIno(t, filepath.Join(c.dir, name)), in}
						}
					case reached:
						stands(step + " " + p)
						if after == stop {
							panic(crash{})
						}
						after++
					}
					return nil
				})
				if !reached {
					return after, false
				}
				stands("after the run")
				for range 2 {
					c.restart(func(step, p string) error {
						stands("restart, " + step + " " + p)
						return nil
					})
				}
				stands("after the restarts")
				// "U\n" saved at the path of the change is the user's
				// too: it is at its name, and not in the Worker's
				// directories.
				if in, ok := users["e"]; ok && in.files["x.md"] != "" {
					for _, hidden := range []string{tmpDir, asideDir} {
						if holdsAnywhere(t, filepath.Join(c.dir, hidden), in.files["x.md"]) {
							t.Errorf("stop %d: the user's save is in %s", stop, hidden)
						}
					}
				}
				return after, true
			}
			boundaries, reached := run(-1)
			if !reached {
				t.Fatalf("the instant %q was not reached: the test does not run what it names", row.instant)
			}
			for stop := 0; stop < boundaries; stop++ {
				run(stop)
			}
		})
	}
}
