package configsync

import (
	"context"
	"os"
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

// A clock that went back does not hold refused changes for longer, as it does not hold a
// refused revision (TestARefusalIsOfWhatTheHeadSaid): what was refused in what is now the
// future is sent again at once. (The Worker starts in between: what one process measures
// goes on by its own clock when the wall clock is set back, and the clock of the tests
// has no such second one.)
func TestChangesRefusedInTheFutureAreSentAgain(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "0\n"})
	e.looks(2)
	c := r5Clock(e)
	e.write("personal/a.md", "1\n")
	e.plane.answer = &Published{Violations: []Violation{{Rule: forbidden}}}
	before := e.plane.attempts
	looks := func() int {
		for range 3 {
			_ = e.once()
			c.pass(5 * time.Second)
		}
		return e.plane.attempts - before
	}
	if n := looks(); n != 1 {
		t.Fatalf("%d sendings in three looks; want one", n)
	}
	c.at = c.at.Add(-24 * time.Hour)
	e.nextSyncer(Unpublished{})
	if n := looks(); n != 2 {
		t.Errorf("%d sendings after the clock went back; want one more", n-1)
	}
}

// The changes of this PC (b.md) were refused as a whole, and the reason is gone. A file
// of the scope that is moved onto a held one in the meantime becomes a question, so that
// what is to be published is what was refused: b.md waits for an hour after the refusal,
// though the user did something since. On main the removal goes at the next look, and
// b.md with it. Worse than on main, and accepted for a time: ADR-037, limit 44, owner
// decision 42, 2 (BL-332). What is asserted here
// is what the Worker does, not what it should do.
func TestARefusalOutlivesAQuestion(t *testing.T) {
	t.Parallel()
	const every = 5 * time.Minute
	forbidden := Published{Violations: []Violation{{Rule: "publish.forbidden"}}}
	resolve := func(mine bool) func(*env) error {
		return func(e *env) error { return Resolve(context.Background(), e.stateDir, "a.md", mine) }
	}
	save := func(name, content string) func(*env) error {
		return func(e *env) error { e.write(name, content); return nil }
	}
	for name, c := range map[string]struct {
		answer Published
		then   func(*env) error
		soon   bool
	}{
		"forbidden":                       {answer: forbidden},
		"not found":                       {answer: Published{NotFound: true, Violations: forbidden.Violations}},
		"all of it breaks a rule":         {answer: Published{Violations: []Violation{{Rule: "tree.too_large"}}}},
		"a rule names a file not in it":   {answer: Published{Violations: []Violation{{Rule: "secret.found", Path: "a.md"}}}},
		"--theirs":                        {answer: forbidden, then: resolve(false)},
		"b.md saved as it was":            {answer: forbidden, then: save("personal/b.md", "B 2\n")},
		"put back":                        {answer: forbidden, then: func(e *env) error { return os.Rename(e.path("personal/h.md"), e.path("personal/a.md")) }},
		"the Worker starts":               {answer: forbidden, then: func(e *env) error { e.nextSyncer(Unpublished{}); return nil }},
		"--mine":                          {answer: forbidden, then: resolve(true), soon: true},
		"b.md saved":                      {answer: forbidden, then: save("personal/b.md", "B 3\n"), soon: true},
		"another file of the scope saved": {answer: forbidden, then: save("personal/z.md", "z 2\n"), soon: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.write("personal/h.md", "H\n")
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "B\n", "z.md": "z\n"})
			e.looks(2)
			e.write("personal/b.md", "B 2\n")
			p, pass := e.tried(every)
			e.syncer.o.Source = &answersWith{tries: p, answer: c.answer}
			pass(every)
			if len(p.at) != 1 {
				t.Fatalf("sent %d times", len(p.at))
			}
			seq, refused := e.personal.Head.Seq, p.at[0]
			if err := os.Rename(e.path("personal/a.md"), e.path("personal/h.md")); err != nil {
				t.Fatal(err)
			}
			pass(2 * every)
			if !e.stillWaits(e.personal, "a.md") {
				t.Fatal("a.md is not asked about")
			}
			if c.then != nil {
				if err := c.then(e); err != nil {
					t.Fatal(err)
				}
			}
			e.syncer.o.Source = p
			for e.personal.Head.Seq == seq && p.c.at.Sub(refused) < 2*refusalRetry {
				pass(every)
			}
			if after := p.at[len(p.at)-1].Sub(refused); e.personal.Head.Seq == seq || (after < refusalRetry) != c.soon || !c.soon && after != refusalRetry {
				t.Errorf("b.md goes %s after it was refused (%v)", after, e.personal.Head.Seq != seq)
			}
		})
	}
}

// answersWith gives one answer to all that is sent, and publishes nothing.
type answersWith struct {
	*tries
	answer Published
}

func (a *answersWith) Publish(_ context.Context, _, _ string, bundle []byte) (Published, error) {
	a.at, a.commits = append(a.at, a.c.at), append(a.commits, commitIn(bundle))
	return a.answer, nil
}
