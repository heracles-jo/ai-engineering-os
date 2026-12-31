package configsync

import (
	"testing"
	"time"
)

// The reproductions of the fourth review of P1-003J (of d02c806) on the
// Syncer's side: what a refusal of who sends holds back (Codex R4-M7,
// Claude R4-L1).

// r5Clock gives the Syncer of e a clock the test moves: a commit says when
// it was made, to the second.
func r5Clock(e *env) *clock {
	c := &clock{at: time.Now()}
	e.syncer.now = c.now
	return c
}

// Claude R4-L1, Codex R4-M7: a first sending is refused for who sends it
// (publish.forbidden). While the directory holds the same changes on the
// same revision, they are not built and sent again at every look, whatever
// the time; another change is tried at once (round 3's N3); and after the
// retry time the same changes are tried again.
func TestR5S4ARefusedFirstSendingIsNotBuiltAgainAtEveryLook(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "0\n", "b.md": "0\n"})
	e.looks(2)
	c := r5Clock(e)
	e.write("personal/a.md", "1\n")
	e.plane.answer = &Published{Violations: []Violation{{Rule: forbidden}}}
	before := e.plane.attempts
	for range 6 {
		_ = e.once()
		c.pass(5 * time.Second)
	}
	if n := e.plane.attempts - before; n != 1 {
		t.Fatalf("%d sendings in six looks, each refused for who sends; want one", n)
	}
	if rp := e.ledger(e.personal).RefusedProposal; rp == nil || rp.Rule != forbidden {
		t.Fatalf("the refusal is not remembered: %+v", rp)
	}

	// After the retry time the same changes are tried once more.
	c.pass(refusalRetry)
	before = e.plane.attempts
	for range 3 {
		_ = e.once()
		c.pass(5 * time.Second)
	}
	if n := e.plane.attempts - before; n != 1 {
		t.Fatalf("%d sendings in three looks after the retry time; want one", n)
	}

	// Another file is saved, and the permission is back: tried at once.
	e.plane.answer = nil
	e.write("personal/b.md", "1\n")
	for range 3 {
		_ = e.once()
		c.pass(5 * time.Second)
	}
	if l := e.ledger(e.personal); l.Files["a.md"] != sha256Hex([]byte("1\n")) || l.Files["b.md"] != sha256Hex([]byte("1\n")) {
		t.Fatalf("other changes were held back by the refusal: the record has a.md %q, b.md %q", l.Files["a.md"], l.Files["b.md"])
	}
}

// A commit that was not answered is sent again and then refused for who sends.
// That is a refusal of the changes on their revision, as at a first sending:
// nothing is sent while the directory holds them, whatever commit they would be.
func TestR5S4ASendingAgainThatIsRefusedHoldsItsStatement(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "0\n"})
	e.looks(2)
	c := r5Clock(e)
	e.write("personal/a.md", "1\n")
	e.plane.delay = func([]byte) bool { return true }
	for look := 0; look < 3 && len(e.plane.delayed) == 0; look++ {
		_ = e.once()
		c.pass(5 * time.Second)
	}
	if len(e.plane.delayed) != 1 {
		t.Fatal("the first sending was not made")
	}
	e.plane.delay = nil
	e.plane.answer = &Published{Violations: []Violation{{Rule: forbidden}}}
	before := e.plane.attempts
	_ = e.once()
	if rp := e.ledger(e.personal).RefusedProposal; e.plane.attempts != before+1 || rp == nil || rp.Rule != forbidden {
		t.Fatalf("%d sendings at the look the answer came, the refusal %+v", e.plane.attempts-before, rp)
	}
	before = e.plane.attempts
	for _, wait := range []time.Duration{5 * time.Second, sameCommit, 5 * time.Second} {
		c.pass(wait) // the last two would be of another commit
		_ = e.once()
	}
	if n := e.plane.attempts - before; n != 0 {
		t.Fatalf("%d sendings of the same changes on the same revision after they were refused for who sends", n)
	}
}
