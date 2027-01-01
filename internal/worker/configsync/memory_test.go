package configsync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec/spectest"
)

// forged writes a record that a test made up as a look would that has just surveyed. (save leaves the record the date it
// had: of a made-up one that would be from before what the test did to the files.)
func (l ledger) forged(dir string) error {
	return l.write(dir, func(now time.Time) time.Time {
		workers.Store(dir, now)
		return now
	})
}

// N32: every failure of an application is held by exactly one of the two
// memories: a refusal of the revision by its verification by the ledger
// (l.Refused), anything else by the scope's memory of a failure to write
// (stalled). Either way a look before the time does not try again. With
// the product's retryAfter.
func TestEveryFailureOfAnApplicationIsHeldByOneMemory(t *testing.T) {
	t.Parallel()
	type kind struct {
		name string
		// refused: held by l.Refused; otherwise by stalled.
		refused bool
		// setup makes the head of the shared scope fail so; it returns
		// how many times the application was tried so far.
		setup func(t *testing.T, e *env) func() int
	}
	kinds := []kind{
		{name: "an error of the disk", setup: func(t *testing.T, e *env) func() int {
			n := 0
			e.syncer.fault = func(step, path string) error {
				if step == "held" && path == "a.md" {
					n++
					return os.ErrPermission
				}
				return nil
			}
			return func() int { return n }
		}},
		{name: "an operation out of its own time", setup: func(t *testing.T, e *env) func() int {
			n := 0
			e.syncer.fault = func(step, path string) error {
				if step == "record" {
					n++
					return fmt.Errorf("git: %w", context.DeadlineExceeded)
				}
				return nil
			}
			return func() int { return n }
		}},
		{name: "apply.changed_meanwhile", setup: func(t *testing.T, e *env) func() int {
			n := 0
			e.syncer.fault = func(step, path string) error {
				if step == "commit" && path == "b.md" {
					// a.md is replaced by now; d/e.md comes after b.md.
					n++
					return os.WriteFile(e.path("shared/d/e.md"), []byte(fmt.Sprintf("changed just now %d\n", n)), 0o644)
				}
				return nil
			}
			return func() int { return n }
		}},
		{name: "apply.not_undone", setup: func(t *testing.T, e *env) func() int {
			// The record says a.md held something the first revision
			// does not have: undoing cannot put it back.
			dir := filepath.Join(e.stateDir, ledgerDir, e.shared.ID)
			l := e.ledger(e.shared)
			l.Files["a.md"] = sha256Hex([]byte("not of the first revision\n"))
			if err := l.forged(dir); err != nil {
				t.Fatal(err)
			}
			e.write("shared/a.md", "not of the first revision\n")
			// The application, then the undoing of what it left (the
			// journal), each an attempt to write here.
			n := 0
			e.syncer.fault = func(step, path string) error {
				if step == "record" {
					n++
					return errors.New("the disk said no")
				}
				return nil
			}
			logs := &lockedBuffer{}
			e.syncer.log = slog.New(slog.NewJSONHandler(logs, nil))
			return func() int { return n + logs.count("an application did not end; undoing it") }
		}},
		{name: "a refusal by verification", refused: true, setup: func(t *testing.T, e *env) func() int {
			commit := e.plane.author.CommitEntries("", []spectest.Entry{{Path: "a.md", Content: "no manifest\n"}})
			e.plane.head(e.shared, commit, sha256Sum(""))
			fetched := len(e.plane.fetched)
			return func() int { return len(e.plane.fetched) - fetched }
		}},
	}
	for _, k := range kinds {
		t.Run(k.name, func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirst(t)
			c := e.clocked(2 * time.Second)
			e.syncer.retryAfter = DefaultInterval * 4 / 5
			tries := k.setup(t, e)
			began := c.at
			_ = e.once()
			if n := tries(); n != 1 {
				t.Fatalf("tried %d times", n)
			}
			l := e.ledger(e.shared)
			_, stalled := e.syncer.stalled[e.shared.ID]
			if refused := l.Refused != nil; refused != k.refused || stalled == k.refused {
				t.Fatalf("held by the ledger's refusal: %v, by the memory of a failure to write: %v", refused, stalled)
			}
			if got := e.last(e.shared); !got.Failed || got.FailedRevisionID != e.shared.Head.ID {
				t.Fatalf("the report: %+v", got)
			}
			// Looks for other reasons, a second apart, before the time.
			for c.at.Add(time.Second).Before(began.Add(e.syncer.retryAfter)) {
				c.pass(time.Second)
				e.write("personal/elsewhere.md", "x\n")
				_ = e.once()
			}
			if n := tries(); n != 1 {
				t.Fatalf("tried %d times before the time", n)
			}
			if k.refused {
				return
			}
			c.at = began.Add(e.syncer.retryAfter)
			_ = e.once()
			if n := tries(); n != 2 {
				t.Fatalf("tried %d times at the time", n)
			}
			// Failing again is remembered again.
			c.pass(time.Second)
			_ = e.once()
			if n := tries(); n != 2 {
				t.Fatalf("tried %d times a second after the time", n)
			}
		})
	}
}

// N33: the first failure of a look is the report of its scope, for both
// kinds of scope: a newer head refused by its verification, beside files
// of the revision followed that cannot be written (placed in the owner's
// scope, written again in the shared one), stays the report in the look
// where both happen, in a look while the failure to write is remembered,
// and in the look after that memory ends.
func TestTheFirstFailureOfALookIsTheReport(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.shared
			if kind == "personal" {
				sc = e.personal
			}
			e.plane.publish(sc, map[string]string{"x.md": "x0\n", "y.md": "y0\n"})
			e.looks(2)
			c := e.clocked(2 * time.Second)
			e.syncer.retryAfter = DefaultInterval * 4 / 5
			if kind == "personal" {
				// x.md was never put here (ledger.Unplaced).
				e.remove("personal/x.md")
				l := e.ledger(e.personal)
				l.Unplaced = map[string]bool{"x.md": true}
				if err := l.forged(filepath.Join(e.stateDir, ledgerDir, e.personal.ID)); err != nil {
					t.Fatal(err)
				}
			} else {
				e.remove("shared/x.md")
			}
			commit := e.plane.author.CommitEntries("", []spectest.Entry{{Path: "x.md", Content: "no manifest\n"}})
			e.plane.head(sc, commit, sha256Sum(""))
			refused := sc.Head.ID
			writes := 0
			e.syncer.fault = func(step, path string) error {
				if path == "x.md" && (step == "stage" || step == "commit") {
					writes++
					return os.ErrPermission
				}
				return nil
			}
			want := func(when string) {
				t.Helper()
				if got := e.last(sc); !got.Failed || got.FailedRevisionID != refused || got.Reason != "manifest.missing" {
					t.Fatalf("%s: the report %+v", when, got)
				}
			}
			began := c.at
			e.mustOnce()
			if writes != 1 {
				t.Fatalf("%d writes in the look where both failed", writes)
			}
			want("the look where both failed")
			c.pass(time.Second)
			e.mustOnce()
			if writes != 1 {
				t.Fatalf("%d writes while the failure was remembered", writes)
			}
			want("a look while the failure to write is remembered")
			c.at = began.Add(e.syncer.retryAfter)
			e.mustOnce()
			if writes != 2 {
				t.Fatalf("%d writes once the memory ended", writes)
			}
			want("the look after the memory ended")
		})
	}
}

// N33: the report of a look is what the state of the scope is at that
// look. R0 is applied; R1 is refused by its verification
// (manifest.missing), and a file of R0 cannot be written in the same look;
// that look's report does not arrive. Before the retry time the head is
// R2. The next look reports the failure remembered, of R0 (apply.failed):
// R1 is no longer the head, and its refusal is not sent again. At the
// retry time, with the disk mended, R2 is applied and so reported.
func TestAReportSaysTheStateOfItsLook(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.shared
			if kind == "personal" {
				sc = e.personal
			}
			r0 := e.plane.publish(sc, map[string]string{"x.md": "x0\n", "y.md": "y0\n"})
			e.looks(2)
			c := e.clocked(2 * time.Second)
			e.syncer.retryAfter = DefaultInterval * 4 / 5
			if kind == "personal" {
				e.remove("personal/x.md")
				l := e.ledger(e.personal)
				l.Unplaced = map[string]bool{"x.md": true}
				if err := l.forged(filepath.Join(e.stateDir, ledgerDir, e.personal.ID)); err != nil {
					t.Fatal(err)
				}
			} else {
				e.remove("shared/x.md")
			}
			commit := e.plane.author.CommitEntries("", []spectest.Entry{{Path: "x.md", Content: "no manifest\n"}})
			e.plane.head(sc, commit, sha256Sum(""))
			r1 := sc.Head.ID
			e.syncer.fault = func(step, path string) error {
				if path == "x.md" && (step == "stage" || step == "commit") {
					return os.ErrPermission
				}
				return nil
			}
			held := func() []Report {
				var out []Report
				for _, r := range e.plane.reports {
					if r.ScopeID == sc.ID {
						out = append(out, r)
					}
				}
				return out
			}
			before := len(held())
			began := c.at
			e.plane.reportErr = errors.New("the gateway cannot be reached")
			_ = e.once()
			e.plane.reportErr = nil
			if n := len(held()); n != before {
				t.Fatalf("look 1: the plane holds %d more reports", n-before)
			}
			r2 := e.plane.publish(sc, map[string]string{"x.md": "x0\n", "y.md": "y0\n", "z.md": "z0\n"})
			c.pass(time.Second)
			_ = e.once()
			got := held()[before:]
			if len(got) != 1 || !got[0].Failed || got[0].FailedRevisionID != r0.ID || got[0].Reason != "apply.failed" || got[0].AppliedRevisionID != r0.ID {
				t.Fatalf("look 2 (R2 the head, R0 not written): the plane holds %+v; want the failure of R0, apply.failed", got)
			}
			for _, r := range got {
				if r.FailedRevisionID == r1 {
					t.Fatalf("the refusal of R1, no longer the head, was sent: %+v", r)
				}
			}
			e.syncer.fault = nil
			c.at = began.Add(e.syncer.retryAfter)
			e.mustOnce()
			if last := e.last(sc); last.Failed || last.AppliedRevisionID != r2.ID {
				t.Fatalf("look 3 (the retry time, the disk mended): the plane holds %+v", last)
			}
		})
	}
}

// Files of the revision followed that are written where none is (placed
// in the owner's scope, written again in the shared one): one that
// somebody puts there meanwhile is theirs, left as it is, and the others
// are written in the same look; that is no failure. Any other error,
// typed or not, is a failure to write: apply.failed, remembered.
func TestAFileWrittenMeanwhileWhereOneIsPutIsLeft(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		for _, how := range []string{"somebody put a file there", "another error with a rule"} {
			t.Run(kind+", "+how, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				sc := e.shared
				if kind == "personal" {
					sc = e.personal
				}
				e.plane.publish(sc, map[string]string{"a.md": "a0\n", "b.md": "b0\n", "x.md": "x0\n"})
				e.looks(2)
				e.syncer.retryAfter = DefaultInterval * 4 / 5
				e.remove(kind + "/a.md")
				e.remove(kind + "/b.md")
				if kind == "personal" {
					// Never put here (ledger.Unplaced): placed.
					l := e.ledger(e.personal)
					l.Unplaced = map[string]bool{"a.md": true, "b.md": true}
					if err := l.forged(filepath.Join(e.stateDir, ledgerDir, e.personal.ID)); err != nil {
						t.Fatal(err)
					}
				}
				e.syncer.fault = func(step, path string) error {
					if step == "commit" && path == "a.md" {
						if how == "another error with a rule" {
							return refuse("path.reserved")
						}
						return os.WriteFile(e.path(kind+"/a.md"), []byte("theirs\n"), 0o644)
					}
					return nil
				}
				reports := len(e.plane.reports)
				_ = e.once()
				_, stalled := e.syncer.stalled[sc.ID]
				got := e.last(sc)
				if how == "another error with a rule" {
					if len(e.plane.reports) == reports || !got.Failed || got.Reason != "apply.failed" || !stalled {
						t.Fatalf("the report %+v, remembered %v", got, stalled)
					}
					return
				}
				if got.Failed || stalled {
					t.Fatalf("the report %+v, remembered %v", got, stalled)
				}
				for p, want := range map[string]string{"a.md": "theirs\n", "b.md": "b0\n"} {
					if raw, err := os.ReadFile(e.path(kind + "/" + p)); err != nil || string(raw) != want {
						t.Fatalf("%s: %q, %v", p, raw, err)
					}
				}
			})
		}
	}
}

// While a failure to write is remembered, the scope is reported failed,
// as the look that failed reported it, until that report arrives: a look
// in the memory sends it when the report of the look that failed did not
// arrive, and sends nothing when it did. For every failure the memory
// holds, whatever way the look in the memory leaves the scope.
func TestARememberedFailureIsReportedUntilItArrives(t *testing.T) {
	t.Parallel()
	type kind struct {
		name  string
		scope func(e *env) *Scope
		// setup makes the next look fail so.
		setup func(t *testing.T, e *env)
	}
	unwritable := func(e *env, path string) {
		e.syncer.fault = func(step, p string) error {
			if p == path && (step == "stage" || step == "commit") {
				return os.ErrPermission
			}
			return nil
		}
	}
	shared := func(e *env) *Scope { return e.shared }
	kinds := []kind{
		{"an application undone", shared, func(t *testing.T, e *env) {
			e.syncer.fault = func(step, path string) error {
				if step == "held" && path == "a.md" {
					return os.ErrPermission
				}
				return nil
			}
		}},
		{"apply.changed_meanwhile", shared, func(t *testing.T, e *env) {
			n := 0
			e.syncer.fault = func(step, path string) error {
				if step == "commit" && path == "b.md" {
					n++
					return os.WriteFile(e.path("shared/d/e.md"), []byte(fmt.Sprintf("changed just now %d\n", n)), 0o644)
				}
				return nil
			}
		}},
		{"apply.not_undone, the journal left", shared, func(t *testing.T, e *env) {
			dir := filepath.Join(e.stateDir, ledgerDir, e.shared.ID)
			l := e.ledger(e.shared)
			l.Files["a.md"] = sha256Hex([]byte("not of the first revision\n"))
			if err := l.forged(dir); err != nil {
				t.Fatal(err)
			}
			e.write("shared/a.md", "not of the first revision\n")
			e.syncer.fault = func(step, path string) error {
				if step == "record" {
					// What was taken out of a.md's place is gone too.
					if err := os.RemoveAll(e.path("shared/" + tmpDir)); err != nil {
						t.Fatal(err)
					}
					return errors.New("the disk said no")
				}
				return nil
			}
		}},
		{"files of the revision that cannot be placed", func(e *env) *Scope { return e.personal }, func(t *testing.T, e *env) {
			e.remove("personal/a.md")
			l := e.ledger(e.personal)
			l.Unplaced = map[string]bool{"a.md": true}
			if err := l.forged(filepath.Join(e.stateDir, ledgerDir, e.personal.ID)); err != nil {
				t.Fatal(err)
			}
			unwritable(e, "a.md")
		}},
		{"files of the shared revision that cannot be written again", shared, func(t *testing.T, e *env) {
			e.remove("shared/c.md")
			unwritable(e, "c.md")
		}},
	}
	for _, k := range kinds {
		for _, mode := range []string{"the report lost", "the report arrived", "the report lost until the retry", "the report arrived and its answer was lost"} {
			arrives, lostLonger, ackLost := mode == "the report arrived", mode == "the report lost until the retry", mode == "the report arrived and its answer was lost"
			if lostLonger && k.name == "apply.changed_meanwhile" {
				// Its retry does not fail.
				continue
			}
			if ackLost && k.name == "apply.not_undone, the journal left" {
				// What it failed of is not mended by the retry (what a.md
				// held before is gone).
				continue
			}
			name := k.name + ", " + mode
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				var e *env
				if k.name == "files of the revision that cannot be placed" {
					e = newEnv(t)
					e.plane.publish(e.personal, map[string]string{"a.md": "a0\n", "x.md": "x0\n"})
					e.looks(2)
				} else if k.name == "files of the shared revision that cannot be written again" {
					e = newEnv(t)
					e.plane.publish(e.shared, map[string]string{"c.md": "c0\n", "x.md": "x0\n"})
					e.looks(2)
				} else {
					e, _, _ = atFirst(t)
				}
				sc := k.scope(e)
				c := e.clocked(2 * time.Second)
				e.syncer.retryAfter = DefaultInterval * 4 / 5
				k.setup(t, e)
				reports := len(e.plane.reports)
				switch {
				case ackLost:
					e.plane.ackLost = errors.New("the answer did not come")
				case !arrives:
					e.plane.reportErr = errors.New("the gateway cannot be reached")
				}
				began := c.at
				_ = e.once()
				if _, ok := e.syncer.stalled[sc.ID]; !ok {
					t.Fatal("the failure is not remembered")
				}
				if ackLost {
					// The failure arrived, its answer did not. What it
					// failed of is mended; the look at the retry time
					// finds the scope well, and that is what the plane
					// holds: the report of a look is sent whatever the
					// one before it, whose arrival is not known.
					if got := e.last(sc); !got.Failed {
						t.Fatalf("the report of the look that failed: %+v", got)
					}
					e.plane.ackLost = nil
					e.syncer.fault = nil
					c.at = began.Add(e.syncer.retryAfter)
					_ = e.once()
					if got := e.last(sc); got.Failed {
						t.Fatalf("the scope is well again, and the plane holds %+v", got)
					}
					return
				}
				var first Report
				if arrives {
					first = e.last(sc)
					if !first.Failed || len(e.plane.reports) == reports {
						t.Fatalf("the report of the look that failed: %+v", first)
					}
				}
				want := map[string]string{
					"an application undone":                                     "apply.failed",
					"apply.changed_meanwhile":                                   "apply.changed_meanwhile",
					"apply.not_undone, the journal left":                        "apply.not_undone",
					"files of the revision that cannot be placed":               "apply.failed",
					"files of the shared revision that cannot be written again": "apply.failed",
				}[k.name]
				if lostLonger {
					// The look in the memory does not reach the gateway
					// either; the retry fails again, and its report is the
					// first to arrive.
					c.pass(time.Second)
					_ = e.once()
					e.plane.reportErr = nil
					sent := len(e.plane.reports)
					c.at = began.Add(e.syncer.retryAfter)
					_ = e.once()
					var got []Report
					for _, r := range e.plane.reports[sent:] {
						if r.ScopeID == sc.ID {
							got = append(got, r)
						}
					}
					if len(got) != 1 || !got[0].Failed || got[0].Reason != want {
						t.Fatalf("the retry, failing again, sent %+v; want one failed report, %s", got, want)
					}
					return
				}
				e.plane.reportErr = nil
				sent := len(e.plane.reports)
				c.pass(time.Second)
				_ = e.once()
				var again []Report
				for _, r := range e.plane.reports[sent:] {
					if r.ScopeID == sc.ID {
						again = append(again, r)
					}
				}
				// The retry fails again, the same way: what arrived is not
				// sent again, and the failure is remembered again.
				retry := func() {
					t.Helper()
					if k.name == "apply.changed_meanwhile" {
						// d/e.md is a file changed here by then, kept: the
						// retry applies the rest.
						return
					}
					sent := len(e.plane.reports)
					c.at = began.Add(e.syncer.retryAfter)
					_ = e.once()
					for _, r := range e.plane.reports[sent:] {
						if r.ScopeID == sc.ID {
							t.Fatalf("the retry sent %+v", r)
						}
					}
					if st, ok := e.syncer.stalled[sc.ID]; !ok || !st.until.Equal(c.at.Add(e.syncer.retryAfter)) {
						t.Fatalf("the retry's failure is not remembered: %+v", st)
					}
				}
				if arrives {
					if len(again) != 0 {
						t.Fatalf("sent again: %+v (first %+v)", again, first)
					}
					retry()
					return
				}
				if len(again) != 1 || !again[0].Failed || again[0].FailedRevisionID == "" {
					t.Fatalf("the look in the memory sent %+v", again)
				}
				defer retry()
				// As the look that failed would have.
				if again[0].Reason != want {
					t.Fatalf("the look in the memory sent %+v, want the reason %s", again[0], want)
				}
			})
		}
	}
}

// F4, N39: a revision of a scope is applied half way and cannot be undone;
// the report of that look does not arrive; the Worker is started again,
// with the head as it was or moved on meanwhile (the failure is
// remembered anew). The scope is reported failed once, as the Control
// Plane takes it: naming the revision the journal was applying, by the
// rule of an application not undone, and the revision applied before
// (none, when there was none). A journal an older Worker wrote names no
// revision: the failure names the head.
func TestNothingAppliedAndNotUndoneIsReported(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root writes anywhere")
	}
	for _, c := range []struct {
		kind                                   string
		appliedBefore, headMoved, olderJournal bool
	}{
		{"shared", true, false, false}, {"shared", false, false, false},
		{"shared", true, true, false}, {"shared", false, true, false},
		{"shared", false, false, true}, {"shared", false, true, true},
		{"personal", false, true, false}, {"personal", true, true, false},
	} {
		t.Run(fmt.Sprintf("%s, applied before %v, the head moved %v, a journal of an older Worker %v", c.kind, c.appliedBefore, c.headMoved, c.olderJournal), func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.shared
			if c.kind == "personal" {
				sc = e.personal
			}
			var head *Revision
			applied := ""
			if c.appliedBefore {
				applied = e.plane.publish(sc, map[string]string{"x.md": "x0\n"}).ID
				e.looks(2)
				head = e.plane.publish(sc, map[string]string{"x.md": "x0\n", "a.md": "a0\n", "b.md": "b0\n"})
			} else {
				head = e.plane.publish(sc, map[string]string{"a.md": "a0\n", "b.md": "b0\n"})
			}
			dir := e.path(c.kind)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
			e.syncer.retryAfter = DefaultInterval * 4 / 5
			e.syncer.fault = func(step, path string) error {
				if step == "record" {
					// The disk says no, and what was written cannot be
					// taken back either.
					if err := os.Chmod(dir, 0o555); err != nil {
						t.Error(err)
					}
					return errors.New("the disk said no")
				}
				return nil
			}
			e.plane.reportErr = errors.New("the gateway cannot be reached")
			_ = e.once()
			st, stalled := e.syncer.stalled[sc.ID]
			if !stalled || st.reason != "apply.not_undone" || !e.journalLeft(sc) {
				t.Fatalf("the setup: remembered %v (%+v), journal left %v", stalled, st, e.journalLeft(sc))
			}
			want := head.ID
			if c.olderJournal {
				path := filepath.Join(e.stateDir, ledgerDir, sc.ID, journalFile)
				raw, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				var j map[string]any
				if err := json.Unmarshal(raw, &j); err != nil || j["toRevision"] != head.ID {
					t.Fatalf("the journal: %v, %v", j, err)
				}
				delete(j, "toRevision")
				if raw, err = json.Marshal(j); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, raw, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if c.headMoved {
				moved := e.plane.publish(sc, map[string]string{"c.md": "c0\n"})
				if c.olderJournal {
					want = moved.ID
				}
			}
			// Started again; the gateway is back; the directory still
			// cannot be written.
			e.plane.reportErr = nil
			e.syncer = e.newSyncer()
			e.syncer.retryAfter = DefaultInterval * 4 / 5
			clock := &clock{at: time.Now()}
			e.syncer.now = clock.now
			sent := len(e.plane.reports)
			for range 12 {
				_ = e.once()
				clock.pass(time.Second)
			}
			var got []Report
			for _, r := range e.plane.reports[sent:] {
				if r.ScopeID == sc.ID {
					got = append(got, r)
				}
			}
			if len(got) != 1 || !got[0].Failed || got[0].Reason != "apply.not_undone" || got[0].FailedRevisionID != want || got[0].AppliedRevisionID != applied {
				t.Fatalf("the scope, half applied and not undone, was reported %+v; want once, apply.not_undone of %s, %q applied", got, want, applied)
			}
		})
	}
}
