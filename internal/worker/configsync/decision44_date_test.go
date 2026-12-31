//go:build darwin || linux

package configsync

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	memory "unsafe" // the package has something else of that name
)

// The date of the record says since when it may not tell where a file is (tree.touched). Only a survey finds that out:
// what else writes the record leaves it the date it had (owner decision 44, 11). Until then a file that was moved onto
// one that waits went from the other PCs alone where something else wrote the record before a look did (934601).

// dateFaults has setting the date of a record in a directory do this first, and fail with what it returns; ahead has the
// clock of the file system of a directory be so much ahead of the Worker's.
var dateFaults, ahead sync.Map

func init() {
	really := setDate
	setDate = func(f *os.File, date func(now time.Time) time.Time) error {
		dir := filepath.Dir(f.Name())
		if fault, ok := dateFaults.Load(dir); ok {
			if err := fault.(func() error)(); err != nil {
				return err
			}
		}
		if by, ok := ahead.Load(dir); ok {
			return really(f, func(now time.Time) time.Time { return date(now.Add(by.(time.Duration))) })
		}
		return really(f, date)
	}
}

// slept is a time d ago as a Worker has it whose PC slept since: by its clock on the wall it is that long ago, and the
// clock that measures how long something takes stood still.
func slept(t *testing.T, d time.Duration) time.Time {
	at := time.Now().Add(-d)
	(*struct { // time.Time
		wall uint64
		ext  int64 // by that clock
		loc  *time.Location
	})(memory.Pointer(&at)).ext += int64(d)
	if took, by := time.Since(at), time.Now().Round(0).Sub(at.Round(0)); took < 0 || took > time.Minute || by < d || by > d+time.Minute {
		t.Fatalf("the times of this Go are not as this test takes them: %v and %v", took, by)
	}
	return at
}

// The date of a survey is that of its start by the clock of the file system the record is on, which need not be the
// Worker's, and by the clock on the wall: a PC may sleep in the middle of a look, and what was moved before that is
// not of before the survey.
func TestDecision44TheClocksOfTheDate(t *testing.T) {
	t.Parallel()
	const long = 2 * time.Hour
	for _, c := range []struct {
		name  string
		began func() start
		ahead time.Duration // the file system's clock
		want  time.Duration // from now, by the Worker's
	}{
		{"one clock", func() start { return start{at: time.Now().Add(-long)} }, 0, -long},
		{"the file system's is behind", func() start { return start{at: time.Now().Add(-long)} }, -long / 2, -long - long/2},
		{"the file system's is ahead", func() start { return start{at: time.Now().Add(-long)} }, long / 2, -long + long/2},
		{"the PC slept", func() start { return start{at: slept(t, long)} }, 0, -long},
		{"something was written just before", func() start { return start{time.Now().Add(-long), time.Now().Add(-long / 2)} }, 0, -long / 2},
		{"the clock was set back since that", func() start { return start{time.Now().Add(-long), time.Now().Add(long)} }, 0, -long},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			must23(t, os.Chmod(dir, 0o700))
			ahead.Store(dir, c.ahead)
			defer ahead.Delete(dir)
			must23(t, ledger{Version: ledgerVersion, ScopeID: "s", Kind: "user"}.surveyed(dir, c.began()))
			at, _, err := writtenAt(dir)
			must23(t, err)
			if off := time.Until(at) - c.want; off.Abs() > time.Minute {
				t.Errorf("it is of %v from now, not %v", time.Until(at).Round(time.Second), c.want)
			}
		})
	}
}

// aStep is longer than one of the clock of the files.
func aStep() { time.Sleep(20 * time.Millisecond) }

// recordIs is the record of the owner's scope as the disk has it.
type recordIs struct {
	id, text string
	date     time.Time
}

func (r *row23) recordIs() recordIs {
	r.t.Helper()
	at := filepath.Join(r.recordsOf(r.personal), ledgerFile)
	info, err := os.Lstat(at)
	must23(r.t, err)
	raw, err := os.ReadFile(at)
	must23(r.t, err)
	return recordIs{inode(info), string(raw), info.ModTime()}
}

// killedOnce has a look killed at the first thing it does after the record on the disk is as is says.
func (r *row23) killedOnce(is func(now recordIs) bool) {
	r.t.Helper()
	was, hit := r.recordIs(), false
	at := func(string, string) error {
		if now := r.recordIs(); now.id != was.id && is(now) {
			hit = true
			panic(crash{})
		}
		return nil
	}
	fault, observe := r.syncer.fault, r.syncer.observe
	with := func(planted func(string, string) error) func(string, string) error {
		return func(step, p string) error {
			if err := at(step, p); err != nil || planted == nil {
				return err
			}
			return planted(step, p)
		}
	}
	r.syncer.fault, r.syncer.observe = with(fault), with(observe)
	if r.stoppable(func() { _ = r.once() }); !hit {
		r.t.Fatalf("the look was not killed: %s", r.recordIs().text)
	}
}

// peerChanges has another PC change files: name, text, …, "" removes one.
func (r *row23) peerChanges(files ...string) *Revision {
	r.t.Helper()
	at := map[string]string{}
	for p, text := range r.filesOf(r.personal) {
		at[p] = text
	}
	for i := 0; i < len(files); i += 2 {
		if at[files[i]] = files[i+1]; files[i+1] == "" {
			delete(at, files[i])
		}
	}
	return r.plane.publish(r.personal, at)
}

// Every place in the package that writes the record and is no survey, by what brings it there. p.md is moved onto h.md
// before that writes; then nothing runs that surveys, until a Worker starts.
//
// Not here: the record of the shared scope, of which nothing goes out; and that of another directory than the record is
// of, or of none (rebind), for what is absent there was not removed.
func TestDecision44OnlyASurveyDatesTheRecord(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	says := func(what string) func(recordIs) bool {
		return func(now recordIs) bool { return strings.Contains(now.text, what) }
	}
	head := func(r *row23) func(recordIs) bool { return says(`"revisionId": "` + r.personal.Head.ID + `"`) }
	// surveyed has act done once the look has surveyed: the ages are asked for the time then.
	surveyed := func(r *row23, act func()) {
		looked, now := false, r.syncer.now
		observe := r.syncer.observe
		r.syncer.observe = func(what, p string) error {
			if looked = looked || p == "z.md"; observe != nil {
				return observe(what, p)
			}
			return nil
		}
		r.syncer.now = func() time.Time {
			if act != nil && looked {
				do := act
				act = nil
				do()
			}
			return now()
		}
	}
	// sends has a look send new.md, with the answer; p.md is moved once it has surveyed, or, with an answer, once it was sent.
	sends := func(answer *Published, kill func(r *row23)) func(r *row23, move func()) {
		return func(r *row23, move func()) {
			r.wr("new.md", "NEW\n")
			r.looks(1) // which sees it for the first time
			aStep()
			r.plane.answer = answer
			if answer == nil {
				surveyed(r, move)
			} else {
				r.plane.onAttempt = move
			}
			kill(r)
			r.plane.answer, r.plane.onAttempt = nil, nil
		}
	}
	kills := func(is func(recordIs) bool) func(r *row23) { return func(r *row23) { r.killedOnce(is) } }
	stopsAt := func(r *row23, what string) {
		hit := false
		r.syncer.fault = func(step, _ string) error {
			if step == what {
				hit = true
				panic(crash{})
			}
			return nil
		}
		if r.stoppable(func() { _ = r.once() }); !hit {
			r.t.Fatalf("the look did not come to %q", what)
		}
	}
	unplaced := func(r *row23) { // m/z.md is not put, for nobody can list m, and then it can be
		r.wr("m/w.md", "WAITS\n")
		r.sh("m", 0o300)
		r.peerChanges("m/z.md", "Z\n")
		r.looks(2)
		if !r.ledger(r.personal).Unplaced["m/z.md"] {
			r.t.Fatal(r.recordIs().text)
		}
		r.sh("m", 0o755)
		aStep()
	}
	for _, c := range []struct {
		name, at string // at is where the record is written
		do       func(r *row23, move func())
	}{
		{"'config add' of a name", "desk.save", func(r *row23, move func()) { move(); r.cmd("add", "w.md") }},
		{"'config add' of a file with a second name", "desk.save", func(r *row23, move func()) { move(); r.cmd("add", "l1.md") }},
		{"'config resolve --mine' of a conflict", "desk.save", func(r *row23, move func()) { move(); r.cmd("mine", "c.md") }},
		{"'config resolve --theirs' of a conflict", "desk.save", func(r *row23, move func()) { move(); r.cmd("theirs", "c.md") }},
		{"'config resolve --mine' of a mark", "desk.save", func(r *row23, move func()) { move(); r.cmd("mine", "u.md") }},
		{"'config resolve --theirs' of a mark", "desk.save", func(r *row23, move func()) { move(); r.cmd("theirs", "u.md") }},
		{"934601: a look is killed before it writes, and then a command", "desk.save", func(r *row23, move func()) {
			move()
			r.restart()
			r.syncer.observe = func(_, p string) error {
				if p == "z.md" {
					panic(crash{})
				}
				return nil
			}
			was := r.recordIs()
			if r.stoppable(func() { _ = r.once() }); r.recordIs() != was {
				r.t.Fatal("the look wrote the record")
			}
			r.cmd("add", "w.md")
		}},
		{"a record of an older form is brought forward", "follow, forward", func(r *row23, move func()) {
			is := r.recordIs()
			at := filepath.Join(r.recordsOf(r.personal), ledgerFile)
			must23(r.t, os.WriteFile(at, []byte(strings.Replace(is.text, `"version": 3`, `"version": 2`, 1)), 0o600))
			r.dated(is.date)
			move()
			r.restart()
			r.killedOnce(says(`"version": 3`))
		}},
		{"a revision that was refused is no longer shown", "follow, Refused", func(r *row23, move func()) {
			was := r.personal.Head
			r.peerChanges("z.md", "Z 2\n").Signature = nil
			r.someLooks(1)
			if !says(`"refused"`)(r.recordIs()) {
				r.t.Fatal(r.recordIs().text)
			}
			r.personal.Head = was
			move()
			r.killedOnce(func(now recordIs) bool { return !says(`"refused"`)(now) })
		}},
		{"a revision is fetched", "apply, Fetched", func(r *row23, move func()) {
			r.peerChanges("z.md", "Z 2\n")
			move()
			r.killedOnce(says(`"fetched"`))
		}},
		{"a revision is refused", "advance, Refused", func(r *row23, move func()) {
			was := r.personal.Head
			r.peerChanges("z.md", "Z 2\n").Signature = nil
			move()
			r.killedOnce(says(`"refused"`))
			r.personal.Head = was
		}},
		{"a revision is put there", "application.record", func(r *row23, move func()) {
			r.peerChanges("z.md", "Z 2\n")
			move()
			r.killedOnce(head(r))
		}},
		{"a revision that removes a file", "application.record", func(r *row23, move func()) {
			r.peerChanges("k.md", "")
			move()
			r.killedOnce(head(r))
		}},
		{"a revision that conflicts", "application.record", func(r *row23, move func()) {
			r.wr("k.md", "K mine\n")
			r.peerChanges("k.md", "K theirs\n")
			move()
			r.killedOnce(head(r))
		}},
		{"a file is saved as it is put there, and marked", "markUncertain", func(r *row23, move func()) {
			r.peerChanges("z.md", "Z 2\n")
			move()
			saved := false
			r.syncer.fault = func(step, p string) error {
				if step == "after" && p == "z.md" && !saved {
					saved = true
					writeInPlace(r.t, r.path("personal/z.md"), "Z mine\n")
				}
				return nil
			}
			r.killedOnce(says(`"z.md": {`))
		}},
		{"a file that was not put there is put there", "conclude, retire", func(r *row23, move func()) {
			unplaced(r)
			surveyed(r, move)
			r.killedOnce(func(now recordIs) bool { return !says(`"unplaced"`)(now) })
		}},
		{"the same, stopped, and taken up when it starts", "conclude, retire", func(r *row23, move func()) {
			unplaced(r)
			stopsAt(r, "after")
			move()
			stopsAt(r, "marked")
		}},
		{"changes that are too large are refused before they are sent", "publish, refuseAll", sends(nil, func(r *row23) {
			r.syncer.maxBundle = 1
			r.killedOnce(says(`"refusedProposal"`))
		})},
		{"changes are about to be sent", "publish, Proposed", sends(nil, func(r *row23) {
			sent := false
			r.plane.onAttempt = func() { sent = true; panic(crash{}) }
			if r.stoppable(func() { _ = r.once() }); !sent {
				r.t.Fatal("nothing was sent")
			}
		})},
		{"changes are refused whole", "publish, refuseAll", sends(&Published{Violations: []Violation{{Rule: "tree.too_large"}}}, kills(says(`"refusedProposal"`)))},
		{"a file is refused by its name", "publish, RefusedFiles", sends(&Published{Violations: []Violation{{Path: "new.md", Rule: "content.secret"}}}, kills(says(`"refusedFiles"`)))},
		{"changes are sent, and another PC was first", "publish, ParentMismatch", sends(&Published{ParentMismatch: true}, func(r *row23) {
			moves, at := r.plane.onAttempt, recordIs{}
			r.plane.onAttempt = func() { moves(); at = r.recordIs() }
			r.killedOnce(func(now recordIs) bool { return at.id != "" && now.id != at.id })
		})},
		{"changes are sent, and the answer is put there", "application.record", sends(nil, func(r *row23) {
			r.killedOnce(func(recordIs) bool {
				return r.personal.Head != nil && r.sentOf()["new.md"] != "" && head(r)(r.recordIs())
			})
		})},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			for _, p := range []string{"h.md", "w.md", "g.md", "d/w.md"} {
				r.wr(p, "WAITS\n")
			}
			r.wr("l1.md", "LINK\n")
			must23(t, os.Link(r.path("personal/l1.md"), r.path("personal/l2.md")))
			files := []string{"p.md", "P\n", "k.md", "K\n", "c.md", "C\n", "u.md", "U\n", "z.md", "Z\n"}
			r.peer(files...)
			r.looks(3)
			r.wr("c.md", "MINE\n")
			r.mv("u.md", "g.md")
			r.peerChanges("c.md", "THEIRS\n")
			r.someLooks(3)
			r.conflicting(r.personal, "c.md")
			if !r.asks("u.md") {
				t.Fatal("u.md is not asked about", r.statusLines())
			}
			aStep()
			r.looks(1)
			var was recordIs
			c.do(r, func() {
				was = r.recordIs()
				r.mv("p.md", "h.md")
				aStep()
			})
			is := r.recordIs()
			if was.id == "" || is.id == was.id || len(r.errs) > 0 {
				t.Fatalf("p.md was not moved, or the record not written: %q", r.errs)
			}
			want := was.date
			switch c.name {
			case "a record of an older form is brought forward": // its date says when it was written, not when files were looked at
				want = undated
			case "a file that was not put there is put there": // a survey of the same look wrote it too, which was done when p.md was moved
				want = is.date
			}
			if !is.date.Equal(want) {
				t.Errorf("%s wrote the record, and its date went from %v by %v", c.at, was.date, is.date.Sub(was.date))
			}
			if moved, err := os.Lstat(r.path("personal/h.md")); err != nil || !is.date.Before(touched(moved)) {
				t.Errorf("the record is of %v, and p.md was moved at %v, %v", is.date, touched(moved), err)
			}
			r.restart()
			r.someLooks(6)
			r.waits44("p.md", "h.md", "P\n", ends44[len(c.name)%len(ends44)])
		})
	}
}

// 'config add --all' lets go of what p.md was moved onto: then it goes out at its new name, as a renamed file does, and
// its removal with it. What does not go by it, a marked name, is asked about as after every other command.
func TestDecision44AddAllAfterAMove(t *testing.T) {
	t.Parallel()
	for _, onto := range []string{"h.md", "u.md"} {
		t.Run(onto, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.wr("h.md", "WAITS\n")
			r.wr("g.md", "WAITS\n")
			r.peer("p.md", "P\n", "u.md", "U\n")
			r.looks(3)
			r.mv("u.md", "g.md")
			r.looks(3)
			if !r.asks("u.md") {
				t.Fatal(r.statusLines())
			}
			aStep()
			was := r.recordIs()
			r.mv("p.md", onto)
			aStep()
			r.cmd("all")
			if is := r.recordIs(); is.id == was.id || !is.date.Equal(was.date) || len(r.errs) > 0 {
				t.Errorf("the record is of %v, and was of %v; %q", is.date, was.date, r.errs)
			}
			r.restart()
			r.looks(6)
			has := r.filesOf(r.personal)
			if onto == "h.md" && (!r.removes("p.md") || r.asks("p.md") || has["h.md"] != "P\n") {
				t.Errorf("it does not go out at its new name: %v; %s", has, r.statusLines())
			}
			if onto == "u.md" && (r.removes("p.md") || !r.asks("p.md") || has["u.md"] != "U\n" || filesBelow(t, r.path("personal"))["u.md"] != "P\n") {
				t.Errorf("it is not asked about: %v; %s", has, r.statusLines())
			}
		})
	}
}

// A look that lasts long, the move in the middle of it. The record is of the time the survey began, and not of its
// writing: nothing afterwards has to be written for it to be asked about.
func TestDecision44ALookThatLastsLong(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, c := range []struct {
		name string
		do   func(r *row23, moves func())
	}{
		{"while it reads the files", func(r *row23, moves func()) {
			r.wr("new.md", "NEW\n") // so that there is something to write
			read := false
			r.syncer.observe = func(_, p string) error {
				if read = read || p == "p.md"; read && p == "z.md" {
					aStep() // the clock of the file system goes by steps: else the move may bear the time of before the look
					moves()
				}
				return nil
			}
			r.looks(1)
		}},
		{"while its changes are sent, and it cannot write after", func(r *row23, moves func()) {
			r.wr("new.md", "NEW\n")
			r.looks(1)
			aStep()
			r.plane.onAttempt = moves
			r.killedOnce(func(now recordIs) bool { return strings.Contains(now.text, `"new.md"`) && r.sentOf()["new.md"] != "" })
			r.plane.onAttempt = nil
		}},
	} {
		for _, then := range []string{"started", "looks that cannot write, and started"} {
			t.Run(c.name+"; "+then, func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.wr("h.md", "WAITS\n")
				r.peer("p.md", "P\n", "z.md", "Z\n")
				r.looks(3)
				aStep()
				was, done := r.recordIs(), false
				c.do(r, func() {
					if !done {
						done = true
						r.mv("p.md", "h.md")
						aStep()
					}
				})
				if !done || r.recordIs().id == was.id {
					t.Fatal("p.md was not moved, or the record not written")
				}
				r.syncer.observe = nil
				if then != "started" {
					r.cannotWrite(2)
				}
				r.restart()
				r.someLooks(6)
				r.waits44("p.md", "h.md", "P\n", ends44[len(c.name+then)%len(ends44)])
			})
		}
	}
}

// The Worker runs when p.md is moved, and the first look that sees it writes the record, for another reason too, and is
// the last: it is killed after any of its writings, or ends. A record whose date is of after the move says of p.md where
// it went, so that date hides nothing; before that the change time of h.md tells.
func TestDecision44TheLookThatSeesAMoveSaysSoWithItsDate(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, c := range []struct {
		why   string
		kills int // after so many writings it can be killed, and does something after each
	}{{"nothing else", 0}, {"new.md is sent", 2}, {"c.md is sent", 2}, {"another PC changed z.md", 2}, {"another PC changed z.md, and new.md is sent", 4}} {
		for kill := range c.kills + 1 { // after that writing, 0 for none
			t.Run(fmt.Sprintf("%s; killed after writing %d", c.why, kill), func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.wr("h.md", "WAITS\n")
				r.peer("p.md", "P\n", "z.md", "Z\n", "c.md", "C\n")
				r.looks(6)
				if strings.Contains(c.why, "new.md") {
					r.wr("new.md", "NEW\n")
				} else if strings.Contains(c.why, "c.md") {
					r.wr("c.md", "C 2\n")
				}
				r.looks(1) // the next sends it
				if strings.Contains(c.why, "z.md") {
					r.peerChanges("z.md", "Z 2\n")
				}
				aStep()
				r.mv("p.md", "h.md")
				aStep()
				was, writings := r.recordIs(), 0
				at := func(string, string) error {
					if now := r.recordIs(); now.id != was.id {
						was = now
						if writings++; writings == kill {
							panic(crash{})
						}
					}
					return nil
				}
				r.syncer.fault, r.syncer.observe = at, at
				if r.stoppable(func() { _ = r.once() }); writings < kill || kill == 0 && writings != c.kills {
					t.Fatalf("it wrote %d times before it did something else", writings)
				}
				moved, err := os.Lstat(r.path("personal/h.md"))
				must23(t, err)
				is, told := r.recordIs(), MovedTo(r.ledger(r.personal).Why["p.md"])
				if after := !is.date.Before(touched(moved)); after && told != "h.md" || kill == 0 && !after {
					t.Errorf("the record is of %v, p.md was moved at %v, and it says %q of it", is.date, touched(moved), told)
				}
				r.restart()
				r.someLooks(6)
				r.waits44("p.md", "h.md", "P\n", ends44[(kill+len(c.why))%len(ends44)])
			})
		}
	}
}

// Where the date cannot be set nothing is written: the record there was stays whole, with its date, the command or the
// look says so, nothing is left beside it, and what was moved is asked about.
func TestDecision44TheDateOfTheRecordCannotBeSet(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	no := errors.New("the file system takes no date")
	for _, who := range []string{"a command", "a look", "a revision is put there"} {
		t.Run(who, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.wr("h.md", "WAITS\n")
			r.wr("w.md", "WAITS\n")
			r.peer("p.md", "P\n", "z.md", "Z\n")
			r.looks(3)
			aStep()
			r.mv("p.md", "h.md")
			dir := r.recordsOf(r.personal)
			in := func() (names []string) {
				all, err := os.ReadDir(dir)
				must23(t, err)
				for _, e := range all {
					names = append(names, e.Name())
				}
				return names
			}
			was, beside, tried := r.recordIs(), in(), 0
			dateFaults.Store(dir, func() error { tried++; return no })
			switch who {
			case "a command":
				if _, err := Add(t.Context(), r.stateDir, []string{"w.md"}, false); !errors.Is(err, no) {
					t.Errorf("the command says %v", err)
				}
			case "a look":
				if err := r.once(); !errors.Is(err, no) {
					t.Errorf("the look says %v", err)
				}
			case "a revision is put there":
				r.peerChanges("z.md", "Z 2\n")
				if err := r.once(); err == nil && r.plane.reports[len(r.plane.reports)-1].Reason == "" {
					t.Error("nothing says that the look failed")
				}
			}
			dateFaults.Delete(dir)
			if is := r.recordIs(); tried == 0 || is != was {
				t.Errorf("the record is another, tried %d times: %v", tried, is)
			}
			if now := in(); !slices.Equal(now, beside) {
				t.Errorf("beside the record there is %v, and there was %v", now, beside)
			}
			r.restart()
			r.someLooks(6)
			r.waits44("p.md", "h.md", "P\n", "--mine")
		})
	}
}

// The record is a file only its owner can read, in a directory only they can write to, however it is written; and the
// first one there is has the time of its writing.
func TestDecision44TheRecordIsStillAKeyFile(t *testing.T) {
	t.Parallel()
	for name, write := range map[string]func(l ledger, dir string) error{
		"save":     func(l ledger, dir string) error { return l.save(dir) },
		"surveyed": func(l ledger, dir string) error { return l.surveyed(dir, start{at: time.Now()}) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			must23(t, os.Chmod(dir, 0o720))
			if err := write(ledger{Kind: "user"}, dir); err == nil {
				t.Error("it is written where others can put another in its place")
			}
			must23(t, os.Chmod(dir, 0o700))
			before := time.Now().Add(-time.Second)
			must23(t, write(ledger{Kind: "user"}, dir))
			info, err := os.Lstat(filepath.Join(dir, ledgerFile))
			must23(t, err)
			if info.Mode() != 0o600 || info.ModTime().Before(before) || info.ModTime().After(time.Now().Add(time.Second)) {
				t.Errorf("it is %v, of %v", info.Mode(), info.ModTime())
			}
		})
	}
}

// It is on the disk, with its date, before it has its name: where the drive cannot be asked for that, the record there was
// stays. And its name is, before the writing is done.
func TestDecision44TheRecordIsFlushedBeforeItHasItsName(t *testing.T) {
	t.Parallel()
	for name, write := range map[string]func(l ledger, dir string) error{
		"save":     func(l ledger, dir string) error { return l.save(dir) },
		"surveyed": func(l ledger, dir string) error { return l.surveyed(dir, start{at: time.Now()}) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			must23(t, os.Chmod(dir, 0o700))
			must23(t, write(ledger{Kind: "user"}, dir))
			was, err := os.ReadFile(filepath.Join(dir, ledgerFile))
			must23(t, err)
			swapped := 0
			dateFaults.Store(dir, func() error {
				written, err := filepath.Glob(filepath.Join(dir, "."+ledgerFile+".*"))
				if err != nil || len(written) != 1 {
					t.Errorf("being written: %v, %v", written, err)
					return err
				}
				swapped = swapHandle(t, written[0])
				return nil
			})
			err = write(ledger{Kind: "project"}, dir)
			dateFaults.Delete(dir)
			if swapped != 1 || err == nil {
				t.Errorf("%d handles were made ones that cannot be flushed, and the writing says %v", swapped, err)
			}
			if is, err := os.ReadFile(filepath.Join(dir, ledgerFile)); err != nil || string(is) != string(was) {
				t.Errorf("the record is %q, not %q; %v", is, was, err)
			}
			if in, err := os.ReadDir(dir); err != nil || len(in) != 1 {
				t.Errorf("there is %v, %v", in, err)
			}
			no := errors.New("the names are not flushed")
			syncFaults.Store(dir, func() error { return no })
			err = write(ledger{Kind: "project"}, dir)
			if syncFaults.Delete(dir); !errors.Is(err, no) {
				t.Errorf("its name is not asked of the drive: %v", err)
			}
			must23(t, write(ledger{Kind: "project"}, dir))
		})
	}
}

// A file that a revision put here and that is renamed while the Worker is off goes as a rename, also beside a file that
// waits and was touched since: it was made before the record was written, and the look surveyed right after. The clock of
// the files goes by steps, and to write takes a while, here so long that the start of that survey, reckoned back from the
// writing, would be of before the file was made. A copy made since is none.
func TestDecision44TheDateIsNotOfBeforeWhatWasPutHere(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, what := range []string{"renamed", "moved over what waits, and a copy left"} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.wr("h.md", "WAITS\n")
			r.peer("p.md", "P\n", "z.md", "Z\n")
			longer := time.Duration(0) // each writing takes longer than the one before, and so than from the putting to the survey
			dateFaults.Store(r.recordsOf(r.personal), func() error {
				longer += 100 * time.Millisecond
				time.Sleep(longer)
				return nil
			})
			r.looks(1)
			dateFaults.Delete(r.recordsOf(r.personal))
			aStep()
			if what == "renamed" {
				r.wr("h.md", "WAITS 2\n")
				r.mv("p.md", "k.md")
			} else {
				r.wr("k.md", "P\n")
				r.mv("p.md", "h.md")
			}
			r.restart()
			r.someLooks(5)
			if what != "renamed" {
				r.waits44("p.md", "h.md", "P\n", "--mine")
				return
			}
			if is := r.filesOf(r.personal); r.asks("p.md") || is["p.md"] != "" || is["k.md"] != "P\n" || len(r.errs) > 0 {
				t.Errorf("p.md is asked about %v, and the others have %v; %q; %s", r.asks("p.md"), is, r.errs, r.statusLines())
			}
		})
	}
}

// writtenBy leaves the record as a build writes it now whose records are of that version: with the date of the writing.
func (r *row23) writtenBy(version int) {
	r.t.Helper()
	text := strings.Replace(r.recordIs().text, `"version": 3`, fmt.Sprintf(`"version": %d`, version), 1)
	must23(r.t, os.WriteFile(filepath.Join(r.recordsOf(r.personal), ledgerFile), []byte(text), 0o600))
	r.dated(time.Now())
}

// A record that another build wrote last has the date of that writing, whatever wrote it. Of main's (form 2) the date
// counts as unknown: what was moved before the upgrade is asked about. Of one that a build of this pull request before
// decision 44 wrote (form 3, never released) nothing tells it apart, once: the removal goes as it went there, and what
// was moved is whole where it waits. From the first survey that this Worker writes down it is asked about. A record that
// no survey ever wrote is of a directory in which nothing is taken for removed.
func TestDecision44ARecordThatAnotherBuildWrote(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, c := range []struct {
		name string
		do   func(r *row23, older func())
		asks bool
	}{
		{"moved, and then that build stops", func(r *row23, older func()) { older(); aStep(); r.mv("p.md", "h.md") }, true},
		{"moved, and then a command of that build", func(r *row23, older func()) { r.mv("p.md", "h.md"); aStep(); older() }, false},
		{"the same, and it was moved after this Worker wrote what a look found", func(r *row23, older func()) {
			older()
			r.restart()
			aStep()
			r.wr("new.md", "NEW\n")
			r.looks(3)
			aStep()
			r.mv("p.md", "h.md")
			aStep()
			r.cmd("add", "w.md")
		}, true},
	} {
		for _, version := range []int{2, 3} {
			t.Run(fmt.Sprintf("%s; form %d", c.name, version), func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.wr("h.md", "WAITS\n")
				r.wr("w.md", "WAITS\n")
				r.peer("p.md", "P\n", "z.md", "Z\n")
				r.looks(3)
				c.do(r, func() { r.writtenBy(version) })
				r.restart()
				r.someLooks(6)
				if c.asks || version == 2 {
					r.waits44("p.md", "h.md", "P\n", "--theirs")
					return
				}
				if !r.removes("p.md") || r.asks("p.md") || filesBelow(t, r.path("personal"))["h.md"] != "P\n" || !r.ledger(r.personal).Held["h.md"] {
					t.Fatalf("it is not as ADR-037 says: %v; %s", r.filesOf(r.personal), r.statusLines())
				}
				r.mv("h.md", "p.md")
				if r.someLooks(5); r.filesOf(r.personal)["p.md"] != "P\n" {
					t.Errorf("p.md does not come back: %v; %s", r.filesOf(r.personal), r.statusLines())
				}
			})
		}
	}
	t.Run("no survey ever wrote it", func(t *testing.T) {
		t.Parallel()
		r := &row23{env: newEnv(t)}
		r.plane.scopes = []*Scope{r.personal}
		r.wr("h.md", "WAITS\n")
		r.peer("p.md", "P\n", "z.md", "Z\n")
		r.looks(3)
		var l map[string]any
		must23(t, json.Unmarshal([]byte(r.recordIs().text), &l))
		for _, k := range []string{"dir", "surveyed", "held", "why"} { // what the first form of the record did not have
			delete(l, k)
		}
		l["version"] = 1
		raw, err := json.Marshal(l)
		must23(t, err)
		must23(t, os.WriteFile(filepath.Join(r.recordsOf(r.personal), ledgerFile), raw, 0o600))
		aStep()
		r.mv("p.md", "h.md")
		aStep()
		r.dated(time.Now())
		r.restart()
		r.someLooks(6)
		here := filesBelow(t, r.path("personal"))
		if r.removes("p.md") || here["h.md"] != "P\n" || here["p.md"] != "P\n" || !r.ledger(r.personal).Held["h.md"] {
			t.Errorf("here %v, the others %v; %s", here, r.filesOf(r.personal), r.statusLines())
		}
	})
}

// The upgrade from main (a record of form 2, whose date counts as unknown), beside the move above: it asks about each
// file that is gone since main's last look where something waits, and about nothing where nothing does; it asks once, for
// the first look here that is through dates the record; and until one is, the next start asks as well.
func TestDecision44TheUpgradeFromMain(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, waits := range []bool{true, false} {
		for _, act := range []string{"nothing", "removed", "renamed", "moved over what waits"} {
			for _, first := range []string{"", "killed once it wrote the record", "cannot survey", "the others are not reached"} {
				if act == "moved over what waits" && !waits {
					continue
				}
				name := fmt.Sprintf("something waits %v; %s", waits, act)
				if first != "" {
					name += "; the first look: " + first
				}
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					if waits {
						r.wr("h.md", "WAITS\n")
					}
					r.peer("p.md", "P\n", "y.md", "Y\n", "z.md", "Z\n")
					r.looks(3)
					aStep()
					switch act {
					case "removed":
						r.rm("p.md")
					case "renamed":
						r.mv("p.md", "k.md")
					case "moved over what waits":
						r.mv("p.md", "h.md")
					}
					aStep()
					r.writtenBy(2)
					mains := r.recordIs()
					r.restart()
					switch first {
					case "killed once it wrote the record":
						r.killedOnce(func(now recordIs) bool { return strings.Contains(now.text, `"version": 3`) })
						r.restart()
					case "cannot survey":
						r.syncer.observe = func(string, string) error {
							if strings.Contains(r.recordIs().text, `"version": 3`) {
								return errors.New("the disk said no")
							}
							return nil
						}
						if r.once() == nil {
							t.Fatal("the look did not fail")
						}
						r.syncer.observe = nil
						r.restart()
					case "the others are not reached":
						r.plane.publishErr = errors.New("this PC is offline")
						_, _ = r.once(), r.once()
						r.plane.publishErr = nil
						r.restart()
					}
					if now := r.recordIs(); first != "" && now.date.Equal(mains.date) {
						t.Fatalf("the record is still of %v: %s", now.date, now.text)
					}
					r.someLooks(6)
					asks := waits && act != "nothing"
					if r.asks("p.md") != asks || r.removes("p.md") != (act != "nothing" && !waits) {
						t.Fatalf("p.md is asked about %v, removed %v; %s", r.asks("p.md"), r.removes("p.md"), r.statusLines())
					}
					if now := r.recordIs(); !strings.Contains(now.text, `"version": 3`) || now.date.Before(mains.date.Add(-time.Hour)) {
						t.Errorf("the record is of %v: %s", now.date, now.text)
					}
					if act == "moved over what waits" {
						r.waits44("p.md", "h.md", "P\n", "moved back")
					} else if asks {
						r.cmd("mine", "p.md")
						r.looks(3)
					}
					// Once: what is removed after that is no question, with the Worker off and beside what waits.
					aStep()
					r.rm("y.md")
					r.restart()
					if r.someLooks(5); r.asks("y.md") || !r.removes("y.md") || len(r.errs) > 0 {
						t.Errorf("y.md is asked about %v, removed %v; %q; %s", r.asks("y.md"), r.removes("y.md"), r.errs, r.statusLines())
					}
				})
			}
		}
	}
}

// What the date of the record costs a rename that nobody touched what waits for: another PC's file is put here by a look
// that failed or was killed before it surveyed again, what waits is held only since the last survey, and the file is
// renamed before a look is through. The date is of before the file was put here, so the new name may be a copy. It is
// asked about, once; it went as the rename that it is before (limit 29 of ADR-037). Beside it, what asks nothing.
func TestDecision44RenamedBeforeALookSawIt(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	const first, long, since = "this PC's first look held h.md", "h.md was held long before", "h.md is held since, by what does not survey"
	const well, failed, killed = "that look ended well", "that look failed", "that look was killed"
	for _, who := range []string{first, long, since} {
		for _, end := range []string{well, failed, killed} {
			for _, seen := range []bool{false, true} {
				name := who + "; " + end
				if seen {
					name += "; and another was through before the rename"
				}
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					if who != since {
						r.wr("h.md", "WAITS\n")
					}
					if who != first {
						r.peer("z.md", "Z\n")
						r.looks(3)
						aStep()
						r.looks(3)
					}
					aStep()
					r.peer("z.md", "Z\n", "p.md", "P\n")
					there := false
					r.syncer.fault = func(step, _ string) error { there = there || step == "recorded"; return nil }
					r.syncer.observe = func(string, string) error {
						switch {
						case there && end == failed:
							return errors.New("the disk said no")
						case there && end == killed:
							panic(crash{})
						}
						return nil
					}
					r.stoppable(func() { _ = r.once() })
					if r.syncer.fault, r.syncer.observe = nil, nil; !there {
						t.Fatal("p.md was not put here")
					}
					if who == since {
						r.wr("h.md", "WAITS\n")
						l := r.ledger(r.personal)
						if l.Held == nil {
							l.Held = map[string]bool{}
						}
						if l.Why == nil {
							l.Why = map[string]string{}
						}
						l.Held["h.md"], l.Why["h.md"] = true, whyHeld
						must23(t, l.save(r.recordsOf(r.personal)))
					}
					if seen {
						r.looks(1)
					}
					aStep()
					r.mv("p.md", "k.md")
					if end == killed {
						r.restart()
					}
					r.someLooks(5)
					asks := !seen && end != well && who != long
					if r.asks("p.md") != asks || r.removes("p.md") == asks {
						t.Fatalf("p.md is asked about %v, removed %v; %s", r.asks("p.md"), r.removes("p.md"), r.statusLines())
					}
					if asks {
						r.cmd("mine", "p.md")
						r.looks(4)
					}
					if is := r.filesOf(r.personal); is["p.md"] != "" || is["k.md"] != "P\n" || is["h.md"] != "" || len(r.errs) > 0 {
						t.Errorf("the others have %v; %q; %s", is, r.errs, r.statusLines())
					}
				})
			}
		}
	}
}
