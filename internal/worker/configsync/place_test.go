package configsync

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeInPlace writes content into the file at path as an editor that
// saves in place does: the same file, truncated and written.
func writeInPlace(t *testing.T, path, content string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(content); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// saveByRename writes content to a file beside path and renames it over
// path, as an editor that saves safely does.
func saveByRename(t *testing.T, path, content string) {
	t.Helper()
	tmp := filepath.Join(filepath.Dir(path), ".~save")
	if err := os.WriteFile(tmp, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, path); err != nil {
		t.Fatal(err)
	}
}

// ADR-037 A: a save made while the Worker puts a revision's file in place
// is not lost, wherever in that step it lands: after the Worker looked at
// the file and before it put the new one there (written in place, saved
// by rename, a file made where none was, a file written that the revision
// removes), or after it was put there and before it was read back, or
// while an application that failed is undone. The application stops as
// changed meanwhile (the undoing one fails as it did), and the save is
// what the path holds then, and after the looks that follow: in the shared
// scope a file changed here, in the owner's own scope a change of this PC.
func TestASaveWhileAFileIsPutInPlaceIsKept(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"shared", "personal"} {
		for _, w := range []struct {
			name, step, path string
			save             func(t *testing.T, path, content string)
			// failAt, when set, fails the application right after this
			// path was changed, so that the save lands while it is undone.
			failAt string
			reason string
		}{
			{"written in place after the look", "place", "a.md", writeInPlace, "", "apply.changed_meanwhile"},
			{"saved by rename after the look", "place", "a.md", saveByRename, "", "apply.changed_meanwhile"},
			{"made where the revision makes a file", "place", "f/g.md", writeInPlace, "", "apply.changed_meanwhile"},
			{"written in place before it is removed", "place", "b.md", writeInPlace, "", "apply.changed_meanwhile"},
			{"written in place after it was put in place", "after", "a.md", writeInPlace, "", "apply.changed_meanwhile"},
			{"saved by rename after it was put in place", "after", "a.md", saveByRename, "", "apply.changed_meanwhile"},
			{"written in place while it is put back", "place", "a.md", writeInPlace, "f/g.md", "apply.failed"},
		} {
			t.Run(kind+", "+w.name, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				sc := e.shared
				if kind == "personal" {
					sc = e.personal
				}
				e.plane.scopes = []*Scope{sc}
				first := e.plane.publish(sc, firstFiles)
				e.looks(2)
				second := e.plane.publish(sc, secondFiles)
				target := e.path(kind + "/" + w.path)
				const mine = "saved just now\n"
				hits, saved, failed := 0, false, false
				e.syncer.fault = func(step, path string) error {
					if w.failAt != "" && step == "after" && path == w.failAt && !failed {
						failed = true
						return errors.New("the disk said no")
					}
					if step == w.step && path == w.path {
						hits++
						// While it is undone: the second time it is
						// put in place.
						if !saved && (w.failAt == "" || hits == 2) {
							saved = true
							if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
								t.Fatal(err)
							}
							w.save(t, target, mine)
						}
					}
					return nil
				}
				_ = e.once()
				if !saved {
					t.Fatal("the application never reached the step the test saves at")
				}
				got, err := os.ReadFile(target)
				if err != nil || string(got) != mine {
					t.Fatalf("%s after the look: %q, %v; want the save", w.path, got, err)
				}
				if r := e.last(sc); !r.Failed || r.Reason != w.reason || r.FailedRevisionID != second.ID || r.AppliedRevisionID != first.ID {
					t.Fatalf("reported %+v; want %s of %s", r, w.reason, second.ID)
				}
				e.syncer.fault = nil
				e.syncer.retryAfter = 0
				e.looks(3)
				if got, err := os.ReadFile(target); err != nil || string(got) != mine {
					t.Fatalf("%s after the looks that follow: %q, %v; want the save", w.path, got, err)
				}
				if kind == "personal" {
					// The save is this PC's change: what was published
					// holds it, or it conflicts with the revision, or it
					// waits for the user (owner decision 28).
					l := e.ledger(sc)
					_, conflicting := l.Conflicts[w.path]
					_, waits := l.Uncertain[w.path]
					if !conflicting && !waits && l.Files[w.path] != sha256Hex([]byte(mine)) {
						t.Fatalf("the save is neither published nor a conflict: %+v", l)
					}
				}
			})
		}
	}
}

// ADR-037 limit 2: a program that opened the file before it was put in
// place, and writes through what it opened after the Worker looked at
// what it held, writes into the file that is no longer at the path. That
// write is lost; the path holds the revision's file. (This documents the
// limit; it is not what is wanted.)
func TestAWriteThroughADescriptorOpenedBeforeIsLost(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirst(t)
	var f *os.File
	e.syncer.fault = func(step, path string) error {
		if step == "commit" && path == "a.md" && f == nil {
			var err error
			if f, err = os.OpenFile(e.path("shared/a.md"), os.O_WRONLY, 0); err != nil {
				t.Fatal(err)
			}
		}
		return nil
	}
	e.mustOnce()
	if f == nil {
		t.Fatal("the application never reached the step the test opens the file at")
	}
	defer f.Close()
	if _, err := f.WriteAt([]byte("late\n"), 0); err != nil {
		t.Fatal(err)
	}
	e.wantFiles(withSecond)
}

// ADR-037 A: a program that opened the file before it was put in place,
// and writes through what it opened before the Worker looked at what the
// path held, has its write put back at the path.
func TestAWriteThroughADescriptorBeforeTheCheckIsKept(t *testing.T) {
	t.Parallel()
	e, first, second := atFirst(t)
	var f *os.File
	defer func() {
		if f != nil {
			f.Close()
		}
	}()
	e.syncer.fault = func(step, path string) error {
		switch {
		case step == "place" && path == "a.md" && f == nil:
			var err error
			if f, err = os.OpenFile(e.path("shared/a.md"), os.O_WRONLY|os.O_TRUNC, 0); err != nil {
				t.Fatal(err)
			}
		case step == "held" && path == "a.md" && f != nil:
			if _, err := f.WriteString("written late\n"); err != nil {
				t.Fatal(err)
			}
		}
		return nil
	}
	_ = e.once()
	if f == nil {
		t.Fatal("the application never reached the step the test opens the file at")
	}
	if got, err := os.ReadFile(e.path("shared/a.md")); err != nil || string(got) != "written late\n" {
		t.Fatalf("a.md: %q, %v", got, err)
	}
	if r := e.last(e.shared); !r.Failed || r.Reason != "apply.changed_meanwhile" || r.FailedRevisionID != second.ID || r.AppliedRevisionID != first.ID {
		t.Fatalf("reported %+v", r)
	}
}

// heldPlacer is a placer over a directory of its own, for the changes,
// its staging directory made; its journal is in memory.
func heldPlacer(t *testing.T, changes []change) (*placer, string) {
	t.Helper()
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	p, err := tree{root: root}.begin(&journal{Version: journalVersion, Changes: changes}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.close)
	return p, dir
}

// once makes f run the first time only.
func once(f func()) func() {
	done := false
	return func() {
		if !done {
			done = true
			f()
		}
	}
}

func fileIs(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if want == "" {
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s: %q, %v; want none", path, got, err)
		}
		return
	}
	if err != nil || string(got) != want {
		t.Fatalf("%s: %q, %v; want %q", path, got, err, want)
	}
}

// noSwap makes a tree's system one without an exchange (errNoSwap).
func noSwap(step, _ string) error {
	if step == "rename" {
		return errNoSwap
	}
	return nil
}

// What was taken out of its place and put back is not left under the
// staging directory; an earlier save that cannot be put back (the path
// was saved again since) is kept, under the path's own name (ADR-037 A 1,
// A 5): it is never removed. With an exchange and without one.
func TestWhatWasHeldIsNotLeftBehind(t *testing.T) {
	t.Parallel()
	sum := func(s string) string { return sha256Hex([]byte(s)) }
	for _, swaps := range []bool{true, false} {
		t.Run(fmt.Sprintf("an exchange: %v", swaps), func(t *testing.T) {
			t.Parallel()
			t.Run("a removal, put back", func(t *testing.T) {
				t.Parallel()
				c := change{Path: "a.md", Before: sum("a1\n")}
				p, dir := heldPlacer(t, []change{c})
				writeInPlace(t, filepath.Join(dir, "a.md"), "a1\n")
				// Written through what a program opened before the file
				// was taken out, right after it was: into the file, where
				// it is now.
				save := once(func() { writeInPlace(t, filepath.Join(dir, tmpDir, "held-0-1"), "saved\n") })
				p.t.fault = func(step, path string) error {
					if step == "after" {
						save()
					}
					if !swaps {
						return noSwap(step, path)
					}
					return nil
				}
				if err := p.commit([]change{c}); ruleOf(err) != "apply.changed_meanwhile" {
					t.Fatalf("commitOne: %v", err)
				}
				fileIs(t, filepath.Join(dir, "a.md"), "saved\n")
				fileIs(t, filepath.Join(dir, tmpDir, "held-0-1"), "")
			})
			t.Run("a replacement, saved twice", func(t *testing.T) {
				t.Parallel()
				c := change{Path: "a.md", Before: sum("a1\n"), After: sum("a2\n")}
				p, dir := heldPlacer(t, []change{c})
				writeInPlace(t, filepath.Join(dir, "a.md"), "a1\n")
				if err := p.stage([]change{c}, func(string) ([]byte, bool) { return []byte("a2\n"), true }); err != nil {
					t.Fatal(err)
				}
				first := once(func() { writeInPlace(t, filepath.Join(dir, "a.md"), "first save\n") })
				second := once(func() { saveByRename(t, filepath.Join(dir, "a.md"), "second save\n") })
				p.t.fault = func(step, path string) error {
					switch step {
					case "swap", "link":
						first()
					case "held":
						second()
					}
					if !swaps {
						return noSwap(step, path)
					}
					return nil
				}
				if err := p.commit([]change{c}); ruleOf(err) != "apply.changed_meanwhile" {
					t.Fatalf("commitOne: %v", err)
				}
				fileIs(t, filepath.Join(dir, "a.md"), "second save\n")
				var n int
				p.t.kept = func(k int) { n += k }
				if _, err := p.clean(); err != nil {
					t.Fatal(err)
				}
				if _, err := os.Stat(filepath.Join(dir, tmpDir)); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("the staging directory is left: %v", err)
				}
				if got := keptFiles(t, dir); n != 1 || len(got) != 1 || got[0] != (kept{"a.md", "first save\n"}) {
					t.Fatalf("kept %d: %+v", n, got)
				}
			})
		})
	}
}

// ADR-037 A 8: where the file system makes no hard links, files are put in
// place as before, with nothing held, and the Worker says so once a
// scope. A link refused for one file only, or any other error making it,
// refuses the application instead: it is tried again at its time, and
// nothing is put in place with nothing held.
func TestWhereNoLinkCanBeMade(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		// err is what making a link for a.md (and f/g.md) returns;
		// probe, what making one for a file of the Worker's own returns.
		err, probe error
		placed     bool
	}{
		{"the file system makes none", errors.ErrUnsupported, nil, true},
		{"refused, and for a file of the Worker's own too", os.ErrPermission, os.ErrPermission, true},
		{"refused for this file only", os.ErrPermission, nil, false},
		{"another error", errors.New("too many links"), nil, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e, first, second := atFirst(t)
			var logs bytes.Buffer
			e.syncer.log = slog.New(slog.NewJSONHandler(&logs, nil))
			e.syncer.fault = func(step, path string) error {
				switch {
				case step == "rename":
					// A system without an exchange: the links decide.
					return errNoSwap
				case step != "link":
				case path == "a.md" || path == "f/g.md":
					return c.err
				case path == tmpDir+"/probe":
					return c.probe
				}
				return nil
			}
			e.mustOnce()
			warned := strings.Count(logs.String(), `"msg":"files are put in place with nothing held`)
			if !c.placed {
				e.wantFiles(withFirst)
				if r := e.last(e.shared); !r.Failed || r.Reason != "apply.failed" || r.FailedRevisionID != second.ID || r.AppliedRevisionID != first.ID {
					t.Fatalf("reported %+v", r)
				}
				if warned != 0 {
					t.Fatalf("warned %d times", warned)
				}
				e.syncer.fault = noSwap
				e.mustOnce()
				e.wantFiles(withSecond)
				return
			}
			e.wantFiles(withSecond)
			e.wantReport(e.shared, Report{AppliedRevisionID: second.ID, Drift: 1})
			// Once a scope, though another revision is put in place so.
			third := map[string]string{}
			for k, v := range secondFiles {
				third[k] = v
			}
			third["a.md"] = "a3\n"
			e.plane.publish(e.shared, third)
			e.mustOnce()
			if got, err := os.ReadFile(e.path("shared/a.md")); err != nil || string(got) != "a3\n" {
				t.Fatalf("a.md: %q, %v", got, err)
			}
			if warned := strings.Count(logs.String(), `"msg":"files are put in place with nothing held`); warned != 1 {
				t.Fatalf("warned %d times, want once:\n%s", warned, logs.String())
			}
			if warned := strings.Count(logs.String(), `"msg":"files are put in place without an exchange`); warned != 1 {
				t.Fatalf("warned %d times of no exchange, want once:\n%s", warned, logs.String())
			}
		})
	}
}
