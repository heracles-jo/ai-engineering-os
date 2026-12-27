//go:build darwin || linux

package configsync

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// The taking-out of a path's file: a rename that replaces nothing, to a
// name of the staging directory that nothing has (placer.takeAway). Only
// the file it took out says, after a stop, that it was made.
//
// Boundary 2 (ADR-037, "제안: 소유자가 정할 경계 셋"; proposed, it waits for the
// owner): a directory put at the path in the instant between the Worker's
// last look and that move is moved with it. It comes back, or it is kept,
// whole, and the path is marked.

// putDirAt puts a directory at the path at, for the file there if there is
// one; with content, one file child.md. It returns its inode number.
func putDirAt(t *testing.T, at, content string) uint64 {
	t.Helper()
	_ = os.Remove(at)
	if err := os.Mkdir(at, 0o755); err != nil {
		t.Fatal(err)
	}
	if content != "" {
		if err := os.WriteFile(filepath.Join(at, "child.md"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dirIno(t, at)
}

// theDir is where the directory of the inode number ino is under
// personal/, "" where it is nowhere or its child does not hold content.
func (e *env) theDir(ino uint64, content string) string {
	e.t.Helper()
	at := ""
	_ = filepath.WalkDir(e.path("personal"), func(p string, d os.DirEntry, err error) error {
		if err != nil || !d.IsDir() || dirIno(e.t, p) != ino {
			return nil
		}
		if content != "" && fileHoldsOrNone(p, "child.md") != content {
			return nil
		}
		at, _ = filepath.Rel(e.path("personal"), p)
		return filepath.SkipAll
	})
	return at
}

// backOrKept says that the directory is at the path at or in the kept
// directory, whole, that the path is marked, that nothing of it was
// published, and that no staging directory is left.
func (e *env) backOrKept(when, at string, ino uint64, content string) {
	e.t.Helper()
	where := e.theDir(ino, content)
	if where != at && filepath.Dir(filepath.Dir(where)) != asideDir {
		e.t.Errorf("%s: the user's directory is at %q, neither at its path nor kept: %v", when, where, everything(e.t, e.path("personal")))
	}
	if u := e.unsure(e.personal); len(u) != 1 || u[0] != at {
		e.t.Errorf("%s: marked %v, want %s: something the Worker had not read came out of it", when, u, at)
	}
	e.nonePublishedUnder(at)
	if _, err := os.Lstat(e.path("personal/" + tmpDir)); err == nil {
		e.t.Errorf("%s: the staging directory is left: %v", when, everything(e.t, e.path("personal/"+tmpDir)))
	}
}

// A directory somebody puts at the path of a file the Worker is about to
// take out: at every boundary of the removal, with a stop of the Worker at
// every boundary after the instant. Put there before the Worker's last look
// at the path, or after the move, it is never moved and nothing is marked.
// In the instant between the two it comes back or is kept, and the path is
// marked. In every one it is the directory it was, with what is in it.
func TestR10ADirectoryAtThePathOfAFileToBeTakenOutIsNeverLost(t *testing.T) {
	t.Parallel()
	const users = "the user's\n"
	before, after := map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"b.md": "b1\n"}
	// The boundaries of the removal nobody disturbs, and whether each finds
	// another disk than the one before (onDisk).
	var trace []string
	var other []bool
	{
		last := ""
		e, _, _ := atFirstOwn(t, before, after)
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
	run := func(t *testing.T, at, stop int, content string) {
		t.Parallel()
		e, _, _ := atFirstOwn(t, before, after)
		dir := e.path("personal/a.md")
		var ino uint64
		n, since, last, was := 0, 0, "", ""
		// whole says the directory is there with what is in it; unless it
		// was put there in the instant, at its path.
		whole := func(when string) {
			t.Helper()
			if where := e.theDir(ino, content); where == "" || at != instant && where != "a.md" {
				t.Errorf("%s: the user's directory is at %q: %v", when, where, everything(t, e.path("personal")))
			}
		}
		stopped := e.stopAt(func(step, p string) error {
			switch {
			case ino == 0 && n == at:
				ino = putDirAt(t, dir, content)
			case ino != 0:
				whole(step + " " + p)
				if stop >= 0 && since <= stop {
					was, last = last, onDisk(t, nil, e.path("personal"), filepath.Join(e.stateDir, ledgerDir))
				}
				if since == stop {
					panic(crash{})
				}
				since++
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
		whole("when the look ended")
		e.someLooks(4)
		whole("after four looks")
		e.holds("personal/b.md", "b1\n")
		switch {
		case at > instant:
			return
		case at == instant:
			e.backOrKept("after four looks", "a.md", ino, content)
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
		// The user takes the directory away: the removal is applied, as it
		// would have been.
		if err := os.Rename(dir, filepath.Join(t.TempDir(), "elsewhere")); err != nil {
			t.Fatal(err)
		}
		e.someLooks(6)
		if _, err := os.Lstat(dir); err == nil {
			t.Errorf("something is at the path after the user took the directory away: %v", everything(t, e.path("personal")))
		}
		if l := e.ledger(e.personal); l.Files["a.md"] != "" && len(e.plane.published) == 0 {
			t.Errorf("the record still has the file, and nothing was published: the removal was not tried again (%+v)", l.Files)
		}
	}
	for at := range trace {
		if at > instant && !other[at] {
			// Nothing changed since the boundary before, and the move is
			// made.
			continue
		}
		t.Run(fmt.Sprintf("at %d %s", at, trace[at]), func(t *testing.T) { run(t, at, -1, users) })
	}
	for stop := range len(trace) - instant {
		t.Run(fmt.Sprintf("in the instant, stop %d", stop), func(t *testing.T) { run(t, instant, stop, users) })
	}
	for stop := -1; stop < 1; stop++ {
		t.Run(fmt.Sprintf("in the instant, empty, stop %d", stop), func(t *testing.T) { run(t, instant, stop, "") })
	}
}

// A stop around the move of a removal, and what the user did at the path
// while the Worker was down. What came out says that the move was made; a
// file at the path, that nothing of it is to be done. Nothing at either is
// what nobody can tell: the user's own removal of the file is marked then,
// not published, until they resolve it (ADR-037, the price of the rename to
// a free name), and what they resolve is published.
func TestR10AStopAroundTheMoveOfARemoval(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name   string
		held   string // what a.md holds, and the revision removes
		at     string // the boundary the Worker dies at
		down   func(e *env)
		want   string // what a.md holds in the end ("": nothing)
		marked bool
	}{
		{"a stop before the move", "A\n", "rename", func(*env) {}, "", false},
		{"a stop before the move, and the user removes the file", "A\n", "rename", func(e *env) { e.remove("personal/a.md") }, "", true},
		{"a stop before the move, and the user saves the file by a rename", "A\n", "rename", func(e *env) {
			saveByRename(e.t, e.path("personal/a.md"), "mine\n")
		}, "mine\n", false},
		{"a stop right after the move", "A\n", justMoved, func(*env) {}, "", false},
		{"a stop right after the move of an empty file", "", justMoved, func(*env) {}, "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, map[string]string{"a.md": c.held, "b.md": "b1\n"}, map[string]string{"b.md": "b1\n"})
			if !e.crashAt(c.at, "a.md") {
				t.Fatal("the Worker did not die at the boundary: the test does not run what it names")
			}
			c.down(e)
			e.restart()
			e.someLooks(8)
			if got, err := os.ReadFile(e.path("personal/a.md")); (err == nil) != (c.want != "") || string(got) != c.want {
				t.Errorf("a.md holds %q (%v); want %q", got, err, c.want)
			}
			if u := e.unsure(e.personal); (len(u) != 0) != c.marked {
				t.Errorf("marked %v, want %v", u, c.marked)
			}
			if got := e.keptOf("personal"); len(got) != 0 {
				t.Errorf("the kept directory holds %+v", got)
			}
			if _, err := os.Lstat(e.path("personal/" + tmpDir)); err == nil {
				t.Errorf("the staging directory is left: %v", everything(t, e.path("personal/"+tmpDir)))
			}
			if !c.marked {
				return
			}
			e.nothingPublished()
			if err := Resolve(t.Context(), e.stateDir, "a.md", true); err != nil {
				t.Fatal(err)
			}
			e.someLooks(6)
			if u := e.unsure(e.personal); len(u) != 0 || e.journalLeft(e.personal) {
				t.Errorf("after the resolution: marked %v, journal left %v", u, e.journalLeft(e.personal))
			}
			if _, err := os.Lstat(e.path("personal/a.md")); err == nil {
				t.Error("after the resolution the file is at the path again")
			}
			e.holds("personal/b.md", "b1\n")
		})
	}
}

// The Worker takes a file out and the machine stops, with the end of the
// log lost, or with all of it; the name the file was moved to is then
// emptied, or holds something else, or the file with another time. None of it reads as a removal by the user: nothing is
// published without b.md, and what was taken out is under the scope's
// directory (Codex R10-H1. The Worker makes no file of its own at that name
// any more: put back there, that file read as the evidence that the move
// had not been made).
func TestR12NothingInTheStagingDirectoryMakesTheWorkersRemovalTheUsers(t *testing.T) {
	t.Parallel()
	names := []string{"emptied", "a file", "an empty file", "a directory", "itself, with another time of making"}
	for n, what := range append(names, names...) {
		whole, name := n >= len(names), what
		if whole {
			name += ", the log whole"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			three := map[string]string{"a.md": "A\n", "b.md": "B\n", "c.md": "C\n"}
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.apart()
			e.plane.publish(e.personal, three)
			e.looks(2)
			e.plane.publish(e.personal, map[string]string{"c.md": "C\n"})
			staging := e.path("personal/" + tmpDir)
			lose := e.flushedLog(e.personal)
			if !e.stopAt(func(step, p string) error {
				if step == justMoved && p == "b.md" {
					panic(crash{})
				}
				return nil
			}) {
				t.Fatal("the Worker did not stop after its move of b.md: the test does not run what it names")
			}
			if !whole && lose() == 0 {
				t.Fatal("the log was all on the disk: the test does not run what it names")
			}
			names, _ := filepath.Glob(filepath.Join(staging, "held-1-*"))
			if len(names) != 1 || fileHolds(t, names[0]) != "B\n" {
				t.Fatalf("what was taken out of b.md is not at one name: %v", names)
			}
			if err := os.Rename(names[0], filepath.Join(staging, "other")); err != nil {
				t.Fatal(err)
			}
			var err error
			switch what {
			case "a file":
				err = os.WriteFile(names[0], []byte("somebody's\n"), 0o644)
			case "an empty file":
				err = os.WriteFile(names[0], nil, 0o644)
			case "a directory":
				err = os.Mkdir(names[0], 0o755)
			case "itself, with another time of making":
				err = os.Rename(filepath.Join(staging, "other"), names[0])
				e.madeAt("personal", names[0], bornText(1, 5))
			}
			if err != nil {
				t.Fatal(err)
			}
			e.plane.publish(e.personal, three)
			sent := len(e.plane.published)
			e.restart()
			e.someLooks(5)
			for i := sent; i < len(e.plane.published); i++ {
				if _, there := e.plane.sentFiles(t, i)["b.md"]; !there {
					t.Errorf("publication %d removes b.md, which the Worker took away", i)
				}
			}
			if u := e.unsure(e.personal); len(u) != 1 || u[0] != "b.md" {
				t.Errorf("marked %v, want b.md", u)
			}
			if got := holdsUnder(t, e.path("personal"), "B\n"); len(got) == 0 {
				t.Errorf("what was taken out of b.md is gone: %v", everything(t, e.path("personal")))
			}
		})
	}
}

// Something is at the name the Worker chose: the move replaces nothing. The
// Worker takes the file to another name, which is on the disk's record
// before the move is made: a stop of the machine right after it, which loses
// what the log held and was not flushed, finds what was taken out (Claude
// L13-1: nothing failed where that record was not flushed).
// What somebody put at the first name stays, whole, and is no save.
func TestR10NothingAtTheNameIsReplaced(t *testing.T) {
	t.Parallel()
	const foreign = "somebody's\n"
	for _, how := range []string{"a file", "a file, and a stop after the move", "a directory with a file"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"b.md": "b1\n"})
			hit := false
			lose := e.flushedLog(e.personal)
			stopped := e.stopAt(func(step, p string) error {
				if step == justMoved && p == "a.md" && how == "a file, and a stop after the move" {
					panic(crash{})
				}
				if step != "rename" || p != "a.md" || hit {
					return nil
				}
				hit = true
				name := e.path("personal/" + tmpDir + "/held-0-1")
				if how != "a directory with a file" {
					if err := os.WriteFile(name, []byte(foreign), 0o644); err != nil {
						t.Fatal(err)
					}
					return nil
				}
				putDirAt(t, name, foreign)
				return nil
			})
			if !hit || stopped != (how == "a file, and a stop after the move") {
				t.Fatalf("something put at the name %v, stopped %v: the test does not run what it names", hit, stopped)
			}
			if stopped {
				lose()
				e.restart()
				e.mustOnce()
			}
			if _, err := os.Lstat(e.path("personal/a.md")); err == nil || e.journalLeft(e.personal) {
				t.Errorf("the run that met it did not make the removal at another name (journal left %v)", e.journalLeft(e.personal))
			}
			e.syncer.fault = nil
			e.someLooks(4)
			if got := holdsUnder(t, e.path("personal"), foreign); len(got) != 1 {
				t.Errorf("what somebody put at the name is not under the directory once: %v", everything(t, e.path("personal")))
			}
			if u := e.unsure(e.personal); len(u) != 0 {
				t.Errorf("marked %v", u)
			}
		})
	}
}

// secondMove is the seam of an application of a new a.md that is undone
// (its record fails once): at is called right before the undoing's move of
// a.md, the second at the path.
func secondMove(at func(), then func(step, p string)) func(step, p string) error {
	moves, failed := 0, false
	return func(step, p string) error {
		switch {
		case step == "record" && !failed:
			failed = true
			return fmt.Errorf("the disk said no")
		case step == "rename" && p == "a.md" && moves < 2:
			if moves++; moves == 2 {
				at()
				return nil
			}
		}
		if moves == 2 {
			then(step, p)
		}
		return nil
	}
}

// So it is for the Worker's own new file, taken out of its path again by an
// undoing (withdraw): a directory put at the path in the instant before that
// move comes back or is kept, whole, and the path is marked; also after a
// stop at any boundary that follows.
func TestR10ADirectoryAtThePathOfAFileTheWorkerTakesBackIsNeverLost(t *testing.T) {
	t.Parallel()
	for _, content := range []string{"the user's\n", ""} {
		t.Run(fmt.Sprintf("content=%q", content), func(t *testing.T) {
			t.Parallel()
			run := func(stop int) (after int) {
				e, _, _ := atFirstOwn(t, map[string]string{"b.md": "b1\n"}, map[string]string{"a.md": "A\n", "b.md": "b2\n"})
				var ino uint64
				stopped := e.stopAt(secondMove(func() { ino = putDirAt(t, e.path("personal/a.md"), content) }, func(step, p string) {
					if e.theDir(ino, content) == "" {
						t.Errorf("stop %d, %s %s: the user's directory is not there: %v", stop, step, p, everything(t, e.path("personal")))
					}
					if after == stop {
						panic(crash{})
					}
					after++
				}))
				if ino == 0 || stopped != (stop >= 0) {
					t.Fatalf("stop %d: substituted %v, stopped %v: the test does not run what it names", stop, ino != 0, stopped)
				}
				if stopped {
					e.restart()
				}
				e.syncer.fault = nil
				e.someLooks(3)
				e.backOrKept(fmt.Sprintf("stop %d, after three looks", stop), "a.md", ino, content)
				return after
			}
			n := run(-1)
			if content == "" {
				n = min(n, 1)
			}
			for stop := range n {
				run(stop)
			}
		})
	}
}

// A stop right before the undoing's move of the Worker's new file. The path
// is as it was before the revision in the end, whether the file is there
// still or the user removed it: nothing is marked, nothing published.
func TestR10AStopBeforeANewFileIsTakenBack(t *testing.T) {
	t.Parallel()
	for _, removed := range []bool{false, true} {
		t.Run(fmt.Sprintf("the path's removed by the user %v", removed), func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, map[string]string{"b.md": "b1\n"}, map[string]string{"a.md": "A\n", "b.md": "b2\n"})
			if !e.stopAt(secondMove(func() { panic(crash{}) }, func(string, string) {})) {
				t.Fatal("the Worker did not stop: the test does not run what it names")
			}
			e.holds("personal/a.md", "A\n")
			if removed {
				e.remove("personal/a.md")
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
			e.nothingPublished()
		})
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
