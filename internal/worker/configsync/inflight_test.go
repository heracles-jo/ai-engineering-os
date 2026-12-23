package configsync

import (
	"os"
	"testing"
)

// ADR-037 B: while a publication of this PC is on its way, the file it
// sends is saved again here as the revision before had it (put back, or
// made again after it was removed). That save is a change of this PC: the
// revision the publication became is applied around it, the file keeps
// what was saved, and the next publication sends it. So when the answer
// arrives, when it is lost (the revision is the head all the same), and
// when the Worker is started again before it applies that head.
func TestASaveWhileAPublicationIsOnItsWayIsKept(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"the answer arrives", "the answer is lost", "the answer is lost, and the Worker starts again"} {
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
				for look := 0; look < 2 && !saved; look++ {
					_ = e.once()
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
