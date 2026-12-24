package configsync

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A sending cut off before the answer is no answer: the Control Plane may
// take it later. Here it takes the first sending of notes.md "1" only
// after the Worker, still on the revision before, sent again; the second
// sending meets a head that moved; the user puts notes.md back to "0"
// meanwhile. When the Worker applies the head (the first sending), what it
// sent is what came before: notes.md "0" is the user's change, kept and
// published, not overwritten with "1". So when the second sending holds
// the same changes, when it holds more, and when the Worker was restarted
// between the two.
func TestASendingThatLandsLateIsWhatCameBefore(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"the same changes sent again", "more changes sent again", "restarted between the two"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"notes.md": "0\n", "other.md": "o\n"})
			e.looks(2)
			e.write("personal/notes.md", "1\n")
			e.plane.delay = func([]byte) bool { return len(e.plane.delayed) == 0 }
			for look := 0; look < 3 && len(e.plane.delayed) == 0; look++ {
				_ = e.once()
			}
			if len(e.plane.delayed) != 1 {
				t.Fatal("the first sending was not made")
			}
			if l := e.ledger(e.personal); len(l.proposals()) != 1 {
				t.Fatalf("the ledger keeps %d proposals after the sending", len(l.proposals()))
			}
			if how == "more changes sent again" {
				e.write("personal/other.md", "x\n")
			}
			if how == "restarted between the two" {
				e.syncer = e.newSyncer()
			}
			// The second sending: the first lands just before it is
			// taken, and the user puts notes.md back.
			landed := false
			e.plane.onPublish = func() {
				e.plane.onPublish = nil
				first := e.plane.delayed[0]
				e.plane.delay = nil
				if _, err := e.plane.Publish(context.Background(), first.scopeID, first.parentID, first.bundle); err != nil {
					t.Fatal(err)
				}
				landed = true
				e.write("personal/notes.md", "0\n")
			}
			for look := 0; look < 3 && !landed; look++ {
				_ = e.once()
			}
			if !landed {
				t.Fatal("nothing was sent again")
			}
			e.looks(4)
			if got := fileHolds(t, e.path("personal/notes.md")); got != "0\n" {
				t.Fatalf("notes.md: %q; the user's revert was overwritten", got)
			}
			l := e.ledger(e.personal)
			if l.Files["notes.md"] != sha256Hex([]byte("0\n")) || len(l.proposals()) != 0 {
				t.Fatalf("the revert was not published: the record %v, %d proposals kept", l.Files, len(l.proposals()))
			}
			if how == "more changes sent again" && l.Files["other.md"] != sha256Hex([]byte("x\n")) {
				t.Fatalf("other.md: %v", l.Files)
			}
		})
	}
}

// The mirror: the first sending never lands, the second does and its
// answer is lost. What the second sent is what came before.
func TestTheSecondSendingLandsAndTheFirstNever(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"notes.md": "0\n", "other.md": "o\n"})
	e.looks(2)
	e.write("personal/notes.md", "1\n")
	e.plane.delay = func([]byte) bool { return len(e.plane.delayed) == 0 }
	for look := 0; look < 3 && len(e.plane.delayed) == 0; look++ {
		_ = e.once()
	}
	if len(e.plane.delayed) != 1 {
		t.Fatal("the first sending was not made")
	}
	e.plane.delay = nil
	e.write("personal/other.md", "x\n")
	sent := false
	e.plane.loseAnswer = true
	e.plane.onPublish = func() {
		e.plane.onPublish = nil
		sent = true
	}
	for look := 0; look < 3 && !sent; look++ {
		_ = e.once()
	}
	if !sent {
		t.Fatal("nothing was sent again")
	}
	e.plane.loseAnswer = false
	e.write("personal/notes.md", "0\n")
	if l := e.ledger(e.personal); len(l.proposals()) != 2 {
		t.Fatalf("%d proposals kept; want both sendings", len(l.proposals()))
	}
	e.syncer = e.newSyncer()
	e.looks(4)
	if got := fileHolds(t, e.path("personal/notes.md")); got != "0\n" {
		t.Fatalf("notes.md: %q; the user's revert was overwritten", got)
	}
	l := e.ledger(e.personal)
	if l.Files["notes.md"] != sha256Hex([]byte("0\n")) || l.Files["other.md"] != sha256Hex([]byte("x\n")) || len(l.proposals()) != 0 {
		t.Fatalf("the record %v, %d proposals kept", l.Files, len(l.proposals()))
	}
}

// A ledger written before the Worker kept more than one proposal loads:
// with one sent and not answered, that one; with none, none.
func TestALedgerOfOneProposalLoads(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	id := "73000000-0000-7000-8000-000000000001"
	for _, c := range []struct {
		proposed string
		want     int
	}{
		{`,"proposed":{"commit":"` + strings.Repeat("a", 40) + `","changes":{"notes.md":""}}`, 1},
		{``, 0},
	} {
		raw := `{"version":2,"scopeId":"` + id + `","kind":"user","files":{}` + c.proposed + `}`
		if err := os.WriteFile(filepath.Join(dir, ledgerFile), []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
		l, err := loadLedger(dir, id, "user")
		if err != nil {
			t.Fatal(err)
		}
		if got := l.proposals(); len(got) != c.want || (c.want == 1 && (got[0].At != 0 || got[0].Changes["notes.md"] != "")) {
			t.Fatalf("%s: proposals %+v", c.proposed, got)
		}
		// And it is written back with nothing it did not say.
		if err := l.save(dir); err != nil {
			t.Fatal(err)
		}
		var back map[string]any
		saved, _ := os.ReadFile(filepath.Join(dir, ledgerFile))
		if err := json.Unmarshal(saved, &back); err != nil {
			t.Fatal(err)
		}
		if _, there := back["unanswered"]; there {
			t.Fatalf("written with unanswered proposals: %s", saved)
		}
	}
}

// Proposals that are not answered are kept, none let go to make room:
// past maxUnanswered besides the last, nothing new is sent, and the log
// says so once. A revision applied (the head moved) ends them all.
func TestUnansweredProposalsAreBounded(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"notes.md": "0\n"})
	e.looks(2)
	var logs bytes.Buffer
	e.syncer.log = slog.New(slog.NewJSONHandler(&logs, nil))
	e.plane.delay = func([]byte) bool { return true }
	for i := range maxUnanswered + 4 {
		e.write("personal/notes.md", strings.Repeat("x", i+1)+"\n")
		_ = e.once()
		_ = e.once()
	}
	if n := len(e.plane.delayed); n != maxUnanswered+1 {
		t.Fatalf("%d sent; want %d", n, maxUnanswered+1)
	}
	l := e.ledger(e.personal)
	if len(l.proposals()) != maxUnanswered+1 {
		t.Fatalf("%d proposals kept", len(l.proposals()))
	}
	if n := strings.Count(logs.String(), `"msg":"changes are not sent: proposals sent before were not answered"`); n != 1 {
		t.Fatalf("said %d times:\n%s", n, logs.String())
	}
	e.plane.delay = nil
	e.plane.publish(e.personal, map[string]string{"notes.md": "2\n"})
	e.looks(3)
	if l := e.ledger(e.personal); len(l.proposals()) > 1 {
		t.Fatalf("%d proposals kept after the head moved", len(l.proposals()))
	}
}

// The same changes sent again on the same revision, while no answer
// comes (the Control Plane cannot be reached), are the same commit: one
// proposal, however often, and the bound is not reached.
func TestTheSameChangesSentAgainAreOneProposal(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"notes.md": "0\n"})
	e.looks(2)
	e.write("personal/notes.md", "1\n")
	e.plane.delay = func([]byte) bool { return true }
	for range 2 * (maxUnanswered + 2) {
		_ = e.once()
	}
	if n := len(e.plane.delayed); n < maxUnanswered+2 {
		t.Fatalf("sent %d times", n)
	}
	if l := e.ledger(e.personal); len(l.proposals()) != 1 {
		t.Fatalf("%d proposals kept", len(l.proposals()))
	}
	for _, d := range e.plane.delayed[1:] {
		if !bytes.Equal(d.bundle, e.plane.delayed[0].bundle) {
			t.Fatal("the same changes were sent as another commit")
		}
	}
}
