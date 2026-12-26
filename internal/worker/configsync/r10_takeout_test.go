//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The taking-out of a path's file since owner decision 30 (Codex R9-H2):
// the file is moved onto a file the Worker made for it in the staging
// directory (placer.spot, tree.moveOnto), which holds the mark of the
// journal, and the system refuses that move where the path holds a
// directory. That file is also what says, after a stop, whether the move
// was made (Codex round 10, R10-H1 and R9-M1).

// spotSays begins what the Worker's own file holds (placer.spotText).
const spotSays = "the Worker's own file: "

// spots are the names in the staging directory of the scope directory dir
// at which the Worker made a file for a path's file to be moved onto
// ("held-<i>-<n>").
func (e *env) spots(dir string) []string {
	var out []string
	top := e.path(dir + "/" + tmpDir)
	entries, _ := os.ReadDir(top)
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "held-") {
			out = append(out, filepath.Join(top, entry.Name()))
		}
	}
	return out
}

// noSpotKeptOrPlaced says that the Worker's own file is nowhere a person
// would find it: not in the kept directory, and not at a path; and that
// it was never published.
func (e *env) noSpotKeptOrPlaced(when string) {
	e.t.Helper()
	for p, c := range everything(e.t, e.path("personal")) {
		if strings.HasPrefix(c, spotSays) && !strings.HasPrefix(p, tmpDir+string(filepath.Separator)) {
			e.t.Errorf("%s: the Worker's own file is at %s", when, p)
		}
	}
	for i := range e.plane.published {
		for p, c := range e.plane.sentFiles(e.t, i) {
			if strings.HasPrefix(c, spotSays) {
				e.t.Errorf("%s: publication %d holds the Worker's own file at %s", when, i, p)
			}
		}
	}
}

// A directory somebody puts at the path of a file the Worker is about to
// take out is never moved: with content or empty, and wherever in the
// application it is put, the instant between the Worker's last look and
// its move included (the boundary "rename a.md"). At every boundary after
// it the directory is at its name, the directory it was (its inode), with
// what was in it, and none stands in the staging directory; so it is
// after the Worker died at any boundary that follows the instant, and
// started again. Where the directory was put there before the move (the
// instant included), nothing came out of the path: it is not marked,
// nothing is in the kept directory, and the revision is refused as
// changed meanwhile and tried again: once the user takes the directory
// away, the removal is applied. (One put there after the move stands
// where the Worker's file was taken from: what the Worker took out is
// then the business of the ending or the undoing, as before.)
//
// (Before, the move took whatever the path held: put there in the
// instant, the directory was in the staging directory until the Worker
// put it back, or until the next start after a stop, and the path was
// marked.)
func TestR10ADirectoryAtThePathOfAFileToBeTakenOutIsNeverMoved(t *testing.T) {
	t.Parallel()
	const users = "the user's\n"
	// The boundaries of the removal nobody disturbs, and whether each finds
	// another disk than the one before (onDisk).
	var trace []string
	var other []bool
	{
		last := ""
		e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"b.md": "b1\n"})
		e.syncer.fault = func(step, p string) error {
			now := onDisk(t, nil, e.path("personal"), filepath.Join(e.stateDir, ledgerDir))
			trace, other, last = append(trace, step+" "+p), append(other, now != last), now
			return nil
		}
		e.mustOnce()
		if _, err := os.Lstat(e.path("personal/a.md")); err == nil {
			t.Fatal("the removal was not made: the test does not run what it names")
		}
	}
	instant := -1
	for i, b := range trace {
		if b == "rename a.md" {
			instant = i
		}
	}
	if instant < 0 {
		t.Fatalf("no boundary right before the move in %q", trace)
	}
	for _, content := range []bool{true, false} {
		for at := range trace {
			// stop -1: the Worker goes on. Otherwise it dies at the
			// stop-th boundary after the substitution.
			for stop := -1; stop < len(trace)-at && (stop < 0 || at == instant); stop++ {
				if at > instant && !other[at] {
					// Nothing changed since the boundary before, and
					// the move is made.
					continue
				}
				if !content && (at != instant || stop > 0) {
					// The system refuses an empty one alike: the instant,
					// and a stop right after it, are enough.
					continue
				}
				name := fmt.Sprintf("content=%v/at %d %s/stop %d", content, at, trace[at], stop)
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"b.md": "b1\n"})
					dir := e.path("personal/a.md")
					var ino uint64
					n, after, last, was := 0, 0, "", ""
					stands := func(when string) {
						t.Helper()
						if now := dirIno(t, dir); now != ino {
							t.Errorf("%s: the user's directory is not at its name (inode %d, was %d)", when, now, ino)
						}
						if content && fileHolds(t, filepath.Join(dir, "child.md")) != users {
							t.Errorf("%s: the user's file is not in the directory at its name", when)
						}
						if got := e.stagedDirs("personal"); len(got) != 0 {
							t.Errorf("%s: a directory stands in the staging directory: %v", when, got)
						}
					}
					stopped := e.stopAt(func(step, p string) error {
						switch {
						case ino == 0 && n == at:
							// (The file is gone from the path after the move.)
							_ = os.Remove(dir)
							if err := os.Mkdir(dir, 0o755); err != nil {
								t.Fatal(err)
							}
							if content {
								if err := os.WriteFile(filepath.Join(dir, "child.md"), []byte(users), 0o644); err != nil {
									t.Fatal(err)
								}
							}
							ino = dirIno(t, dir)
						case ino != 0:
							stands(step + " " + p)
							if stop >= 0 && after <= stop {
								was, last = last, onDisk(t, nil, e.path("personal"), filepath.Join(e.stateDir, ledgerDir))
							}
							if after == stop {
								panic(crash{})
							}
							after++
						}
						n++
						return nil
					})
					if ino == 0 {
						t.Skip("the run ended before this boundary")
					}
					if stop >= 0 && !stopped {
						t.Skip("no such boundary after the substitution")
					}
					if stop > 0 && was == last {
						t.Skip("a stop here leaves the disk of the boundary before, which is run")
					}
					if stopped {
						e.restart()
					}
					e.syncer.fault = nil
					stands("when the look ended")
					e.someLooks(4)
					stands("after four looks")
					e.noSpotKeptOrPlaced("after four looks")
					if at > instant {
						return
					}
					if u := e.unsure(e.personal); len(u) != 0 {
						t.Errorf("marked %v: nothing came out of the path", u)
					}
					if got := e.keptOf("personal"); len(got) != 0 {
						t.Errorf("the kept directory holds %+v", got)
					}
					if _, err := os.Lstat(e.path("personal/" + tmpDir)); err == nil {
						t.Errorf("the staging directory is left: %v", everything(t, e.path("personal/"+tmpDir)))
					}
					// The user takes the directory away: the removal is
					// applied, as it would have been.
					if err := os.RemoveAll(dir); err != nil {
						t.Fatal(err)
					}
					e.someLooks(6)
					if _, err := os.Lstat(dir); err == nil {
						t.Errorf("something is at the path after the user took the directory away: %v", everything(t, e.path("personal")))
					}
					if l := e.ledger(e.personal); l.Files["a.md"] != "" && len(e.plane.published) == 0 {
						t.Errorf("the record still has the file, and nothing was published: the removal was not tried again (%+v)", l.Files)
					}
					e.holds("personal/b.md", "b1\n")
				})
			}
		}
	}
}

// The file the Worker makes for a path's file to be moved onto is its
// own, and only that: after a stop before the move it is not kept as
// a save, not put at the path and not published, whatever the user did at
// the path while the Worker was down; after a stop right after the move
// the file that came out is judged as ever. In each, once the looks have
// run, the staging directory is gone, nothing is in the kept directory,
// no path is marked, and the Worker's file is nowhere. (One row removes an
// empty file: what came out is told from the Worker's own file, which is
// why that one is not empty.)
func TestR10TheWorkersOwnFileIsNeverASave(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		held string // what a.md holds, and the revision removes
		at   string // the boundary the Worker dies at
		down func(e *env)
		want string // what a.md holds in the end ("": nothing)
	}{
		{"a stop before the move", "A\n", "rename", func(*env) {}, ""},
		{"a stop before the move, and the user removes the file", "A\n", "rename", func(e *env) { e.remove("personal/a.md") }, ""},
		{"a stop before the move, and the user saves the file by a rename", "A\n", "rename", func(e *env) {
			e.write("personal/a.md.new", "mine\n")
			if err := os.Rename(e.path("personal/a.md.new"), e.path("personal/a.md")); err != nil {
				e.t.Fatal(err)
			}
		}, "mine\n"},
		{"a stop right after the move", "A\n", justMoved, func(*env) {}, ""},
		{"a stop right after the move of an empty file", "", justMoved, func(*env) {}, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, map[string]string{"a.md": c.held, "b.md": "b1\n"}, map[string]string{"b.md": "b1\n"})
			if !e.crashAt(c.at, "a.md") {
				t.Fatal("the Worker did not die at the boundary: the test does not run what it names")
			}
			spots := e.spots("personal")
			switch {
			case c.at == "rename" && (len(spots) != 1 || !strings.HasPrefix(fileHolds(t, spots[0]), spotSays) || fileHolds(t, e.path("personal/a.md")) != c.held):
				t.Fatalf("before the move: the Worker's own files are %v, a.md holds %q", spots, fileHolds(t, e.path("personal/a.md")))
			case c.at == justMoved && (len(spots) != 1 || fileHolds(t, spots[0]) != c.held):
				t.Fatalf("after the move: the names are %v", spots)
			}
			c.down(e)
			e.restart()
			e.someLooks(8)
			if got, err := os.ReadFile(e.path("personal/a.md")); (err == nil) != (c.want != "") || string(got) != c.want {
				t.Errorf("a.md holds %q (%v); want %q", got, err, c.want)
			}
			e.noSpotKeptOrPlaced("after the looks")
			if u := e.unsure(e.personal); len(u) != 0 {
				t.Errorf("marked %v", u)
			}
			if got := e.keptOf("personal"); len(got) != 0 {
				t.Errorf("the kept directory holds %+v", got)
			}
			if _, err := os.Lstat(e.path("personal/" + tmpDir)); err == nil {
				t.Errorf("the staging directory is left: %v", everything(t, e.path("personal/"+tmpDir)))
			}
		})
	}
}

// What is not the Worker's own file, as the Worker wrote it, at the name
// the path's file is to be moved onto is not moved over. Before the move
// (between the making of that file and its flush, "journal", or right
// before the move, "rename") somebody replaces it by one of their own,
// writes into it, replaces it by a directory with a file, or removes it:
// the Worker makes another, at another name, and moves the path's file
// onto that. What somebody put there is under the scope's directory
// afterwards, whole.
func TestR10NothingIsMovedOverWhatIsNotTheWorkersOwnFile(t *testing.T) {
	t.Parallel()
	const foreign = "somebody's\n"
	for _, c := range []struct{ how, at string }{
		{"replaced by a file", "rename"},
		{"written into", "rename"},
		{"written into", "journal"},
		{"replaced by a directory with a file", "rename"},
		{"removed", "rename"},
	} {
		t.Run(c.how+" at "+c.at, func(t *testing.T) {
			t.Parallel()
			how := c.how
			e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"b.md": "b1\n"})
			hit := false
			e.syncer.fault = func(step, p string) error {
				if step != c.at || p != "a.md" || hit {
					return nil
				}
				spots := e.spots("personal")
				if len(spots) != 1 {
					t.Fatalf("the Worker's own files: %v", spots)
				}
				hit = true
				var err error
				switch how {
				case "replaced by a file":
					if err = os.WriteFile(spots[0]+".x", []byte(foreign), 0o644); err == nil {
						err = os.Rename(spots[0]+".x", spots[0])
					}
				case "written into":
					err = os.WriteFile(spots[0], []byte(foreign), 0o644)
				case "replaced by a directory with a file":
					if err = os.Remove(spots[0]); err == nil {
						if err = os.Mkdir(spots[0], 0o755); err == nil {
							err = os.WriteFile(filepath.Join(spots[0], "child.md"), []byte(foreign), 0o644)
						}
					}
				default:
					err = os.Remove(spots[0])
				}
				if err != nil {
					t.Fatal(err)
				}
				return nil
			}
			_ = e.once()
			if !hit {
				t.Fatal("nothing was done at the name: the test does not run what it names")
			}
			if _, err := os.Lstat(e.path("personal/a.md")); err == nil || e.journalLeft(e.personal) {
				t.Errorf("the run that met it did not make the removal onto another file of the Worker's (journal left %v)", e.journalLeft(e.personal))
			}
			e.syncer.fault = nil
			e.someLooks(4)
			if _, err := os.Lstat(e.path("personal/a.md")); err == nil {
				t.Errorf("the removal was not made")
			}
			if how != "removed" && len(holdsUnder(t, e.path("personal"), foreign)) != 1 {
				t.Errorf("what somebody put at the name is not under the directory once: %v", everything(t, e.path("personal")))
			}
			if u := e.unsure(e.personal); len(u) != 0 {
				t.Errorf("marked %v", u)
			}
			e.noSpotKeptOrPlaced("after the looks")
		})
	}
}

// So it is for the Worker's own new file, taken out of its path again by
// an undoing (withdraw): a directory somebody puts at the path in the
// instant before that move is not moved either. It stays at its name with
// what is in it, in every boundary after it and after a stop at any of
// them; nothing came out of the path, so it is not marked. (Until
// 2026-12-27 that move went to a free name and took the directory with
// it.)
func TestR10ADirectoryAtThePathOfAFileTheWorkerTakesBackIsNeverMoved(t *testing.T) {
	t.Parallel()
	const users = "the user's\n"
	for _, content := range []bool{true, false} {
		t.Run(fmt.Sprintf("content=%v", content), func(t *testing.T) {
			t.Parallel()
			// run makes the substitution and stops the Worker at the
			// stop-th boundary after it (-1: it goes on); it returns how
			// many came after.
			run := func(stop int) (after int) {
				e, _, _ := atFirstOwn(t, map[string]string{"b.md": "b1\n"}, map[string]string{"a.md": "A\n", "b.md": "b2\n"})
				dir := e.path("personal/a.md")
				var ino uint64
				moves, failed := 0, false
				stands := func(when string) {
					t.Helper()
					if now := dirIno(t, dir); now != ino {
						t.Errorf("stop %d, %s: the user's directory is not at its name (inode %d, was %d)", stop, when, now, ino)
					}
					if content && fileHolds(t, filepath.Join(dir, "child.md")) != users {
						t.Errorf("stop %d, %s: the user's file is not in the directory at its name", stop, when)
					}
					if got := e.stagedDirs("personal"); len(got) != 0 {
						t.Errorf("stop %d, %s: a directory stands in the staging directory: %v", stop, when, got)
					}
				}
				stopped := e.stopAt(func(step, p string) error {
					switch {
					case ino == 0 && step == "record" && !failed:
						failed = true
						return fmt.Errorf("the disk said no")
					case ino == 0 && step == "rename" && p == "a.md":
						if moves++; moves != 2 {
							return nil
						}
						if err := os.Remove(dir); err != nil {
							t.Fatal(err)
						}
						if err := os.Mkdir(dir, 0o755); err != nil {
							t.Fatal(err)
						}
						if content {
							if err := os.WriteFile(filepath.Join(dir, "child.md"), []byte(users), 0o644); err != nil {
								t.Fatal(err)
							}
						}
						ino = dirIno(t, dir)
					case ino != 0:
						stands(step + " " + p)
						if after == stop {
							panic(crash{})
						}
						after++
					}
					return nil
				})
				if ino == 0 || stopped != (stop >= 0) {
					t.Fatalf("stop %d: substituted %v, stopped %v: the test does not run what it names", stop, ino != 0, stopped)
				}
				if stopped {
					e.restart()
				}
				if !stopped && e.journalLeft(e.personal) {
					t.Error("the run did not end its undoing: a directory at the path is the user's, and no failure")
				}
				e.syncer.fault = nil
				stands("when the look ended")
				e.someLooks(3)
				stands("after three looks")
				e.noSpotKeptOrPlaced("after three looks")
				if u := e.unsure(e.personal); len(u) != 0 {
					t.Errorf("stop %d: marked %v: nothing came out of the path", stop, u)
				}
				if got := e.keptOf("personal"); len(got) != 0 {
					t.Errorf("stop %d: the kept directory holds %+v", stop, got)
				}
				return after
			}
			n := run(-1)
			if !content {
				// The system refuses an empty one alike: one stop is enough.
				n = min(n, 1)
			}
			for stop := range n {
				run(stop)
			}
		})
	}
}

// The Worker's file a new file is taken back onto is not flushed: a stop
// of the machine can leave it without its content, or not at all. The
// move was not made then, and nothing at the name is a save: whatever the
// path holds, nothing is put there from the staging directory and nothing
// is marked.
func TestR10WhatAStopOfTheMachineLeavesOfTheFileIsNoSave(t *testing.T) {
	t.Parallel()
	for _, left := range []string{"whole", "empty", "gone"} {
		for _, removed := range []bool{false, true} {
			t.Run(fmt.Sprintf("the file %s, the path's removed by the user %v", left, removed), func(t *testing.T) {
				t.Parallel()
				e, _, _ := atFirstOwn(t, map[string]string{"b.md": "b1\n"}, map[string]string{"a.md": "A\n", "b.md": "b2\n"})
				// The undoing's move: the second at the path.
				moves, failed := 0, false
				stopped := e.stopAt(func(step, p string) error {
					if step == "record" && !failed {
						failed = true
						return fmt.Errorf("the disk said no")
					}
					if step == "rename" && p == "a.md" {
						if moves++; moves == 2 {
							panic(crash{})
						}
					}
					return nil
				})
				spots := e.spots("personal")
				if !stopped || len(spots) != 1 {
					t.Fatalf("stopped %v, the Worker's files %v: the test does not run what it names", stopped, spots)
				}
				var err error
				switch left {
				case "empty":
					err = os.Truncate(spots[0], 0)
				case "gone":
					err = os.Remove(spots[0])
				}
				if removed {
					err = errors.Join(err, os.Remove(e.path("personal/a.md")))
				}
				if err != nil {
					t.Fatal(err)
				}
				e.plane.publish(e.personal, map[string]string{"b.md": "b1\n"})
				e.restart()
				e.someLooks(4)
				if got := fileHoldsOrNone(e.path("personal"), "a.md"); got != "" {
					t.Errorf("the path holds %q, want nothing", got)
				}
				e.holds("personal/b.md", "b1\n")
				if u := e.unsure(e.personal); len(u) != 0 || e.journalLeft(e.personal) {
					t.Errorf("marked %v, journal left %v", u, e.journalLeft(e.personal))
				}
				if n := len(e.plane.published); n != 0 {
					t.Errorf("%d publications", n)
				}
			})
		}
	}
}

// The undoing's move is on the disk's log before it is made. A save lands
// at the path of a new file in the instant the Worker takes that file
// back, and the machine stops: right after the move, when everything
// written to the log had been flushed, or at one of the records after it,
// when what was written since is lost. The save is known as what came out
// in each, and is at its path in the end.
func TestR10ASaveTakenOutByAnUndoingGoesBackAfterTheLogLostItsEnd(t *testing.T) {
	t.Parallel()
	some := false
	for n := 0; ; n++ {
		e, _, _ := atFirstOwn(t, map[string]string{"b.md": "b1\n"}, map[string]string{"a.md": "A\n", "b.md": "b2\n"})
		lose := e.flushedLog(e.personal)
		moves, records, moved, failed := 0, 0, false, false
		stopped := e.stopAt(func(step, p string) error {
			switch {
			case step == "record" && !failed:
				failed = true
				return fmt.Errorf("the disk said no")
			case step == "rename" && p == "a.md":
				if moves++; moves == 2 {
					saveByRename(t, e.path("personal/a.md"), "mine\n")
				}
			case step == justMoved && p == "a.md" && moves == 2:
				moved = true
				if n == 0 {
					panic(crash{})
				}
			case step == "journal" && moved:
				if records++; records == n+1 {
					panic(crash{})
				}
			}
			return nil
		})
		if !stopped {
			if n < 2 {
				t.Fatal("no record is written after the move: the test does not run what it names")
			}
			break
		}
		switch lost := lose(); {
		case n == 0 && lost != 0:
			t.Errorf("%d bytes of the log were not on the disk when the move was made", lost)
		case lost > 0:
			some = true
		}
		e.plane.publish(e.personal, map[string]string{"b.md": "b1\n"})
		e.restart()
		e.someLooks(4)
		if got := fileHoldsOrNone(e.path("personal"), "a.md"); got != "mine\n" {
			t.Errorf("stopped at record %d after the move: the path holds %q", n, got)
		}
		if got := e.keptOf("personal"); len(got) != 0 {
			t.Errorf("stopped at record %d after the move: kept %+v: the save is the user's at its path", n, got)
		}
	}
	if !some {
		t.Error("no stop lost anything of the log: the test does not run what it names")
	}
}

// The Worker takes its file back onto a file of its own, and somebody who
// kept that one puts it at its name again in the instant after the move:
// what was taken back is not there, and nothing says where it is. The
// undoing says that it failed and the journal stays (Codex R11-M5).
func TestR11AnUndoingWhoseFileIsNotWhereItTookItIsNotDone(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"b.md": "b1\n"}, map[string]string{"a.md": "A\n", "b.md": "b2\n"})
	moves, failed, put := 0, false, false
	name, id := "", ""
	var text []byte
	e.syncer.fault = func(step, p string) error {
		switch {
		case step == "record" && !failed:
			failed = true
			return fmt.Errorf("the disk said no")
		case step == "rename" && p == "a.md":
			if moves++; moves == 2 {
				spots := e.spots("personal")
				if len(spots) != 1 {
					t.Fatalf("the Worker's files: %v", spots)
				}
				name, id = spots[0], trueID(t, spots[0])
				text = []byte(fileHolds(t, name))
			}
		case step == justMoved && p == "a.md" && moves == 2:
			// The file itself, from a link made after the Worker's last
			// look at it: a copy read under its identity stands for it.
			beside := e.path("personal/" + tmpDir + "/beside")
			if err := errors.Join(os.WriteFile(beside, text, 0o600), os.Rename(beside, name)); err != nil {
				t.Fatal(err)
			}
			readAs(t, name, id)
			put = true
		}
		return nil
	}
	err := e.once()
	e.syncer.fault = nil
	if !put {
		t.Fatal("the undoing made no move of a.md: the test does not run what it names")
	}
	if got := e.last(e.personal); err != nil || got.Reason != "apply.not_undone" || !e.journalLeft(e.personal) {
		t.Errorf("the look says %v, the scope reports %+v, journal left %v: want that the undoing failed, and the journal kept", err, got, e.journalLeft(e.personal))
	}
	e.nothingPublished()
}

// A save by rename that lands while the record of the removal is written,
// at each of the writes there are before the move: the Worker looks at the
// path once more, and does not move the save out of its place to give it
// back. (Only a save in the instant between that look and the move is
// taken out, and goes back: the matrix has those.)
func TestR10ASaveBeforeTheLastLookIsNeverMoved(t *testing.T) {
	t.Parallel()
	for k := 1; ; k++ {
		e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "B\n"}, map[string]string{"b.md": "B\n"})
		writes, moves, saved := 0, 0, false
		e.syncer.fault = func(step, p string) error {
			switch {
			case p != "a.md":
			case step == "rename":
				moves++
			case step == "journal" && moves == 0:
				if writes++; writes == k {
					saved = true
					saveByRename(t, e.path("personal/a.md"), "mine\n")
				}
			}
			return nil
		}
		_ = e.once()
		if !saved {
			if k == 1 {
				t.Fatal("nothing is recorded before the move: the test does not run what it names")
			}
			return
		}
		if moves != 0 {
			t.Errorf("saved at write %d: %d moves at the path", k, moves)
		}
		e.holds("personal/a.md", "mine\n")
	}
}
