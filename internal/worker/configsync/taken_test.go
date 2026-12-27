package configsync

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fileHolds says what the file at path holds, "" for none.
func fileHolds(t *testing.T, path string) string {
	t.Helper()
	got, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(got)
}

// keptAside returns what the kept directory of a scope holds, file by
// file.
func keptAside(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	for _, k := range keptFiles(t, dir) {
		out = append(out, k.content)
	}
	return out
}

// kept is a file of the kept directory: the path of the scope it is
// kept as (ADR-037 A 5), and what it holds.
type kept struct{ path, content string }

// keptFiles returns the files of the kept directory of a scope:
// .aeos-kept/<time>-<n>/<path>; not those the Worker took away (tookAway).
func keptFiles(t *testing.T, dir string) []kept {
	t.Helper()
	top := filepath.Join(dir, asideDir)
	var out []kept
	err := filepath.WalkDir(top, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(top, p)
		if err != nil {
			return err
		}
		if _, at, _ := strings.Cut(filepath.ToSlash(rel), "/"); !tookAway(asideDir + "/" + rel) {
			out = append(out, kept{path: at, content: fileHolds(t, p)})
		}
		return nil
	})
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// ADR-037 A 6: a save the Worker took out of its place (it landed before
// the exchange, or before the removal) is put back when the application
// stops before the Worker examined it: by an error, and by a Worker that
// is stopped there and started again. It is never removed with the
// staging directory.
func TestASaveTakenOutOfItsPlaceIsPutBack(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"a.md", "b.md"} {
		for _, how := range []string{"an error", "a stop"} {
			t.Run(path+", "+how, func(t *testing.T) {
				t.Parallel()
				e, first, _ := atFirst(t)
				const mine = "saved just now\n"
				saved := false
				fault := func(step, p string) error {
					if p != path {
						return nil
					}
					switch step {
					case "place":
						if !saved {
							saved = true
							writeInPlace(t, e.path("shared/"+path), mine)
						}
					case "held":
						if how == "a stop" {
							panic(crash{})
						}
						return errors.New("stopped where the save is held")
					}
					return nil
				}
				if how == "a stop" {
					e.syncer.fault = fault
					func() {
						defer func() {
							if r := recover(); r != nil {
								if _, ours := r.(crash); !ours {
									panic(r)
								}
							}
						}()
						_ = e.once()
					}()
					e.syncer = e.newSyncer()
					e.shared.Head = first
				} else {
					e.syncer.fault = fault
				}
				_ = e.once()
				if !saved {
					t.Fatal("the application never reached the step the test saves at")
				}
				if got := fileHolds(t, e.path("shared/"+path)); got != mine {
					t.Fatalf("%s: %q; want the save", path, got)
				}
				if _, err := os.Stat(e.path("shared/" + tmpDir)); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("the staging directory is left: %v", err)
				}
			})
		}
	}
}

// ADR-037 A 1: a save that lands at the path between the last look and
// the exchange stands; so does a removal; and of two saves, the one before
// the exchange and one after the Worker found it, the later stands at the
// path and the earlier is kept, not removed. With an exchange: the
// interleavings of the hold and the rename, closed.
func TestTheExchangeKeepsWhatLandsAroundIt(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		at   map[string]func(e *env)
		want string // at a.md, "" for none
		kept []string
	}{
		{"saved by rename before the exchange", map[string]func(e *env){
			"swap": func(e *env) { saveByRename(e.t, e.path("shared/a.md"), "saved\n") },
		}, "saved\n", nil},
		{"removed before the exchange", map[string]func(e *env){
			"swap": func(e *env) { e.remove("shared/a.md") },
		}, "", nil},
		// The first save is written in place right before the move,
		// after the Worker's last look (the seam "rename"): written
		// before that look, it is seen there and nothing comes out.
		{"saved, and saved again before it is put back", map[string]func(e *env){
			"rename": func(e *env) { writeInPlace(e.t, e.path("shared/a.md"), "first save\n") },
			"held":   func(e *env) { saveByRename(e.t, e.path("shared/a.md"), "second save\n") },
		}, "second save\n", []string{"first save\n"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e, first, second := atFirst(t)
			done := map[string]bool{}
			e.syncer.fault = func(step, p string) error {
				if f := c.at[step]; f != nil && p == "a.md" && !done[step] {
					done[step] = true
					f(e)
				}
				return nil
			}
			_ = e.once()
			if len(done) != len(c.at) {
				t.Fatalf("the application reached %v of the steps", done)
			}
			if got := fileHolds(t, e.path("shared/a.md")); got != c.want {
				t.Fatalf("a.md: %q; want %q", got, c.want)
			}
			if r := e.last(e.shared); !r.Failed || r.Reason != "apply.changed_meanwhile" || r.FailedRevisionID != second.ID || r.AppliedRevisionID != first.ID {
				t.Fatalf("reported %+v", r)
			}
			if got := keptAside(t, e.path("shared")); fmt.Sprint(got) != fmt.Sprint(c.kept) {
				t.Fatalf("kept %q; want %q", got, c.kept)
			}
		})
	}
}

// ADR-037 A 4, 6: a removal somebody else made first is not the Worker's, and
// an undoing does not make the file again; a file that took the place of a
// directory the Worker left empty is not removed with it.
func TestAnUndoingKeepsWhatSomebodyElseRemovedOrPut(t *testing.T) {
	t.Parallel()
	t.Run("removed before the Worker removes it", func(t *testing.T) {
		t.Parallel()
		e, first, second := atFirst(t)
		removed := false
		e.syncer.fault = func(step, p string) error {
			switch {
			case step == "place" && p == "b.md" && !removed:
				removed = true
				e.remove("shared/b.md")
			case step == "commit" && p == "d/e.md":
				return errors.New("the disk said no")
			}
			return nil
		}
		_ = e.once()
		if _, err := os.Stat(e.path("shared/b.md")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("b.md was made again: %v", err)
		}
		if r := e.last(e.shared); !r.Failed || r.FailedRevisionID != second.ID || r.AppliedRevisionID != first.ID {
			t.Fatalf("reported %+v", r)
		}
	})
	t.Run("a file where the directory was", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.shared}
		e.plane.publish(e.shared, map[string]string{"d/a.md": "a\n", "k.md": "k\n"})
		e.mustOnce()
		e.plane.publish(e.shared, map[string]string{"k.md": "k\n"})
		e.syncer.fault = func(step, p string) error {
			if step == "held" && p == "d/a.md" {
				// d is empty now: a file of the user's takes its place.
				if err := os.Remove(e.path("shared/d")); err != nil {
					t.Fatal(err)
				}
				e.write("shared/d", "the user's\n")
			}
			return nil
		}
		_ = e.once()
		if got := fileHolds(t, e.path("shared/d")); got != "the user's\n" {
			t.Fatalf("d: %q", got)
		}
	})
}

// ADR-037 A 7: a directory on the way that becomes a link (to another
// directory of the scope) between the look and the placement does not
// lead the Worker to a file of that directory.
func TestAParentSwappedForALinkLeadsNowhere(t *testing.T) {
	t.Parallel()
	e, first, second := atFirst(t)
	// What the Worker would replace there, were it led there.
	e.write("shared/other/e.md", "e1\n")
	e.syncer.fault = func(step, p string) error {
		if step == "place" && p == "d/e.md" {
			if err := os.Rename(e.path("shared/d"), e.path("shared/d-aside")); err != nil {
				t.Fatal(err)
			}
			link(t, "other", e.path("shared/d"))
		}
		return nil
	}
	_ = e.once()
	if got := fileHolds(t, e.path("shared/other/e.md")); got != "e1\n" {
		t.Fatalf("other/e.md: %q", got)
	}
	if got := fileHolds(t, e.path("shared/d-aside/e.md")); got != "e1\n" {
		t.Fatalf("d-aside/e.md: %q", got)
	}
	if r := e.last(e.shared); !r.Failed || r.FailedRevisionID != second.ID || r.AppliedRevisionID != first.ID {
		t.Fatalf("reported %+v", r)
	}
}

// ADR-037 A 1: what was staged and changed before it was placed is not
// the revision's: it is not put in place, the file is what it was, and
// the application fails as an error of the Worker's own (apply.failed),
// not as a save made meanwhile. Changed before the last look at the path,
// and after it, before the staged file is verified right before the
// exchange (owner decision 28 keeps that check). The staged file no longer
// holds what the Worker wrote: it is kept, not removed (ADR-037 A 5).
func TestAStagedFileChangedBeforeItIsPlacedIsNotLeftInPlace(t *testing.T) {
	t.Parallel()
	for _, step := range []string{"place", "swap"} {
		t.Run(step, func(t *testing.T) {
			t.Parallel()
			e, first, second := atFirst(t)
			hit := false
			e.syncer.fault = func(s, p string) error {
				if s == step && p == "a.md" && !hit {
					hit = true
					writeInPlace(t, e.path("shared/"+tmpDir+"/0"), "not what was signed\n")
				}
				return nil
			}
			_ = e.once()
			if !hit {
				t.Fatal("the application never reached the step")
			}
			if got := fileHolds(t, e.path("shared/a.md")); got != "a1\n" {
				t.Fatalf("a.md: %q", got)
			}
			if r := e.last(e.shared); !r.Failed || r.Reason != "apply.failed" || r.FailedRevisionID != second.ID || r.AppliedRevisionID != first.ID {
				t.Fatalf("reported %+v", r)
			}
			want := []kept{{"a.md", "not what was signed\n"}}
			if got := keptFiles(t, e.path("shared")); fmt.Sprint(got) != fmt.Sprint(want) {
				t.Fatalf("kept %q; want %q", got, want)
			}
			if err := os.RemoveAll(e.path("shared/" + asideDir)); err != nil {
				t.Fatal(err)
			}
			e.syncer.fault = nil
			e.syncer.retryAfter = 0
			e.mustOnce()
			e.wantFiles(withSecond)
		})
	}
}

// A removal whose staging directory is gone does not count the file as
// removed: it is still there, and the application fails. The revision
// removes it and changes nothing else.
func TestARemovalWithoutTheStagingDirectory(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.shared}
	first := e.plane.publish(e.shared, map[string]string{"a.md": "a1\n", "b.md": "b1\n"})
	e.mustOnce()
	second := e.plane.publish(e.shared, map[string]string{"a.md": "a1\n"})
	e.syncer.fault = func(step, p string) error {
		if step == "place" && p == "b.md" {
			if err := os.RemoveAll(e.path("shared/" + tmpDir)); err != nil {
				t.Fatal(err)
			}
		}
		return nil
	}
	_ = e.once()
	if got := fileHolds(t, e.path("shared/b.md")); got != "b1\n" {
		t.Fatalf("b.md: %q", got)
	}
	if r := e.last(e.shared); !r.Failed || r.FailedRevisionID != second.ID || r.AppliedRevisionID != first.ID {
		t.Fatalf("reported %+v", r)
	}
}

// On macOS and Linux the files are put in place by the exchange, with no
// warning: on the file system the tests run on (on CI, Linux's). Where
// the system has none the scope is refused and nothing is placed (owner
// decision 29, item 4): no file is put in place in another way.
func TestTheExchangeIsUsedWhereTheSystemHasIt(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirst(t)
	var logs bytes.Buffer
	e.syncer.log = slog.New(slog.NewJSONHandler(&logs, nil))
	swapped := 0
	e.syncer.fault = func(step, _ string) error {
		if step == "swap" {
			swapped++
		}
		return nil
	}
	e.mustOnce()
	e.wantFiles(withSecond)
	warned := strings.Count(logs.String(), `"msg":"a scope is not synced`)
	switch runtime.GOOS {
	case "darwin", "linux":
		if warned != 0 || swapped == 0 {
			t.Fatalf("exchanges %d, refused %d times:\n%s", swapped, warned, logs.String())
		}
	default:
		if warned == 0 || swapped != 0 {
			t.Fatalf("exchanges %d, refused %d times; want every scope refused and nothing placed:\n%s", swapped, warned, logs.String())
		}
	}
}
