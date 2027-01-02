package configsync

import (
	"context"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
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
// What the directory holds then goes as another commit: at once when it is another
// change, and fifty minutes after the first when it is the same, for until then the
// first may have become a revision and nothing said so. A change that was taken back
// does not go at all, nothing is said to wait, and the next one meets no pace of the
// fault before it.
func TestOneCommitThatIsNotTakenKeepsNothingBack(t *testing.T) {
	t.Parallel()
	const every = time.Minute
	for name, c := range map[string]struct {
		then func(*env, *tries)
		back string // what notes.md holds two hours after the change was taken back
		same bool   // it is the same change still
	}{
		"nothing else happens": {same: true},
		"the Worker starts":    {same: true, then: func(e *env, _ *tries) { e.nextSyncer(Unpublished{}) }},
		"the connection is another one, again and again": {same: true, then: func(e *env, p *tries) {
			fails := p.judge
			p.judge = func(bundle []byte) error {
				err := fails(bundle)
				if err != nil {
					p.cut()
				}
				return err
			}
		}},
		"it is saved again":                          {then: func(e *env, _ *tries) { e.write("personal/notes.md", "v3\n") }},
		"another file is made":                       {then: func(e *env, _ *tries) { e.write("personal/more.md", "m\n") }},
		"a part of it is taken back":                 {then: func(e *env, _ *tries) { e.write("personal/gone.md", "g\n") }},
		"it is taken back":                           {back: "v4\n"},
		"it is taken back, and later made once more": {back: "v2\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e, other := changed(t)
			seq := e.personal.Head.Seq
			p, pass := e.tried(every)
			bad := map[string]bool{}
			p.judge = func(bundle []byte) error { bad[commitIn(bundle)] = true; p.judge = allBut(bad); return errServerFault }
			pass(20 * time.Minute)
			first, n := p.commits[0], len(p.commits)
			if c.then != nil {
				c.then(e, p)
			}
			left := e.files()
			switch {
			case c.same:
				pass(29 * time.Minute)
				for i, commit := range p.commits {
					if commit != first {
						t.Fatalf("try %d, %s after the first, is of another commit", i+1, p.at[i].Sub(p.at[0]))
					}
				}
				if e.personal.Head.Seq != seq || len(p.commits) < 10 {
					t.Fatalf("the head is revision %d, sent %d times", e.personal.Head.Seq, len(p.commits))
				}
				n = len(p.commits)
				pass(7 * time.Minute)
			case c.back != "":
				e.write("personal/notes.md", "v1\n")
				e.write("personal/gone.md", "g\n")
				pass(2 * time.Hour)
				report := e.last(e.personal)
				if st := e.statusOf(e.personal); st.Pending+len(st.Unsynced)+len(st.Conflicts)+report.Pending+report.Unsynced != 0 || st.ProposalRefused != "" || report.Failed {
					t.Errorf("said to wait: %+v, and to the Control Plane %+v", st, report)
				}
				if len(p.commits) != n || e.personal.Head.Seq != seq {
					t.Errorf("sent %d times more, the head is revision %d", len(p.commits)-n, e.personal.Head.Seq)
				}
				e.write("personal/notes.md", c.back)
				if c.back == "v2\n" {
					e.remove("personal/gone.md")
				}
				left = e.files()
				// It meets one connection that is lost, and goes at the interval after that.
				lost := false
				p.judge = func([]byte) error { p.judge, lost = nil, true; return errServerFault }
				pass(3 * every)
				if !lost {
					t.Error("it was not sent")
				}
				n++
			default:
				// What was there before goes, and what the user did now after
				// it or with it.
				if pass(every); e.personal.Head.Seq == seq {
					pass(every)
				}
				n++
			}
			if e.personal.Head.Seq != seq+1 || len(p.published) != 1 || len(p.commits) > n+2 {
				t.Errorf("the head is revision %d, published %d times, sent %d times more", e.personal.Head.Seq, len(p.published), len(p.commits)-n)
			}
			e.settledWith(other, left)
		})
	}
}

// Nothing that holds one certain file is taken: it is too large for the line, or a
// check does not end on it. While it is there nothing goes, for what is sent is the
// directory whole. When it is gone the rest goes at once, however long it was there.
func TestAFileTheServerDoesNotTakeKeepsNothingBackOnceItIsGone(t *testing.T) {
	t.Parallel()
	const every = 10 * time.Minute
	e, other := twoPCs(t, map[string]string{"notes.md": "v1\n"})
	seq := e.personal.Head.Seq
	e.write("personal/large.md", "large\n")
	p, pass := e.tried(every)
	p.judge = func([]byte) error {
		if _, err := os.Lstat(e.path("personal/large.md")); err == nil {
			return errServerFault
		}
		return nil
	}
	pass(8 * time.Hour)
	if e.personal.Head.Seq != seq || len(p.at) < 40 {
		t.Fatalf("sent %d times, the head is revision %d", len(p.at), e.personal.Head.Seq)
	}
	e.remove("personal/large.md")
	e.write("personal/notes.md", "v2\n")
	pass(2 * every)
	if e.personal.Head.Seq != seq+1 {
		t.Fatalf("the head is revision %d", e.personal.Head.Seq)
	}
	e.settledWith(other, map[string]string{"personal/notes.md": "v2\n"})
}

// A proposal of before and the one made after it, for the changes are others or fifty
// minutes are over, are on one revision,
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
						if first == nil {
							t.Fatal("nothing was sent")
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
							// Until another is made, the first is not answered.
							next := p.judge
							p.judge = func(bundle []byte) error {
								if commitIn(bundle) == commitIn(first) {
									return errServerFault
								}
								p.judge = next
								return next(bundle)
							}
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

// The record of a fault holds what may still land and nothing else: a commit is let
// go two hours after it was sent last, by the clock of the process, and not before.
// Nothing is kept back for the number of them.
func TestTheRecordOfALongFaultHoldsWhatMayLand(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		every   time.Duration
		saves   bool // another change at every other look: one that was just made is not sent yet
		lost    bool // what was sent before is not found
		undated bool // the record has a proposal of a Worker that wrote no date
		cut     bool // the connection ends with each try
		most    int
	}{
		"nothing is taken":                      {every: sameCommit / 2, most: 4},
		"and what was sent before is not found": {every: 10 * time.Minute, lost: true, most: 13},
		"and the user goes on saving":           {every: 10 * time.Minute, saves: true, most: 13},
		"and each try ends the connection":      {every: 10 * time.Minute, undated: true, cut: true, saves: true, most: 14},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e, other := changed(t)
			seq, older := e.personal.Head.Seq, strings.Repeat("a", 40)
			if c.undated {
				l := e.ledger(e.personal)
				l.Unanswered = []proposed{{Commit: older, Changes: map[string]string{"notes.md": sha256Hex([]byte("older"))}}}
				if err := l.forged(filepath.Join(e.stateDir, ledgerDir, e.personal.ID)); err != nil {
					t.Fatal(err)
				}
			}
			p, pass := e.tried(c.every)
			again := false
			p.judge = func(bundle []byte) error {
				n := len(p.commits) - 1
				if again = !again && slices.Contains(p.commits[:n], p.commits[n]); again && c.lost {
					return configrepo.ErrUnknownCommit
				}
				if c.cut {
					p.cut()
				}
				return errServerFault
			}
			holds := func() (out []string) {
				for _, sent := range e.ledger(e.personal).proposals() {
					out = append(out, sent.Commit)
				}
				return out
			}
			most := 0
			for i := range 5 * time.Hour / c.every {
				if c.saves && i%2 == 0 {
					e.write("personal/notes.md", fmt.Sprintf("save %d\n", i))
				}
				pass(c.every)
				now := holds()
				most = max(most, len(now))
				if len(now) > c.most {
					t.Fatalf("the record holds %d proposals", len(now))
				}
				for i, commit := range p.commits {
					if p.c.at.Sub(p.at[i]) < landsWithin && !slices.Contains(now, commit) {
						t.Fatalf("a commit sent %s ago is not in the record", p.c.at.Sub(p.at[i]))
					}
				}
				if c.undated && (p.c.at.Sub(p.at[0]) < landsWithin) != slices.Contains(now, older) {
					t.Fatalf("%s after the first try the one before is there: %v", p.c.at.Sub(p.at[0]), slices.Contains(now, older))
				}
			}
			commits := map[string]bool{}
			for _, commit := range p.commits {
				commits[commit] = true
			}
			t.Logf("sent %d times, as %d commits, %d in the record at the most", len(p.at), len(commits), most)
			if c.saves && !c.cut && len(commits) < 15 {
				t.Errorf("the saves did not go out: %d commits", len(commits))
			}
			if e.personal.Head.Seq != seq || e.ledger(e.personal).RefusedProposal != nil {
				t.Errorf("the head is revision %d", e.personal.Head.Seq)
			}
			left := e.files()
			p.judge = nil
			pass(2 * c.every)
			if e.personal.Head.Seq != seq+1 {
				t.Errorf("the head is revision %d", e.personal.Head.Seq)
			}
			e.settledWith(other, left)
		})
	}
}

// Nothing limits the size of the record. This one is of 225 commits, each of every
// file a scope may hold, and what waits for the user in it is read back. It is not
// the largest there can be: saves of many files in turn make ten times as many
// commits in two hours (ADR-037, limit 43).
func TestARecordOfManyProposalsIsReadBack(t *testing.T) {
	t.Parallel()
	dir, id := t.TempDir(), "73000000-0000-7000-8000-000000000001"
	l := ledger{Version: ledgerVersion, ScopeID: id, Kind: "user", RevisionID: id, Seq: 1, GitCommit: strings.Repeat("c", 40),
		Files: map[string]string{"notes.md": sha256Hex(nil)}, Held: map[string]bool{"held.md": true},
		Uncertain: map[string]conflict{"asked.md": {Mine: sha256Hex(nil)}}}
	changes := map[string]string{}
	for i := range configspec.MaxFiles {
		changes[fmt.Sprintf("claude/skills/one/file-%04d.md", i)] = sha256Hex([]byte{byte(i)})
	}
	const sent = 225
	for i := range sent {
		l.Unanswered = append(l.Unanswered, proposed{Commit: fmt.Sprintf("%040d", i), Changes: changes, At: int64(i)})
	}
	if err := l.forged(dir); err != nil {
		t.Fatal(err)
	}
	back, err := loadLedger(dir, id, "user")
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(filepath.Join(dir, ledgerFile)); err == nil {
		t.Logf("%d MB", info.Size()>>20)
	}
	if len(back.proposals()) != sent || !back.Held["held.md"] || !back.waits("asked.md") || !maps.Equal(back.Unanswered[sent-1].Changes, changes) {
		t.Errorf("%d proposals, held %v, asked %v", len(back.proposals()), back.Held, back.Uncertain)
	}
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
				if l := e.ledger(e.personal); l.RefusedProposal != nil || len(l.proposals()) > len(was) {
					t.Fatalf("%d proposals, refused %+v", len(l.proposals()), l.RefusedProposal)
				}
				e.nextSyncer(Unpublished{})
				e.mustOnce()
			}
			n := len(p.at)
			p.judge = nil
			pass(2 * every)
			if e.personal.Head.Seq != seq+1 || n < 30 || n > 30*looks {
				t.Errorf("the head is revision %d, after %d tries", e.personal.Head.Seq, n)
			}
			t.Logf("sent %d times, as %d commits", n, len(was))
			e.settledWith(other, left)
		})
	}
}

// The Control Plane does not find a commit that was sent before, however often it is
// sent again, and takes one that comes for the first time. The look after the first
// such answer sends another, also when what was sent before is known from the record
// alone: the Worker started since, or something else was saved and taken back.
func TestWhatIsNotFoundGoesAsAnotherCommit(t *testing.T) {
	t.Parallel()
	for name, before := range map[string]func(e *env, pass func(time.Duration)) int{
		"nothing before":          func(*env, func(time.Duration)) int { return 2 },
		"after a start":           func(e *env, _ func(time.Duration)) int { e.nextSyncer(Unpublished{}); return 3 }, // its first look sends nothing
		"another save, and back":  func(e *env, pass func(time.Duration)) int { e.savedAndBack(pass, 3); return 3 },  // nor the one that finds it back
		"another save, soon back": func(e *env, pass func(time.Duration)) int { e.savedAndBack(pass, 1); return 3 },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e, other := changed(t)
			seq, left := e.personal.Head.Seq, e.files()
			p, pass := e.tried(eightSeconds)
			p.judge = always(errServerFault)
			pass(5 * eightSeconds)
			looks := before(e, func(d time.Duration) { pass(d * eightSeconds) })
			p.judge = func([]byte) error {
				if n := len(p.commits) - 1; slices.Contains(p.commits[:n], p.commits[n]) {
					return configrepo.ErrUnknownCommit
				}
				return nil
			}
			n := len(p.commits)
			pass(time.Duration(looks) * eightSeconds)
			if e.personal.Head.Seq != seq+1 || len(p.commits)-n > looks {
				t.Errorf("after %d looks and %d tries the head is revision %d", looks, len(p.commits)-n, e.personal.Head.Seq)
			}
			e.settledWith(other, left)
		})
	}
}

// The other commit has the second of one that was sent before, for the clock is set
// back to it, and so it is that one. Not found again it is refused as any other:
// what goes anew is asked about once.
func TestWhatGoesAnewIsAskedAboutOnce(t *testing.T) {
	t.Parallel()
	e, _ := changed(t)
	p, pass := e.tried(eightSeconds)
	p.judge = always(errServerFault)
	pass(eightSeconds)
	p.judge = always(configrepo.ErrUnknownCommit)
	pass(eightSeconds)
	if l := e.ledger(e.personal); len(p.commits) != 2 || p.commits[0] != p.commits[1] || l.RefusedProposal != nil {
		t.Fatalf("sent %v, refused %+v", p.commits, l.RefusedProposal)
	}
	p.c.at = moved(t, p.c.at, p.at[0].Round(0).Sub(p.c.at.Round(0))-eightSeconds, 0)
	pass(eightSeconds)
	if len(p.commits) != 3 || p.commits[2] != p.commits[0] {
		t.Fatalf("the commit is not the one of before: %v", p.commits)
	}
	if e.ledger(e.personal).RefusedProposal == nil {
		t.Error("it was not found a second time, and is no refusal")
	}
}

// What goes anew waits for the interval as what failed does: a look that comes before,
// for something else, does not send it.
func TestWhatGoesAnewWaitsForTheInterval(t *testing.T) {
	t.Parallel()
	e, _ := changed(t)
	p, pass := e.tried(eightSeconds)
	p.judge = always(errServerFault)
	pass(eightSeconds)
	p.judge = always(configrepo.ErrUnknownCommit)
	pass(eightSeconds)
	if len(p.commits) != 2 || p.commits[0] != p.commits[1] {
		t.Fatalf("sent %v", p.commits)
	}
	p.judge = nil
	e.passes(p, time.Second, 5*time.Second)
	if len(p.commits) != 2 {
		t.Errorf("sent again %s after it was not found", p.at[2].Sub(p.at[1]))
	}
	pass(eightSeconds)
	if len(p.commits) != 3 || p.commits[2] == p.commits[0] {
		t.Errorf("at the interval: sent %v", p.commits)
	}
}

// savedAndBack has the user of e save notes.md and, after some looks, put back what
// was there.
func (e *env) savedAndBack(pass func(time.Duration), looks time.Duration) {
	was := e.files()["personal/notes.md"]
	e.write("personal/notes.md", "another\n")
	pass(looks)
	e.write("personal/notes.md", was)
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
	var first []byte
	p.judge = func(bundle []byte) error {
		if first == nil {
			first = bundle
		}
		return errServerFault
	}
	for i := range 4 {
		pass(3 * time.Minute)
		p.c.at = moved(t, p.c.at, 6*time.Hour, 0)
		e.write("personal/z.md", fmt.Sprintf("z %d\n", i))
	}
	pass(3 * time.Minute)
	e.write("personal/notes.md", "v1\n")
	e.write("personal/gone.md", "g\n")
	left := e.files()
	if answer, err := p.plane.Publish(context.Background(), e.personal.ID, parent, first); err != nil || answer.Revision == nil {
		t.Fatal(answer, err)
	}
	p.judge = nil
	pass(5 * time.Minute)
	if got := e.files(); !maps.Equal(got, left) {
		t.Errorf("the PC holds %q; want %q", got, left)
	}
	// The first commit; then z.md, which had been as it is for some looks; and then
	// the two that were put back a moment ago.
	if e.personal.Head.Seq != seq+3 {
		t.Errorf("the head is revision %d", e.personal.Head.Seq)
	}
	e.settledWith(other, left)
}

// Neither is it for the number that came since. The removal of a file is sent and the
// connection ends; the user puts the file back and saves others, more often than the
// limit of before allowed; then the first call lands. The file stays.
func TestNoNumberOfSavesForgetsWhatWasSent(t *testing.T) {
	t.Parallel()
	e, other := twoPCs(t, map[string]string{"gone.md": "g\n", "notes.md": "v1\n"})
	parent := headOf(e.personal)
	e.remove("personal/gone.md")
	p, pass := e.tried(eightSeconds)
	var first []byte
	p.judge = func(bundle []byte) error {
		if first == nil {
			first = bundle
		}
		return errServerFault
	}
	pass(eightSeconds)
	if first == nil {
		t.Fatal("the removal was not sent")
	}
	e.write("personal/gone.md", "g\n")
	const limit = 8 // that once stood here
	for i := range limit + 2 {
		e.write("personal/notes.md", fmt.Sprintf("save %d\n", i))
		pass(2 * eightSeconds) // two looks have to find the same
	}
	left := e.files()
	if n := len(e.ledger(e.personal).proposals()); n <= limit {
		t.Fatalf("%d proposals: the test does not come to what it asks about", n)
	}
	if answer, err := p.plane.Publish(context.Background(), e.personal.ID, parent, first); err != nil || answer.Revision == nil {
		t.Fatal(answer, err)
	}
	p.judge = nil
	pass(4 * eightSeconds)
	e.settledWith(other, left)
}

// Eight fixed sequences of saves, removals, starts, connections that end, a clock that
// is set, calls that fail, are not found, or land without an answer or later, in any
// order. (The walks of names have no step in which a publication fails.) What the user
// left is what both PCs hold in the end, nobody is asked, and no revision repeats the one
// before it.
func TestPublicationsThatFailInAnyOrder(t *testing.T) {
	t.Parallel()
	const every = 4 * time.Minute
	for seed := range uint64(8) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			r := rand.New(rand.NewPCG(seed, 41))
			e, other := twoPCs(t, map[string]string{"notes.md": "v1\n", "z.md": "z\n"})
			p, _ := e.tried(every)
			type call struct {
				parent string
				bundle []byte
			}
			var late []call
			var steps []string
			lands := func(c call) {
				answer, err := p.plane.Publish(context.Background(), e.personal.ID, c.parent, c.bundle)
				steps = append(steps, fmt.Sprintf("%.6s lands: %v, %v", commitIn(c.bundle), answer.Revision != nil, err))
			}
			mode := "fails"
			p.judge = func(bundle []byte) error {
				n, now := len(p.commits)-1, call{headOf(e.personal), bundle}
				steps = append(steps, fmt.Sprintf("%.6s sent: %s", p.commits[n], mode))
				switch mode {
				case "taken":
					return nil
				case "taken, and not heard":
					lands(now)
				case "goes on":
					late = append(late, now)
				case "not found":
					if slices.Contains(p.commits[:n], p.commits[n]) {
						return configrepo.ErrUnknownCommit
					}
				}
				return errServerFault
			}
			names := []string{"personal/notes.md", "personal/a.md", "personal/z.md"}
			for range 24 {
				at := names[r.IntN(3)]
				switch k := r.IntN(12); {
				case k < 3:
					steps = append(steps, "saved "+at)
					e.write(at, fmt.Sprintf("s%d\n", r.IntN(4)))
				case k == 3:
					if _, there := e.files()[at]; there {
						steps = append(steps, "removed "+at)
						e.remove(at)
					}
				case k == 4:
					steps = append(steps, "started")
					e.nextSyncer(Unpublished{})
				case k == 5:
					steps = append(steps, "connected")
					e.nextSyncer(e.syncer.failed)
				case k == 6 && len(late) > 0:
					lands(late[0])
					late = late[1:]
				case k == 7 && seed%2 == 1:
					set := time.Duration(r.IntN(13)-6) * time.Hour
					steps = append(steps, "clock "+set.String())
					p.c.at = moved(t, p.c.at, set, 0)
				default:
					mode = []string{"taken", "fails", "taken, and not heard", "goes on", "not found"}[r.IntN(5)]
				}
				e.passes(p, every, time.Duration(1+r.IntN(5))*every)
			}
			for _, i := range r.Perm(len(late)) {
				lands(late[i])
			}
			mode = "taken"
			left := e.files()
			e.passes(p, every, 8*every)
			e.settledWith(other, left)
			tree := ""
			for commit := e.personal.Head.GitCommit; commit != ""; commit = e.plane.author.Git(nil, "log", "-1", "--format=%P", commit) {
				before := tree
				if tree = e.plane.author.Git(nil, "rev-parse", commit+"^{tree}"); tree == before {
					t.Errorf("%.6s and the revision after it hold the same", commit)
				}
			}
			t.Logf("sent %d times, revision %d", len(p.commits), e.personal.Head.Seq)
			if t.Failed() {
				t.Log(strings.Join(steps, "\n"))
			}
		})
	}
}
