package configsync

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
)

// allBut fails on the commits of bad, and takes every other.
func allBut(bad map[string]bool) func([]byte) error {
	return func(bundle []byte) error {
		if bad[commitIn(bundle)] {
			return errServerFault
		}
		return nil
	}
}

// files is what the directory of e holds under personal/.
func (e *env) files() map[string]string {
	out := map[string]string{}
	for p, text := range e.listing() {
		out[p] = text
	}
	return out
}

// settledWith has e and the other PC look until nothing goes any more, and checks
// that both hold what e's user left there, that e asks nothing of its user, and
// that no proposal waits for an answer.
func (e *env) settledWith(other *env, want map[string]string) {
	e.t.Helper()
	for range 6 {
		_ = other.syncer.Once(context.Background())
		_ = e.syncer.Once(context.Background())
	}
	if got := e.files(); !maps.Equal(got, want) {
		e.t.Errorf("this PC holds %q, and its user left %q", got, want)
	}
	if got := other.files(); !maps.Equal(got, want) {
		e.t.Errorf("the other PC holds %q, not %q", got, want)
	}
	if l := e.ledger(e.personal); len(l.Conflicts)+len(l.Uncertain)+len(l.proposals()) != 0 {
		e.t.Errorf("the record: conflicts %v, uncertain %v, not answered %v", l.Conflicts, l.Uncertain, l.proposals())
	}
}

// The Control Plane fails on one commit whenever it comes, and takes every other.
// The changes in it, and all that is changed after, go fifty minutes after it was
// made, as another commit: a save or a start of the Worker does not bring that
// forward, for until then the first may have become a revision and nothing said so
// (ADR-037 B 3). What was taken back meanwhile does not go at all, and is not sent
// again after that time.
func TestOneCommitThatIsNotTakenKeepsNothingBackForLong(t *testing.T) {
	t.Parallel()
	const every = time.Minute
	takenBack := func(e *env, _ *tries) {
		e.write("personal/notes.md", "v1\n")
		e.write("personal/gone.md", "g\n")
	}
	for name, c := range map[string]struct {
		then func(*env, *tries)
		back string // it is taken back, and what notes.md holds two hours later
	}{
		"nothing else happens": {},
		"it is saved again":    {then: func(e *env, _ *tries) { e.write("personal/notes.md", "v3\n") }},
		"another file is made": {then: func(e *env, _ *tries) { e.write("personal/more.md", "m\n") }},
		"the Worker starts":    {then: func(e *env, _ *tries) { e.nextSyncer(Unpublished{}) }},
		"the connection is another one, again and again": {then: func(e *env, p *tries) {
			fails := p.judge
			p.judge = func(bundle []byte) error {
				err := fails(bundle)
				if err != nil {
					p.cut()
				}
				return err
			}
		}},
		"it is taken back":                           {back: "v4\n", then: takenBack},
		"it is taken back, and later made once more": {back: "v2\n", then: takenBack},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e, other := changed(t)
			seq := e.personal.Head.Seq
			p, pass := e.tried(every)
			bad := map[string]bool{}
			p.judge = func(bundle []byte) error { bad[commitIn(bundle)] = true; p.judge = allBut(bad); return errServerFault }
			pass(10 * time.Minute)
			if c.then != nil {
				c.then(e, p)
			}
			left := e.files()
			pass(39 * time.Minute)
			if e.personal.Head.Seq != seq || len(p.commits) < 10 {
				t.Fatalf("the head is revision %d, sent %d times", e.personal.Head.Seq, len(p.commits))
			}
			for i, commit := range p.commits {
				if commit != p.commits[0] {
					t.Fatalf("try %d, %s after the first, is of another commit", i+1, p.at[i].Sub(p.at[0]))
				}
			}
			n := len(p.commits)
			pass(7 * time.Minute)
			if c.back != "" {
				e.passes(p, 10*time.Minute, 2*time.Hour)
				if late := p.at[len(p.at)-1].Sub(p.at[0]); late >= sameCommit || e.personal.Head.Seq != seq || len(e.ledger(e.personal).proposals()) != 1 {
					t.Errorf("it was sent until %s after the first try, the head is revision %d", late, e.personal.Head.Seq)
				}
				// Nothing is said to wait, and the next change does not wait
				// for what nobody wants any more.
				report := e.last(e.personal)
				if st := e.statusOf(e.personal); st.Pending+len(st.Unsynced)+len(st.Conflicts)+report.Pending+report.Unsynced != 0 || st.ProposalRefused != "" || report.Failed {
					t.Errorf("said to wait: %+v, and to the Control Plane %+v", st, report)
				}
				e.write("personal/notes.md", c.back)
				if c.back == "v2\n" {
					e.remove("personal/gone.md")
				}
				left = e.files()
				pass(2 * every)
			}
			if e.personal.Head.Seq != seq+1 || len(p.published) != 1 || c.back == "" && len(p.commits) > n+2 {
				t.Errorf("the head is revision %d, published %d times, sent %d times more", e.personal.Head.Seq, len(p.published), len(p.commits)-n)
			}
			e.settledWith(other, left)
		})
	}
}

// The proposal of before and the one made after fifty minutes are on one revision,
// and the Control Plane takes no commit whose parent is not the head: so one of them
// at most becomes a revision, in whatever order they come there and whoever hears of
// it. Whichever it is, the Worker finds its own change at the head. What the user did
// meanwhile goes after it, nothing the user has is changed, and both PCs hold the same.
func TestTheProposalOfBeforeAndTheOneAfter(t *testing.T) {
	t.Parallel()
	const every = sameCommit / 2
	changes := map[string]func(*env){
		"a file is changed": func(e *env) { e.write("personal/notes.md", "v2\n") },
		"a file is new":     func(e *env) { e.write("personal/new.md", "n\n") },
		"a file is removed": func(e *env) { e.remove("personal/notes.md") },
	}
	since := map[string]func(*env){
		"nothing":      func(*env) {},
		"saved again":  func(e *env) { e.write("personal/notes.md", "v3\n"); e.write("personal/new.md", "n2\n") },
		"another file": func(e *env) { e.write("personal/more.md", "m\n") },
		"taken back": func(e *env) {
			e.write("personal/notes.md", "v1\n")
			_ = os.Remove(e.path("personal/new.md"))
		},
	}
	// lands gives what becomes of the two. old has the first commit come late, and next
	// says what the Control Plane does with the second when it comes.
	type orders struct {
		first bool // the first lands before another is sent
		next  func(p *tries, old func())
	}
	lands := map[string]orders{
		"the old one, before the other is sent": {first: true},
		"the old one, as the other comes": {next: func(p *tries, old func()) {
			p.judge = func([]byte) error { old(); p.judge = nil; return nil }
		}},
		"the other one, and the old one comes after it": {next: func(p *tries, old func()) {
			p.judge = func(bundle []byte) error {
				if _, err := p.plane.Publish(context.Background(), p.scopes[0].ID, headOf(p.scopes[0]), bundle); err != nil {
					p.t.Error(err)
				}
				old()
				p.judge = nil
				return errServerFault // nobody hears of either
			}
		}},
		"the other one, which is not found when it is sent again": {next: func(p *tries, old func()) {
			p.judge = func(bundle []byte) error {
				if _, err := p.plane.Publish(context.Background(), p.scopes[0].ID, headOf(p.scopes[0]), bundle); err != nil {
					p.t.Error(err)
				}
				p.judge = func([]byte) error { return configrepo.ErrUnknownCommit }
				return errServerFault
			}
		}},
		"the other one, and it is said": {next: func(p *tries, old func()) { p.judge = func([]byte) error { p.judge = nil; return nil } }},
	}
	for change, does := range changes {
		for meanwhile, then := range since {
			for order, o := range lands {
				if meanwhile == "taken back" && !o.first {
					continue // no other one is made
				}
				for _, restart := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s, since then %s, there lands %s, started anew: %v", change, meanwhile, order, restart), func(t *testing.T) {
						t.Parallel()
						e, other := twoPCs(t, map[string]string{"notes.md": "v1\n", "z.md": "z\n"})
						does(e)
						p, pass := e.tried(every)
						var first []byte
						parent := headOf(e.personal)
						p.judge = func(bundle []byte) error {
							if first == nil {
								first = bundle
							}
							return errServerFault
						}
						pass(every)
						then(e)
						left := e.files()
						pass(every) // the next try is fifty minutes after the first
						for _, commit := range p.commits {
							if first == nil || commit != commitIn(first) {
								t.Fatalf("sent %v", p.commits)
							}
						}
						landed := 0
						old := func() {
							answer, err := p.plane.Publish(context.Background(), e.personal.ID, parent, first)
							if err != nil {
								t.Error(err)
							}
							if answer.Revision != nil {
								landed++
							}
						}
						if o.first {
							old()
							p.judge = nil
						} else {
							o.next(p, old)
						}
						if restart {
							e.nextSyncer(Unpublished{})
						}
						pass(5 * every)
						e.settledWith(other, left)
						// Each revision changes something, and none is made twice of one change.
						holds := map[string]bool{}
						for _, rev := range e.plane.made {
							if holds[rev.ManifestHash] && meanwhile != "taken back" {
								t.Errorf("two revisions hold the same")
							}
							holds[rev.ManifestHash] = true
						}
						if o.first && landed != 1 {
							t.Error("the first did not land")
						}
						// The change, and what was done since in one more at most.
						if n := e.personal.Head.Seq - 1; n < 1 || n > 2 || meanwhile == "nothing" && n != 1 {
							t.Errorf("%d revisions of it", n)
						}
					})
				}
			}
		}
	}
}

func headOf(sc *Scope) string {
	if sc.Head == nil {
		return ""
	}
	return sc.Head.ID
}

// The record of a fault of a day holds maxUnanswered proposals and no more. None is
// let go to make room, and the last is sent on until the fault ends.
func TestTheProposalsOfALongFaultAreFew(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		every   time.Duration
		lost    bool // what was sent before is not found
		undated bool // the record has a proposal of a Worker that wrote no date
		commits int
	}{
		"nothing is taken":                      {every: sameCommit / 2, commits: maxUnanswered},
		"and one before is of an unknown time":  {every: sameCommit / 2, undated: true, commits: maxUnanswered - 1},
		"and what was sent before is not found": {every: 10 * time.Minute, lost: true, commits: maxUnanswered},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e, other := changed(t)
			seq := e.personal.Head.Seq
			if c.undated {
				l := e.ledger(e.personal)
				l.Unanswered = []proposed{{Commit: strings.Repeat("a", 40), Changes: map[string]string{"notes.md": sha256Hex([]byte("older"))}}}
				if err := l.save(filepath.Join(e.stateDir, ledgerDir, e.personal.ID)); err != nil {
					t.Fatal(err)
				}
			}
			p, pass := e.tried(c.every)
			was, again := map[string]bool{}, false
			p.judge = func(bundle []byte) error {
				commit := commitIn(bundle)
				if again = !again && was[commit]; again && c.lost {
					return configrepo.ErrUnknownCommit
				}
				was[commit] = true
				return errServerFault
			}
			before := e.ledger(e.personal).proposals()
			for range 24 * time.Hour / c.every {
				pass(c.every)
				now := e.ledger(e.personal).proposals()
				if len(now) > maxUnanswered || len(now) < len(before) {
					t.Fatalf("the record holds %d proposals, after %d", len(now), len(before))
				}
				for i := range before {
					if now[i].Commit != before[i].Commit {
						t.Fatalf("proposal %d was let go", i)
					}
				}
				before = now
			}
			if len(was) != c.commits || e.personal.Head.Seq != seq || e.ledger(e.personal).RefusedProposal != nil {
				t.Errorf("%d commits were sent, the head is revision %d", len(was), e.personal.Head.Seq)
			}
			t.Logf("sent %d times, as %d commits", len(p.at), len(was))
			e.write("personal/more.md", "m\n")
			left := e.files()
			p.judge = nil
			pass(4 * c.every)
			if e.personal.Head.Seq != seq+2 {
				t.Errorf("the head is revision %d", e.personal.Head.Seq)
			}
			e.settledWith(other, left)
		})
	}
}

// When the record is full, a scope that is gone is still asked twice in an hour and
// no more, and one that is there again takes what waited.
func TestAFullRecordAsksAScopeThatIsGoneTwiceAnHour(t *testing.T) {
	t.Parallel()
	const every = time.Minute
	e, other := changed(t)
	seq, left := e.personal.Head.Seq, e.files()
	p, pass := e.tried(every)
	was := map[string]bool{}
	p.judge = func(bundle []byte) error {
		if commit := commitIn(bundle); !was[commit] {
			was[commit] = true
			return errServerFault
		}
		return configrepo.ErrUnknownCommit
	}
	for len(e.ledger(e.personal).proposals()) < maxUnanswered {
		pass(every)
	}
	n := len(p.at)
	p.judge = always(configrepo.ErrUnknownCommit)
	pass(2 * time.Hour)
	if more := len(p.at) - n; more < 2 || more > 6 || len(e.ledger(e.personal).proposals()) != maxUnanswered {
		t.Errorf("asked %d times in two hours", more)
	}
	p.judge = nil
	e.passes(p, 5*time.Minute, 65*time.Minute)
	if e.personal.Head.Seq != seq+1 {
		t.Errorf("the head is revision %d", e.personal.Head.Seq)
	}
	e.settledWith(other, left)
}

// A commit that is not found and a Worker that starts anew, in turn. Who starts
// does not know that it was not found and asks for the same commit again: that is
// no refusal, however often, and it ends with the first answer.
func TestNotFoundAndARestartInTurnIsNoRefusal(t *testing.T) {
	t.Parallel()
	for name, looks := range map[string]int{"right after the answer": 1, "after the next try": 2} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			const every = 5 * time.Minute
			e, other := changed(t)
			seq, left := e.personal.Head.Seq, e.files()
			p, pass := e.tried(every)
			waits, was := map[string]bool{}, map[string]bool{}
			p.judge = func(bundle []byte) error {
				commit := commitIn(bundle)
				was[commit] = true
				if waits[commit] = !waits[commit]; waits[commit] {
					return errServerFault // it came, and its publication failed
				}
				return configrepo.ErrUnknownCommit // and was forgotten: it can come again
			}
			for range 30 {
				pass(time.Duration(looks) * every)
				if l := e.ledger(e.personal); l.RefusedProposal != nil || len(l.proposals()) > maxUnanswered {
					t.Fatalf("%d proposals, refused %+v", len(l.proposals()), l.RefusedProposal)
				}
				e.nextSyncer(Unpublished{})
				e.mustOnce()
			}
			n := len(p.at)
			p.judge = nil
			pass(2 * every)
			if e.personal.Head.Seq != seq+1 || n < 30 {
				t.Errorf("the head is revision %d, after %d tries", e.personal.Head.Seq, n)
			}
			t.Logf("sent %d times, as %d commits", n, len(was))
			e.settledWith(other, left)
		})
	}
}

// The wait after a long fault goes on when the next connection comes after it was
// over: that one's first look sends the proposal of before, for it does not know yet
// how long the changes have been there, and the look after it does not send again.
func TestTheProposalOfBeforeKeepsThePace(t *testing.T) {
	t.Parallel()
	const every = time.Minute
	e, _ := changed(t)
	p, pass := e.tried(every)
	p.judge = always(errServerFault)
	pass(20 * time.Minute)
	e.nextSyncer(e.syncer.failed)
	p.c.pass(10 * time.Minute)
	n := len(p.at)
	pass(20 * time.Minute)
	if len(p.at) < n+4 || p.at[n].Sub(p.at[n-1]) < 10*time.Minute {
		t.Fatalf("sent %d times more", len(p.at)-n)
	}
	for i := n + 1; i < len(p.at); i++ {
		if gap := p.at[i].Sub(p.at[i-1]); gap < 4*time.Minute {
			t.Errorf("try %d on the next connection comes %s after the one before", i-n+1, gap)
		}
	}
}

// What the Control Plane published while the answer was lost is found at the head
// before it is sent again, whatever the Control Plane would say of it then.
func TestWhatWasPublishedIsNotAskedForAgain(t *testing.T) {
	t.Parallel()
	for _, restart := range []bool{false, true} {
		e, other := changed(t)
		seq, left := e.personal.Head.Seq, e.files()
		p, pass := e.tried(time.Minute)
		p.judge = always(errServerFault)
		pass(5 * time.Minute)
		n := len(p.commits)
		p.loseAnswer = true
		p.judge = func([]byte) error {
			p.judge = func([]byte) error { return configrepo.ErrUnknownCommit }
			return nil
		}
		for e.personal.Head.Seq == seq {
			pass(time.Minute)
		}
		p.loseAnswer = false
		if restart {
			e.nextSyncer(Unpublished{})
		}
		e.passes(p, 10*time.Minute, 2*time.Hour)
		if len(p.commits) != n+1 || e.personal.Head.Seq != seq+1 {
			t.Errorf("started anew %v: sent %d times more, the head is revision %d", restart, len(p.commits)-n, e.personal.Head.Seq)
		}
		if l := e.ledger(e.personal); l.RefusedProposal != nil {
			t.Errorf("written down as refused: %+v", l.RefusedProposal)
		}
		e.settledWith(other, left)
	}
}

// What was sent and not answered is not forgotten because the PC's clock says that
// it was long ago. The change is taken back, and then the first commit lands after
// all: that is what this PC sent, no other PC's wish, and the user's files stay.
func TestAClockSetForwardForgetsNoProposal(t *testing.T) {
	t.Parallel()
	e, other := twoPCs(t, map[string]string{"notes.md": "v1\n", "gone.md": "g\n", "z.md": "z\n"})
	seq, parent := e.personal.Head.Seq, headOf(e.personal)
	e.write("personal/notes.md", "v2\n")
	e.remove("personal/gone.md")
	p, pass := e.tried(time.Minute)
	// The answer is lost, and the next one is that it is not found: each time
	// another commit is made, and the record is full in minutes.
	var bundles [][]byte
	was := map[string]bool{}
	p.judge = func(bundle []byte) error {
		commit := commitIn(bundle)
		if was[commit] {
			return configrepo.ErrUnknownCommit
		}
		was[commit] = true
		bundles = append(bundles, bundle)
		return errServerFault
	}
	for len(e.ledger(e.personal).proposals()) < maxUnanswered {
		pass(time.Minute)
	}
	for range 3 {
		p.c.pass(6 * time.Hour)
		pass(2 * time.Minute)
	}
	e.write("personal/notes.md", "v1\n")
	e.write("personal/gone.md", "g\n")
	left := e.files()
	p.judge = always(errServerFault)
	pass(3 * time.Minute)
	if answer, err := p.plane.Publish(context.Background(), e.personal.ID, parent, bundles[0]); err != nil || answer.Revision == nil {
		t.Fatal(answer, err)
	}
	p.judge = nil
	pass(10 * time.Minute)
	if got := e.files(); !maps.Equal(got, left) {
		t.Errorf("the PC holds %q; want %q", got, left)
	}
	if e.personal.Head.Seq != seq+2 {
		t.Errorf("the head is revision %d", e.personal.Head.Seq)
	}
	e.settledWith(other, left)
}
