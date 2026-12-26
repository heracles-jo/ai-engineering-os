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
// ordinary save is marked). (What the end of a recovery that waits then
// publishes, R10-H2, is in r11_anew_test.go.)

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
