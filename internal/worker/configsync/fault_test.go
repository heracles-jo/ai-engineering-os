package configsync

import (
	"errors"
	"testing"
	"time"
)

// A fault of the server is no refusal. The Worker keeps the changes, says that
// they wait, and sends them again at each interval and not in between, for as
// long as it lasts: also past the hour a refusal is remembered. Nothing is
// written down against them. When it is over they are published, once.
func TestAFaultOfTheServerIsNoRefusal(t *testing.T) {
	t.Parallel()
	e, other := twoPCs(t, map[string]string{"notes.md": "v1\n", "gone.md": "g\n"})
	head := e.personal.Head
	c := e.clocked(0)
	e.syncer.retryAfter = time.Minute
	e.write("personal/notes.md", "v2\n")
	e.remove("personal/gone.md")
	e.mustOnce()
	e.plane.publishErr = errors.New("rpc error: code = Unavailable")
	tries := int(refusalRetry/time.Minute) + 10
	for i := 1; i <= tries; i++ {
		e.looks(2)
		if e.plane.attempts != i {
			t.Fatalf("after %d intervals it was sent %d times", i, e.plane.attempts)
		}
		c.pass(time.Minute)
	}
	if l := e.ledger(e.personal); l.RefusedProposal != nil || len(l.RefusedFiles) != 0 {
		t.Errorf("written down as refused: %+v, %+v", l.RefusedProposal, l.RefusedFiles)
	}
	e.wantReport(e.personal, Report{AppliedRevisionID: head.ID, Drift: 2, Pending: 2})
	e.wantFiles(map[string]string{"personal/notes.md": "v2\n"})

	e.plane.publishErr = nil
	for range 5 {
		e.looks(2)
		c.pass(time.Minute)
	}
	if len(e.plane.published) != 1 || e.personal.Head.Seq != head.Seq+1 {
		t.Errorf("published %d times, the head is revision %d", len(e.plane.published), e.personal.Head.Seq)
	}
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
	other.mustOnce()
	other.wantFiles(map[string]string{"personal/notes.md": "v2\n"})
}

// The server published the changes and its answer was a fault, or none came. The
// Worker finds its own commit at the head: it sends nothing again, and has no
// conflict with itself.
func TestWhatWasPublishedWithoutAnAnswerIsNotSentAgain(t *testing.T) {
	t.Parallel()
	e, other := twoPCs(t, map[string]string{"notes.md": "v1\n", "gone.md": "g\n"})
	seq := e.personal.Head.Seq
	c := e.clocked(0)
	e.syncer.retryAfter = time.Minute
	e.write("personal/notes.md", "v2\n")
	e.remove("personal/gone.md")
	e.mustOnce()
	e.plane.loseAnswer = true
	e.mustOnce()
	e.plane.loseAnswer = false
	for range 5 {
		e.looks(2)
		c.pass(time.Minute)
	}
	if e.plane.attempts != 1 || e.personal.Head.Seq != seq+1 {
		t.Errorf("sent %d times, the head is revision %d", e.plane.attempts, e.personal.Head.Seq)
	}
	if l := e.ledger(e.personal); len(l.Conflicts) != 0 || l.Proposed != nil || l.RefusedProposal != nil {
		t.Errorf("the record: %+v", l)
	}
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
	want := map[string]string{"personal/notes.md": "v2\n"}
	e.wantFiles(want)
	other.mustOnce()
	other.wantFiles(want)
}
