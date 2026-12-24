package configsync

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The reproductions of the fourth review of P1-003J (of d02c806) on the
// Syncer's side: what a refusal of who sends holds back (Codex R4-M7,
// Claude R4-L1), and the bundle kept of a proposal (Codex §7).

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

// The two ways of sending know the same refusal. A proposal that was not
// answered is sent again as it was while the directory holds other changes
// (here: the file saved once more), and that sending is refused for who
// sends. Then its bundle is gone (B 5), so that the next look builds the
// changes of the directory anew: the same changes on the same revision as
// when the refusal came. Nothing is sent.
func TestR5S4BothWaysOfSendingHoldTheSameRefusal(t *testing.T) {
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
	// Saved again. With no answer the proposal is sent again as it was at
	// each look; after these the save is a change that may be sent.
	e.write("personal/a.md", "2\n")
	for range 3 {
		_ = e.once()
		c.pass(5 * time.Second)
	}
	// Now an answer comes: refused for who sends.
	e.plane.delay = nil
	e.plane.answer = &Published{Violations: []Violation{{Rule: forbidden}}}
	before := e.plane.attempts
	_ = e.once()
	c.pass(5 * time.Second)
	if e.plane.attempts != before+1 {
		t.Fatalf("%d sendings at the look the answer came", e.plane.attempts-before)
	}
	if rp := e.ledger(e.personal).RefusedProposal; rp == nil || rp.Rule != forbidden {
		t.Fatalf("the refusal is not remembered: %+v", rp)
	}
	if err := os.Remove(filepath.Join(e.stateDir, ledgerDir, e.personal.ID, sentFile)); err != nil {
		t.Fatal(err)
	}
	before = e.plane.attempts
	for range 4 {
		_ = e.once()
		c.pass(5 * time.Second)
	}
	if n := e.plane.attempts - before; n != 0 {
		t.Fatalf("%d sendings of the same changes on the same revision after they were refused for who sends", n)
	}
}

// Codex §7: once no proposal waits for an answer, the bundle kept to send
// one again is of no use and does not stay.
func TestR5S6TheKeptBundleGoesWhenNothingWaitsForAnAnswer(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "0\n"})
	e.looks(2)
	e.write("personal/a.md", "1\n")
	e.looks(3)
	if n := len(e.plane.published); n != 1 {
		t.Fatalf("published %d times", n)
	}
	if l := e.ledger(e.personal); len(l.proposals()) != 0 {
		t.Fatalf("%d proposals wait for an answer", len(l.proposals()))
	}
	if _, err := os.Lstat(filepath.Join(e.stateDir, ledgerDir, e.personal.ID, sentFile)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the bundle of a proposal that was answered is still kept (%v)", err)
	}
}

// While a proposal waits for its answer, its bundle stays: it is what is
// sent again.
func TestR5S6TheKeptBundleStaysWhileAProposalWaits(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "0\n"})
	e.looks(2)
	e.write("personal/a.md", "1\n")
	e.plane.delay = func([]byte) bool { return true }
	e.someLooks(4)
	l := e.ledger(e.personal)
	if len(l.proposals()) == 0 {
		t.Fatal("no proposal waits for an answer")
	}
	last := l.proposals()[len(l.proposals())-1]
	if _, ok := sentBundle(filepath.Join(e.stateDir, ledgerDir, e.personal.ID), last.Commit); !ok {
		t.Fatal("the bundle of the proposal that waits is not kept")
	}
}
