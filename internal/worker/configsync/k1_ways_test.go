package configsync

import (
	"errors"
	"fmt"
	"io/fs"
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
		{Path: "c", ID: idC, State: dirRemoving},
		{Path: "d", ID: idD, State: dirRemoving},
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
				err := p.level(nil, 0, level, disk, disk != "", false)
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
	p := &placer{j: &journal{Dirs: []dirEvent{{Path: "c", ID: "1:30", State: dirRemoving}}}, log: log, last: map[string]string{}}
	p.acting = map[string]bool{"c": true}
	if err := p.level(nil, 0, "c", "1:30", true, false); err != nil || len(log.recs) != 0 || p.wayOf("c").pending == nil {
		t.Fatalf("the level of an intent the run acts on now: %v, %d records, pending %v", err, len(log.recs), p.wayOf("c").pending)
	}
	p.acting = nil
	if err := p.level(nil, 0, "c", "1:30", true, false); err != nil || len(log.recs) != 1 || log.recs[0].Way.State != dirNot {
		t.Fatalf("the same intent, found by a later operation: %v, %d records", err, len(log.recs))
	}
}
