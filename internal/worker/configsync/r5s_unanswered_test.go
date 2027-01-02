//go:build darwin || linux

package configsync

import (
	"context"
	"testing"
)

// The reproductions of the fourth review of P1-003J (of d02c806) on the
// Syncer's side: nothing is sent for a path that waits for the user, nor
// what was sent before it did (Codex R4-H6). The path comes to wait as decision
// 28 has it, right after an exchange: where the exchange is (the tests of
// the placement that make that moment are of these systems too).

// r5Unanswered returns a Worker of the owner's own scope whose proposal of
// a.md ("proposed") was sent and not answered, and never lands.
func r5Unanswered(t *testing.T) *env {
	t.Helper()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b1\n"})
	e.looks(2)
	e.write("personal/a.md", "proposed\n")
	e.plane.delay = func([]byte) bool { return true }
	for look := 0; look < 3 && len(e.plane.delayed) == 0; look++ {
		_ = e.once()
	}
	if len(e.plane.delayed) != 1 {
		t.Fatal("the first sending was not made")
	}
	if l := e.ledger(e.personal); len(l.proposals()) != 1 {
		t.Fatalf("%d proposals kept after the sending", len(l.proposals()))
	}
	return e
}

// r5CommandEndsUncertain is the command that makes a.md what the scope has
// (config resolve, without mine), with a save landing right after its
// exchange: the path does not hold what the command put there, and waits
// (owner decision 28).
func r5CommandEndsUncertain(t *testing.T, e *env) {
	t.Helper()
	ctx := context.Background()
	d, err := openDesk(ctx, e.stateDir)
	if err != nil {
		t.Fatal(err)
	}
	hit := false
	d.t.fault = func(step, p string) error {
		if step == justMoved && p == "a.md" && !hit {
			hit = true
			saveByRename(t, e.path("personal/a.md"), "unsigned\n")
		}
		return nil
	}
	_, _ = d.resolve(ctx, "a.md", false, false, false)
	d.close()
	if !hit {
		t.Fatal("the command moved nothing")
	}
	e.waits(e.personal, "a.md")
	e.holds("personal/a.md", "unsigned\n")
}

// sentAt returns what the publications that reached the Control Plane
// from the i-th on held at the path p, in order.
func (e *env) sentAt(from int, p string) []string {
	e.t.Helper()
	var out []string
	for i := from; i < len(e.plane.published); i++ {
		out = append(out, e.plane.sentFiles(e.t, i)[p])
	}
	return out
}

// Codex R4-H6: a proposal was sent and not answered; then its path came to
// wait for the user. The proposal is kept (it may have landed), and
// nothing is sent for that path again: not the proposal as it was either.
func TestR5S2AnUnansweredProposalIsNotSentAgainForAPathThatWaits(t *testing.T) {
	t.Parallel()
	e := r5Unanswered(t)
	r5CommandEndsUncertain(t, e)
	// The Control Plane answers again, and the Worker is started again.
	e.plane.delay = nil
	e.restart()
	attempts, published := e.plane.attempts, len(e.plane.published)
	e.someLooks(4)
	if got := e.sentAt(published, "a.md"); len(got) != 0 || e.plane.attempts != attempts {
		t.Fatalf("%d sendings while a.md waits for the user; they hold %q at a.md", e.plane.attempts-attempts, got)
	}
	e.waits(e.personal, "a.md")
	e.holds("personal/a.md", "unsigned\n")
	l := e.ledger(e.personal)
	if len(l.proposals()) != 1 || l.Files["a.md"] != sha256Hex([]byte("A\n")) {
		t.Fatalf("the evidence of the sending is not kept as it was: %d proposals, the record has %q at a.md", len(l.proposals()), l.Files["a.md"])
	}
}

// The same, with another file saved meanwhile: that one is published, by a
// commit that holds for a.md what the revision has; and once the user says
// the file here stays, it is published too.
func TestR5S2OtherChangesGoOutWhileAPathWaits(t *testing.T) {
	t.Parallel()
	e := r5Unanswered(t)
	r5CommandEndsUncertain(t, e)
	e.plane.delay = nil
	e.restart()
	published := len(e.plane.published)
	e.write("personal/b.md", "b2\n")
	e.someLooks(4)
	for _, got := range e.sentAt(published, "a.md") {
		if got != "A\n" {
			t.Fatalf("a sending holds %q at a.md, which waits for the user", got)
		}
	}
	if l := e.ledger(e.personal); l.Files["b.md"] != sha256Hex([]byte("b2\n")) || l.Files["a.md"] != sha256Hex([]byte("A\n")) {
		t.Fatalf("the record has a.md %q, b.md %q", l.Files["a.md"], l.Files["b.md"])
	}
	e.waits(e.personal, "a.md")
	e.holds("personal/a.md", "unsigned\n")

	if err := Resolve(context.Background(), e.stateDir, "a.md", true); err != nil {
		t.Fatal(err)
	}
	e.someLooks(4)
	if l := e.ledger(e.personal); l.Files["a.md"] != sha256Hex([]byte("unsigned\n")) {
		t.Fatalf("after the user chose this PC's file the record has %q at a.md", l.Files["a.md"])
	}
}
