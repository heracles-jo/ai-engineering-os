//go:build darwin || linux

package configsync

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The way out of a recovery that waits (the file system gives no birth
// time: TestR9WithNoBirthTimeAJournalLeftByAStopWaitsForAPerson) is that
// a person removes the journal. The record of the scope still tells the
// revision before the one that was being applied, and the directory holds
// that application half made: a file the Worker took out is not at its
// path, a file it placed is.
//
// What must not come of it: that the half made application is read as
// what the user did here and is published, so that a file the Worker took
// out is deleted on every other PC, or a content the scope has left since
// comes back. The table is every such path: a removal, a replacement and
// a creation, stopped before and after its move, in both scopes, under a
// directory and (the shared scope: the owner's own directory has its
// mark, and does not wait) at the top, with the head as it was and moved
// back to the revision before while the recovery waited.
//
//   - The owner's own scope: a path the Worker had moved is marked in the
//     record while the recovery waits, and the mark outlives the journal:
//     nothing is published from the path and nothing is put there until
//     the user resolves it ('config resolve'). A path the Worker had not
//     moved yet does not wait at all: nothing of the application is
//     there, and the recovery ends by itself.
//   - The shared scope is only received: nothing is published from it.
//     What its record has and the directory lacks is written again.
//
// What the way out leaves to the person, in the shared scope and only
// when the head moved while the recovery waited (pinned here, the rows
// "left"): a file the Worker had placed stays. Where the scope still has
// a file at the path, the status counts it as a file changed here, and
// the scope's file is written once the person removes it (no command
// resolves a file changed in the shared directory); where the scope has
// none there any more, it stays as a file of the user's would, and no
// status shows it. The copy of the journal says which paths those are.
func TestR9TheWayOutOfAWaitingRecoveryPublishesNothingOfTheApplication(t *testing.T) {
	t.Parallel()
	type cell struct{ kind, level, op, stop, head string }
	var cells []cell
	for _, kind := range []string{"personal", "shared"} {
		for _, level := range []string{"", "d"} {
			for _, op := range []string{"removal", "replacement", "creation"} {
				for _, stop := range []string{"commit", "after"} {
					for _, head := range []string{"stays", "moved back"} {
						if kind != "personal" || level != "" {
							cells = append(cells, cell{kind, level, op, stop, head})
						}
					}
				}
			}
		}
	}
	for _, c := range cells {
		t.Run(fmt.Sprintf("%s, under %q, a %s stopped at %s, the head %s", c.kind, c.level, c.op, c.stop, c.head), func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.shared
			if c.kind == "personal" {
				sc = e.personal
			}
			e.plane.scopes = []*Scope{sc}
			e.without(c.kind)
			at := path.Join(c.level, "a.md")
			keep := path.Join(c.level, "keep.md")
			// What the path holds in the revision before and in the one
			// applied ("": no file).
			was, becomes := "A\n", ""
			switch c.op {
			case "replacement":
				becomes = "B\n"
			case "creation":
				was, becomes = "", "N\n"
			}
			revision := func(content string) map[string]string {
				files := map[string]string{keep: "k\n"}
				if content != "" {
					files[at] = content
				}
				return files
			}
			e.plane.publish(sc, revision(was))
			e.looks(2)
			e.plane.publish(sc, revision(becomes))
			if !e.crashAt(c.stop, at) || !e.journalLeft(sc) {
				t.Fatal("the Worker did not stop with a journal: the test does not run what it names")
			}
			stopped := was
			if c.stop == "after" {
				stopped = becomes
			}
			if got := fileHoldsOrNone(e.path(c.kind), at); got != stopped {
				t.Fatalf("the stop left %q at the path, want %q: the test does not run what it names", got, stopped)
			}
			e.restart()
			e.someLooks(3)
			head := becomes
			if c.head == "moved back" {
				head = was
				e.plane.publish(sc, revision(was))
			}
			sent := len(e.plane.published)
			nothingSent := func(when string) {
				t.Helper()
				for i := sent; i < len(e.plane.published); i++ {
					t.Errorf("%s: publication %d of the scope holds %v", when, i, e.plane.sentFiles(t, i))
				}
			}
			if c.kind == "personal" && c.stop == "commit" {
				// Nothing of the application was at the path: nothing
				// waits, and the scope is followed.
				if e.journalLeft(sc) {
					t.Fatal("a journal is left where the Worker had moved nothing")
				}
				e.someLooks(3)
				nothingSent("no recovery waited")
				if got := fileHoldsOrNone(e.path(c.kind), at); got != head {
					t.Errorf("the path holds %q, want what the head has, %q", got, head)
				}
				return
			}
			if st := e.asked(sc); !e.journalLeft(sc) || st.Waiting == "" {
				t.Fatalf("journal left %v, the status says %q: the recovery does not wait, and the test does not run what it names", e.journalLeft(sc), st.Waiting)
			}
			// The way out.
			dir := filepath.Join(e.stateDir, ledgerDir, sc.ID)
			for _, name := range []string{journalFile, logFile} {
				if err := os.Remove(filepath.Join(dir, name)); err != nil {
					t.Fatal(err)
				}
			}
			e.restart()
			e.someLooks(5)
			nothingSent("after the way out")
			if was != "" && c.stop == "after" {
				if got := holdsUnder(t, e.path(c.kind+"/"+asideDir), was); len(got) != 1 {
					t.Errorf("what the Worker had taken out is in %v of the kept directory, want once", got)
				}
			}
			st := e.asked(sc)
			got := fileHoldsOrNone(e.path(c.kind), at)
			if c.kind == "personal" {
				// The mark outlived the journal: the path is as the stop
				// left it, and waits for the user.
				if got != stopped || len(st.Uncertain) != 1 || st.Uncertain[0].Path != at {
					t.Fatalf("the path holds %q (the stop left %q) and the status marks %v, want the path marked and as it was", got, stopped, st.Uncertain)
				}
				if _, err := ResolveIn(context.Background(), e.stateDir, ScopePersonal, at, false); err != nil {
					t.Fatalf("config resolve --theirs: %v", err)
				}
				e.restart()
				e.someLooks(3)
				nothingSent("after the path was resolved for the scope's content")
				if got := fileHoldsOrNone(e.path(c.kind), at); got != head {
					t.Errorf("resolved, the path holds %q, want what the head has, %q", got, head)
				}
				if st := e.asked(sc); len(st.Uncertain) != 0 {
					t.Errorf("resolved, the status still marks %v", st.Uncertain)
				}
				return
			}
			left := c.stop == "after" && c.head == "moved back" && becomes != ""
			switch {
			case !left:
				if got != head || st.Drift != 0 {
					t.Errorf("the path holds %q and %d file(s) differ, want what the head has, %q", got, st.Drift, head)
				}
			case was != "":
				// Left: the Worker's file of the revision that was being
				// applied, where the head has the file of the revision
				// before again. Shown as a file changed here.
				if got != becomes || st.Drift != 1 {
					t.Fatalf("the path holds %q and %d file(s) differ; the limit this test pins (%q stays, shown as changed here) is gone: say so in ADR-037", got, st.Drift, becomes)
				}
				// No command resolves a file changed in the shared
				// directory (it is only received): the person removes
				// it, and the next look writes the scope's file.
				if _, err := ResolveIn(context.Background(), e.stateDir, ScopeShared, at, false); err == nil {
					t.Fatal("config resolve --shared --theirs took a path that is not marked: the way to end this changed; say so in RECOVERY.md")
				}
				if err := os.Remove(e.path(c.kind + "/" + at)); err != nil {
					t.Fatal(err)
				}
				e.someLooks(3)
				if got, st := fileHoldsOrNone(e.path(c.kind), at), e.asked(sc); got != head || st.Drift != 0 {
					t.Errorf("the file removed, the path holds %q and %d file(s) differ, want what the head has, %q", got, st.Drift, head)
				}
			default:
				// Left: the Worker's file, where the head has none any
				// more. No status shows it.
				if got != becomes || st.Drift != 0 {
					t.Fatalf("the path holds %q and %d file(s) differ; the limit this test pins (%q stays, shown nowhere) is gone: say so in ADR-037", got, st.Drift, becomes)
				}
			}
		})
	}
}

// stampedAhead has the file system of the scope's directory say, of that
// directory and of every one in it, that it was made at until: a time
// later than now, as of directories made while the clock was ahead, or
// before the clock was set back.
func (e *env) stampedAhead(kind string, until time.Time) {
	e.t.Helper()
	name := e.path(kind)
	birthless.Store(name, func(birth) birth { return birth{at: until, known: true} })
	e.t.Cleanup(func() { birthless.Delete(name) })
}

// A directory stamped as made later than now is not one "made after the
// application began": its stamp says nothing. Were it taken so, nothing
// would be applied in a scope whose directory was made while the clock
// was ahead until the clock passed the stamp, a day for a clock a day
// ahead, with nothing but a failed application at every look to show
// for it. (So did the build that first read the birth times: it refused
// to begin in such a directory, and refused every path under such a
// directory as changed meanwhile.) The revision is applied: such a time
// is no time, and the run that began the journal goes on by the
// identity, as where the file system gives no birth time.
func TestR9ADirectoryStampedLaterThanNowIsAppliedTo(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.shared
			if kind == "personal" {
				sc = e.personal
			}
			e.plane.scopes = []*Scope{sc}
			e.plane.publish(sc, map[string]string{"a.md": "A\n", "d/b.md": "b\n"})
			e.looks(2)
			e.stampedAhead(kind, time.Now().Add(24*time.Hour))
			e.plane.publish(sc, map[string]string{"a.md": "A2\n", "d/b.md": "b2\n", "d/c.md": "c\n"})
			if err := e.once(); err != nil {
				t.Fatalf("the look: %v", err)
			}
			if r := e.last(sc); r.Failed || r.Reason != "" {
				t.Fatalf("the report: %+v; want the revision applied", r)
			}
			e.holds(kind+"/a.md", "A2\n")
			e.holds(kind+"/d/b.md", "b2\n")
			e.holds(kind+"/d/c.md", "c\n")
			if st := e.asked(sc); st.Waiting != "" || len(st.Uncertain) != 0 || e.journalLeft(sc) {
				t.Errorf("the status: %+v, journal left %v", st, e.journalLeft(sc))
			}
		})
	}
}

// What a stamp later than now costs: after a stop, the journal is one
// left by a run before, in a directory whose time is no evidence, as
// where the file system gives none. In the shared directory the recovery
// waits for a person, and the status says so; the owner's own directory
// has its mark, and its journal is taken up, but for the paths under a
// directory, which wait and are marked.
func TestR9AStopInADirectoryStampedLaterThanNow(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.shared
			if kind == "personal" {
				sc = e.personal
			}
			e.plane.scopes = []*Scope{sc}
			e.plane.publish(sc, map[string]string{"a.md": "A\n", "d/b.md": "b\n"})
			e.looks(2)
			e.stampedAhead(kind, time.Now().Add(24*time.Hour))
			e.plane.publish(sc, map[string]string{"a.md": "A2\n", "d/b.md": "b2\n"})
			if !e.crashAt("record", "") || !e.journalLeft(sc) {
				t.Fatal("the Worker did not stop with a journal: the test does not run what it names")
			}
			e.restart()
			e.someLooks(3)
			st := e.asked(sc)
			if !e.journalLeft(sc) || !strings.Contains(st.Waiting, "RECOVERY.md") {
				t.Fatalf("journal left %v, the status says %q; want that the recovery waits and where to read on", e.journalLeft(sc), st.Waiting)
			}
			if kind == "shared" {
				// Not taken up at all: nothing moved.
				if !strings.Contains(st.Waiting, "later than now") {
					t.Errorf("the status does not say why: %q", st.Waiting)
				}
				e.holds("shared/a.md", "A2\n")
				e.holds("shared/d/b.md", "b2\n")
				return
			}
			// The owner's own directory is known by its mark: the path at
			// the top is undone; the one under a directory waits.
			e.holds("personal/a.md", "A\n")
			e.holds("personal/d/b.md", "b2\n")
			if len(st.Uncertain) != 1 || st.Uncertain[0].Path != "d/b.md" {
				t.Errorf("the status marks %v, want d/b.md", st.Uncertain)
			}
		})
	}
}

// Limit, pinned: the stop came while the directory was stamped later than
// now, and the Worker starts again when the clock has passed the stamp.
// The stamp is then a time after the journal began, as that of a
// directory made anew is, and nothing tells the two apart: the recovery
// waits for a person (the safe side), and the status says the directory
// was made after the application began.
func TestR9LimitARecoveryAfterTheClockPassedAStampThatWasAhead(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	sc := e.shared
	e.plane.scopes = []*Scope{sc}
	e.plane.publish(sc, map[string]string{"a.md": "A\n"})
	e.looks(2)
	until := time.Now().Add(1500 * time.Millisecond)
	e.stampedAhead("shared", until)
	e.plane.publish(sc, map[string]string{"a.md": "A2\n"})
	if time.Now().After(until) {
		t.Skip("the machine was too slow for the stamp to be ahead at the stop")
	}
	if !e.crashAt("record", "") || !e.journalLeft(sc) {
		t.Fatal("the Worker did not stop with a journal: the test does not run what it names")
	}
	time.Sleep(time.Until(until) + 20*time.Millisecond)
	e.restart()
	e.someLooks(3)
	st := e.asked(sc)
	if !e.journalLeft(sc) || !strings.Contains(st.Waiting, "made after the application began") {
		t.Fatalf("journal left %v, the status says %q: the limit this test pins is gone; say so in ADR-037 and remove the test", e.journalLeft(sc), st.Waiting)
	}
	e.holds("shared/a.md", "A2\n")
}
