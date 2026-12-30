package configsync

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"testing"
	"time"
	memory "unsafe" // the package has something else of that name

	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

var errServerFault = errors.New("rpc error: code = Unavailable")

// tries is a plane that writes down when it was sent a commit, by the test's
// clock, and which. An error of judge is its answer.
type tries struct {
	*plane
	c       *clock
	at      []time.Time
	commits []string
	judge   func(bundle []byte) error
	// cut ends the connection, and with it the look that goes on. The next look
	// is another Syncer's, which is handed what this one remembers.
	cut context.CancelFunc
}

func (p *tries) Publish(ctx context.Context, scopeID, parentID string, bundle []byte) (Published, error) {
	header, _, _ := bytes.Cut(bundle, []byte("\n\n"))
	commit, _, _ := bytes.Cut(header[bytes.LastIndexByte(header, '\n')+1:], []byte(" "))
	p.at, p.commits = append(p.at, p.c.at), append(p.commits, string(commit))
	if p.judge != nil {
		if err := p.judge(bundle); err != nil {
			return Published{}, err
		}
	}
	return p.plane.Publish(ctx, scopeID, parentID, bundle)
}

// tried has e look every so often by the test's clock, as Run does at the
// interval. What was changed before is found, and goes at the next look. pass is
// time that passes so, and never more than it says.
func (e *env) tried(every time.Duration) (p *tries, pass func(time.Duration)) {
	c := e.clocked(0)
	p = &tries{plane: e.plane, c: c}
	e.syncer.o.Source, e.syncer.retryAfter = p, every*4/5
	e.mustOnce()
	return p, func(d time.Duration) {
		for end := c.at.Add(d); !c.at.Add(every).After(end); {
			c.pass(every)
			ctx, cut := context.WithCancel(context.Background())
			p.cut = cut
			_ = e.syncer.Once(ctx)
			if ctx.Err() != nil {
				e.nextSyncer(e.syncer.failed)
			}
			cut()
		}
	}
}

// changed is a PC on which a file was changed and one removed.
func changed(t *testing.T) (e, other *env) {
	e, other = twoPCs(t, map[string]string{"notes.md": "v1\n", "gone.md": "g\n"})
	e.write("personal/notes.md", "v2\n")
	e.remove("personal/gone.md")
	return e, other
}

// nextSyncer starts another in the place of e's, which remembers so much.
func (e *env) nextSyncer(remembers Unpublished) {
	e.t.Helper()
	was := e.syncer
	s, err := New(Options{StateDir: e.stateDir, SyncDir: e.syncDir, TenantID: e.plane.tenant, Source: was.o.Source, Unpublished: remembers})
	if err != nil {
		e.t.Fatal(err)
	}
	s.now, s.confirmAge, s.groupWait, s.retryAfter = was.now, was.confirmAge, was.groupWait, was.retryAfter
	e.syncer = s
}

func always(err error) func([]byte) error { return func([]byte) error { return err } }

// A fault of the server is no refusal. The Worker keeps the changes, says that
// they wait, and sends them again for as long as it lasts, also past the hour a
// refusal is remembered: at the interval for five minutes, then more and more
// rarely, down to once in five minutes. Nothing is written down against them.
// When it is over they are published, once.
func TestAFaultOfTheServerIsNoRefusal(t *testing.T) {
	t.Parallel()
	const steady, rare = 5 * time.Minute, 5 * time.Minute
	e, other := changed(t)
	head := e.personal.Head
	p, pass := e.tried(DefaultInterval)
	p.judge = always(errServerFault)
	pass(refusalRetry + 10*time.Minute)
	var gaps []time.Duration
	for i := 1; i < len(p.at); i++ {
		gap, after := p.at[i].Sub(p.at[i-1]), p.at[i-1].Sub(p.at[0])
		if after < steady && gap != DefaultInterval || gap > rare || i > 1 && gap < gaps[i-2] {
			t.Errorf("%s after the first try it waited %s; before that, %v", after, gap, gaps)
		}
		gaps = append(gaps, gap)
	}
	if len(gaps) == 0 || gaps[len(gaps)-1] <= rare-DefaultInterval*6/5 {
		t.Errorf("at the end it does not wait five minutes: %v", gaps)
	}
	t.Logf("sent %d times in %s, after waits of %v", len(p.at), p.c.at.Sub(p.at[0]), gaps)
	if n := len(p.at); n < 60 || n > 70 { // 48 at the interval, five while the wait grows, one in five minutes
		t.Errorf("sent %d times: %v", n, gaps)
	}
	if l := e.ledger(e.personal); l.RefusedProposal != nil || len(l.RefusedFiles) != 0 {
		t.Errorf("written down as refused: %+v, %+v", l.RefusedProposal, l.RefusedFiles)
	}
	e.wantReport(e.personal, Report{AppliedRevisionID: head.ID, Drift: 2, Pending: 2})
	e.wantFiles(map[string]string{"personal/notes.md": "v2\n"})

	p.judge = nil
	pass(2 * rare)
	if len(p.published) != 1 || e.personal.Head.Seq != head.Seq+1 {
		t.Errorf("published %d times, the head is revision %d", len(p.published), e.personal.Head.Seq)
	}
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
	other.mustOnce()
	other.wantFiles(map[string]string{"personal/notes.md": "v2\n"})
}

// How long changes still wait once the fault is over. Slower is only what the
// Control Plane itself did not take, when it had told the heads: not what a
// broken connection or a fault of this PC kept.
func TestAfterAFault(t *testing.T) {
	t.Parallel()
	server := func(_ *env, p *tries) { p.judge = always(errServerFault) }
	for name, c := range map[string]struct {
		lasts time.Duration
		fault func(*env, *tries)
		// then is what else happens as it ends.
		then   func(*env, *tries)
		within time.Duration
	}{
		"of a minute":          {time.Minute, server, nil, DefaultInterval},
		"of twenty minutes":    {20 * time.Minute, server, nil, 5 * time.Minute},
		"a file is saved":      {20 * time.Minute, server, func(e *env, _ *tries) { e.write("personal/notes.md", "v3\n") }, 2 * DefaultInterval},
		"another file is made": {20 * time.Minute, server, func(e *env, _ *tries) { e.write("personal/more.md", "m\n") }, 2 * DefaultInterval},
		"the Worker starts": {20 * time.Minute, server, func(e *env, _ *tries) {
			e.nextSyncer(Unpublished{})
		}, 2 * DefaultInterval},
		"its connection is a new one": {20 * time.Minute, server, func(e *env, _ *tries) {
			e.nextSyncer(e.syncer.failed)
		}, 5 * time.Minute},
		"ten minutes without a network": {10 * time.Minute, func(_ *env, p *tries) { p.listErr = errServerFault }, nil, DefaultInterval},
		"the network goes while it is sent": {10 * time.Minute, func(_ *env, p *tries) {
			p.judge = func([]byte) error { p.listErr = errServerFault; return p.listErr }
		}, nil, DefaultInterval},
		"the network goes while it is sent, and is not steady when it is back": {10 * time.Minute, func(_ *env, p *tries) {
			p.judge = func([]byte) error { p.listErr = errServerFault; return p.listErr }
		}, func(_ *env, p *tries) {
			p.judge = func([]byte) error {
				p.judge = func([]byte) error { p.judge = nil; return errServerFault }
				return errServerFault
			}
		}, 3 * DefaultInterval},
		"the connection breaks each time it is sent": {20 * time.Minute, func(_ *env, p *tries) {
			p.judge = func([]byte) error { p.cut(); return errServerFault }
		}, nil, 5 * time.Minute},
		"twenty minutes of a git that is killed on the PC": {20 * time.Minute, func(e *env, _ *tries) {
			e.syncer.git.Path, _ = killedWhenAsked(e.t, e.syncer.git.Path)
		}, nil, DefaultInterval},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e, _ := changed(t)
			seq, git := e.personal.Head.Seq, e.syncer.git.Path
			p, pass := e.tried(DefaultInterval)
			c.fault(e, p)
			pass(c.lasts)
			if e.personal.Head.Seq != seq {
				t.Fatal("it was published during the fault")
			}
			p.judge, p.listErr, e.syncer.git.Path = nil, nil, git
			if c.then != nil {
				c.then(e, p)
			}
			pass(c.within)
			if got := e.last(e.personal); e.personal.Head.Seq == seq || got.Pending != 0 {
				t.Errorf("%s after the end: the head is revision %d, and %+v; it was sent %d times", c.within, e.personal.Head.Seq, got, len(p.at))
			}
			// The next fault begins at the interval again.
			pass(5*time.Minute + 2*DefaultInterval)
			e.write("personal/notes.md", "v9\n")
			p.judge = always(errServerFault)
			n := len(p.at)
			pass(6 * DefaultInterval)
			if got := len(p.at) - n; got != 5 {
				t.Errorf("the next fault: sent %d times in six intervals, the first of which finds the change", got)
			}
		})
	}
}

// A connection that breaks while a change is sent is no reason to send it again
// before the interval is over, whatever has the next connection look.
func TestABrokenConnectionWaitsForTheInterval(t *testing.T) {
	t.Parallel()
	e, _ := changed(t)
	p, pass := e.tried(time.Second)
	e.syncer.retryAfter = DefaultInterval * 4 / 5
	p.judge = func([]byte) error { p.cut(); return errServerFault }
	pass(5 * time.Minute)
	if len(p.at) < 30 {
		t.Fatalf("sent %d times", len(p.at))
	}
	for i := 1; i < len(p.at); i++ {
		if gap := p.at[i].Sub(p.at[i-1]); gap < DefaultInterval*4/5 || p.commits[i] != p.commits[0] {
			t.Errorf("try %d came %s after the one before, with %s", i+1, gap, p.commits[i])
		}
	}
}

// The changes were published, and the connection broke before the answer: also
// after a long fault, when they would wait for minutes. They are not sent again,
// and what is changed next does not wait for them, whether that is before the
// Worker is connected again or later.
func TestWhatWasPublishedAsTheConnectionBrokeHoldsNothingBack(t *testing.T) {
	t.Parallel()
	for _, faulty := range []time.Duration{0, 20 * time.Minute} {
		for _, later := range []time.Duration{0, DefaultInterval, 10 * time.Minute} {
			t.Run(fmt.Sprintf("after a fault of %s, the next change %s later", faulty, later), func(t *testing.T) {
				t.Parallel()
				e, _ := changed(t)
				seq := e.personal.Head.Seq
				p, pass := e.tried(DefaultInterval)
				p.judge = always(errServerFault)
				pass(faulty)
				p.judge, p.loseAnswer = func([]byte) error { p.cut(); return nil }, true
				for range 40 {
					if pass(DefaultInterval); e.personal.Head.Seq != seq {
						break
					}
				}
				p.judge, p.loseAnswer = nil, false
				n := len(p.commits)
				if e.personal.Head.Seq != seq+1 || e.personal.Head.GitCommit != p.commits[n-1] {
					t.Fatalf("sent %d times, the head is %+v", n, e.personal.Head)
				}
				pass(later)
				e.write("personal/notes.md", "next\n")
				pass(2 * DefaultInterval)
				if len(p.commits) != n+1 || e.personal.Head.Seq != seq+2 {
					t.Errorf("sent %d times more, the head is %+v", len(p.commits)-n, e.personal.Head)
				}
				if l := e.ledger(e.personal); len(l.Conflicts) != 0 || l.Proposed != nil || len(e.syncer.failed) != 0 {
					t.Errorf("the record: %+v, and %v is remembered", l, e.syncer.failed)
				}
				e.wantFiles(map[string]string{"personal/notes.md": "next\n"})
			})
		}
	}
}

// A refusal is an answer: the server was there. When the changes are sent again
// an hour later, a fault that meets them begins at the interval, however long
// the one before the refusal had lasted.
func TestAFaultAfterARefusal(t *testing.T) {
	t.Parallel()
	e, _ := changed(t)
	p, pass := e.tried(DefaultInterval)
	p.judge = always(errServerFault)
	pass(20 * time.Minute)
	p.judge, p.answer = nil, &Published{Violations: []Violation{{Rule: "tree.too_large"}}}
	pass(5 * time.Minute)
	p.judge, p.answer = always(errServerFault), nil
	n := len(p.at)
	pass(refusalRetry + time.Minute)
	if len(p.at) < n+7 {
		t.Fatalf("sent %d times after the hour of the refusal", len(p.at)-n)
	}
	for i, at := range p.at[n+1:] {
		if wait := at.Sub(p.at[n+i]); wait != DefaultInterval {
			t.Errorf("wait %d is %s", i+1, wait)
		}
	}
}

// Changes that are sent again are the same commit, and wait once at the Control
// Plane. Another PC's upload, which has waited longer, still waits after ten
// minutes in which a store took the commit each time and the publication
// failed. What is published in the end is that commit. So it is when the
// connection breaks each minute, or in each publication: before the commit came
// or after.
func TestAFailingWorkerTakesOnePlace(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("gitleaks"); err != nil {
		t.Skip("gitleaks is not installed")
	}
	for _, breaks := range []string{"never", "each minute", "before the upload", "after the upload"} {
		t.Run("the connection breaks "+breaks, func(t *testing.T) { takesOnePlace(t, breaks) })
	}
}

func takesOnePlace(t *testing.T, breaks string) {
	t.Parallel()
	store, err := configrepo.Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	key := configrepo.RepoKey{TenantID: tenant.ID{1}, ScopeID: tenant.ID{2}}
	receive := func(bundle []byte) error {
		if _, err := store.Receive(context.Background(), key, "", bytes.NewReader(bundle)); err != nil {
			t.Errorf("the store: %v", err)
		}
		return errServerFault
	}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	other := e.peer()
	e.mustOnce()
	other.mustOnce()
	other.write("personal/theirs.md", "theirs\n")
	e.write("personal/notes.md", "mine\n")
	theirs, look := other.tried(20 * time.Second)
	theirs.judge = receive
	look(20 * time.Second)

	mine, pass := e.tried(20 * time.Second)
	mine.judge = func(bundle []byte) error {
		err := errServerFault
		if breaks != "before the upload" {
			err = receive(bundle)
		}
		if strings.HasSuffix(breaks, "the upload") {
			mine.cut()
		}
		return err
	}
	for range 10 {
		pass(time.Minute)
		if breaks == "each minute" {
			e.nextSyncer(e.syncer.failed)
		}
	}
	if len(theirs.commits) != 1 || len(mine.commits) < 15 {
		t.Fatalf("sent %d and %d times", len(theirs.commits), len(mine.commits))
	}
	commit := mine.commits[0]
	for i, c := range mine.commits {
		if c != commit {
			t.Fatalf("try %d is another commit than the first", i+1)
		}
	}
	waits := map[string]string{"the other PC's": theirs.commits[0]}
	if breaks != "before the upload" {
		waits["the Worker's"] = commit
	}
	for whose, commit := range waits {
		if _, err := store.Staged(key, commit); err != nil {
			t.Errorf("%s does not wait: %v", whose, err)
		}
	}
	mine.judge = nil
	pass(5 * time.Minute)
	if h := e.personal.Head; h == nil || h.GitCommit != commit || h.Seq != 1 {
		t.Errorf("the head is %+v, want %s", h, commit)
	}
}

// The Control Plane forgets a commit an hour after it came. The Worker sends
// another before that, so that no publication meets that hour: also when the PC
// slept meanwhile, or its clock was set.
func TestTheSameCommitIsNotSentForAnHour(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		// wall and ran are what the two clocks go on by after twenty minutes, and
		// took what that took.
		wall, ran, took time.Duration
		every           time.Duration
		commits         int
	}{
		"nothing happens":                          {0, 0, 0, time.Minute, 4},
		"the PC sleeps for 45 minutes":             {45 * time.Minute, 0, 45 * time.Minute, 5 * time.Minute, 5},
		"it sleeps for ten minutes":                {10 * time.Minute, 0, 10 * time.Minute, 5 * time.Minute, 4},
		"its clock is set back, by twenty minutes": {-20 * time.Minute, 0, 0, 5 * time.Minute, 4},
		"its clock is set back, by an hour":        {-time.Hour, 0, 0, 5 * time.Minute, 5},
		"its clock is set ahead by an hour":        {time.Hour, 0, 0, 5 * time.Minute, 5},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e, _ := changed(t)
			p, pass := e.tried(c.every)
			p.judge = always(errServerFault)
			pass(20 * time.Minute)
			n := len(p.at)
			p.c.at = moved(t, p.c.at, c.wall, c.ran)
			pass(3*time.Hour - 20*time.Minute)
			first := map[string]time.Duration{}
			for i, commit := range p.commits {
				after := p.at[i].Sub(p.at[0])
				if i >= n { // what the clock that runs did not see
					after += c.took - c.ran
				}
				if _, known := first[commit]; !known {
					first[commit] = after
				}
				if d := after - first[commit]; d > configrepo.StagingTTL-10*time.Minute {
					t.Errorf("a commit is sent again %s after it was first", d)
				}
			}
			if len(first) != c.commits {
				t.Errorf("%d commits", len(first))
			}
		})
	}
}

// moved is at when the wall clock went on by wall and the monotonic one by ran.
// Nothing but a sleep or a clock that is set makes such a time, so its second
// field, the monotonic reading, is changed here.
func moved(t *testing.T, at time.Time, wall, ran time.Duration) time.Time {
	t.Helper()
	to := at.Add(wall)
	*(*int64)(memory.Add(memory.Pointer(&to), 8)) += int64(ran - wall)
	if to.Sub(at) != ran || to.Round(0).Sub(at.Round(0)) != wall {
		t.Fatalf("a time is not made so here: %s and %s", to.Sub(at), to.Round(0).Sub(at.Round(0)))
	}
	return to
}

// The server published the changes, at a later try with the same commit, and its
// answer was a fault, or none came. The Worker finds its own commit at the head:
// it sends nothing again, and has no conflict with itself.
func TestWhatWasPublishedWithoutAnAnswerIsNotSentAgain(t *testing.T) {
	t.Parallel()
	e, other := changed(t)
	seq := e.personal.Head.Seq
	p, pass := e.tried(DefaultInterval)
	p.judge = always(errServerFault)
	pass(3 * DefaultInterval)
	p.judge, p.loseAnswer = nil, true
	pass(DefaultInterval)
	p.loseAnswer = false
	pass(10 * time.Minute)
	if n := len(p.commits); n != 4 || p.commits[3] != p.commits[0] || e.personal.Head.Seq != seq+1 || e.personal.Head.GitCommit != p.commits[0] {
		t.Errorf("sent %v, the head is %+v", p.commits, e.personal.Head)
	}
	if l := e.ledger(e.personal); len(l.Conflicts) != 0 || l.Proposed != nil || l.RefusedProposal != nil {
		t.Errorf("the record: %+v", l)
	}
	e.wantReport(e.personal, Report{AppliedRevisionID: e.personal.Head.ID})
	want := map[string]string{"personal/notes.md": "v2\n"}
	e.wantFiles(want)
	other.mustOnce()
	other.wantFiles(want)
}
