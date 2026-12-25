//go:build darwin || linux

package configsync

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
)

// Codex R5-M3 (TestZZCrowd): answers do not come; each proposal sent comes
// to touch a path that waits for the user, as mark records it, and the next
// change, on another path, is sent as a proposal of its own beside it
// (Codex R4-H6). Eight such proposals are kept. Then the Control Plane
// answers again and the Worker is started again: a change of a file no
// proposal touches must be published. A proposal that waits is never sent
// again; it is kept only as the evidence of what may have landed
// (accepted), and the limit is of what the Worker sends and waits an
// answer for. (At a47726a nothing was sent: the eight filled the limit,
// and only a revision applied would have freed it.)
func TestR6S6ProposalsThatWaitDoNotFillTheLimit(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.looks(2)
	e.plane.delay = func([]byte) bool { return true }
	dir := filepath.Join(e.stateDir, ledgerDir, e.personal.ID)
	for i := range maxUnanswered {
		p := fmt.Sprintf("f%d.md", i)
		content := fmt.Sprintf("change %d\n", i)
		e.write("personal/"+p, content)
		sent := len(e.plane.delayed)
		for look := 0; look < 6 && len(e.plane.delayed) == sent; look++ {
			_ = e.once()
		}
		l := e.ledger(e.personal)
		if l.Proposed == nil || l.Proposed.Changes[p] == "" {
			t.Fatalf("change %d was not sent as a proposal of its own: %+v", i, l.Proposed)
		}
		// The path of the proposal just sent comes to wait for the user.
		if err := mark(map[string]conflict{p: {Mine: sha256Hex([]byte(content))}}, &l, dir); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(e.ledger(e.personal).proposals()); n != maxUnanswered {
		t.Fatalf("%d proposals kept, want %d: the test does not come to what it asks about", n, maxUnanswered)
	}
	e.plane.delay = nil
	e.restart()
	published := len(e.plane.published)
	e.write("personal/free.md", "free\n")
	e.someLooks(12)
	if got := e.sentAt(published, "free.md"); len(got) == 0 || got[len(got)-1] != "free\n" {
		t.Fatalf("free.md was not published with the Control Plane answering: %q; %d proposals kept", got, len(e.ledger(e.personal).proposals()))
	}
	// What waits stays as it was: not published, still marked.
	for i := range maxUnanswered {
		p := fmt.Sprintf("f%d.md", i)
		e.waits(e.personal, p)
		if got := e.sentAt(published, p); len(got) > 0 && got[len(got)-1] != "" {
			t.Fatalf("%s, which waits for the user, was published: %q", p, got)
		}
	}
}

// The follow-up to R5-M3 (an analysis of 789851d, not a review): nine
// proposals, each made to wait in turn, are kept; the user resolves the
// paths of the first eight and the ninth still waits. None of the eight is
// ever sent again (only the last is, B3), and the last cannot be: a
// change of a file no proposal touches must still be published with the
// Control Plane answering. (At 789851d the eight resolved counted against
// the limit again, and nothing was sent until a revision was applied.)
func TestR6S6ProposalsResolvedSinceDoNotFillTheLimit(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.looks(2)
	e.plane.delay = func([]byte) bool { return true }
	dir := filepath.Join(e.stateDir, ledgerDir, e.personal.ID)
	for i := range maxUnanswered + 1 {
		p := fmt.Sprintf("f%d.md", i)
		content := fmt.Sprintf("change %d\n", i)
		e.write("personal/"+p, content)
		sent := len(e.plane.delayed)
		for look := 0; look < 6 && len(e.plane.delayed) == sent; look++ {
			_ = e.once()
		}
		l := e.ledger(e.personal)
		if l.Proposed == nil || l.Proposed.Changes[p] == "" {
			t.Fatalf("change %d was not sent as a proposal of its own: %+v", i, l.Proposed)
		}
		if err := mark(map[string]conflict{p: {Mine: sha256Hex([]byte(content))}}, &l, dir); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(e.ledger(e.personal).proposals()); n != maxUnanswered+1 {
		t.Fatalf("%d proposals kept, want %d: the test does not come to what it asks about", n, maxUnanswered+1)
	}
	// The user takes back the first eight; the last still waits.
	for i := range maxUnanswered {
		if _, err := ResolveIn(context.Background(), e.stateDir, ScopePersonal, fmt.Sprintf("f%d.md", i), false); err != nil {
			t.Fatal(err)
		}
	}
	e.plane.delay = nil
	e.restart()
	published := len(e.plane.published)
	e.write("personal/free.md", "free\n")
	e.someLooks(12)
	if got := e.sentAt(published, "free.md"); len(got) == 0 || got[len(got)-1] != "free\n" {
		t.Fatalf("free.md was not published with the Control Plane answering: %q; %d proposals kept", got, len(e.ledger(e.personal).proposals()))
	}
	e.waits(e.personal, fmt.Sprintf("f%d.md", maxUnanswered))
}

// The same, the other way the analysis names: eight proposals made to wait,
// then a ninth, sent and refused for its content (an answer: that commit
// ends, B3). The last kept is now the eighth, whose bundle the ninth's
// replaced: it is never sent again. Once the user resolves the eight, a
// change of a file no proposal touches must be published.
func TestR6S6AProposalRefusedLeavesNoneToSendAndNothingBlocked(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.looks(2)
	e.plane.delay = func([]byte) bool { return true }
	dir := filepath.Join(e.stateDir, ledgerDir, e.personal.ID)
	for i := range maxUnanswered {
		p := fmt.Sprintf("f%d.md", i)
		content := fmt.Sprintf("change %d\n", i)
		e.write("personal/"+p, content)
		sent := len(e.plane.delayed)
		for look := 0; look < 6 && len(e.plane.delayed) == sent; look++ {
			_ = e.once()
		}
		l := e.ledger(e.personal)
		if l.Proposed == nil || l.Proposed.Changes[p] == "" {
			t.Fatalf("change %d was not sent as a proposal of its own: %+v", i, l.Proposed)
		}
		if err := mark(map[string]conflict{p: {Mine: sha256Hex([]byte(content))}}, &l, dir); err != nil {
			t.Fatal(err)
		}
	}
	// The Control Plane answers again, and refuses the next proposal for
	// what it holds.
	e.plane.delay = nil
	e.plane.answer = &Published{}
	e.write("personal/refused.md", "refused\n")
	attempts := e.plane.attempts
	for look := 0; look < 6 && e.plane.attempts == attempts; look++ {
		_ = e.once()
	}
	l := e.ledger(e.personal)
	if l.RefusedProposal == nil || l.Proposed != nil || len(l.Unanswered) != maxUnanswered {
		t.Fatalf("refused %+v, last %+v, %d kept: the test does not come to what it asks about", l.RefusedProposal, l.Proposed, len(l.Unanswered))
	}
	e.plane.answer = nil
	e.remove("personal/refused.md")
	for i := range maxUnanswered {
		if _, err := ResolveIn(context.Background(), e.stateDir, ScopePersonal, fmt.Sprintf("f%d.md", i), false); err != nil {
			t.Fatal(err)
		}
	}
	e.restart()
	published := len(e.plane.published)
	e.write("personal/free.md", "free\n")
	e.someLooks(12)
	if got := e.sentAt(published, "free.md"); len(got) == 0 || got[len(got)-1] != "free\n" {
		t.Fatalf("free.md was not published with the Control Plane answering: %q; %d proposals kept", got, len(e.ledger(e.personal).proposals()))
	}
}
