package configsync

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec/spectest"
)

// A refusal that no longer holds is not the report. R1 is refused; then
// what it was judged from changes (its key is shown), or the refusal ages
// past its retry time (a pack sent whole after one that was not); judged
// again it passes, and its application fails half way and cannot be
// undone. The report of that look does not arrive. With reporting back,
// the undo still blocked and R1 still the head, every report of the scope
// is the failure to undo R1, never the refusal; and so after a restart,
// the journal left. So too when, after that look, the key is withdrawn
// again inside the hour, and the old refusal holds again: the directory
// is between revisions, and the failure of the head itself is the report.
func TestARefusalThatNoLongerHoldsIsNotTheReport(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root writes anywhere")
	}
	for _, kind := range []string{"personal", "shared"} {
		for _, how := range []string{"the key shown", "the refusal an hour old", "the key withdrawn again"} {
			t.Run(kind+", "+how, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				sc := e.shared
				if kind == "personal" {
					sc = e.personal
				}
				e.plane.scopes = []*Scope{sc}
				r0 := e.plane.publish(sc, map[string]string{"a.md": "a0\n", "b.md": "b0\n"})
				e.looks(2)
				c := &clock{at: time.Now()}
				e.syncer.now = c.now
				r1 := e.plane.publish(sc, map[string]string{"a.md": "a1\n", "b.md": "b0\n", "c.md": "c1\n"})
				want := "signature.unknown_key"
				var mend func()
				after := func() {}
				if how != "the refusal an hour old" {
					keys := e.plane.keys
					e.plane.keys = map[string]ed25519.PublicKey{}
					mend = func() { e.plane.keys = keys }
					if how == "the key withdrawn again" {
						// Inside the hour: what R1 was refused for is
						// said of it again.
						after = func() { e.plane.keys = map[string]ed25519.PublicKey{} }
					}
				} else {
					want = "pack.incomplete"
					whole := e.plane.packs[r1.GitCommit]
					e.plane.packs[r1.GitCommit] = e.plane.author.PackWithout(r1.GitCommit, "b.md")
					mend = func() { e.plane.packs[r1.GitCommit] = whole; c.pass(refusalRetry) }
				}
				if got := e.reason(sc); got != want {
					t.Fatalf("refused for %q, want %q", got, want)
				}
				if l := e.ledger(sc); l.Refused == nil || l.Refused.RevisionID != r1.ID {
					t.Fatalf("the refusal was not remembered: %+v", l.Refused)
				}
				mend()
				dir := e.path(kind)
				t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
				e.syncer.retryAfter = DefaultInterval * 4 / 5
				e.syncer.fault = func(step, path string) error {
					if step == "record" {
						// The disk says no, and what was written cannot
						// be taken back either.
						if err := os.Chmod(dir, 0o555); err != nil {
							t.Error(err)
						}
						return errors.New("the disk said no")
					}
					return nil
				}
				e.plane.reportErr = errors.New("the gateway cannot be reached")
				_ = e.once()
				e.plane.reportErr = nil
				if st, ok := e.syncer.stalled[sc.ID]; !ok || st.reason != "apply.not_undone" || !e.journalLeft(sc) {
					t.Fatalf("the setup: remembered %v (%+v), journal left %v", ok, st, e.journalLeft(sc))
				}
				if l := e.ledger(sc); l.Refused == nil || l.Refused.RevisionID != r1.ID {
					t.Fatalf("the setup: the record no longer holds the refusal: %+v", l.Refused)
				}
				after()
				check := func(when string) {
					t.Helper()
					sent := len(e.plane.reports)
					for range 12 {
						_ = e.once()
						c.pass(time.Second)
					}
					var got []Report
					for _, r := range e.plane.reports[sent:] {
						if r.ScopeID == sc.ID {
							got = append(got, r)
						}
					}
					if len(got) == 0 {
						t.Fatalf("%s: nothing reported", when)
					}
					for _, r := range got {
						if !r.Failed || r.FailedRevisionID != r1.ID || r.Reason != "apply.not_undone" || r.AppliedRevisionID != r0.ID {
							t.Fatalf("%s: reported %+v; want apply.not_undone of %s, %s applied", when, got, r1.ID, r0.ID)
						}
					}
				}
				check("the looks after")
				e.syncer = e.newSyncer()
				e.syncer.retryAfter = DefaultInterval * 4 / 5
				e.syncer.now = c.now
				check("after a restart")
			})
		}
	}
}

// A refusal whose statement changed while a failure of another revision
// is remembered: R0's files cannot be written (placed in the owner's
// scope, written again in the shared one) in the look where R1 is refused
// for a key not shown; then the key is shown, inside the retry time. The
// report is the failure remembered, of R0 (R1 is not judged again before
// the time); at the retry time, the disk mended, R1 is judged and applied.
func TestARefusalThatChangedWhileAnotherFailureIsRemembered(t *testing.T) {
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
			r1 := e.plane.publish(sc, map[string]string{"x.md": "x0\n", "y.md": "y1\n"})
			keys := e.plane.keys
			e.plane.keys = map[string]ed25519.PublicKey{}
			e.syncer.fault = func(step, path string) error {
				if path == "x.md" && (step == "stage" || step == "commit") {
					return os.ErrPermission
				}
				return nil
			}
			began := c.at
			e.mustOnce()
			if got := e.last(sc); !got.Failed || got.FailedRevisionID != r1.ID || got.Reason != "signature.unknown_key" {
				t.Fatalf("the look where both failed reported %+v", got)
			}
			if st, ok := e.syncer.stalled[sc.ID]; !ok || st.head != r0.ID {
				t.Fatalf("the failure to write R0 is not remembered: %+v", st)
			}
			e.plane.keys = keys
			c.pass(time.Second)
			e.mustOnce()
			if got := e.last(sc); !got.Failed || got.FailedRevisionID != r0.ID || got.Reason != "apply.failed" || got.AppliedRevisionID != r0.ID {
				t.Fatalf("the key shown, inside the retry time: reported %+v; want the failure of R0, apply.failed", got)
			}
			e.syncer.fault = nil
			c.at = began.Add(e.syncer.retryAfter)
			e.mustOnce()
			if got := e.last(sc); got.Failed || got.AppliedRevisionID != r1.ID {
				t.Fatalf("at the retry time: reported %+v; want R1 applied", got)
			}
		})
	}
}

// The revision applied shown with another commit is refused
// (revision.replaced), and its id is the id of the revision applied. A
// failure remembered of writing the files of the revision applied again
// names that id too, and is no failure of applying the head: the refusal,
// which holds, stays the report.
func TestTheAppliedRevisionReplacedWhileItsFilesAreNotWritten(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.shared
			if kind == "personal" {
				sc = e.personal
			}
			first := *e.plane.publish(sc, map[string]string{"x.md": "x0\n", "y.md": "y0\n"})
			second := *e.plane.publish(sc, map[string]string{"x.md": "x1\n", "y.md": "y1\n"})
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
			changed := second
			changed.GitCommit = first.GitCommit
			if kind == "personal" {
				e.personal.Head = &changed
			} else {
				e.shared.Head = &changed
			}
			e.syncer.fault = func(step, path string) error {
				if path == "x.md" && (step == "stage" || step == "commit") {
					return os.ErrPermission
				}
				return nil
			}
			e.mustOnce()
			if st, ok := e.syncer.stalled[sc.ID]; !ok || st.head != second.ID {
				t.Fatalf("the failure to write the revision applied is not remembered: %+v", st)
			}
			for i := 0; i < 3; i++ {
				if got := e.last(sc); !got.Failed || got.FailedRevisionID != second.ID || got.Reason != "revision.replaced" || got.AppliedRevisionID != second.ID {
					t.Fatalf("look %d reported %+v; want the head refused, revision.replaced", i, got)
				}
				c.pass(time.Second)
				e.mustOnce()
			}
		})
	}
}

// A failure to undo that can name no revision: a journal an older Worker
// wrote (it names none), nothing applied before, and no head listed now.
// It is not sent (the Control Plane takes no failure without a revision);
// it is logged, and the look fails for the undo alone, not for a report
// refused.
func TestAFailureThatNamesNoRevisionIsNotSent(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root writes anywhere")
	}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.shared}
	e.plane.publish(e.shared, map[string]string{"a.md": "a0\n", "b.md": "b0\n"})
	dir := e.path("shared")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	e.syncer.fault = func(step, path string) error {
		if step == "record" {
			if err := os.Chmod(dir, 0o555); err != nil {
				t.Error(err)
			}
			return errors.New("the disk said no")
		}
		return nil
	}
	e.plane.reportErr = errors.New("the gateway cannot be reached")
	_ = e.once()
	e.plane.reportErr = nil
	if !e.journalLeft(e.shared) {
		t.Fatal("the setup: no journal left")
	}
	path := filepath.Join(e.stateDir, ledgerDir, e.shared.ID, journalFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var j map[string]any
	if err := json.Unmarshal(raw, &j); err != nil {
		t.Fatal(err)
	}
	delete(j, "toRevision")
	if raw, err = json.Marshal(j); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	e.shared.Head = nil
	e.syncer = e.newSyncer()
	var logs bytes.Buffer
	e.syncer.log = slog.New(slog.NewJSONHandler(&logs, nil))
	sent := len(e.plane.reports)
	err = e.once()
	if err == nil {
		t.Fatal("a look whose undo failed returned no error")
	}
	if st, ok := e.syncer.stalled[e.shared.ID]; !ok || st.head != "" || st.reason != "apply.not_undone" {
		t.Fatalf("the setup: remembered %v (%+v)", ok, st)
	}
	if n := len(e.plane.reports) - sent; n != 0 || len(e.plane.refusedReports) != 0 {
		t.Fatalf("sent %d reports, %d refused: %+v", n, len(e.plane.refusedReports), e.plane.reports[sent:])
	}
	if !strings.Contains(logs.String(), `"msg":"a failure names no revision; it is not reported"`) {
		t.Fatalf("not logged:\n%s", logs.String())
	}
	if strings.Contains(err.Error(), "report") {
		t.Fatalf("the look failed for a report: %v", err)
	}
}

// The test plane judges what the Worker sends of a report: the conflicts
// counted whole and listed by their first fifty, each count at most
// maxDrift.
func TestTheTestPlaneJudgesWhatIsSent(t *testing.T) {
	t.Parallel()
	conflicts := func(n int) []Conflict {
		var out []Conflict
		for i := range n {
			out = append(out, Conflict{Path: fmt.Sprintf("c/%03d.md", i), Mine: sha256Hex([]byte("m")), Theirs: sha256Hex([]byte("t"))})
		}
		return out
	}
	base := Report{ScopeID: spectest.ID('s', 1)}
	beyond := conflicts(maxConflicts + 1)
	beyond[maxConflicts].Mine = beyond[maxConflicts].Theirs
	within := conflicts(maxConflicts)
	within[0].Mine = within[0].Theirs
	for _, c := range []struct {
		name string
		edit func(*Report)
		ok   bool
	}{
		{"more conflicts than are listed", func(r *Report) { r.Conflicts = conflicts(maxConflicts * 3) }, true},
		{"a conflict past those listed is not judged", func(r *Report) { r.Conflicts = beyond }, true},
		{"a listed conflict the same on both sides", func(r *Report) { r.Conflicts = within }, false},
		{"a count past the most is sent as the most", func(r *Report) { r.Drift = maxDrift * 2 }, true},
		{"conflicts out of order", func(r *Report) {
			r.Conflicts = conflicts(2)
			r.Conflicts[0], r.Conflicts[1] = r.Conflicts[1], r.Conflicts[0]
		}, false},
		{"a failure that names no revision", func(r *Report) { r.Failed, r.Reason = true, "apply.failed" }, false},
	} {
		r := base
		c.edit(&r)
		if err := validReport(r); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}
