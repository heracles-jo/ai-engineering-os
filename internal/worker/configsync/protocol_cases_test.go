//go:build darwin || linux

package configsync

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
)

// The record protocol of a directory level, by what somebody else does
// at the instant of an act of it (ADR-037 "한 단계의 기록 규약"), and the
// reported cases the protocol was written for, each through the entry
// point it was reported at. The cells where nobody but the Worker acts
// are in protocol_test.go.

// The instants of the removal of an empty directory: before its intent is
// written (the seam "note"), and between the intent, on the disk, and the
// removal (the seam "rmdir").
var removalInstants = []string{"note", "rmdir"}

// A file saved into a directory the Worker saw empty and is about to
// remove stays in it, at its name, whatever comes next: the directory is
// not removed, and nothing of it is moved anywhere to be looked at. (The
// removal before this one took whatever had the name into the staging
// directory first: a file saved in that instant left its path, and after
// a stop, or when the name was taken again, was found only in the kept
// directory.)
func TestAFileSavedIntoADirectoryAboutToBeRemovedStaysAtItsName(t *testing.T) {
	t.Parallel()
	const saved = "U\n"
	for _, instant := range removalInstants {
		t.Run(instant, func(t *testing.T) {
			t.Parallel()
			// run applies the removal of the only file of e; at the
			// instant the user saves the file again; the Worker dies at
			// the stop-th boundary after that (-1: it goes on). It
			// returns the boundaries passed after the save.
			run := func(stop int) (c *wayCell, after int, reached bool) {
				c = wayOne(t, map[string]string{"e/x.md": "A\n", "top.md": "t\n"}, change{Path: "e/x.md", Before: waySum("A\n"), After: absent})
				e := filepath.Join(c.dir, "e")
				var was uint64
				_ = c.apply(func(step, p string) error {
					switch {
					case !reached && step == instant && p == "e":
						reached = true
						was = dirIno(t, e)
						return os.WriteFile(filepath.Join(e, "x.md"), []byte(saved), 0o644)
					case reached:
						// At every boundary after, the directory is at
						// its name with the file in it.
						if got := dirIno(t, e); got != was || fileHoldsOrNone(c.dir, "e/x.md") != saved {
							t.Errorf("at %s %s the directory with the file saved into it is not at its name (inode %d, was %d; e/x.md %q)", step, p, got, was, fileHoldsOrNone(c.dir, "e/x.md"))
						}
						if after == stop {
							panic(crash{})
						}
						after++
					}
					return nil
				})
				return c, after, reached
			}
			_, boundaries, reached := run(-1)
			if !reached {
				t.Fatalf("the instant %q of the removal was not reached: the test does not run what it names", instant)
			}
			for stop := -1; stop < boundaries; stop++ {
				c, _, _ := run(stop)
				for range 2 {
					c.restart(nil)
				}
				if got := fileHoldsOrNone(c.dir, "e/x.md"); got != saved {
					t.Errorf("death at boundary %d after the save: e/x.md holds %q; the user saved %q there", stop, got, saved)
				}
				for _, hidden := range []string{tmpDir, asideDir} {
					if holdsAnywhere(t, filepath.Join(c.dir, hidden), saved) {
						t.Errorf("death at boundary %d after the save: the user's save is in %s", stop, hidden)
					}
				}
				if c.journal() {
					t.Errorf("death at boundary %d after the save: the journal stays", stop)
				}
			}
		})
	}
}

// The same with a program that makes the directory whenever it is
// missing (as an archiver or an editor's save does): the file put into
// the directory is in it after, each time. Before, the directory was
// taken out of its name to be looked at, the program made another at the
// name in that instant, and the directory with the file could not be put
// back.
func TestAFilePutIntoADirectoryAboutToBeRemovedIsNotTakenOutOfTheScope(t *testing.T) {
	t.Parallel()
	gone := 0
	const tries = 20
	for range tries {
		c := wayOne(t, map[string]string{"e/x.md": "A\n", "top.md": "t\n"}, change{Path: "e/x.md", Before: waySum("A\n"), After: absent})
		e := filepath.Join(c.dir, "e")
		var stop atomic.Bool
		done := make(chan struct{})
		started := false
		var put error
		_ = c.apply(func(step, p string) error {
			if step != "note" || p != "e" || started {
				return nil
			}
			started = true
			if put = os.WriteFile(filepath.Join(e, "new.md"), []byte("N\n"), 0o644); put != nil {
				return put
			}
			go func() {
				defer close(done)
				for !stop.Load() {
					_ = syscall.Mkdir(e, 0o755)
				}
			}()
			return nil
		})
		stop.Store(true)
		if !started || put != nil {
			// (The first record of the directory is the intent of its
			// removal: the directory is there then.)
			t.Fatalf("no removal of the directory was begun with the directory still there (begun %v: %v): the test does not run what it names", started, put)
		}
		<-done
		if fileHoldsOrNone(c.dir, "e/new.md") != "N\n" {
			gone++
		}
	}
	if gone > 0 {
		t.Errorf("%d of %d: the file put into the directory is not in it", gone, tries)
	}
}

// A removal the Worker did not make is not believed. In the instant of
// the removal somebody moves the directory away, or puts another in its
// place. The Worker removed nothing, and says so: the path, whose file is
// taken out, waits for the directory it knows; nothing is undone into a
// directory the Worker does not know, none is made where one was moved
// away, and nothing is concluded from what another directory holds. When
// the directory is back, the next start ends it. (Before, the record of
// the removal was written first and stayed the last word of the level:
// the undoing took the level as removed by the Worker.)
func TestARemovalTheWorkerDidNotMakeIsNotBelieved(t *testing.T) {
	t.Parallel()
	for _, instant := range removalInstants {
		for _, how := range []string{"moved away", "another directory put there", "another directory with a file at the path"} {
			t.Run(instant+"/"+how, func(t *testing.T) {
				t.Parallel()
				c := wayOne(t, map[string]string{"e/x.md": "A\n", "top.md": "t\n"}, change{Path: "e/x.md", Before: waySum("A\n"), After: absent})
				e := filepath.Join(c.dir, "e")
				var was, theirs uint64
				_ = c.apply(func(step, p string) error {
					if step == instant && p == "e" && was == 0 {
						was = dirIno(t, e)
						if how == "moved away" {
							return os.Rename(e, e+"-away")
						}
						theirs = replaceDir(t, e)
						name := "user.md"
						if how == "another directory with a file at the path" {
							name = "x.md"
						}
						return os.WriteFile(filepath.Join(e, name), []byte("u\n"), 0o644)
					}
					if step == "record" {
						return errors.New("the record could not be written")
					}
					return nil
				})
				if was == 0 {
					t.Fatalf("the instant %q of the removal was not reached: the test does not run what it names", instant)
				}
				for range 2 {
					c.restart(nil)
				}
				_, marked := c.record().Uncertain["e/x.md"]
				if !c.journal() || !marked {
					t.Errorf("the directory the Worker knows was moved away with its file taken out: journal %v, marked %v; want the path to wait", c.journal(), marked)
				}
				if c.applied {
					t.Errorf("the revision is recorded as applied")
				}
				if !holdsAnywhere(t, c.dir, "A\n") {
					t.Errorf("the content the path held before is nowhere")
				}
				if got := dirIno(t, e+"-away"); got != was {
					t.Errorf("the directory that was moved away is gone or another (inode %d, was %d)", got, was)
				}
				switch _, err := os.Lstat(e); {
				case how == "moved away" && err == nil:
					t.Errorf("a directory was made where one was moved away")
				case how != "moved away" && dirIno(t, e) != theirs:
					t.Errorf("the directory somebody put there is gone or another")
				case how != "moved away" && fileHoldsOrNone(c.dir, "e/x.md") == "A\n":
					t.Errorf("the file was put back into a directory the Worker does not know")
				}
				// Put right: the directory is back at its name.
				if err := os.RemoveAll(e); err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(e+"-away", e); err != nil {
					t.Fatal(err)
				}
				var last error
				for range 2 {
					_, last = c.restart(nil)
				}
				if c.journal() {
					t.Errorf("the directory is back, and the journal still stays: %v", last)
				}
				if got := fileHoldsOrNone(c.dir, "e/x.md"); got != "A\n" || dirIno(t, e) != was {
					t.Errorf("the directory is back, and e/x.md holds %q (the directory's inode %d, was %d); want what it held before, in it", got, dirIno(t, e), was)
				}
			})
		}
	}
}

// A directory that only stayed is not told as made by the Worker. A
// revision removes the only file of e and puts another there; a file put
// into e in the instant of its removal keeps it; the application is
// undone, and by then that file is gone again. The directory, empty, is
// the one that was there before the Worker came, and stays: the Worker
// removes, of the empty ones, only those of its own making. (Before, the
// directory that was not removed was recorded as made, and went.)
func TestADirectoryThatStayedIsNotOfTheWorkersMaking(t *testing.T) {
	t.Parallel()
	for _, instant := range removalInstants {
		t.Run(instant, func(t *testing.T) {
			t.Parallel()
			c := wayOne(t, map[string]string{"e/x.md": "A\n", "top.md": "t\n"}, change{Path: "e/x.md", Before: waySum("A\n"), After: absent})
			c.changes = append(c.changes, change{Path: "e/y.md", Before: absent, After: waySum("B\n")})
			e := filepath.Join(c.dir, "e")
			was := dirIno(t, e)
			put, taken := false, false
			err := c.apply(func(step, p string) error {
				switch {
				case step == instant && p == "e" && !put:
					put = true
					return os.WriteFile(filepath.Join(e, "u.md"), []byte("u\n"), 0o644)
				case step == "record":
					return errors.New("the record could not be written")
				case step == "undo" && p == "e/y.md" && !taken:
					taken = true
					return os.Remove(filepath.Join(e, "u.md"))
				}
				return nil
			})
			if !put || !taken {
				t.Fatalf("the instants were not reached (file put %v, taken away %v): the test does not run what it names (%v)", put, taken, err)
			}
			for range 2 {
				c.restart(nil)
			}
			if c.journal() || c.applied {
				t.Fatalf("journal %v, applied %v; want the application undone", c.journal(), c.applied)
			}
			if got := dirIno(t, e); got != was {
				t.Errorf("the directory that was there before, and that the Worker did not make, is gone or another (inode %d, was %d)", got, was)
			}
			if got := fileHoldsOrNone(c.dir, "e/x.md"); got != "A\n" {
				t.Errorf("e/x.md holds %q after the undoing; it held %q", got, "A\n")
			}
		})
	}
}

// A path that waits for its way costs one record, not one for each start
// that finds it waiting: the log does not grow while it waits.
func TestAPathThatWaitsAddsNothingToTheLogAtEachStart(t *testing.T) {
	t.Parallel()
	c := newWayCell(t, wayOps[0])
	change := wayChanges[0]
	done := false
	_ = c.apply(func(step, p string) error {
		if step != "record" || done {
			return nil
		}
		done = true
		if err := change.do(c.dir); err != nil {
			t.Fatal(err)
		}
		return errors.New("the record could not be written")
	})
	size := func() int64 {
		info, err := os.Stat(filepath.Join(c.state, logFile))
		if err != nil {
			t.Fatal(err)
		}
		return info.Size()
	}
	if !done || !c.journal() {
		t.Fatalf("no path waits (boundary reached %v, journal %v): the test does not run what it names", done, c.journal())
	}
	c.restart(nil)
	first := size()
	for n := range 5 {
		c.restart(nil)
		if got := size(); got != first {
			t.Fatalf("start %d of a path that waits: the log is %d bytes, was %d", n+2, got, first)
		}
	}
	if _, marked := c.record().Uncertain[wayPath]; !marked || !c.journal() {
		t.Errorf("the path does not wait any more (marked %v, journal %v)", marked, c.journal())
	}
	// The wait ends as ever.
	if err := change.back(c.dir); err != nil {
		t.Fatal(err)
	}
	c.restart(nil)
	if c.journal() {
		t.Errorf("the directory is back, and the journal stays")
	}
}

// The Syncer does not wait after its own interruption. A revision takes
// the only file of d/a away and puts another there: the Worker removes
// d/a and d, and makes them again. It is interrupted at a record of d
// (the n-th: of the removal, its outcome, the making, its outcome), by a
// death or by a record that cannot be written; or the flush of that
// record fails. Nobody else touches anything. The Worker started again
// applies the revision.
func TestTheSyncerDoesNotWaitAfterItsOwnInterruptionInADirectoryMadeAgain(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"death", "the record fails", "the flush of the record fails"} {
		for n := 1; n <= 4; n++ {
			t.Run(how+"/"+string(rune('0'+n)), func(t *testing.T) {
				t.Parallel()
				e, _, two := atFirstOwn(t,
					map[string]string{"d/a/x.md": "A\n", "top.md": "t\n"},
					map[string]string{"d/a/y.md": "B\n", "top.md": "t\n"})
				dir := e.recordsOf(e.personal)
				notes, hit, armed := 0, false, false
				logSyncFaults.Store(dir, func() error {
					if armed {
						armed = false
						return errors.New("the journal's log could not be flushed")
					}
					return nil
				})
				t.Cleanup(func() { logSyncFaults.Delete(dir) })
				stopped := e.stopAt(func(step, p string) error {
					if step != "note" || p != "d" || hit {
						return nil
					}
					if notes++; notes != n {
						return nil
					}
					hit = true
					switch how {
					case "death":
						panic(crash{})
					case "the record fails":
						return errors.New("short write")
					}
					armed = true
					return nil
				})
				e.syncer.fault = nil
				if !hit {
					t.Skipf("d has no %d-th record in this application", n)
				}
				if how == "death" != stopped {
					t.Fatalf("stopped %v", stopped)
				}
				e.restart()
				for range 3 {
					_ = e.once()
				}
				if e.journalLeft(e.personal) {
					t.Fatalf("nobody but the Worker touched a directory, and the scope still waits after a start and three looks: %+v", e.last(e.personal))
				}
				if l := e.onDisk(e.personal); l.RevisionID != two.ID {
					t.Errorf("the record names %s; want the second revision", l.RevisionID)
				}
				personal := e.path("personal")
				if x, y := fileHoldsOrNone(personal, "d/a/x.md"), fileHoldsOrNone(personal, "d/a/y.md"); x != "" || y != "B\n" {
					t.Errorf("d/a/x.md %q, d/a/y.md %q; want none and the revision's", x, y)
				}
				if unsure := e.unsure(e.personal); len(unsure) != 0 {
					t.Errorf("paths wait for the user: %v", unsure)
				}
			})
		}
	}
}

// A path left waiting by a command ends when its way is back. 'config
// resolve' of a path the revision holds no file at removes the file under
// a journal of its own; a directory on the way changes right after the
// removal was concluded, so the directories it emptied cannot be proven
// and the path waits. With the directory back, the Worker's next look
// ends the journal. (Before, nothing proved the way again for a journal
// of a command: it waited for ever.)
func TestAPathLeftWaitingByACommandEndsWhenItsWayIsBack(t *testing.T) {
	t.Parallel()
	for _, change := range wayChanges[:2] {
		t.Run(change.name, func(t *testing.T) {
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"d/sub/b.md": "b\n", "top.md": "t\n"})
			e.looks(2)
			personal := e.path("personal")
			e.uncertainAt(e.personal, wayPath, "mine\n")

			ctx := context.Background()
			root, unlock, err := lockState(ctx, e.stateDir)
			if err != nil {
				t.Fatal(err)
			}
			d, err := openLocked(ctx, root, "user")
			if err != nil {
				unlock()
				t.Fatal(err)
			}
			done := false
			d.t.fault = func(step, p string) error {
				if step == "held" && p == wayPath && !done {
					done = true
					if err := change.do(personal); err != nil {
						t.Fatal(err)
					}
				}
				return nil
			}
			_, rerr := d.resolve(ctx, wayPath, false, false, true)
			d.close()
			unlock()
			if !done {
				t.Fatal("the boundary was not reached: the test does not run what it names")
			}
			if !e.journalLeft(e.personal) {
				t.Fatalf("the command left no journal: nothing waits (%v)", rerr)
			}
			for range 2 {
				_ = e.once()
			}
			if !e.journalLeft(e.personal) {
				t.Fatalf("the journal ended while the directory was changed")
			}
			if err := change.back(personal); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				_ = e.once()
			}
			if e.journalLeft(e.personal) {
				t.Errorf("the directory is back, and the journal stays after two looks: %+v", e.last(e.personal))
			}
			if got := fileHoldsOrNone(personal, wayPath); got != "" {
				t.Errorf("the path holds %q; the command removed the file", got)
			}
			if _, err := os.Lstat(filepath.Join(personal, tmpDir)); err == nil {
				t.Errorf("the staging directory is left")
			}
		})
	}
}

// A journal of the build before the states of a directory's record
// (ADR-037 "한 단계의 기록 규약": a record without a state is read as that
// build wrote it), left as the pre-verification found it (B-1, FR-1,
// PRE-1): that build removed the directory, made it again, lost the
// record of the making, and had recorded the move of the new file under
// it. It waited for ever. This build concludes from the log that nothing
// of that move is under a directory the journal tells as removed and not
// as made: the other end says whether the move was made, and the journal
// ends. Nobody touches anything.
func TestAJournalOfTheBuildBeforeTheStatesDoesNotWaitUnderADirectoryItRemoved(t *testing.T) {
	t.Parallel()
	b := protoBatches[0]
	whole := newProtoCell(t, b, false, false)
	whole.run(protoFault{at: -1})
	for _, moved := range []bool{false, true} {
		name, step := "the move not made", "rename"
		if moved {
			name, step = "the move made", "after"
		}
		t.Run(name, func(t *testing.T) {
			at := -1
			for i, e := range whole.runs[0] {
				if e.step == step && e.path == "e/y.md" && at < 0 {
					at = i
				}
			}
			if at < 0 {
				t.Fatalf("no boundary %s of e/y.md: the test does not run what it names", step)
			}
			c := newProtoCell(t, b, false, false)
			if hit, _ := c.run(protoFault{at, protoDeath}); !hit {
				t.Fatal("the boundary was not reached")
			}
			// The log as the build before wrote it, with the record of
			// the making lost: no intents, no outcome "not", and the
			// removal told without a state.
			logAt := filepath.Join(c.state, logFile)
			raw, err := os.ReadFile(logAt)
			if err != nil {
				t.Fatal(err)
			}
			var out []byte
			lost, removed := 0, 0
			for _, line := range bytes.Split(bytes.TrimSuffix(raw, []byte("\n")), []byte("\n")) {
				var r record
				if err := json.Unmarshal(line, &r); err != nil {
					t.Fatal(err)
				}
				if r.Way != nil {
					switch r.Way.State {
					case dirMade:
						lost++
						continue
					case dirRemoved:
						removed++
						r.Way.State = ""
					default:
						continue
					}
					if line, err = json.Marshal(r); err != nil {
						t.Fatal(err)
					}
				}
				out = append(append(out, line...), '\n')
			}
			if lost == 0 || removed == 0 {
				t.Fatalf("the log tells of %d makings and %d removals: the test does not run what it names", lost, removed)
			}
			if err := os.WriteFile(logAt, out, 0o644); err != nil {
				t.Fatal(err)
			}
			for n := 0; c.journal() && n < 4; n++ {
				c.run(protoFault{at: -1})
			}
			if c.journal() {
				t.Fatal("nobody touched anything, and the journal stays")
			}
			files, _, _ := c.tree()
			l := c.record()
			_, marked := l.Uncertain["e/y.md"]
			t.Logf("the record names %q; the directory holds %v; marked %v", l.GitCommit, files, l.Uncertain)
			if files["e/x.md"] != "A\n" && l.GitCommit != "to" {
				t.Errorf("the revision is not applied, and e/x.md holds %q; it held %q", files["e/x.md"], "A\n")
			}
			// The file the build before moved under the directory whose
			// making it lost is not taken for the user's without a mark.
			if got, there := files["e/y.md"]; there && l.GitCommit != "to" && !marked {
				t.Errorf("the revision is not applied, e/y.md holds %q, and the path is not marked", got)
			}
		})
	}
}
