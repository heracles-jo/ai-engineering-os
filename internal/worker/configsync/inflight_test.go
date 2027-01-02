//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
)

// stopsAsItSends is a plane that takes a commit, and the Worker is stopped then.
type stopsAsItSends struct{ *plane }

func (p stopsAsItSends) Publish(ctx context.Context, scopeID, parentID string, bundle []byte) (Published, error) {
	_, _ = p.plane.Publish(ctx, scopeID, parentID, bundle)
	panic(crash{})
}

// ADR-037 B: while a publication of this PC is on its way, the file it
// sends is saved again here as the revision before had it (put back, or
// made again after it was removed). That save is a change of this PC: the
// revision the publication became is applied around it, the file keeps
// what was saved, and the next publication sends it. So when the answer
// arrives, when it is lost (the revision is the head all the same), when
// the Worker is started again before it applies that head, and when it was
// stopped before the answer could come: the record has what was sent by then.
func TestASaveWhileAPublicationIsOnItsWayIsKept(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"the answer arrives", "the answer is lost", "the answer is lost, and the Worker starts again", "the Worker is stopped as it waits for the answer"} {
		for _, change := range []string{"a change put back", "a removal made again"} {
			t.Run(how+", "+change, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				r0 := e.plane.publish(e.personal, map[string]string{"notes.md": "v0\n", "other.md": "o0\n"})
				e.looks(2)
				// The change, and what it is saved back to on its way.
				if change == "a change put back" {
					e.write("personal/notes.md", "v1\n")
				} else {
					e.remove("personal/notes.md")
				}
				saved := false
				e.plane.onPublish = func() {
					if !saved {
						saved = true
						e.write("personal/notes.md", "v0\n")
					}
				}
				e.plane.loseAnswer = how != "the answer arrives"
				if how == "the Worker is stopped as it waits for the answer" {
					e.syncer.o.Source = stopsAsItSends{e.plane}
				}
				for look := 0; look < 2 && !saved; look++ {
					e.stoppable(func() { _ = e.once() })
				}
				if !saved {
					t.Fatal("nothing was published")
				}
				if len(e.plane.published) != 1 || e.personal.Head.ID == r0.ID {
					t.Fatalf("the publication did not become the head: %d published", len(e.plane.published))
				}
				e.plane.onPublish, e.plane.loseAnswer = nil, false
				if how == "the answer is lost, and the Worker starts again" {
					e.syncer = e.newSyncer()
				}
				e.looks(4)
				if got, err := os.ReadFile(e.path("personal/notes.md")); err != nil || string(got) != "v0\n" {
					t.Fatalf("notes.md: %q, %v; want what was saved on the publication's way", got, err)
				}
				// Sent: the head has what was saved.
				l := e.ledger(e.personal)
				if l.RevisionID != e.personal.Head.ID || l.Files["notes.md"] != sha256Hex([]byte("v0\n")) || len(e.plane.published) != 2 {
					t.Fatalf("the save was not published: %d published, the record %+v", len(e.plane.published), l.Files)
				}
			})
		}
	}
}

// A publication whose answer was lost became the head, and another PC
// changed the same file on top of it before this Worker applied either:
// the file saved back here meanwhile (to what the revision before had) is
// this PC's change against what it sent, and the other PC's is a change
// too. Both changed it: a conflict (ADR-016), not the other PC's content
// over the save. So with one revision on top and with two.
func TestASaveOnAPublicationsWayMeetsAnotherPCsChangeOfIt(t *testing.T) {
	t.Parallel()
	for _, on := range []int{1, 2} {
		t.Run(fmt.Sprintf("%d revisions on top", on), func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"notes.md": "0\n"})
			e.looks(2)
			e.write("personal/notes.md", "1\n")
			saved := false
			e.plane.onPublish = func() {
				if !saved {
					saved = true
					e.write("personal/notes.md", "0\n")
				}
			}
			e.plane.loseAnswer = true
			for look := 0; look < 2 && !saved; look++ {
				_ = e.once()
			}
			if !saved || len(e.plane.published) != 1 {
				t.Fatal("nothing was published")
			}
			e.plane.onPublish, e.plane.loseAnswer = nil, false
			for i := range on {
				e.plane.publish(e.personal, map[string]string{"notes.md": fmt.Sprintf("2.%d\n", i)})
			}
			e.syncer = e.newSyncer()
			e.looks(4)
			got, err := os.ReadFile(e.path("personal/notes.md"))
			if err != nil || string(got) != "0\n" {
				t.Fatalf("notes.md: %q, %v; want what was saved here", got, err)
			}
			if l := e.ledger(e.personal); len(l.Conflicts) != 1 {
				t.Fatalf("no conflict: %+v, %d published", l.Conflicts, len(e.plane.published))
			}
		})
	}
}

// A proposal the Control Plane refused is no part of what came before: a
// file it removed, put back here as it was, and removed later by another
// PC, is removed here, not published again as a file of this PC. So it is
// with one whose answer is not known (it never arrived; the head was said to
// have moved, and had not) and that did not land: the directory was put back
// since, so nothing is sent (ADR-037 B).
func TestARefusedProposalIsNoBaseline(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"a file of it refused", "all of it refused", "the head had moved", "it never arrived"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"notes.md": "0\n", "other.md": "o\n"})
			e.looks(2)
			e.remove("personal/notes.md")
			e.write("personal/bad.md", "refused\n")
			answered := false
			if how == "it never arrived" {
				// No answer, and nothing published: the proposal stays
				// in the ledger, and is in no head's line.
				e.plane.publishErr = errors.New("the connection broke before it arrived")
			}
			e.plane.receive = func(string, []byte) *Published {
				answered = true
				switch how {
				case "a file of it refused":
					return &Published{Violations: []Violation{{Rule: "content.secret", Path: "bad.md"}}}
				case "all of it refused":
					return &Published{Violations: []Violation{{Rule: "publish.rejected"}}}
				}
				return &Published{ParentMismatch: true}
			}
			for look := 0; look < 2 && !answered && e.plane.attempts == 0; look++ {
				_ = e.once()
			}
			if !answered && e.plane.attempts == 0 {
				t.Fatal("nothing was sent")
			}
			sent := len(e.plane.published)
			if how == "it never arrived" && e.ledger(e.personal).Proposed == nil {
				t.Fatal("the proposal whose answer did not come is not in the ledger")
			}
			e.plane.receive, e.plane.publishErr = nil, nil
			e.write("personal/notes.md", "0\n")
			e.remove("personal/bad.md")
			e.looks(3)
			if n := len(e.plane.published); n != sent {
				t.Fatalf("%d sent, and nothing differs from the revision", n-sent)
			}
			e.plane.publish(e.personal, map[string]string{"other.md": "o\n"})
			e.syncer = e.newSyncer()
			e.looks(4)
			if _, err := os.Stat(e.path("personal/notes.md")); !os.IsNotExist(err) {
				t.Fatalf("notes.md is here again: %v", err)
			}
			if n := len(e.plane.published); n != sent {
				t.Fatalf("%d sent: the file another PC removed was published again", n-sent)
			}
		})
	}
}
