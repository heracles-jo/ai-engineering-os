//go:build darwin || linux

package configsync

import (
	"context"
	"slices"
	"testing"
)

// What the runbook says of a proposal sent and not answered when the path
// it changes is resolved since ('config resolve --theirs'): the Worker does
// not send it again, and the command cannot take it back. If it lands after
// all, the revision after holds what was sent, and this PC's choice (here
// the scope's content, taken back) follows as the revision after that
// (ADR-037 B: what was sent is the content before).
func TestR6S9AProposalSentBeforeTheirsMayStillLand(t *testing.T) {
	t.Parallel()
	e := r5Unanswered(t) // a.md "proposed\n" sent, no answer
	if _, err := ResolveIn(context.Background(), e.stateDir, ScopePersonal, "a.md", false); err != nil {
		t.Fatal(err)
	}
	e.holds("personal/a.md", "A\n")
	e.plane.delay = nil
	e.restart()
	published := len(e.plane.published)
	e.someLooks(4)
	if got := e.sentAt(published, "a.md"); len(got) != 0 {
		t.Fatalf("sent at a.md after --theirs: %q", got)
	}
	first := e.plane.delayed[0]
	if _, err := e.plane.Publish(context.Background(), first.scopeID, first.parentID, first.bundle); err != nil {
		t.Fatal(err)
	}
	e.someLooks(4)
	if got := e.sentAt(published, "a.md"); !slices.Equal(got, []string{"proposed\n", "A\n"}) {
		t.Fatalf("published at a.md once it landed: %q, want it and then this PC's choice", got)
	}
	e.holds("personal/a.md", "A\n")
}
