//go:build darwin || linux

package configsync

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The reproductions of the ninth review of P1-003J (Codex R9-H1, H2), each
// as it was reported.

// holdsUnder returns the paths under dir, the Worker's own directories
// included, of the files that hold content.
func holdsUnder(t *testing.T, dir, content string) []string {
	t.Helper()
	var out []string
	for p, c := range everything(t, dir) {
		if c == content {
			out = append(out, p)
		}
	}
	return out
}

// nonePublishedUnder says that no publication holds a file whose path
// begins with prefix.
func (e *env) nonePublishedUnder(prefix string) {
	e.t.Helper()
	for i := range e.plane.published {
		for p, c := range e.plane.sentFiles(e.t, i) {
			if strings.HasPrefix(p, prefix) {
				e.t.Errorf("publication %d holds %s (%q)", i, p, c)
			}
		}
	}
}

// stagedDirs are the directories that stand in the staging directory of
// the scope directory dir.
func (e *env) stagedDirs(dir string) []string {
	var out []string
	top := e.path(dir + "/" + tmpDir)
	entries, _ := os.ReadDir(top)
	for _, entry := range entries {
		if entry.IsDir() {
			out = append(out, filepath.Join(top, entry.Name()))
		}
	}
	return out
}

// R9-H1, the first path: while the Worker makes the directory d for
// d/a.md, somebody puts a file into every directory that stands in the
// staging directory. No directory that stood there becomes a directory of
// the scope, and what somebody put there is published by no look. (Since
// the fix no directory stands there at any boundary, which the test says
// first; the rest is what the reproduction reported, and holds of a build
// that made one there.)
func TestR9NoDirectoryOfStagingBecomesADirectoryOfTheScope(t *testing.T) {
	t.Parallel()
	for _, stop := range []string{"", "mkdir", "the record of the making"} {
		t.Run("stopped at "+stop, func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, map[string]string{"top.md": "t\n"}, map[string]string{"top.md": "t\n", "d/a.md": "A\n"})
			staged := map[uint64]bool{}
			put, made := 0, false
			stopped := e.stopAt(func(step, p string) error {
				for _, dir := range e.stagedDirs("personal") {
					staged[dirIno(t, dir)] = true
					if err := os.WriteFile(filepath.Join(dir, "child.md"), []byte("foreign\n"), 0o644); err == nil {
						put++
					}
				}
				switch {
				case step == "mkdir" && p == "d":
					made = true
					if stop == "mkdir" {
						panic(crash{})
					}
				case step == "note" && p == "d" && made && stop == "the record of the making":
					panic(crash{})
				}
				return nil
			})
			if !made || stopped != (stop != "") {
				t.Fatalf("made %v, stopped %v: the test does not run what it names", made, stopped)
			}
			if len(staged) != 0 {
				t.Errorf("a directory stood in the staging directory (%d of them; %d files were put into them)", len(staged), put)
			}
			if stopped {
				e.restart()
			}
			e.syncer.fault = nil
			e.someLooks(3)
			if put > 0 && len(holdsUnder(t, e.path("personal"), "foreign\n")) == 0 {
				t.Errorf("what somebody put in the staging directory was deleted")
			}
			e.holds("personal/d/a.md", "A\n")
			e.plane.publish(e.personal, map[string]string{"top.md": "t2\n", "d/a.md": "A\n"})
			e.someLooks(3)
			e.restart()
			e.someLooks(3)
			for p, c := range everything(t, e.path("personal")) {
				if c != "/" || strings.HasPrefix(p, tmpDir) || strings.HasPrefix(p, asideDir) || p == "." {
					continue
				}
				if staged[dirIno(t, e.path("personal/"+p))] {
					t.Errorf("the directory %s of the scope is one that stood in the staging directory", p)
				}
			}
			e.nonePublishedUnder("d/child.md")
			e.nothingPublished()
			if u := e.unsure(e.personal); len(u) != 0 {
				t.Errorf("marked %v, and nobody but the Worker did anything in the scope", u)
			}
		})
	}
}

// R9-H1, the second path: right before the Worker moves its staged file
// to a.md, somebody replaces that file, in the staging directory, by a
// directory with a file in it. Nothing under a.md is published, and the
// file somebody made is not deleted.
func TestR9ADirectoryPutWhereTheStagedFileWasIsNotPublished(t *testing.T) {
	t.Parallel()
	for _, stop := range []bool{false, true} {
		t.Run(fmt.Sprintf("stopped=%v", stop), func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, map[string]string{"top.md": "t\n"}, map[string]string{"top.md": "t\n", "a.md": "A\n"})
			hit := false
			stopped := e.stopAt(func(step, p string) error {
				if step == "rename" && p == "a.md" && !hit {
					for _, name := range e.stagedHolding("personal", "A\n") {
						if err := os.Rename(name, name+".x"); err != nil {
							t.Fatal(err)
						}
						if err := os.Mkdir(name, 0o755); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(filepath.Join(name, "child.md"), []byte("foreign\n"), 0o644); err != nil {
							t.Fatal(err)
						}
						hit = true
					}
					return nil
				}
				if hit && stop && step == justMoved {
					panic(crash{})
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
			e.someLooks(3)
			// A later revision, in which a.md is no file.
			e.plane.publish(e.personal, map[string]string{"top.md": "t2\n"})
			e.someLooks(3)
			e.restart()
			e.someLooks(3)
			e.nonePublishedUnder("a.md/")
			if len(holdsUnder(t, e.path("personal"), "foreign\n")) == 0 {
				t.Errorf("what somebody made in the staging directory was deleted: %v", everything(t, e.path("personal")))
			}
			if fi, err := os.Lstat(e.path("personal/a.md")); err == nil && fi.IsDir() {
				e.waits(e.personal, "a.md")
			}
		})
	}
}

// R9-H1, the third path: after the Worker exchanged its file for the one
// at a.md, somebody opens what came out by its name in the staging
// directory and writes into it. The object is the one the Worker looked
// at; who wrote its bytes, and through which name, nothing says. It is
// not published (the files are of three lines: what was written merges
// with the revision's change, and a merge is published), it is not
// deleted, and the path waits.
func TestR9WhatWasWrittenThroughTheStagingNameIsNotPublished(t *testing.T) {
	t.Parallel()
	for _, stop := range []bool{false, true} {
		t.Run(fmt.Sprintf("stopped=%v", stop), func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, map[string]string{"a.md": "one\ntwo\nthree\n", "b.md": "b1\n"}, map[string]string{"a.md": "ONE\ntwo\nthree\n", "b.md": "b2\n"})
			hit := false
			stopped := e.stopAt(func(step, p string) error {
				if step == justMoved && p == "a.md" && !hit {
					for _, name := range e.stagedHolding("personal", "one\ntwo\nthree\n") {
						if err := os.WriteFile(name, []byte("one\ntwo\nFOREIGN\n"), 0o644); err != nil {
							t.Fatal(err)
						}
						hit = true
					}
					if hit && stop {
						panic(crash{})
					}
				}
				return nil
			})
			if !hit || stopped != stop {
				t.Fatalf("written %v, stopped %v: the test does not run what it names", hit, stopped)
			}
			if stop {
				e.restart()
			}
			e.syncer.fault = nil
			e.someLooks(6)
			for i := range e.plane.published {
				if got := e.plane.sentFiles(t, i)["a.md"]; strings.Contains(got, "FOREIGN") {
					t.Errorf("publication %d holds %q at a.md", i, got)
				}
			}
			if len(holdsUnder(t, e.path("personal"), "one\ntwo\nFOREIGN\n")) == 0 {
				t.Errorf("what was written is deleted: %v", everything(t, e.path("personal")))
			}
			e.waits(e.personal, "a.md")
		})
	}
}

// R9-H2: a.md is a file the Worker follows. After the Worker's last look
// at it, right before a move that takes what the path holds out of it,
// somebody puts a directory with a file in its place.
//
// A removal does not move it (2026-12-27): the path's file is moved onto
// a file of the Worker's, and the system refuses to rename a directory
// onto a file. The directory never leaves its name, nothing came out of
// the path, and it is not marked.
//
// An exchange (a replacement, and its undoing) takes the directory into
// the staging directory: no call of darwin or Linux exchanges two names
// only where neither holds a directory. The owner's condition (decision
// 30: a user's data is not moved by force) is not met there, and the
// owner has not decided that case. The test pins what holds, and does not
// say that it is accepted. The table: the operation (a replacement, the
// undoing of a replacement after the record failed) x the Worker going on
// or dying at each boundary after the substitution that leaves another
// disk than the one before. (A removal does not move it:
// TestR10ADirectoryAtThePathOfAFileToBeTakenOutIsNeverMoved.)
// At every boundary the directory exists once, as the directory it was
// (its inode), with its file: at its name, or in the staging directory.
// When the look ends it is at its name; after a stop, when the next look
// ends. After an exchange the path is marked, nothing below it is
// published, and nothing of it is in the kept directory.
func TestR9ADirectoryWithContentPutAtAFilesPathInTheInstantOfTheMove(t *testing.T) {
	t.Parallel()
	const users = "the user's\n"
	for _, op := range []struct {
		name       string
		after      map[string]string
		failRecord bool
		move       int // which move at the path
	}{
		{"replacement", map[string]string{"a.md": "B\n", "b.md": "b1\n"}, false, 1},
		{"the undoing of a replacement", map[string]string{"a.md": "B\n", "b.md": "b2\n"}, true, 2},
	} {
		t.Run(op.name, func(t *testing.T) {
			t.Parallel()
			// run makes the substitution, and stops the Worker at the
			// stop-th boundary after it (-1: it goes on); it returns the
			// boundaries after it at which a stop leaves another disk than
			// at the one before (onDisk).
			run := func(stop int) (stops []int) {
				after, last := 0, ""
				e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, op.after)
				at := e.path("personal/a.md")
				var ino uint64
				moves, failed, staged := 0, false, 0
				stands := func(when string) (where string) {
					t.Helper()
					got := holdsUnder(t, e.path("personal"), users)
					if len(got) != 1 {
						t.Fatalf("stop %d, %s: the user's file is at %v", stop, when, got)
					}
					dir := e.path("personal/" + filepath.Dir(got[0]))
					if got[0] != "a.md/child.md" && !strings.HasPrefix(got[0], tmpDir+"/") {
						t.Errorf("stop %d, %s: the user's file is at %s", stop, when, got[0])
					}
					if now := dirIno(t, dir); now != ino {
						t.Errorf("stop %d, %s: the user's directory is another (inode %d, was %d)", stop, when, now, ino)
					}
					return got[0]
				}
				stopped := e.stopAt(func(step, p string) error {
					switch {
					case ino == 0 && step == "record" && op.failRecord && !failed:
						failed = true
						return fmt.Errorf("the disk said no")
					case ino == 0 && step == "rename" && p == "a.md":
						if moves++; moves != op.move {
							return nil
						}
						if err := os.Rename(at, at+".old"); err != nil {
							t.Fatal(err)
						}
						if err := os.Mkdir(at, 0o755); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(filepath.Join(at, "child.md"), []byte(users), 0o644); err != nil {
							t.Fatal(err)
						}
						ino = dirIno(t, at)
					case ino != 0:
						if stands(step+" "+p) != "a.md/child.md" {
							staged++
						}
						if after == stop {
							panic(crash{})
						}
						if stop < 0 {
							if now := onDisk(t, nil, e.path("personal"), filepath.Join(e.stateDir, ledgerDir)); now != last {
								stops, last = append(stops, after), now
							}
						}
						after++
					}
					return nil
				})
				if ino == 0 || stopped != (stop >= 0) {
					t.Fatalf("stop %d: substituted %v, stopped %v: the test does not run what it names", stop, ino != 0, stopped)
				}
				if stop < 0 {
					if staged == 0 {
						t.Errorf("the directory never left its name: the test does not run what it names")
					} else if staged > 0 {
						t.Logf("the directory was in the staging directory at %d of %d boundaries", staged, after)
					}
					if where := stands("when the look ended"); where != "a.md/child.md" {
						t.Errorf("when the look ended the user's directory was not back: its file is at %s", where)
					}
				} else {
					e.restart()
				}
				e.syncer.fault = nil
				e.someLooks(1)
				if where := stands("after the next look"); where != "a.md/child.md" {
					t.Errorf("stop %d: after the next look the user's directory is not back: its file is at %s", stop, where)
				}
				e.someLooks(3)
				stands("after four looks")
				e.waits(e.personal, "a.md")
				e.nonePublishedUnder("a.md/")
				for _, k := range e.keptOf("personal") {
					if k.content == users {
						t.Errorf("stop %d: the user's file is in the kept directory: %+v", stop, k)
					}
				}
				return stops
			}
			stops := run(-1)
			if len(stops) < 3 {
				t.Fatalf("the stops after the substitution leave %d disks: the test does not run what it names", len(stops))
			}
			for _, stop := range stops {
				run(stop)
			}
		})
	}
}
