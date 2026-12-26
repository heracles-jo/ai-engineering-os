//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"testing"
)

// The directories of a batch are told to the journal a depth at a time
// (makeWays, clearWays): a revision that makes or empties many
// directories costs flushes of the log by the batch and the depth, not by
// the directory. Each directory made cost two flushes before (its making
// told, then that it was made), each removed one: on a Mac, where a flush
// empties the drive's cache, the directories of a large revision alone
// took longer than the files.
func TestTheLogIsFlushedByTheDepthNotByTheDirectory(t *testing.T) {
	t.Parallel()
	const dirs = 300 // more than one batch (stageBatch)
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.shared}
	files := map[string]string{"top.md": "t\n"}
	for i := range dirs {
		files[fmt.Sprintf("x/%03d/f.md", i)] = fmt.Sprintf("%d\n", i)
	}
	flushes := 0
	e.syncer.flushed = func() { flushes++ }
	e.plane.publish(e.shared, files)
	e.mustOnce()
	e.holds("shared/x/000/f.md", "0\n")
	e.holds(fmt.Sprintf("shared/x/%03d/f.md", dirs-1), fmt.Sprintf("%d\n", dirs-1))
	// Two batches; in each, two flushes for a depth with a directory to
	// make, one for the moves recorded, and the ending.
	made := flushes
	if made == 0 || made > 24 {
		t.Errorf("the log was flushed %d times to make %d directories; want a number that does not grow with the directories (24 at most)", made, dirs+1)
	}
	flushes = 0
	e.plane.publish(e.shared, map[string]string{"top.md": "t\n"})
	e.mustOnce()
	if got := fileHoldsOrNone(e.path("shared"), "x/000/f.md"); got != "" {
		t.Fatalf("the file is left: %q", got)
	}
	if left := everything(t, e.path("shared")); len(left) != 2 {
		t.Errorf("the directories emptied are left: %d entries, want the file at the top and the directory itself", len(left))
	}
	if flushes == 0 || flushes > 24 {
		t.Errorf("the log was flushed %d times to remove %d directories; want a number that does not grow with the directories (24 at most)", flushes, dirs+1)
	}
	t.Logf("flushes of the log: %d to make %d directories, %d to remove them", made, dirs+1, flushes)
}

// Several levels with an intent that has no outcome, as a stop between
// the acts of one depth leaves them (or a stop of the machine that lost
// the outcomes written and not flushed): each is concluded where it is
// gone through, from what it holds itself, whatever is concluded of the
// others and in whatever order; and one record is written for each.
//
// The levels: a and b were about to be made, c and d about to be removed
// (the directories 1:30 and 1:40). The disk: every combination of the
// act made and not made.
func TestSeveralIntentsWithoutAnOutcomeAreConcludedEachFromItsOwnLevel(t *testing.T) {
	t.Parallel()
	const idC, idD = "1:30", "1:40"
	intents := []dirEvent{
		{Path: "a", State: dirMaking},
		{Path: "b", State: dirMaking},
		{Path: "c", ID: idC, Born: lvBorn(idC), State: dirRemoving},
		{Path: "d", ID: idD, Born: lvBorn(idD), State: dirRemoving},
	}
	// What the level holds when the act was made, and when it was not.
	acted := map[string]string{"a": "1:51", "b": "1:52", "c": "", "d": ""}
	not := map[string]string{"a": "", "b": "", "c": idC, "d": idD}
	orders := [][]string{{"a", "b", "c", "d"}, {"d", "c", "b", "a"}, {"b", "d", "a", "c"}, {"c", "a", "d", "b"}}
	for mask := range 16 {
		for _, order := range orders {
			log := &memLog{}
			p := &placer{j: &journal{Dirs: append([]dirEvent{}, intents...)}, log: log, last: map[string]string{}}
			where := fmt.Sprintf("acts made %04b, concluded in the order %v", mask, order)
			for n, level := range order {
				k := map[string]int{"a": 0, "b": 1, "c": 2, "d": 3}[level]
				disk := not[level]
				if mask&(1<<k) != 0 {
					disk = acted[level]
				}
				err := p.level(nil, 0, level, disk, lvBorn(disk), disk != "", false)
				// The look that judges a change takes the level as it is.
				if (disk == "") != errors.Is(err, fs.ErrNotExist) || (disk != "" && err != nil) {
					t.Errorf("%s: %s holds %q, and the level is concluded %v", where, level, disk, err)
				}
				if len(log.recs) != n+1 || log.recs[n].Way == nil || log.recs[n].Way.Path != level {
					t.Fatalf("%s: after %s, %d records; want one for each level concluded, the last of %s", where, level, len(log.recs), level)
				}
				// A making that told no identity is concluded not made,
				// whatever the name holds (the directory is not known to
				// be the Worker's); a removal by whether its directory
				// still has the name, and one that was not made is on
				// the disk before the conclusion is returned.
				want, durable := dirNot, false
				switch {
				case level == "c" || level == "d":
					if disk == "" {
						want = dirRemoved
					} else {
						durable = true
					}
				}
				if got := log.recs[n].Way.State; got != want {
					t.Errorf("%s: %s holds %q, and the record written is %q; want %q", where, level, disk, got, want)
				}
				if durable != (log.flushed == n+1) {
					t.Errorf("%s: the record of %s on the disk before the conclusion: %v; want %v", where, level, log.flushed == n+1, durable)
				}
				// The others still wait for their own level.
				for _, other := range order[n+1:] {
					if p.wayOf(other).pending == nil {
						t.Errorf("%s: concluding %s concluded %s", where, level, other)
					}
				}
			}
			for _, level := range order {
				if p.wayOf(level).pending != nil {
					t.Errorf("%s: %s is left without an outcome", where, level)
				}
			}
		}
	}
}

// An intent this run told for a batch and has not acted on yet is not
// concluded by its own act going through the level (clearWays): the
// removal is what concludes it.
func TestAnIntentOfTheBatchIsNotConcludedByItsOwnAct(t *testing.T) {
	t.Parallel()
	log := &memLog{}
	p := &placer{j: &journal{Dirs: []dirEvent{{Path: "c", ID: "1:30", Born: lvBorn("1:30"), State: dirRemoving}}}, log: log, last: map[string]string{}}
	p.acting = map[string]bool{"c": true}
	if err := p.level(nil, 0, "c", "1:30", lvBorn("1:30"), true, false); err != nil || len(log.recs) != 0 || p.wayOf("c").pending == nil {
		t.Fatalf("the level of an intent the run acts on now: %v, %d records, pending %v", err, len(log.recs), p.wayOf("c").pending)
	}
	p.acting = nil
	if err := p.level(nil, 0, "c", "1:30", lvBorn("1:30"), true, false); err != nil || len(log.recs) != 1 || log.recs[0].Way.State != dirNot {
		t.Fatalf("the same intent, found by a later operation: %v, %d records", err, len(log.recs))
	}
}

// The records that the directories of a depth were made are flushed
// before the Worker goes on to anything else: a stop of the machine at
// the first act after the makings (and at every later boundary) leaves no
// directory behind, empty, that the journal does not know for the
// Worker's. Without that flush the records wait for the next one, and a
// stop while the files of the batch are prepared leaves every directory
// of the batch's last depth.
func TestAStopAfterTheMakingsAreRecordedLeavesNoDirectory(t *testing.T) {
	t.Parallel()
	for _, b := range protoBatches {
		if b.name != "three directories made, one of them nested" && b.name != "two files into a new directory" && b.name != "two directories emptied and two made" {
			continue
		}
		t.Run(b.name, func(t *testing.T) {
			t.Parallel()
			whole := newProtoCell(t, b, false, false)
			whole.run(protoFault{at: -1})
			events := whole.runs[0]
			last := -1
			for at, e := range events {
				if e.step == "mkdir" {
					last = at
				}
			}
			if last < 0 {
				t.Fatalf("no directory was made: %v", events)
			}
			// The first act after the makings and their records.
			after := last + 1
			for after < len(events) && (events[after].step == "note" || events[after].step == "flush") {
				after++
			}
			if after == len(events) {
				t.Fatalf("nothing follows the makings: %v", events)
			}
			for at := after; at < len(events); at++ {
				c := newProtoCell(t, b, false, false)
				where := fmt.Sprintf("the machine stops at boundary %d (%s)", at, events[at])
				if hit, _ := c.run(protoFault{at, protoStop}); !hit {
					t.Fatalf("%s: the boundary was not reached", where)
				}
				c.quiet(where)
				if _, empty, _ := c.tree(); len(empty) != 0 {
					t.Errorf("%s: directories are left empty: %v", where, empty)
				}
			}
		})
	}
}

// A directory is removed only if it is still the one that was looked at
// when its removal was told (clearWays looks at the levels of a depth,
// tells the removals, and then removes). Somebody removes the emptied
// directory in between and makes another of the same name: that one is
// theirs, and it stays. Two things keep it: the way to the level is
// proven again before the removal (the directory there is not the one the
// application saw, and the application is refused), and the removal is
// of the identity that was told. The first alone holds in this test:
// without the second the test passes as well.
func TestADirectoryMadeAnewBetweenTheLookAndTheRemovalStays(t *testing.T) {
	t.Parallel()
	e, other := twoPCs(t, map[string]string{"e/x.md": "x\n", "f/y.md": "y\n", "top.md": "t\n"})
	other.remove("personal/e/x.md")
	other.remove("personal/f/y.md")
	other.looks(2)
	at, fresh := e.path("personal/e"), e.path("personal/fresh")
	swapped, id := false, ""
	e.syncer.fault = func(step, path string) error {
		if step != "note" || path != "e" || swapped {
			return nil
		}
		// The removal of e is being told: it was looked at, and found
		// empty. The new directory exists before the old one goes, so
		// that it is another object whatever the file system does with
		// the numbers of removed ones.
		swapped = true
		if err := os.Mkdir(fresh, 0o755); err != nil {
			t.Error(err)
		}
		id = trueID(t, fresh)
		if err := os.Remove(at); err != nil {
			t.Errorf("the directory was not empty when its removal was told: %v", err)
		}
		if err := os.Rename(fresh, at); err != nil {
			t.Error(err)
		}
		return nil
	}
	_ = e.once()
	if !swapped {
		t.Fatal("the removal of the directory was not told: the test does not run what it names")
	}
	if info, err := os.Lstat(at); err != nil || !info.IsDir() || trueID(t, at) != id {
		t.Fatalf("the directory somebody made while the removal was told: %v; want it there, as made", err)
	}
	var said Report
	for _, r := range e.plane.reports {
		if r.ScopeID == e.personal.ID {
			said = r
		}
	}
	// The application is refused and undone as far as it can be: the
	// file it had taken out of the directory that is gone waits for the
	// user, kept.
	if _, marked := e.ledger(e.personal).Uncertain["e/x.md"]; !said.Failed || !marked {
		t.Errorf("the scope is reported %+v, e/x.md marked: %v; want the application refused and the path waiting", said, marked)
	}
}

// A making that fails stops the application there, as it did when each
// path made its own directories: the directory is not made by a second
// try of the same application, and nothing of the batch is placed. The
// application is undone and tried again at its time.
func TestAMakingThatFailsStopsTheBatch(t *testing.T) {
	t.Parallel()
	e, other := twoPCs(t, map[string]string{"top.md": "t\n"})
	other.write("personal/m/a.md", "a\n")
	other.write("personal/n/b.md", "b\n")
	other.looks(2)
	tries := map[string]int{}
	e.syncer.fault = func(step, path string) error {
		if step != "mkdir" {
			return nil
		}
		tries[path]++
		if path == "m" && tries[path] == 1 {
			return errors.New("the disk said no")
		}
		return nil
	}
	_ = e.once()
	if tries["m"] != 1 {
		t.Fatalf("the making of m was come to %d times by one application; want once, and the application stopped (the makings: %v)", tries["m"], tries)
	}
	var said Report
	for _, r := range e.plane.reports {
		if r.ScopeID == e.personal.ID {
			said = r
		}
	}
	if !said.Failed {
		t.Errorf("the scope is reported %+v; want the application failed", said)
	}
	e.wantFiles(map[string]string{"personal/top.md": "t\n"})
	for _, d := range []string{"personal/m", "personal/n"} {
		if _, err := os.Lstat(e.path(d)); !os.IsNotExist(err) {
			t.Errorf("%s after the application that failed: %v; want nothing there", d, err)
		}
	}
}
