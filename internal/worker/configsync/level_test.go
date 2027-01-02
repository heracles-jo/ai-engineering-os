package configsync

import (
	"errors"
	"io/fs"
	"testing"
)

// The record protocol of one directory level (ADR-037 "한 단계의 기록
// 규약"): the table of what is concluded from every pair of what the
// journal tells of a level and what the level holds, as the ADR has it.
// The test is the table: each row is a state of the log, each column a
// state of the disk, each cell the conclusion for a move of the
// application and for an undoing, and the record the conclusion writes.
// (A level that holds a link or a file is not asked here: tree.dirAt
// concludes it not proven before any record is read; the cells of
// TestTheWayInvariants hold that.)

// memLog is a log in memory: what was added, and how much of it a flush
// reached.
type memLog struct {
	recs    []record
	flushed int
}

func (m *memLog) add(r record) error { m.recs = append(m.recs, r); return nil }
func (m *memLog) sync() error        { m.flushed = len(m.recs); return nil }

// What a cell concludes.
const (
	lvProven   = "proven"
	lvMissing  = "missing: the Worker may make it"
	lvUnproven = "not proven"
	// lvBackOnly: proven for an undoing, not proven for a move of the
	// application.
	lvBackOnly = "an undoing goes in, a move of the application does not"
)

// The directories of the table, by identity: the one the step looked at,
// one the Worker made, another one.
const (
	lvW = "1:10"
	lvZ = "1:20"
	lvU = "1:77"
)

// lvDisks are the columns: nothing at the level, the directory the step
// looked at, the one the Worker made, another.
var lvDisks = [4]string{"", lvW, lvZ, lvU}

// lvCell is one cell: the conclusion, the state of the record the
// conclusion writes ("" none), and whether that record is on the disk
// before the conclusion is returned.
type lvCell struct {
	want    string
	note    string
	durable bool
}

type lvCells [4]lvCell

// lvKnown: the step knows the directory id at the level.
func lvKnown(id string) lvCells {
	var out lvCells
	for k, d := range lvDisks {
		out[k].want = lvUnproven
		if d == id {
			out[k].want = lvProven
		}
	}
	return out
}

// lvGone: the step knows the level gone. lvAsIs: every level is taken as
// it is.
var (
	lvGone = lvCells{{want: lvMissing}, {want: lvBackOnly}, {want: lvBackOnly}, {want: lvBackOnly}}
	lvAsIs = lvCells{{want: lvMissing}, {want: lvProven}, {want: lvProven}, {want: lvProven}}
)

// settled returns cells where the column of the directory id concludes
// that it has the name (want, with the record there, on the disk), and
// every other column writes the record other, not flushed.
func (cells lvCells) settled(id, want, there, other string) lvCells {
	for k, d := range lvDisks {
		if d == id {
			cells[k] = lvCell{want: want, note: there, durable: true}
		} else {
			cells[k].note = other
		}
	}
	return cells
}

// notMade returns cells where every column writes that what was intended
// was not made, not flushed.
func (cells lvCells) notMade() lvCells {
	for k := range cells {
		cells[k].note = dirNot
	}
	return cells
}

// lvBorn is when the directory id of the table was made: each at its own
// time.
func lvBorn(id string) string {
	if id == "" {
		return ""
	}
	return "1." + id
}

func lvRec(state, id string) dirEvent {
	return dirEvent{Path: "d", ID: id, Born: lvBorn(id), State: state}
}

func lvLog(parts ...[]dirEvent) []dirEvent {
	var out []dirEvent
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func TestWhatTheJournalAndTheDiskSayOfALevel(t *testing.T) {
	t.Parallel()
	removedW := []dirEvent{lvRec(dirRemoving, lvW), lvRec(dirRemoved, lvW)}
	madeZ := lvLog(removedW, []dirEvent{lvRec(dirMaking, lvZ), lvRec(dirMade, lvZ)})
	for _, row := range []struct {
		name string
		// ways is what the step looked at (nil: the look that judges a
		// change, or a step of a journal without the directories).
		ways  []string
		dirs  []dirEvent
		cells lvCells
	}{
		// Row 1: no fact about the directory the step looked at.
		{"1: looked at, nothing told", []string{lvW}, nil, lvKnown(lvW)},
		{"1: a removal that was not made", []string{lvW}, []dirEvent{lvRec(dirRemoving, lvW), lvRec(dirNot, lvW)}, lvKnown(lvW)},
		{"1: what the Worker did to another directory there says nothing", []string{lvW}, []dirEvent{lvRec(dirRemoving, lvU), lvRec(dirRemoved, lvU)}, lvKnown(lvW)},
		{"1: a directory the Worker made where it did not remove the step's", []string{lvW}, []dirEvent{lvRec(dirMaking, lvZ), lvRec(dirMade, lvZ)}, lvKnown(lvW)},
		{"1: a record of another level", []string{lvW}, []dirEvent{{Path: "d/sub", ID: lvW, State: dirRemoving}, {Path: "d/sub", ID: lvW, State: dirRemoved}}, lvKnown(lvW)},
		// Row 2: the Worker made the directory the step knows.
		{"2: removed and made again", []string{lvW}, madeZ, lvKnown(lvZ)},
		{"2: made, then looked at", []string{lvZ}, []dirEvent{lvRec(dirMaking, lvZ), lvRec(dirMade, lvZ)}, lvKnown(lvZ)},
		{"2: removed and made again, as the builds before the states told it", []string{lvW}, []dirEvent{{Path: "d", ID: lvW, Born: lvBorn(lvW)}, {Path: "d", ID: lvZ, Born: lvBorn(lvZ), Made: true}}, lvKnown(lvZ)},
		// Row 3: the Worker removed the directory the step knows.
		{"3: removed", []string{lvW}, removedW, lvGone},
		{"3: removed, as the builds before the states told it", []string{lvW}, []dirEvent{{Path: "d", ID: lvW, Born: lvBorn(lvW)}}, lvGone},
		{"3: removed, and a making that was not made", []string{lvW}, lvLog(removedW, []dirEvent{lvRec(dirMaking, lvZ), lvRec(dirNot, lvZ)}), lvGone},
		{"3: made and removed again", []string{lvW}, lvLog(madeZ, []dirEvent{lvRec(dirRemoving, lvZ), lvRec(dirRemoved, lvZ)}), lvGone},
		// Row 4: a making without its outcome. Nothing at the name is
		// evidence of it: it is not taken for the Worker's.
		{"4: a making without its outcome", []string{lvW}, lvLog(removedW, []dirEvent{lvRec(dirMaking, "")}), lvGone.notMade()},
		{"4: a making without its outcome, at the first look", nil, []dirEvent{lvRec(dirMaking, "")}, lvAsIs.notMade()},
		// Row 5: a removal without its outcome.
		{"5: a removal without its outcome", []string{lvW}, []dirEvent{lvRec(dirRemoving, lvW)},
			lvGone.settled(lvW, lvProven, dirNot, dirRemoved)},
		{"5: a removal of the directory the Worker made, without its outcome", []string{lvW}, lvLog(madeZ, []dirEvent{lvRec(dirRemoving, lvZ)}),
			lvGone.settled(lvZ, lvProven, dirNot, dirRemoved)},
		// Row 6: the look that judges a change.
		{"6: the first look", nil, nil, lvAsIs},
		{"6: the first look, whatever the Worker did there before", nil, removedW, lvAsIs},
	} {
		for k, disk := range lvDisks {
			for _, back := range []bool{false, true} {
				log := &memLog{}
				p := &placer{j: &journal{Dirs: append([]dirEvent{}, row.dirs...)}, log: log, last: map[string]string{}}
				var st *step
				if row.ways != nil {
					st = &step{Ways: row.ways}
					for _, id := range row.ways {
						st.WaysBorn = append(st.WaysBorn, lvBorn(id))
					}
				}
				c := row.cells[k]
				want := c.want
				if want == lvBackOnly {
					want = map[bool]string{false: lvUnproven, true: lvProven}[back]
				}
				where := row.name + " / " + map[string]string{"": "nothing there", lvW: "the directory looked at", lvZ: "the directory the Worker made", lvU: "another directory"}[disk] + map[bool]string{false: "", true: " / an undoing"}[back]
				said := func(err error) string {
					switch {
					case err == nil:
						return lvProven
					case errors.Is(err, fs.ErrNotExist):
						return lvMissing
					case errors.Is(err, errUnproven):
						return lvUnproven
					}
					return err.Error()
				}
				got := said(p.level(st, 0, "d", disk, lvBorn(disk), disk != "", back))
				if got != want {
					t.Errorf("%s: %s; want %s", where, got, want)
				}
				// The record the conclusion wrote, and whether it was on
				// the disk before the conclusion was returned.
				note := ""
				if len(log.recs) > 1 {
					t.Errorf("%s: %d records written, want one at most", where, len(log.recs))
				}
				if len(log.recs) == 1 && log.recs[0].Way != nil {
					note = log.recs[0].Way.State
				}
				if note != c.note {
					t.Errorf("%s: the record written is %q; want %q", where, note, c.note)
				}
				if note != "" && (log.flushed == 1) != c.durable {
					t.Errorf("%s: the record %q on the disk before the conclusion: %v; want %v", where, note, log.flushed == 1, c.durable)
				}
				// Concluded once: asked again, the same is said, and
				// nothing more is written.
				if again := said(p.level(st, 0, "d", disk, lvBorn(disk), disk != "", back)); again != got || len(log.recs) > 1 {
					t.Errorf("%s: asked again: %s (was %s), %d records", where, again, got, len(log.recs))
				}
			}
		}
	}
}

// What the table above does not have as a column or a row: a step that has
// not looked at its way yet takes it as it is; a level the step did not
// look at is not proven; and the
// directory of the Worker's own making is the one whose making is the
// last the Worker did at the level.
func TestTheEdgesOfWhatAStepKnowsOfALevel(t *testing.T) {
	t.Parallel()
	p := &placer{j: &journal{}}
	if err := p.level(&step{}, 0, "d", lvW, lvBorn(lvW), true, false); err != nil {
		t.Errorf("a step that has not looked at its way yet: %v", err)
	}
	if err := p.level(&step{Ways: []string{lvW}}, 1, "d/sub", lvU, lvBorn(lvU), true, false); !errors.Is(err, errUnproven) {
		t.Errorf("a level the step did not look at: %v; want not proven", err)
	}
	if err := p.level(&step{Ways: []string{lvW}}, 1, "d/sub", "", "", false, true); !errors.Is(err, errUnproven) {
		t.Errorf("a level the step did not look at, missing: %v; want not proven", err)
	}
	for _, c := range []struct {
		name string
		dirs []dirEvent
		id   string
		want bool
	}{
		{"made", []dirEvent{lvRec(dirMaking, lvZ), lvRec(dirMade, lvZ)}, lvZ, true},
		{"made, another identity", []dirEvent{lvRec(dirMaking, lvZ), lvRec(dirMade, lvZ)}, lvU, false},
		{"nothing told", nil, lvW, false},
		{"a making without its outcome", []dirEvent{lvRec(dirMaking, lvZ)}, lvZ, false},
		{"made and removed", []dirEvent{lvRec(dirMaking, lvZ), lvRec(dirMade, lvZ), lvRec(dirRemoving, lvZ), lvRec(dirRemoved, lvZ)}, lvZ, false},
		{"made, a removal not made", []dirEvent{lvRec(dirMaking, lvZ), lvRec(dirMade, lvZ), lvRec(dirRemoving, lvZ), lvRec(dirNot, lvZ)}, lvZ, true},
		{"made, a removal without its outcome", []dirEvent{lvRec(dirMaking, lvZ), lvRec(dirMade, lvZ), lvRec(dirRemoving, lvZ)}, lvZ, false},
		{"made, as the builds before the states told it", []dirEvent{{Path: "d", ID: lvZ, Born: lvBorn(lvZ), Made: true}}, lvZ, true},
	} {
		p := &placer{j: &journal{Dirs: c.dirs}}
		if got := p.madeHere("d", c.id, lvBorn(c.id)); got != c.want {
			t.Errorf("of the Worker's own making, %s: %v; want %v", c.name, got, c.want)
		}
	}
}

// When the directory at a level was made (placer.level; ADR-037 W1, Codex
// R9-H3). The two times are compared by equality and by nothing else: an
// earlier one is another directory as much as a later one is, and so is
// one nothing says the time of.
func TestR9WhenADirectoryWasMadeAtALevel(t *testing.T) {
	t.Parallel()
	const was, earlier, later = "1700000000.000000500", "1600000000.000000500", "1700000000.000000501"
	removedW := []dirEvent{{Path: "d", ID: lvW, Born: was, State: dirRemoving}, {Path: "d", ID: lvW, Born: was, State: dirRemoved}}
	made := func(id, born string) []dirEvent {
		return lvLog(removedW, []dirEvent{lvRec(dirMaking, ""), {Path: "d", ID: id, Born: born, State: dirMade}})
	}
	for _, c := range []struct {
		name     string
		ways     []string
		waysBorn []string
		dirs     []dirEvent
		id, born string
		want     error
	}{
		{"the time recorded", []string{lvW}, []string{was}, nil, lvW, was, nil},
		{"a later time", []string{lvW}, []string{was}, nil, lvW, later, errReborn},
		{"an earlier time", []string{lvW}, []string{was}, nil, lvW, earlier, errReborn},
		{"made by the Worker, the time it recorded", []string{lvW}, []string{was}, made(lvZ, later), lvZ, later, nil},
		{"made by the Worker, another time", []string{lvW}, []string{was}, made(lvZ, later), lvZ, was, errReborn},
		{"made by the Worker under the identity of the one it removed", []string{lvW}, []string{was}, made(lvW, later), lvW, later, nil},
		{"the same, and the time of the one it removed", []string{lvW}, []string{was}, made(lvW, later), lvW, was, errReborn},
		{"the Worker removed another under the same identity", []string{lvW}, []string{was}, []dirEvent{{Path: "d", ID: lvW, Born: later, State: dirRemoving}, {Path: "d", ID: lvW, Born: later, State: dirRemoved}}, lvW, later, errReborn},
		{"what took the place of a directory the Worker removed is not asked", []string{lvW}, []string{was}, removedW, lvU, later, nil},
		{"the look that judges a change is not asked", nil, nil, nil, lvU, later, nil},
		{"none told now", []string{lvW}, []string{was}, nil, lvW, "", errReborn},
		{"none recorded", []string{lvW}, nil, nil, lvW, was, errReborn},
		{"none of either", []string{lvW}, nil, nil, lvW, "", errReborn},
		{"made by the Worker, none recorded", []string{lvW}, []string{was}, made(lvZ, ""), lvZ, "", errReborn},
	} {
		p := &placer{j: &journal{Dirs: append([]dirEvent{}, c.dirs...)}, log: &memLog{}, last: map[string]string{}}
		var st *step
		if c.ways != nil {
			st = &step{Ways: c.ways, WaysBorn: c.waysBorn}
		}
		// As an undoing, which goes into what took the place too.
		err := p.level(st, 0, "d", c.id, c.born, true, true)
		switch {
		case c.want == nil && err != nil:
			t.Errorf("%s: %v, want proven", c.name, err)
		case c.want != nil && (!errors.Is(err, c.want) || !errors.Is(err, errUnproven)):
			t.Errorf("%s: %v, want %v, as a way that is not proven", c.name, err, c.want)
		}
	}
}

// The directory the Worker made is the one it made (placer.madeHere, which
// an undoing asks before it removes one): the identity it recorded, and
// not made at another time than it recorded.
func TestR10WhatTheWorkerMadeIsNotWhatWasMadeAnewThere(t *testing.T) {
	t.Parallel()
	const at, other = "1700000000.000000500", "1700000000.000000501"
	p := &placer{j: &journal{Dirs: []dirEvent{lvRec(dirMaking, ""), {Path: "d", ID: lvZ, Born: at, State: dirMade}}}, log: &memLog{}, last: map[string]string{}}
	for _, c := range []struct {
		id, born string
		want     bool
	}{{lvZ, at, true}, {lvZ, other, false}, {lvU, at, false}, {lvZ, "", false}} {
		if got := p.madeHere("d", c.id, c.born); got != c.want {
			t.Errorf("the directory %s made at %q: the Worker's %v, want %v", c.id, c.born, got, c.want)
		}
	}
}

// A removal without its outcome, concluded with when the directory was
// made (placer.settle): the name has a directory of the identity the
// removal told. Made at the time the removal told, it is the one, not
// removed, and that is on the disk
// before anything goes through it. Made at another time, it is another
// under the same identity: the removal was made, and the undoing goes into
// what took its place (no move of an application does).
func TestR9ARemovalWithoutItsOutcomeIsConcludedWithWhenItWasMade(t *testing.T) {
	t.Parallel()
	const was, earlier, later = "1700000000.000000500", "1600000000.000000500", "1700000000.000000501"
	removing := func(born string) []dirEvent {
		return []dirEvent{{Path: "d", ID: lvW, Born: born, State: dirRemoving}}
	}
	for _, c := range []struct {
		name string
		dirs []dirEvent
		disk string
		born string
		want string
	}{
		{"the time told", removing(was), lvW, was, dirNot},
		{"a later time", removing(was), lvW, later, dirRemoved},
		{"an earlier time", removing(was), lvW, earlier, dirRemoved},
		{"none told now", removing(was), lvW, "", dirRemoved},
		{"another directory there, of the same time", removing(was), lvU, was, dirRemoved},
	} {
		log := &memLog{}
		p := &placer{j: &journal{Dirs: append([]dirEvent{}, c.dirs...)}, log: log, last: map[string]string{}}
		if err := p.settle("d", c.disk, true, c.born); err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if len(log.recs) != 1 || log.recs[0].Way == nil || log.recs[0].Way.State != c.want {
			t.Errorf("%s: the records written are %+v; want one, %q", c.name, log.recs, c.want)
			continue
		}
		if durable := log.flushed == 1; durable != (c.want == dirNot) {
			t.Errorf("%s: %q on the disk before the conclusion is returned: %v", c.name, c.want, durable)
		}
		// What the judge says of the level then, for
		// a step that looked at the directory of the removal.
		st := &step{Ways: []string{lvW}, WaysBorn: []string{c.dirs[0].Born}}
		for _, back := range []bool{false, true} {
			err := p.level(st, 0, "d", c.disk, c.born, true, back)
			if want := c.want == dirNot || back; (err == nil) != want {
				t.Errorf("%s, an undoing %v: %v; want proven: %v", c.name, back, err, want)
			}
		}
	}
}
