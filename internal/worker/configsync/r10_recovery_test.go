//go:build darwin || linux

package configsync

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The reproductions of Codex round 10 of what the recovery after a stop
// concludes: R10-H1 (a deletion nobody made is published) and R9-M1 (an
// ordinary save is marked), and what the documented end of a recovery
// that waits then publishes (R10-H2).

// flushedLog follows how much of the log of sc's journal the Worker of e
// put on the disk, and returns a function that cuts the log there: what
// was appended since is lost, as by a stop of the machine.
func (e *env) flushedLog(sc *Scope) (lose func() (lost int64)) {
	at := filepath.Join(e.stateDir, ledgerDir, sc.ID, logFile)
	durable := int64(0)
	e.syncer.flushed = func() {
		if info, err := os.Stat(at); err == nil {
			durable = info.Size()
		}
	}
	return func() int64 {
		e.t.Helper()
		info, err := os.Stat(at)
		if err != nil {
			e.t.Fatal(err)
		}
		if durable == 0 || info.Size() < durable {
			e.t.Fatalf("the log holds %d bytes, %d of them flushed: the test does not run what it names", info.Size(), durable)
		}
		if err := os.Truncate(at, durable); err != nil {
			e.t.Fatal(err)
		}
		return info.Size() - durable
	}
}

// R10-H1 (TestZZLostTail, TestZZRenamedTail). A revision removes a.md and
// b.md. The machine stops right after the Worker's move of b.md: both
// moves are recorded, and what they did is lost with the end of the log.
// The file taken out of b.md is then removed from the staging directory,
// or has another name there. The head goes back to the three files. The
// removal of b.md is the Worker's: it is not published as the user's, and
// the path waits.
func TestR10ARemovalWhoseOutcomeIsLostIsNoDeletionOfTheUsers(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"removed", "renamed"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			three := map[string]string{"a.md": "A\n", "b.md": "B\n", "c.md": "C\n"}
			e, _, _ := atFirstOwn(t, three, map[string]string{"c.md": "C\n"})
			lose := e.flushedLog(e.personal)
			if !e.crashAt(justMoved, "b.md") {
				t.Fatal("the Worker did not stop after its move of b.md: the test does not run what it names")
			}
			if lose() == 0 {
				t.Fatal("the log was all on the disk: nothing is lost, and the test does not run what it names")
			}
			staged := e.stagedHolding("personal", "B\n")
			if len(staged) != 1 {
				t.Fatalf("the file taken out of b.md is at %v", staged)
			}
			var err error
			if how == "removed" {
				err = os.Remove(staged[0])
			} else {
				err = os.Rename(staged[0], filepath.Join(filepath.Dir(staged[0]), "other"))
			}
			if err != nil {
				t.Fatal(err)
			}
			e.plane.publish(e.personal, three)
			sent := len(e.plane.published)
			e.restart()
			e.someLooks(5)
			for i := sent; i < len(e.plane.published); i++ {
				t.Errorf("publication %d of the scope holds %v", i, e.plane.sentFiles(t, i))
			}
			e.holds("personal/a.md", "A\n")
			e.waits(e.personal, "b.md")
			if how == "renamed" && len(holdsUnder(t, e.path("personal"), "B\n")) != 1 {
				t.Errorf("what was taken out of b.md is not there once: %v", everything(t, e.path("personal")))
			}
		})
	}
}

// R9-M1, as round 10 has it (TestZZDown/personaltwice, sharedtwice). A
// revision removes a.md and b.md, and the Worker stops before it came to
// b.md: before its move of a.md, right after it, or right before its move
// of b.md. While it is down b.md is saved by a rename. The start that
// follows is ended too, by a stop or by an error, at the record of b.md in
// its recovery (at boundaries spread over it for the case as it
// was reported); and the one after goes to its end. The save is an ordinary
// change: nothing is marked, the save is not kept aside, and in the owner's
// own scope it is published.
func TestR10ASaveAtAPathTheWorkerHadNotComeToIsOrdinaryAfterASecondStop(t *testing.T) {
	t.Parallel()
	// ends says at which boundary (the i-th, where) the first start is
	// ended; run returns false where it had no such boundary.
	run := func(t *testing.T, kind, step, at string, crashes bool, ends func(i int, where string) bool) bool {
		e := r5Both(t)
		sc := e.personal
		if kind == "shared" {
			sc = e.shared
		}
		e.plane.scopes = []*Scope{sc}
		e.plane.publish(sc, map[string]string{"c.md": "c\n"})
		if !e.crashAt(step, at) {
			t.Fatalf("the Worker did not stop at %s %s: the test does not run what it names", step, at)
		}
		e.holds(kind+"/b.md", "b1\n")
		saveByRename(t, e.path(kind+"/b.md"), "mine\n")
		// A head that leaves b.md as it was.
		e.plane.publish(sc, map[string]string{"b.md": "b1\n", "c.md": "c\n"})
		e.restart()
		ended, i := "", 0
		e.stopAt(func(step, p string) error {
			where := step + " " + p
			i++
			if ended != "" || !ends(i-1, where) {
				return nil
			}
			ended = where
			if crashes {
				panic(crash{})
			}
			return errors.New("the disk said no")
		})
		if ended == "" {
			return false
		}
		if crashes {
			e.restart()
		}
		e.syncer.fault = nil
		e.someLooks(5)
		if got := fileHolds(t, e.path(kind+"/b.md")); got != "mine\n" {
			t.Errorf("ended at %s: b.md holds %q", ended, got)
		}
		if u := e.unsure(sc); len(u) != 0 {
			t.Errorf("ended at %s: marked %v: the Worker had not come to b.md when it stopped", ended, u)
		}
		if got := holdsUnder(t, e.path(kind), "mine\n"); len(got) != 1 {
			t.Errorf("ended at %s: the save is at %v", ended, got)
		}
		if kind == "personal" {
			e.publishedLast("b.md", "mine\n")
		}
		return true
	}
	for _, kind := range []string{"personal", "shared"} {
		for _, c := range []struct{ step, at string }{{"rename", "a.md"}, {justMoved, "a.md"}, {"rename", "b.md"}} {
			for _, crashes := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s, stopped at %s %s, then a stop %v", kind, c.step, c.at, crashes), func(t *testing.T) {
					t.Parallel()
					if !run(t, kind, c.step, c.at, crashes, func(_ int, where string) bool { return where == "journal b.md" }) {
						t.Fatal("the recovery wrote no record of b.md: the test does not run what it names")
					}
					if kind != "personal" || c.step != justMoved || !crashes {
						return
					}
					// (Every third is run: a case takes some fifty commands
					// of git.)
					for n := 2; n < 12; n += 3 {
						run(t, kind, c.step, c.at, crashes, func(i int, _ string) bool { return i == n })
					}
				})
			}
		}
	}
}

// remountedJournal has the journal left of sc name its directory with
// another device number: the same directory after a remount.
func (e *env) remountedJournal(sc *Scope) {
	e.t.Helper()
	head := e.journalHead(sc)
	root, _ := head["root"].(string)
	dev, ino, ok := strings.Cut(root, ":")
	if !ok {
		e.t.Fatalf("the journal names the root %q: the test does not run what it names", root)
	}
	head["root"] = dev + "1:" + ino
	raw, err := json.Marshal(head)
	if err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.stateDir, ledgerDir, sc.ID, journalFile), raw, 0o600); err != nil {
		e.t.Fatal(err)
	}
}

// R10-H2 (TestZZWayOut). A revision changes several files, under several
// directories and at the top, and the Worker stops in the middle of it:
// right after each of its moves, and before the record of the revision.
// The recovery then waits for a person: the file system gives no birth
// time, so the directories above the paths cannot be told; or the
// directory looks like the one of the journal after a remount. The head
// goes back to the revision before, and the person removes the journal
// with nothing compared and nothing put back: what the runbook says was
// not followed.
//
// Whatever the operation, nothing of the interrupted revision is
// published then, and no deletion: every path of the journal is as the
// revision before had it, or is marked. What the user saves meanwhile is
// published as ever, at a new path and at one of the journal's that the
// recovery had put back.
func TestR10TheWayOutPublishesNothingOfAnApplicationOfSeveralPaths(t *testing.T) {
	t.Parallel()
	before := map[string]string{"a.md": "A\n", "d/b.md": "B\n", "d/keep.md": "k\n", "e/c.md": "C\n", "e/keep.md": "k\n", "z.md": "Z\n"}
	without := func(ps ...string) map[string]string {
		out := map[string]string{}
		for p, c := range before {
			out[p] = c
		}
		for _, p := range ps {
			delete(out, p)
		}
		return out
	}
	with := func(files map[string]string, ps ...string) map[string]string {
		for _, p := range ps {
			files[p] = "other " + p + "\n"
		}
		return files
	}
	ops := []struct {
		name string
		next map[string]string
		// moves are the paths the revision changes, in order.
		moves []string
	}{
		{"replacement", with(without(), "a.md", "d/b.md", "e/c.md", "z.md"), []string{"a.md", "d/b.md", "e/c.md", "z.md"}},
		{"removal", without("a.md", "d/b.md", "e/c.md", "z.md"), []string{"a.md", "d/b.md", "e/c.md", "z.md"}},
		{"creation", with(without(), "a2.md", "d/b2.md", "e/c2.md", "z2.md"), []string{"a2.md", "d/b2.md", "e/c2.md", "z2.md"}},
		{"all three", with(without("a.md", "e/c.md"), "d/b.md", "e/c2.md", "z.md"), []string{"a.md", "d/b.md", "e/c.md", "e/c2.md", "z.md"}},
	}
	run := func(t *testing.T, kind, why string, next map[string]string, step, at string) {
		e := newEnv(t)
		sc := e.personal
		if kind == "shared" {
			sc = e.shared
		}
		e.plane.scopes = []*Scope{sc}
		e.without(kind)
		e.plane.publish(sc, before)
		e.looks(2)
		e.plane.publish(sc, next)
		if !e.crashAt(step, at) || !e.journalLeft(sc) {
			t.Fatal("the Worker did not stop with a journal: the test does not run what it names")
		}
		if why == "remounted" {
			e.remountedJournal(sc)
		}
		e.restart()
		e.someLooks(3)
		if !e.journalLeft(sc) || e.asked(sc).Waiting == "" {
			t.Fatalf("the recovery does not wait (journal left %v): the test does not run what it names", e.journalLeft(sc))
		}
		e.plane.publish(sc, before)
		for _, name := range []string{journalFile, logFile} {
			if err := os.Remove(filepath.Join(e.stateDir, ledgerDir, sc.ID, name)); err != nil {
				t.Fatal(err)
			}
		}
		e.restart()
		e.someLooks(3)
		marked := map[string]bool{}
		for _, p := range e.unsure(sc) {
			marked[p] = true
		}
		mine := ""
		if kind == "personal" {
			e.write("personal/new.md", "new\n")
			if !marked["a.md"] {
				mine = "my a\n"
				e.write("personal/a.md", mine)
			}
		}
		e.someLooks(5)
		for i := range e.plane.published {
			got := e.plane.sentFiles(t, i)
			for p, c := range before {
				if got[p] != c && (p != "a.md" || mine == "" || got[p] != mine) {
					t.Errorf("publication %d holds %q at %s; the revision before has %q", i, got[p], p, c)
				}
			}
			for p, c := range got {
				if _, was := before[p]; !was && p != "new.md" {
					t.Errorf("publication %d holds %q at %s, which nobody made here", i, c, p)
				}
			}
		}
		if kind == "personal" {
			e.publishedLast("new.md", "new\n")
			if mine != "" {
				e.publishedLast("a.md", mine)
			}
		} else if len(e.plane.published) != 0 {
			t.Errorf("%d publications of a scope that is only received", len(e.plane.published))
		}
	}
	for _, op := range ops {
		for _, why := range []string{"no birth time", "remounted"} {
			for n := range len(op.moves) + 1 {
				step, at := "record", ""
				if n < len(op.moves) {
					step, at = justMoved, op.moves[n]
				}
				if why == "no birth time" && n == 0 {
					// Only the top of the owner's own directory, which its
					// mark tells: the recovery waits for nobody.
					continue
				}
				// Every stop is run where the revision does all three (a
				// case takes some fifty commands of git). Each by itself is
				// stopped at its record, and in its middle.
				one := 1
				if why == "no birth time" {
					one = len(op.moves)
				}
				if op.name != "all three" && n != one {
					continue
				}
				t.Run(fmt.Sprintf("personal, %s, %s, stopped at %s %s", op.name, why, step, at), func(t *testing.T) {
					t.Parallel()
					run(t, "personal", why, op.next, step, at)
				})
			}
		}
		if op.name != "all three" {
			continue
		}
		t.Run("shared, "+op.name+", no birth time", func(t *testing.T) {
			t.Parallel()
			run(t, "shared", "no birth time", op.next, "record", "")
		})
	}
}

// While a path waits for a person, a path of the same application that
// could not be undone for another reason (here: the undoing of it fails
// each time) is marked too: the person may remove the journal then.
// Without a path that waits, the same failure marks nothing: the next look
// undoes the path.
func TestR10WhatIsHalfMadeIsMarkedOnlyWhileARecoveryWaitsForAPerson(t *testing.T) {
	t.Parallel()
	for _, waits := range []bool{true, false} {
		t.Run(fmt.Sprintf("waits %v", waits), func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			if waits {
				e.without("personal")
			}
			before := map[string]string{"a.md": "A\n", "d/b.md": "B\n", "d/keep.md": "k\n"}
			e.plane.publish(e.personal, before)
			e.looks(2)
			e.plane.publish(e.personal, map[string]string{"a.md": "other\n", "d/b.md": "other\n", "d/keep.md": "k\n"})
			if !e.crashAt("record", "") {
				t.Fatal("the Worker did not stop: the test does not run what it names")
			}
			e.restart()
			failed := false
			e.syncer.fault = func(step, p string) error {
				if step == "undo" && p == "a.md" {
					failed = true
					return errors.New("the disk said no")
				}
				return nil
			}
			e.someLooks(2)
			if !failed || !e.journalLeft(e.personal) {
				t.Fatalf("the undoing failed %v, a journal is left %v: the test does not run what it names", failed, e.journalLeft(e.personal))
			}
			want := "[]"
			if waits {
				want = "[a.md d/b.md]"
			}
			if got := fmt.Sprint(e.unsure(e.personal)); got != want {
				t.Fatalf("marked %s, want %s", got, want)
			}
			if waits {
				return
			}
			e.syncer.fault = nil
			e.plane.publish(e.personal, before)
			e.someLooks(3)
			if e.journalLeft(e.personal) || len(e.unsure(e.personal)) != 0 {
				t.Fatalf("a journal is left %v, marked %v", e.journalLeft(e.personal), e.unsure(e.personal))
			}
			e.holds("personal/a.md", "A\n")
			e.nothingPublished()
		})
	}
}
