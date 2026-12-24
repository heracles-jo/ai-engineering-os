package configsync

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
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

// The mirror: the first sending never lands, the one after does and its
// answer is lost. While the first is not answered, the one after is the
// first sent again, the same commit (publish): what it sent is what came
// before, and what was changed since is published after it.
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
	if l := e.ledger(e.personal); len(l.proposals()) != 1 {
		t.Fatalf("%d proposals kept; want the one sent twice", len(l.proposals()))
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

// Proposals that are not answered are settled first (ADR-037 B): while
// the head is the revision they were made on, the last is sent again, as
// the same commit, at every look, whatever was saved since; nothing new
// is made. The list stays one proposal, however long no answer comes.
// When the Control Plane answers again, it lands, and the save made last
// is published after it: no other PC has to move the head.
func TestUnansweredProposalsAreSentAgainUntilAnswered(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"notes.md": "0\n"})
	e.looks(2)
	e.plane.delay = func([]byte) bool { return true }
	last := ""
	for i := range maxUnanswered + 4 {
		last = strings.Repeat("x", i+1) + "\n"
		e.write("personal/notes.md", last)
		_ = e.once()
		_ = e.once()
	}
	if n := len(e.plane.delayed); n < 2*(maxUnanswered+4)-1 {
		t.Fatalf("sent %d times", n)
	}
	for _, d := range e.plane.delayed {
		if !bytes.Equal(d.bundle, e.plane.delayed[0].bundle) {
			t.Fatal("something else was sent while the first was not answered")
		}
	}
	if l := e.ledger(e.personal); len(l.proposals()) != 1 {
		t.Fatalf("%d proposals kept", len(l.proposals()))
	}
	e.plane.delay = nil
	e.looks(3)
	l := e.ledger(e.personal)
	if l.Files["notes.md"] != sha256Hex([]byte(last)) || l.RevisionID != e.personal.Head.ID || len(l.proposals()) != 0 {
		t.Fatalf("after the answers: %+v", l)
	}
	if n := len(e.plane.published); n != 2 {
		t.Fatalf("published %d times; want the first proposal, then the last save", n)
	}
}

// A ledger of an older Worker can hold proposals whose bundle was not
// kept: then none is let go to make room, and past maxUnanswered (all of
// them, the last included) nothing new is sent, and the log says so once.
// A revision applied (the head moved) ends them all.
func TestUnansweredProposalsOfAnOlderLedgerAreBounded(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"notes.md": "0\n"})
	e.looks(2)
	dir := filepath.Join(e.stateDir, ledgerDir, e.personal.ID)
	l := e.ledger(e.personal)
	for i := range maxUnanswered {
		l.Unanswered = append(l.Unanswered, proposed{Commit: strings.Repeat(strconv.Itoa(i), 40), Changes: map[string]string{"notes.md": sha256Hex([]byte(strconv.Itoa(i)))}})
	}
	if err := l.save(dir); err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	e.syncer.log = slog.New(slog.NewJSONHandler(&logs, nil))
	e.write("personal/notes.md", "new\n")
	e.looks(4)
	if e.plane.attempts != 0 {
		t.Fatalf("sent %d times", e.plane.attempts)
	}
	if got := len(e.ledger(e.personal).proposals()); got != maxUnanswered {
		t.Fatalf("%d proposals kept; want %d", got, maxUnanswered)
	}
	if n := strings.Count(logs.String(), `"msg":"changes are not sent: proposals sent before were not answered"`); n != 1 {
		t.Fatalf("said %d times:\n%s", n, logs.String())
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

// Codex H6, case A: a proposal whose answer was lost is kept when the
// directory is made the record's again (its mark was lost): it may have
// landed, and the user's change made meanwhile is theirs. In a directory
// that is the record's anew, a file that differs from the revision is a
// conflict (TestADirectoryThatIsNotTheOneOfTheRecord): it stays, and is
// not published or overwritten.
func TestH6AProposalOutlivesARebinding(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "0\n"})
	e.looks(2)
	e.write("personal/a.md", "1\n")
	e.plane.loseAnswer = true
	sent := false
	e.plane.onPublish = func() {
		e.plane.onPublish = nil
		sent = true
		e.write("personal/a.md", "0\n")
	}
	for look := 0; look < 3 && !sent; look++ {
		_ = e.once()
	}
	if !sent {
		t.Fatal("nothing was sent")
	}
	e.plane.loseAnswer = false
	if l := e.ledger(e.personal); len(l.proposals()) != 1 {
		t.Fatalf("%d proposals kept", len(l.proposals()))
	}
	e.remove("personal/" + markFile)
	e.restart()
	e.looks(4)
	if got := fileHolds(t, e.path("personal/a.md")); got != "0\n" {
		t.Fatalf("a.md: %q; the user's revert was overwritten", got)
	}
	e.conflicting(e.personal, "a.md")
	if n := len(e.plane.published); n != 1 {
		t.Fatalf("published %d times", n)
	}
}

// Codex H6, case B: the first sending is delayed, the same commit is sent
// again, the first lands, and the one after is refused as forbidden (the
// Control Plane asks who sends before it looks at the head). The refusal
// says nothing of the first: the proposal is kept, and the user's change
// made meanwhile is theirs.
func TestH6ARefusalOfWhoSendsKeepsTheProposal(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "0\n"})
	e.looks(2)
	e.write("personal/a.md", "1\n")
	e.plane.delay = func([]byte) bool { return len(e.plane.delayed) == 0 }
	for look := 0; look < 3 && len(e.plane.delayed) == 0; look++ {
		_ = e.once()
	}
	if len(e.plane.delayed) != 1 {
		t.Fatal("the first sending was not made")
	}
	landed := false
	e.plane.onPublish = func() {
		e.plane.onPublish = nil
		first := e.plane.delayed[0]
		e.plane.delay = nil
		if _, err := e.plane.Publish(context.Background(), first.scopeID, first.parentID, first.bundle); err != nil {
			t.Fatal(err)
		}
		landed = true
		e.plane.answer = &Published{Violations: []Violation{{Rule: forbidden}}}
		e.write("personal/a.md", "0\n")
	}
	for look := 0; look < 3 && !landed; look++ {
		_ = e.once()
	}
	if !landed {
		t.Fatal("nothing was sent again")
	}
	if n := len(e.plane.published); n != 2 || e.plane.published[0].commit != e.plane.published[1].commit {
		t.Fatalf("not the same commit sent twice: %d", n)
	}
	e.plane.answer = nil
	if l := e.ledger(e.personal); len(l.proposals()) != 1 {
		t.Fatalf("%d proposals kept after the refusal", len(l.proposals()))
	}
	e.restart()
	e.looks(4)
	if got := fileHolds(t, e.path("personal/a.md")); got != "0\n" {
		t.Fatalf("a.md: %q; the user's revert was overwritten", got)
	}
	if l := e.ledger(e.personal); l.Files["a.md"] != sha256Hex([]byte("0\n")) || len(l.Conflicts) != 0 {
		t.Fatalf("the revert was not published: %v, conflicts %v", l.Files, l.Conflicts)
	}
}

// Claude N6: a proposal the Control Plane refused in part (files it
// named) is answered: it is not kept as one that may still land.
func TestAProposalRefusedInPartIsNotKept(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"notes.md": "0\n"})
	e.looks(2)
	e.write("personal/bad.md", "refused\n")
	e.write("personal/notes.md", "1\n")
	e.plane.receive = func(string, []byte) *Published {
		return &Published{Violations: []Violation{{Rule: "content.secret", Path: "bad.md"}}}
	}
	for look := 0; look < 3 && e.plane.attempts == 0; look++ {
		_ = e.once()
	}
	if e.plane.attempts == 0 {
		t.Fatal("nothing was sent")
	}
	l := e.ledger(e.personal)
	if len(l.proposals()) != 0 {
		t.Fatalf("%d proposals kept after a refusal", len(l.proposals()))
	}
	if _, refused := l.RefusedFiles["bad.md"]; !refused {
		t.Fatalf("refused files %v", l.RefusedFiles)
	}
}

// A proposal sent again, unanswered before, and refused for what it holds
// is over (the Control Plane judges what a commit holds only after it
// found its parent to be the head, the same bytes by the same rules): the
// save made since is sent next, as a proposal of its own.
func TestAProposalSentAgainAndRefusedForWhatItHoldsIsOver(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"notes.md": "0\n"})
	e.looks(2)
	e.plane.delay = func([]byte) bool { return true }
	e.write("personal/notes.md", "1\n")
	for range 3 {
		_ = e.once()
	}
	if len(e.plane.delayed) == 0 {
		t.Fatal("nothing was sent")
	}
	e.write("personal/notes.md", "2\n")
	e.plane.delay = nil
	e.plane.receive = func(string, []byte) *Published {
		return &Published{Violations: []Violation{{Rule: "content.secret", Path: "notes.md"}}}
	}
	_ = e.once()
	if l := e.ledger(e.personal); len(l.proposals()) != 0 {
		t.Fatalf("%d proposals kept after the refusal", len(l.proposals()))
	}
	e.plane.receive = nil
	e.looks(3)
	if l := e.ledger(e.personal); l.Files["notes.md"] != sha256Hex([]byte("2\n")) || len(l.proposals()) != 0 {
		t.Fatalf("after the refusal: %+v", l)
	}
}
