//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"
	memory "unsafe" // the package has something else of that name
)

// The date of the record, round 26 of the review: where it is made, read and compared there is one rule (ledger.surveyed,
// writtenAt, before). Each of these failed on 02ab16aa, but for one that says so.

// real gives the Syncer the margin that the product has.
func (r *row23) real() { r.syncer.margin = lookMargin }

// A record whose date is still to come (the clock was set back) says of nothing when it was: neither of what waits that it
// was not touched since, nor of a new file that it was there before. Until round 26 (R26-M1, L26-2) the second was
// believed, and the removal went out unasked with a copy that was made after the move.
func TestReport26ADateThatIsStillToCome(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name                string
		future, copy, fails bool
	}{
		{"the clock is set back, and a copy is made after the move", true, true, false},
		{"the same, and a look that cannot write its record", true, true, true},
		{"the clock is set back, and no copy is made", true, false, false},
		{"the clock is right, and a copy is made after the move", false, true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.wr("h.md", "WAITS\n")
			r.peer("p.md", "P\n")
			r.looks(3)
			aStep()
			if c.future {
				r.dated(time.Now().Add(time.Hour))
			}
			r.mv("p.md", "h.md")
			aStep()
			if c.copy {
				r.wr("x.md", "P\n")
			}
			if c.fails {
				r.cannotWrite(1)
			}
			r.restart()
			r.real()
			r.someLooks(6)
			if got := r.filesOf(r.personal)["x.md"]; c.copy != (got == "P\n") {
				t.Errorf("the others have %q at x.md; %s", got, r.statusLines())
			}
			r.waits44("p.md", "h.md", "P\n", "--mine")
		})
	}
}

// setBack is a time d ago by the clock that measures how long something takes, and by more later than that by the clock on
// the wall: that one was set back by so much since.
func setBack(t *testing.T, d, more time.Duration) time.Time {
	at := time.Now().Add(-d)
	wall := at.Add(more)
	(*struct { // time.Time
		wall uint64
		ext  int64 // by the clock that measures
		loc  *time.Location
	})(memory.Pointer(&wall)).ext -= int64(more)
	if took, by := time.Since(wall), time.Now().Round(0).Sub(wall.Round(0)); took < d || took > d+time.Minute || by < d-more || by > d-more+time.Minute {
		t.Fatalf("the times of this Go are not as this test takes them: %v and %v", took, by)
	}
	return wall
}

// plainRename renames p.md while the Worker is off, beside a directory that nobody can list, where the file may be for
// what the Worker can see: what was there when the record was written goes as any renamed file.
func (r *row23) plainRename() {
	r.t.Helper()
	aStep()
	r.mkdir("shut")
	r.sh("shut", 0)
	r.mv("p.md", "q.md")
	r.restart()
	r.real()
	r.someLooks(6)
	if has := r.filesOf(r.personal); r.asks("p.md") || has["p.md"] != "" || has["q.md"] != "P\n" {
		r.t.Errorf("p.md is asked about %v, and the others have %v; %s", r.asks("p.md"), has, r.statusLines())
	}
}

// The clock on the wall goes back while a look surveys, by a moment or by much. The record is this Worker's all the same,
// and of no later than the survey began. Until round 26 (R26-M2 (a)) it passed for another program's, and no look dated
// it again.
func TestReport26TheClockGoesBackWhileItSurveys(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, by := range []time.Duration{0, time.Nanosecond, 10 * time.Millisecond, time.Second, time.Hour} {
		t.Run(by.String(), func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.peer("p.md", "P\n")
			r.looks(3)
			aStep()
			dir := r.recordsOf(r.personal)
			const took = 300 * time.Microsecond
			began := setBack(t, took, by)
			must23(t, r.ledger(r.personal).surveyed(dir, start{at: began}))
			date, last, err := writtenAt(dir)
			must23(t, err)
			if date.Equal(undated) || !date.Before(last) || last.Sub(date) < took && by > 0 || last.Sub(date) > time.Minute {
				t.Errorf("the record is of %v, %v before it was written", date, last.Sub(date))
			}
			r.plainRename()
		})
	}
}

// Whatever the clocks say of when a survey began, also that it is still to come, its record is this Worker's: the date is
// before the file was made. One of that very time would be taken for another program's (writtenAt).
func TestReport26TheDateIsAlwaysBeforeTheMaking(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	must23(t, os.Chmod(dir, 0o700))
	must23(t, ledger{Version: ledgerVersion}.surveyed(dir, start{at: time.Now().Add(time.Hour)}))
	date, last, err := writtenAt(dir)
	must23(t, err)
	if date.Equal(undated) || !date.Before(last) || last.Sub(date) > time.Minute {
		t.Errorf("the record is of %v, %v before it was written", date, last.Sub(date))
	}
}

// What a command puts back in quiet is a new file, and the command has nothing to write into the record. The next look that
// is through dates it. Until round 26 the date stayed of before the file, no clock having gone wrong, and its plain
// rename was asked about after a start.
func TestReport26PutBackByACommand(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, c := range []struct {
		name string
		do   func(r *row23)
	}{
		{"nothing is done", func(*row23) {}},
		{"removed, and put back before a look", func(r *row23) { r.rm("p.md"); r.cmd("theirs", "p.md") }},
		{"removed, and saved as it was before a look", func(r *row23) { r.rm("p.md"); r.wr("p.md", "P\n") }},
		{"saved as it was by a rename", func(r *row23) { saveByRename(r.t, r.path("personal/p.md"), "P\n") }},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.real()
			r.plane.scopes = []*Scope{r.personal}
			r.peer("p.md", "P\n")
			r.looks(3)
			aStep()
			c.do(r)
			if len(r.errs) > 0 {
				t.Fatal(r.errs)
			}
			aStep()
			r.looks(2)
			was := r.recordIs()
			aStep()
			if r.looks(5); r.recordIs() != was {
				t.Errorf("a look that found nothing wrote the record: %v, and before %v", r.recordIs(), was)
			}
			r.plainRename()
		})
	}
}

// Whether the record is to be written again for its date is asked of the survey as it is remembered, and that stays what
// it was: a file that is saved after the survey and before the question is no file that the survey saw. (Walk 934512.)
func TestReport26TheQuestionOfTheDateChangesNoMemory(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, then := range []string{"nothing", "saved by a rename", "saved in place"} {
		t.Run(then, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.real()
			r.plane.scopes = []*Scope{r.personal}
			r.peer("p.md", "P\n")
			r.looks(3)
			aStep()
			at := time.Now()
			aStep()
			saveByRename(t, r.path("personal/p.md"), "P\n")
			aStep()
			r.looks(1)
			past := r.syncer.last[r.personal.ID][everyName].past
			past.dated = at // the file was made since, and nothing else
			saw := maps.Clone(past.ids)
			if saw["p.md"].all == "" {
				t.Errorf("that look remembers p.md as %+v", saw["p.md"])
			}
			switch then {
			case "saved by a rename":
				saveByRename(t, r.path("personal/p.md"), "P 2\n")
			case "saved in place":
				r.wr("p.md", "P 2\n")
			}
			root, err := os.OpenRoot(r.path("personal"))
			must23(t, err)
			defer root.Close()
			tr := tree{root: root, last: r.syncer.last[r.personal.ID]}
			if got := tr.outdated(r.ledger(r.personal), past.reads, past.last, time.Now(), lookMargin); got != (then != "saved by a rename") {
				t.Errorf("to be written again: %v", got)
			}
			if !maps.Equal(past.ids, saw) {
				t.Errorf("the survey saw %+v, and is said to have seen %+v", saw["p.md"], past.ids["p.md"])
			}
		})
	}
}

// looksLikeTheLastOne has the Syncer take the record as it is for the one that a survey dated last, by every time it has.
func (r *row23) looksLikeTheLastOne() {
	if past := r.syncer.last[r.personal.ID][everyName].past; past != nil {
		var err error
		past.reads, past.last, err = writtenAt(r.recordsOf(r.personal))
		must23(r.t, err)
	}
}

// Another program writes the record while the Worker runs, and its date is none that is known. Nothing of the files says
// so, and the next look dates it again all the same: else each rename of after the next start would be asked about. (So
// it was on 02ab16aa as well.)
func TestReport26AnotherProgramWritesTheRecord(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for name, write := range map[string]func(at string, raw []byte) error{
		"into the file": func(at string, raw []byte) error { return os.WriteFile(at, raw, 0o600) },
		"a new file":    func(at string, raw []byte) error { return errors.Join(os.Remove(at), os.WriteFile(at, raw, 0o600)) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.real()
			r.plane.scopes = []*Scope{r.personal}
			r.peer("p.md", "P\n")
			r.looks(3)
			aStep()
			dir := r.recordsOf(r.personal)
			at := filepath.Join(dir, ledgerFile)
			raw, err := os.ReadFile(at)
			must23(t, err)
			must23(t, write(at, raw))
			aStep()
			r.looks(1)
			if date, _, err := writtenAt(dir); err != nil || date.Equal(undated) {
				t.Errorf("after a look the record is of %v, %v", date, err)
			}
			was := r.recordIs()
			if r.looks(3); r.recordIs() != was {
				t.Errorf("a look that found nothing wrote the record: %v, and before %v", r.recordIs(), was)
			}
			r.plainRename()
		})
	}
}

// The record is written in the same step of the clock of the files in which a survey dated it, by what put a file here. No
// time of the record tells, and the file does: the next look dates the record again. Until round 26 (R26-M2 (b)) none did.
func TestReport26TheRecordIsWrittenAgainInOneStep(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	r := &row23{env: newEnv(t)}
	r.real()
	r.plane.scopes = []*Scope{r.personal}
	r.peer()
	r.looks(3)
	old := r.recordIs()
	aStep()
	r.peer("p.md", "P\n")
	same := func(string, string) error { // as it would be in that step
		r.looksLikeTheLastOne()
		return nil
	}
	r.syncer.fault, r.syncer.observe = same, same
	r.looks(1)
	r.syncer.fault, r.syncer.observe = nil, nil
	if r.recordIs().id == old.id {
		t.Fatal("that look did not write the record")
	}
	r.looks(3)
	r.plainRename()
}

// Linux has the time of the last step for a file, up to some milliseconds before now, and the Worker reckons finer. A file
// that seems made just before the date may have been made after it: it is no renamed file. (52 times on 02ab16aa, with the
// real margin, a copy made right after the move: two went out unasked.)
func TestReport26ACopyMadeInTheStepOfTheDate(t *testing.T) {
	t.Parallel()
	if clockStep == 0 {
		t.Skip("the times of files here are not behind the clock")
	}
	for _, by := range []time.Duration{0, 1, time.Millisecond, clockStep - 1, clockStep} {
		t.Run(by.String(), func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.wr("h.md", "WAITS\n")
			r.peer("p.md", "P\n")
			r.looks(3)
			aStep()
			r.mv("p.md", "h.md")
			r.wr("x.md", "P\n")
			var sec, nsec int64
			_, err := fmt.Sscanf(bornAt(t, r.path("personal/x.md")), "%d.%d", &sec, &nsec)
			must23(t, err)
			r.dated(time.Unix(sec, nsec).Add(by))
			aStep()
			r.restart()
			r.real()
			r.someLooks(6)
			if by == clockStep { // it was there before the record was: it may be the file, renamed
				if r.asks("p.md") || !r.removes("p.md") {
					t.Errorf("p.md is asked about: %s", r.statusLines())
				}
				return
			}
			r.waits44("p.md", "h.md", "P\n", "--theirs")
		})
	}
}

// Whatever a look puts here, the date it gives the record is of after that by a step of the clock: however close the
// survey comes after the putting, a later rename is told from a copy.
func TestReport26EveryFileThatIsPutHereIsOfBeforeTheDate(t *testing.T) {
	t.Parallel()
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.peer()
	r.looks(2)
	for n := range 40 {
		p := fmt.Sprintf("p%d.md", n)
		r.peer(p, "P\n")
		r.looks(1)
		date, _, err := writtenAt(r.recordsOf(r.personal))
		must23(t, err)
		if born := bornAt(t, r.path("personal/"+p)); !before(born, textOf(date, 0)) {
			t.Errorf("%s is of %s, and the record of %s", p, born, textOf(date, 0))
		}
	}
}

// How times are compared, in one place: what happened at a stamp is over before a date when a whole step of the clock of
// the files lies between the two. Where a file system keeps whole seconds only, that is a second.
func TestReport26WhatIsBeforeTheDate(t *testing.T) {
	t.Parallel()
	at := func(sec, nsec int64) string { return bornText(sec, nsec) }
	for _, c := range []struct {
		name        string
		stamp, date string
		want        bool
	}{
		{"long before", at(50, 5), at(100, 5), true},
		{"a step before", textOf(time.Unix(100, 5), -clockStep), at(100, 5), true},
		{"less than a step before", textOf(time.Unix(100, 5), 1-clockStep), at(100, 5), false},
		{"the same", at(100, 5), at(100, 5), clockStep == 0},
		{"after", at(100, 6), at(100, 5), false},
		{"long after, a file of the future", at(5000, 6), at(100, 5), false},
		{"in the second of the date, of whole seconds", at(100, 0), at(100, 900_000_000), false},
		{"in the second before, of whole seconds", at(99, 0), at(100, 0), true},
		{"before 1970", at(-10, 5), at(100, 5), true},
		{"both before 1970", at(-2, 5), at(-10, 5), false},
		{"the file system says not when", "", at(100, 5), false},
		{"there is no date", at(100, 5), "", false},
		{"the date is unknown", at(100, 5), textOf(undated, 0), false},
		{"the date is unknown, less the margin", at(100, 5), textOf(undated, -lookMargin), false},
	} {
		if got := before(c.stamp, c.date); got != c.want {
			t.Errorf("%s: %q is before %q: %v", c.name, c.stamp, c.date, got)
		}
	}
}

// What a look is told of the date, for each way in which the clock and the files can be: this Worker's own is believed and
// no later than the survey began; where it cannot be known it is unknown, or the look fails.
func TestReport26EveryWayTheDateIsRead(t *testing.T) {
	t.Parallel()
	const ago = time.Minute
	for _, c := range []struct {
		name string
		do   func(t *testing.T, dir, path string)
		want string // "own", "unknown" or "fails"
	}{
		{"as it was written", func(*testing.T, string, string) {}, "own"},
		{"it is still to come", func(t *testing.T, dir, path string) {
			soon := time.Now().Add(time.Hour)
			must23(t, os.Chtimes(path, soon, soon))
			info, err := os.Lstat(path)
			must23(t, err)
			workers.Store(dir, info.ModTime()) // (this Worker gave it, before the clock was set back)
		}, "unknown"},
		{"touched", func(t *testing.T, _, path string) {
			aStep()
			now := time.Now()
			must23(t, os.Chtimes(path, now, now))
		}, "unknown"},
		{"nobody can ask when it was made", func(_ *testing.T, dir, _ string) {
			askFaults.Store(dir, errors.New("the disk said no"))
		}, "fails"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			must23(t, os.Chmod(dir, 0o700))
			t.Cleanup(func() { workers.Delete(dir); askFaults.Delete(dir) })
			l := ledger{Version: ledgerVersion, ScopeID: "s", Kind: "user"}
			began := time.Now().Add(-ago)
			must23(t, l.surveyed(dir, start{at: began}))
			c.do(t, dir, filepath.Join(dir, ledgerFile))
			date, _, err := writtenAt(dir)
			got := "own"
			switch {
			case err != nil:
				got = "fails"
			case date.Equal(undated):
				got = "unknown"
			case date.After(began) || began.Sub(date) > time.Second:
				got = date.String()
			}
			if got != c.want {
				t.Errorf("it is read as %s, not %s", got, c.want)
			}
			if c.want == "unknown" { // and what writes the record next, a command too, leaves it so
				must23(t, l.save(dir))
				if date, _, err := writtenAt(dir); err != nil || !date.Equal(undated) {
					t.Errorf("a command makes it %v, %v", date, err)
				}
			}
		})
	}
}
