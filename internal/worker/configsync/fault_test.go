package configsync

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"
	memory "unsafe" // the package has something else of that name

	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/testprogram"
)

// eightSeconds is the interval of the tests of long faults. The pace is reckoned
// in waits and not in looks: at DefaultInterval, half of it, there are twice the
// looks and nothing else (TestThePaceAtTheInterval).
const eightSeconds = 8 * time.Second

var errServerFault = errors.New("rpc error: code = Unavailable")

// notFound is what the Worker's client makes of the answer NotFound.
var notFound = Published{NotFound: true, Violations: []Violation{{Rule: "publish.forbidden"}}}

// tries is a plane that writes down when it was sent a commit, by the test's
// clock, and which. An error of judge is its answer: ErrUnknownCommit as the
// gateway and the Worker's client tell it.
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
	p.at, p.commits = append(p.at, p.c.at), append(p.commits, commitIn(bundle))
	if p.judge != nil {
		if err := p.judge(bundle); errors.Is(err, configrepo.ErrUnknownCommit) {
			return notFound, nil
		} else if err != nil {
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
	return p, func(d time.Duration) { e.passes(p, every, d) }
}

func (e *env) passes(p *tries, every, d time.Duration) {
	for end := p.c.at.Add(d); !p.c.at.Add(every).After(end); {
		p.c.pass(every)
		ctx, cut := context.WithCancel(context.Background())
		p.cut = cut
		_ = e.syncer.Once(ctx)
		if ctx.Err() != nil {
			e.nextSyncer(e.syncer.failed)
		}
		cut()
	}
}

// goesOn is pass of tried with an interval of a minute, for a fault that is long
// already when a test begins: the wait has grown as much, after ten tries and not
// after fifty, and a try is most of what a test costs.
func (e *env) goesOn(p *tries, d time.Duration) {
	e.t.Helper()
	was := e.syncer.retryAfter
	e.syncer.retryAfter = time.Minute * 4 / 5
	e.passes(p, time.Minute, d)
	e.syncer.retryAfter = was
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
	s.now, s.confirmAge, s.unsureAge, s.groupWait, s.retryAfter, s.margin = was.now, was.confirmAge, was.unsureAge, was.groupWait, was.retryAfter, was.margin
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
	p, pass := e.tried(eightSeconds)
	p.judge = always(errServerFault)
	pass(refusalRetry + 10*time.Minute)
	var gaps []time.Duration
	for i := 1; i < len(p.at); i++ {
		gap, after := p.at[i].Sub(p.at[i-1]), p.at[i-1].Sub(p.at[0])
		if after < steady && gap != eightSeconds || gap > rare || i > 1 && gap < gaps[i-2] {
			t.Errorf("%s after the first try it waited %s; before that, %v", after, gap, gaps)
		}
		gaps = append(gaps, gap)
	}
	if len(gaps) == 0 || gaps[len(gaps)-1] <= rare-eightSeconds*6/5 {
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
		// long: the test begins when it is long already (goesOn).
		long  bool
		fault func(*env, *tries)
		// then is what else happens as it ends.
		then   func(*env, *tries)
		within time.Duration
	}{
		"of a minute":          {time.Minute, false, server, nil, eightSeconds},
		"of twenty minutes":    {20 * time.Minute, true, server, nil, 5 * time.Minute},
		"a file is saved":      {20 * time.Minute, true, server, func(e *env, _ *tries) { e.write("personal/notes.md", "v3\n") }, 2 * eightSeconds},
		"another file is made": {20 * time.Minute, true, server, func(e *env, _ *tries) { e.write("personal/more.md", "m\n") }, 2 * eightSeconds},
		"the Worker starts": {20 * time.Minute, true, server, func(e *env, _ *tries) {
			e.nextSyncer(Unpublished{})
		}, 2 * eightSeconds},
		"its connection is a new one": {20 * time.Minute, true, server, func(e *env, _ *tries) {
			e.nextSyncer(e.syncer.failed)
		}, 5 * time.Minute},
		"ten minutes without a network": {10 * time.Minute, false, func(_ *env, p *tries) { p.listErr = errServerFault }, nil, eightSeconds},
		"the network goes while it is sent": {10 * time.Minute, false, func(_ *env, p *tries) {
			p.judge = func([]byte) error { p.listErr = errServerFault; return p.listErr }
		}, nil, eightSeconds},
		"the network goes while it is sent, and is not steady when it is back": {10 * time.Minute, false, func(_ *env, p *tries) {
			p.judge = func([]byte) error { p.listErr = errServerFault; return p.listErr }
		}, func(_ *env, p *tries) {
			p.judge = func([]byte) error {
				p.judge = func([]byte) error { p.judge = nil; return errServerFault }
				return errServerFault
			}
		}, 3 * eightSeconds},
		"the connection breaks each time it is sent": {20 * time.Minute, true, func(_ *env, p *tries) {
			p.judge = func([]byte) error { p.cut(); return errServerFault }
		}, nil, 5 * time.Minute},
		"twenty minutes of a git that is killed on the PC": {20 * time.Minute, false, func(e *env, _ *tries) {
			e.syncer.git.Path, _ = killedWhenAsked(e.t, e.syncer.git.Path)
		}, nil, eightSeconds},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e, _ := changed(t)
			seq, git := e.personal.Head.Seq, e.syncer.git.Path
			p, pass := e.tried(eightSeconds)
			c.fault(e, p)
			if c.long {
				e.goesOn(p, c.lasts)
			} else {
				pass(c.lasts)
			}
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
			pass(5*time.Minute + 2*eightSeconds)
			e.write("personal/notes.md", "v9\n")
			p.judge = always(errServerFault)
			n := len(p.at)
			pass(6 * eightSeconds)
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
	e.syncer.retryAfter = eightSeconds * 4 / 5
	p.judge = func([]byte) error { p.cut(); return errServerFault }
	pass(5 * time.Minute)
	if len(p.at) < 30 {
		t.Fatalf("sent %d times", len(p.at))
	}
	for i := 1; i < len(p.at); i++ {
		if gap := p.at[i].Sub(p.at[i-1]); gap < eightSeconds*4/5 || p.commits[i] != p.commits[0] {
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
		for _, later := range []time.Duration{0, eightSeconds, 10 * time.Minute} {
			t.Run(fmt.Sprintf("after a fault of %s, the next change %s later", faulty, later), func(t *testing.T) {
				t.Parallel()
				e, _ := changed(t)
				seq := e.personal.Head.Seq
				p, pass := e.tried(eightSeconds)
				p.judge = always(errServerFault)
				e.goesOn(p, faulty)
				p.judge, p.loseAnswer = func([]byte) error { p.cut(); return nil }, true
				for range 40 {
					if pass(eightSeconds); e.personal.Head.Seq != seq {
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
				pass(2 * eightSeconds)
				if len(p.commits) != n+1 || e.personal.Head.Seq != seq+2 {
					t.Errorf("sent %d times more, the head is %+v", len(p.commits)-n, e.personal.Head)
				}
				if l := e.ledger(e.personal); len(l.Conflicts) != 0 || l.Proposed != nil || e.syncer.failed[e.personal.ID].said != "" {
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
	p, pass := e.tried(eightSeconds)
	p.judge = always(errServerFault)
	e.goesOn(p, 20*time.Minute)
	p.judge, p.answer = nil, &Published{Violations: []Violation{{Rule: "tree.too_large"}}}
	pass(5 * time.Minute)
	p.judge, p.answer = always(errServerFault), nil
	n := len(p.at)
	pass(refusalRetry + time.Minute)
	if len(p.at) < n+7 {
		t.Fatalf("sent %d times after the hour of the refusal", len(p.at)-n)
	}
	for i, at := range p.at[n+1:] {
		if wait := at.Sub(p.at[n+i]); wait != eightSeconds {
			t.Errorf("wait %d is %s", i+1, wait)
		}
	}
}

// Changes that are sent again are the same commit, and wait once at the Control
// Plane. Another PC's upload, which has waited longer, still waits after ten
// minutes in which a store took the commit each time and the publication
// failed. What is published in the end is that commit. So it is when the
// connection breaks each minute, or in each publication: before the commit came
// or after. There the store is not given again what waits in it (waitingRoom.all).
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
		if _, err := store.Staged(key, commitIn(bundle)); err == nil && breaks != "never" {
			return errServerFault
		}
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

// commitIn is the commit a bundle brings.
func commitIn(bundle []byte) string {
	header, _, _ := bytes.Cut(bundle, []byte("\n\n"))
	commit, _, _ := bytes.Cut(header[bytes.LastIndexByte(header, '\n')+1:], []byte(" "))
	return string(commit)
}

// waitingRoom is the store of a Control Plane that takes uploads and publishes
// nothing, on the test's clock: what waits there is as old as that clock says.
type waitingRoom struct {
	t     *testing.T
	store *configrepo.Store
	root  string
	key   configrepo.RepoKey
	c     *clock
	// came is when a commit began to wait, by the test's clock, and wrote the date
	// its record has for that: another one says that it began anew.
	came, wrote map[string]time.Time
	// all has every upload go to the store. If not, one of a commit that waits
	// there does not: it changes nothing, and is most of what a test costs.
	all bool
}

func newWaitingRoom(t *testing.T, c *clock) *waitingRoom {
	t.Helper()
	root := t.TempDir()
	store, err := configrepo.Open(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	return &waitingRoom{t: t, store: store, root: root, c: c, key: configrepo.RepoKey{TenantID: tenant.ID{1}, ScopeID: tenant.ID{2}},
		came: map[string]time.Time{}, wrote: map[string]time.Time{}}
}

// age gives every record the date that makes it as old as it is by the test's
// clock.
func (r *waitingRoom) age() {
	r.t.Helper()
	records, err := filepath.Glob(filepath.Join(r.root, "staging", "*", "*", "*", "staged.json"))
	for _, path := range records {
		var st configrepo.Staged
		raw, failed := os.ReadFile(path)
		err = errors.Join(err, failed, json.Unmarshal(raw, &st))
		if !st.StagedAt.Equal(r.wrote[st.Commit]) {
			r.came[st.Commit] = r.c.at
		}
		st.StagedAt = time.Now().Add(-r.c.at.Sub(r.came[st.Commit])).UTC().Truncate(time.Second)
		r.wrote[st.Commit] = st.StagedAt
		raw, failed = json.Marshal(st)
		err = errors.Join(err, failed, os.WriteFile(path, raw, 0o600),
			os.Chtimes(path, st.StagedAt, st.StagedAt), os.Chtimes(filepath.Dir(path), st.StagedAt, st.StagedAt))
	}
	if err != nil {
		r.t.Fatal(err)
	}
}

// takes has a bundle come, and the commit in it wait.
func (r *waitingRoom) takes(bundle []byte) string {
	r.t.Helper()
	r.age()
	if commit := commitIn(bundle); !r.all && r.waits(commit) {
		return commit
	}
	st, err := r.store.Receive(context.Background(), r.key, "", bytes.NewReader(bundle))
	if err != nil {
		r.t.Fatalf("the store: %v", err)
	}
	r.age()
	if !r.waits(st.Commit) {
		r.t.Errorf("%s came and does not wait", st.Commit)
	}
	return st.Commit
}

// take has uploads come one after the other, a second apart, the last a second
// before so long ago. Each waits as one store kept it that took it (uploads): the
// checks are not made again. No more may come than have a place, for nothing goes.
func (r *waitingRoom) take(come []upload, ago time.Duration) (commits []string) {
	r.t.Helper()
	now, scope := r.c.at, filepath.Join(r.root, "staging", tenant.FormatID(r.key.TenantID), tenant.FormatID(r.key.ScopeID))
	for i, u := range come {
		r.c.at = now.Add(time.Duration(i-len(come))*time.Second - ago)
		r.age()
		if err := os.CopyFS(filepath.Join(scope, u.commit), u.kept); err != nil {
			r.t.Fatal(err)
		}
		r.age()
		if !r.waits(u.commit) {
			r.t.Errorf("%s came and does not wait", u.commit)
		}
		commits = append(commits, u.commit)
	}
	if all, err := os.ReadDir(scope); err != nil || len(all) > 8 {
		r.t.Fatalf("%d wait, more than have a place: %v", len(all), err)
	}
	r.c.at = now
	return commits
}

func (r *waitingRoom) waits(commit string) bool {
	r.t.Helper()
	_, err := r.store.Staged(r.key, commit)
	if err != nil && !errors.Is(err, configrepo.ErrUnknownCommit) {
		r.t.Errorf("%s: %v", commit, err)
	}
	return err == nil
}

// No publication succeeds for hours. Fifty minutes after the first try the Worker
// sends another commit, and the one before waits until an hour after it came to the
// store. When the first try came there, both wait for ten minutes and the time of a
// call. When only later ones did it is longer, and there can be three. There are
// never four: a commit is sent for fifty minutes and waits for sixty, so the first
// is over long before the fourth, at 150. So nothing of five others goes before its
// hour. When all eight places are taken the one that has waited longest goes, as for
// any upload (ADR-014, decision 1), and it may be another PC's: with six others only
// one that waited for 45 minutes or more, with seven there is no such bound. Sent
// again it waits again, and can be published.
func TestThePlacesOfALongFault(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("gitleaks"); err != nil {
		t.Skip("gitleaks is not installed")
	}
	for name, c := range map[string]longFault{
		"six others wait, and came before": {
			others: 6, before: 2 * time.Minute, lasts: 108 * time.Minute, commits: 3, places: 2, all: true},
		"five others wait, and came as the first try reached the store, late": {
			others: 5, unreached: 45 * time.Minute, lasts: 170 * time.Minute, commits: 4, places: 3},
		"six others wait, and came as the first try reached the store, late": {
			others: 6, unreached: 45 * time.Minute, lasts: 108 * time.Minute, commits: 3, places: 3,
			goes: []time.Duration{50 * time.Minute}},
		"seven others wait, and came later": {
			others: 7, before: -5 * time.Minute, lasts: 58 * time.Minute, commits: 2, places: 1},
		"seven others wait, and came before": {
			others: 7, before: 2 * time.Minute, lasts: 58 * time.Minute, commits: 2, places: 2,
			goes: []time.Duration{50 * time.Minute}},
		"seven others wait, and came as the first try reached the store, late": {
			others: 7, unreached: 45 * time.Minute, lasts: 108 * time.Minute, commits: 3, places: 3,
			goes: []time.Duration{0, 50 * time.Minute}},
		"eight others wait, and came as the first try reached the store": {
			others: 8, unreached: 2 * time.Minute, lasts: 4 * time.Minute, commits: 1, places: 1, goes: []time.Duration{0}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c.test(t)
		})
	}
}

type longFault struct {
	others int
	// before is how long before the Worker's first try the others came.
	before time.Duration
	// unreached is how long the tries did not reach the store. When that is set
	// the others came just before the first that did.
	unreached time.Duration
	lasts     time.Duration
	// commits is how many the Worker makes of its changes, and all is that of the
	// waitingRoom.
	commits int
	all     bool
	// places is how many it has at once at most.
	places int
	// goes has a time for each of the others that goes before its hour is over, in
	// the order they came: it had waited for that, and no more than ten minutes longer.
	goes []time.Duration
}

func (c longFault) test(t *testing.T) {
	const every, hour = time.Minute, configrepo.StagingTTL
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.mustOnce()
	uploads := uploads(t)[:c.others]
	e.write("personal/notes.md", "mine\n")
	mine, pass := e.tried(every)
	room := newWaitingRoom(t, mine.c)
	room.all = c.all
	begins := mine.c.at.Add(every) // the first try
	var others []string
	come := func(ago time.Duration) { others = room.take(uploads, ago) }
	if c.before > 0 {
		come(c.before - every)
	}
	sent := map[string]bool{}
	mine.judge = func(bundle []byte) error {
		if mine.c.at.Before(begins.Add(c.unreached)) {
			return errServerFault
		}
		if c.unreached > 0 && others == nil {
			come(0)
		}
		sent[room.takes(bundle)] = true
		return errServerFault
	}

	went, places := map[int]bool{}, 0
	// two is the time with more than one place, and longest the most of it at a stretch.
	var two, stretch, longest time.Duration
	for mine.c.at.Before(begins.Add(c.lasts)) {
		pass(every)
		if c.before < 0 && others == nil && !mine.c.at.Before(begins.Add(-c.before)) {
			come(0)
		}
		room.age()
		have := 0
		for commit := range sent {
			if room.waits(commit) {
				have++
			}
		}
		if have > 3 || have == 0 && len(sent) > 0 {
			t.Fatalf("%s after the first try the Worker has %d places", mine.c.at.Sub(begins), have)
		}
		if stretch += every; have < 2 {
			stretch = 0
		} else {
			two, longest = two+every, max(longest, stretch)
		}
		places = max(places, have)
		for i, commit := range others {
			old := mine.c.at.Sub(room.came[commit])
			if room.waits(commit) || old >= hour-every || went[i] {
				continue
			}
			n := len(went)
			went[i] = true
			t.Logf("%s after the first try commit %d of the others goes, which waited %s", mine.c.at.Sub(begins), i+1, old)
			if i != n || n >= len(c.goes) || old < c.goes[n] || old > c.goes[n]+10*time.Minute {
				t.Errorf("it is not the one that waited longest, or not one of %v", c.goes)
			}
		}
	}
	t.Logf("sent %d times, as %d commits, %d places at most, more than one for %s, %s of it at a stretch", len(mine.at), len(sent), places, two, longest)
	if len(went) != len(c.goes) || len(sent) != c.commits || places != c.places {
		t.Errorf("%d of the others went before their hour was over; %d commits, %d places at most: want %+v", len(went), len(sent), places, c)
	}
	if c.unreached == 0 && (two > time.Duration(c.commits-1)*10*time.Minute || c.others < 7 && two < 5*time.Minute) {
		t.Errorf("more than one place for %s, and the first try reached the store", two)
	}
	// What went waits again when it is sent again, and can be published. So can
	// what the Worker sent last.
	last := mine.commits[len(mine.commits)-1]
	for i := range went {
		room.takes(uploads[i].bundle)
		room.canBePublished(others[i])
	}
	room.canBePublished(last)

	// The fault is over. One revision comes of all the commits.
	mine.judge = nil
	pass(5*time.Minute + every)
	if h := e.personal.Head; h == nil || h.GitCommit != last || h.Seq != 1 || len(mine.published) != 1 {
		t.Errorf("published %d times, the head is %+v", len(mine.published), h)
	}
}

// upload is a commit that somebody else made, the first of its repository: its
// bundle, and what the store of a Control Plane keeps of it while it waits.
type upload struct {
	bundle []byte
	commit string
	kept   fstest.MapFS
}

// uploads are eight, made once: the tests share them.
func uploads(t *testing.T) []upload {
	t.Helper()
	eightUploads.Do(func() {
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		e.mustOnce()
		p, look := e.tried(time.Minute)
		room := newWaitingRoom(t, p.c)
		p.judge = func(bundle []byte) error {
			u := upload{bundle: bundle, commit: room.takes(bundle), kept: fstest.MapFS{}}
			files, err := filepath.Glob(filepath.Join(room.root, "staging", "*", "*", u.commit))
			if err == nil && len(files) == 1 {
				kept := os.DirFS(files[0])
				err = fs.WalkDir(kept, ".", func(path string, d fs.DirEntry, err error) error {
					if err != nil || d.IsDir() {
						return err
					}
					raw, err := fs.ReadFile(kept, path)
					u.kept[path] = &fstest.MapFile{Data: raw, Mode: 0o600}
					return err
				})
			}
			if err != nil || u.kept["staged.json"] == nil {
				t.Errorf("the store keeps %v: %v", files, err)
			}
			eightUploads.all = append(eightUploads.all, u)
			return errServerFault
		}
		for i := range 8 {
			e.write("personal/theirs.md", fmt.Sprintf("theirs, %d\n", i))
			look(2 * time.Minute)
		}
	})
	if len(eightUploads.all) != 8 {
		t.Fatalf("made %d commits of 8", len(eightUploads.all))
	}
	return eightUploads.all
}

var eightUploads struct {
	sync.Once
	all []upload
}

// Two PCs of one owner fail for hours, and six commits of a person wait beside
// theirs. The second commit of one Worker is the ninth, and what goes for it is
// what the other still sends. That Worker sends it again by itself, no later than
// five minutes after: it waits again, and can be published. Its file is as it was,
// and nothing is written down against it. For it the oldest of the person's goes,
// and one more for the second commit of the other Worker. Here it ends with that,
// for nobody uploads those again. When the fault is over both changes reach both
// PCs, each as one revision.
func TestWhatGoesOfAnotherWorkerIsSentAgain(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("gitleaks"); err != nil {
		t.Skip("gitleaks is not installed")
	}
	const every, lasts = time.Minute, 2 * time.Hour
	one := newEnv(t)
	one.plane.scopes = []*Scope{one.personal}
	two := one.peer()
	one.mustOnce()
	two.mustOnce()
	uploads := uploads(t)[:6]
	one.write("personal/one.md", "one\n")
	first, _ := one.tried(every)
	second, _ := two.tried(every)
	c, begins := first.c, first.c.at.Add(every)
	second.c, two.syncer.now = c, c.now
	room := newWaitingRoom(t, c)

	// What a Worker sent last, how often that went before its hour was over, and
	// since when it is gone.
	type sender struct {
		e    *env
		p    *tries
		from time.Time // its tries reach the store from here on
		last string
		went int
		gone time.Time
	}
	workers := []*sender{{e: one, p: first, from: begins.Add(48 * time.Minute)}, {e: two, p: second}}
	var longest time.Duration
	for _, w := range workers {
		w.p.judge = func(bundle []byte) error {
			if c.at.Before(w.from) {
				return errServerFault
			}
			w.last = room.takes(bundle)
			if !w.gone.IsZero() {
				longest, w.gone = max(longest, c.at.Sub(w.gone)), time.Time{}
				room.canBePublished(w.last)
			}
			return errServerFault
		}
	}
	look := func() {
		c.pass(every)
		for i, w := range workers {
			_ = w.e.syncer.Once(context.Background())
			room.age()
			for j, w := range workers {
				if w.last != "" && w.gone.IsZero() && !room.waits(w.last) {
					w.went++
					w.gone = c.at
					t.Logf("%s after the first try Worker %d looks, and what Worker %d sent last goes, which waited %s", c.at.Sub(begins), i+1, j+1, c.at.Sub(room.came[w.last]))
				}
			}
		}
	}
	var persons []string
	early := map[string]bool{}
	for c.at.Before(begins.Add(lasts)) {
		switch c.at.Sub(begins) {
		case 36 * time.Minute:
			two.write("personal/two.md", "two\n")
		case 42 * time.Minute:
			persons = room.take(uploads, 0)
		}
		look()
		for i, commit := range persons {
			if old := c.at.Sub(room.came[commit]); !early[commit] && !room.waits(commit) && old < configrepo.StagingTTL-every {
				early[commit] = true
				t.Logf("%s after the first try commit %d of the person goes, which waited %s", c.at.Sub(begins), i+1, old)
			}
		}
	}
	t.Logf("sent %d and %d times; what each sent last went %d and %d times, and was gone for %s at most", len(first.at), len(second.at), workers[0].went, workers[1].went, longest)
	if workers[0].went != 0 || workers[1].went != 1 || !workers[1].gone.IsZero() || longest <= 0 || longest > 5*time.Minute || len(early) > 2 {
		t.Errorf("%d of the person's went before their hour was over", len(early))
	}
	if l := two.ledger(two.personal); l.RefusedProposal != nil || len(l.Conflicts) != 0 {
		t.Errorf("written down: %+v", l)
	}
	two.wantFiles(map[string]string{"personal/two.md": "two\n"})

	first.judge, second.judge = nil, nil
	for range 8 {
		look()
	}
	want := map[string]string{"personal/one.md": "one\n", "personal/two.md": "two\n"}
	one.wantFiles(want)
	two.wantFiles(want)
	if h := one.personal.Head; h == nil || h.Seq != 2 {
		t.Errorf("the head is %+v", h)
	}
}

func (r *waitingRoom) canBePublished(commit string) {
	r.t.Helper()
	st, err := r.store.Staged(r.key, commit)
	if err == nil {
		err = r.store.Promote(context.Background(), r.key, st)
	}
	if err != nil {
		r.t.Errorf("%s cannot be published: %v", commit, err)
	}
}

// The commit of the first fifty minutes is published after all, by a call that
// went on, as the next one is on its way; and the file is saved again just then.
// The next one is refused for its parent: one revision comes of the two. What was
// saved since is the next change, not a conflict with what this PC sent before.
func TestTheCommitBeforeIsPublishedAfterAll(t *testing.T) {
	t.Parallel()
	e, other := changed(t)
	seq := e.personal.Head.Seq
	p, pass := e.tried(time.Minute)
	var first []byte
	two := 0 // how many had been sent when the second commit was
	p.judge = func(bundle []byte) error {
		if first == nil {
			first = bundle
		}
		if p.commits[len(p.commits)-1] == p.commits[0] {
			return errServerFault
		}
		p.judge, two = nil, len(p.commits)
		late, err := p.plane.Publish(context.Background(), e.personal.ID, e.personal.Head.ID, first)
		if err != nil || late.Revision == nil {
			t.Errorf("the first: %+v, %v", late, err)
		}
		e.write("personal/notes.md", "v3\n")
		return nil
	}
	for range 90 {
		if two == 0 {
			pass(time.Minute)
		}
	}
	if two < 2 || e.personal.Head.Seq != seq+1 || e.personal.Head.GitCommit != p.commits[0] {
		t.Fatalf("sent %v, the head is %+v", p.commits, e.personal.Head)
	}
	pass(5 * time.Minute)
	if n := len(p.commits); n != two+1 || e.personal.Head.Seq != seq+2 || e.personal.Head.GitCommit != p.commits[n-1] {
		t.Errorf("sent %v, the head is %+v", p.commits[two-1:], e.personal.Head)
	}
	if l := e.ledger(e.personal); len(l.Conflicts) != 0 || l.Proposed != nil || l.RefusedProposal != nil || e.syncer.failed[e.personal.ID].said != "" {
		t.Errorf("the record: %+v, and %v is remembered", l, e.syncer.failed)
	}
	want := map[string]string{"personal/notes.md": "v3\n"}
	e.wantFiles(want)
	other.mustOnce()
	other.wantFiles(want)
}

// Another PC's revision comes during a long fault. The changes are then another
// commit, on that one, which was not sent before: they go at once, and at the
// interval again.
func TestAnotherRevisionBeginsAtTheInterval(t *testing.T) {
	t.Parallel()
	e, other := changed(t)
	p, pass := e.tried(eightSeconds)
	p.judge = always(errServerFault)
	pass(20 * time.Minute)
	other.write("personal/theirs.md", "theirs\n")
	other.looks(2)
	n := len(p.at)
	pass(6 * eightSeconds)
	if got := len(p.at) - n; got != 6 || p.commits[n] == p.commits[n-1] {
		t.Fatalf("sent %d times in six intervals: %v", got, p.commits[n-1:])
	}
	p.judge = nil
	pass(eightSeconds)
	other.mustOnce()
	want := map[string]string{"personal/notes.md": "v2\n", "personal/theirs.md": "theirs\n"}
	e.wantFiles(want)
	other.wantFiles(want)
}

// The file that waits to be sent is written as a look reads it, and is the same as
// before by the next. For that look there is nothing to send, and the wait goes on:
// a program that writes the same file again and again has no more tries than none.
func TestAWaitGoesOnWhileTheFileIsWritten(t *testing.T) {
	t.Parallel()
	e, _ := twoPCs(t, map[string]string{"notes.md": "v1\n"})
	e.write("personal/notes.md", "v2\n")
	p, pass := e.tried(eightSeconds)
	p.judge = always(errServerFault)
	e.goesOn(p, 20*time.Minute)
	for n := len(p.at); len(p.at) == n; {
		pass(eightSeconds)
	}
	n, until, written := len(p.at), e.syncer.failed[e.personal.ID].until, 0
	for !p.c.at.Add(3 * eightSeconds).After(until) {
		e.syncer.fault = func(step, path string) error {
			if step == "read" && path == "notes.md" {
				written++
				e.write("personal/notes.md", "being written\n")
			}
			return nil
		}
		pass(eightSeconds)
		e.syncer.fault = nil
		e.write("personal/notes.md", "v2\n")
		pass(2 * eightSeconds)
	}
	if written < 5 || len(p.at) != n {
		t.Fatalf("written %d times as it was read, and sent %d times before %s", written, len(p.at)-n, until)
	}
}

// Another save during a long fault is a commit of its own time, not of the time of
// the one before it: it goes again as that one for as long as any other.
func TestAnotherSaveHasItsOwnTime(t *testing.T) {
	t.Parallel()
	e, _ := twoPCs(t, map[string]string{"notes.md": "v1\n"})
	e.write("personal/notes.md", "v2\n")
	p, pass := e.tried(time.Minute)
	p.judge = always(errServerFault)
	pass(40 * time.Minute)
	e.write("personal/notes.md", "v3\n")
	n := len(p.at)
	pass(40 * time.Minute)
	if len(p.at) == n {
		t.Fatal("the save was not sent")
	}
	if at, first := e.ledger(e.personal).Proposed.At, p.at[n].Unix(); at != first {
		t.Errorf("the save has the time %s, and was first sent at %s", time.Unix(at, 0), time.Unix(first, 0))
	}
	for i, commit := range p.commits[n:] {
		if commit != p.commits[n] || slices.Contains(p.commits[:n], commit) {
			t.Fatalf("the save is sent as another commit after %s", p.at[n+i].Sub(p.at[n]))
		}
	}
}

// Between two tries nothing is made to be sent, and git is not run at all: a
// change that waits costs the PC as little as none. So it is when the connection
// is another one, which is handed the wait.
func TestBetweenTheTriesNoGitRuns(t *testing.T) {
	t.Parallel()
	e, _ := changed(t)
	p, pass := e.tried(eightSeconds)
	p.judge = always(errServerFault)
	e.goesOn(p, 20*time.Minute)
	path, times := counted(t, e.syncer.git.Path)
	e.syncer.git.Path = path
	n, looks := len(p.at), int(30*time.Minute/eightSeconds)
	for i := range looks {
		if i%50 == 49 {
			e.nextSyncer(e.syncer.failed)
			e.syncer.git.Path = path
		}
		ran, tries := times(), len(p.at)
		pass(eightSeconds)
		if ran = times() - ran; len(p.at) == tries && ran != 0 || len(p.at) != tries && ran == 0 {
			t.Fatalf("git ran %d times in a look that sent %d", ran, len(p.at)-tries)
		}
	}
	tries := len(p.at) - n
	t.Logf("%d looks, %d tries, git ran %d times", looks, tries, times())
	if tries < 5 || tries > 7 {
		t.Errorf("sent %d times in half an hour", tries)
	}
}

// counted is git, and how often it was run.
func counted(t *testing.T, git string) (path string, times func() int) {
	t.Helper()
	dir := t.TempDir()
	path, count := filepath.Join(dir, "git"), filepath.Join(dir, "count")
	testprogram.Write(t, path, "#!/bin/sh\necho >> '"+count+"'\nexec '"+git+"' \"$@\"\n")
	if err := exec.Command(path, "version").Run(); err != nil {
		t.Skip("this system runs no script")
	}
	times = func() int {
		raw, _ := os.ReadFile(count)
		return len(raw)
	}
	return path, times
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

// A commit that is sent again is as old as when it first came. So it can lose its
// place between its own upload and its publication: one more upload comes, and it is
// the one that has waited longest; or its hour ends, which the clocks of the PC did
// not tell. The Control Plane does not find it then. That is no refusal of the
// changes. The next look sends them as another commit, and they are published.
func TestWhatLostItsPlaceIsSentAnew(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("gitleaks"); err != nil {
		t.Skip("gitleaks is not installed")
	}
	const every = time.Minute
	for name, c := range map[string]struct {
		// others came after the commit, and one more comes between the two.
		others int
		// slept is what no clock of the PC tells after ten minutes: it slept, and
		// its clock was set back by as much.
		slept time.Duration
		// second: after fifty minutes its clock is set to the second of the first
		// try, and what it sends then is the same commit.
		second bool
		// at is how long the commit has waited when the fault is over.
		at time.Duration
	}{
		"one more upload comes":                      {others: 7, at: 20 * time.Minute},
		"its hour ends, for the PC slept":            {slept: 45 * time.Minute, at: 55 * time.Minute},
		"its hour ends, for the clock was set to it": {slept: 4 * time.Minute, second: true, at: 55 * time.Minute},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.mustOnce()
			uploads := uploads(t)
			e.write("personal/notes.md", "mine\n")
			p, pass := e.tried(every)
			begins := p.c.at.Add(every)
			room := newWaitingRoom(t, &clock{at: begins})
			lost := 0 // how many had been sent when it was not found
			p.judge = func(bundle []byte) error {
				ran := p.c.at.Sub(begins)
				if room.c.at = begins.Add(ran); ran > 10*time.Minute {
					room.c.pass(c.slept)
				}
				commit := room.takes(bundle)
				if room.c.at.Sub(begins) < c.at {
					return errServerFault
				}
				if lost > 0 {
					return nil
				}
				lost = len(p.commits)
				if c.others > 0 {
					room.takes(uploads[c.others].bundle)
				} else { // it takes as long as a call may
					room.c.pass(5 * time.Minute)
					p.c.pass(5 * time.Minute)
					room.age()
				}
				_, err := room.store.Staged(room.key, commit)
				return err
			}
			came := false
			for lost == 0 && p.c.at.Sub(begins) < 58*time.Minute {
				if ran := p.c.at.Sub(begins); c.second && ran >= sameCommit-every {
					p.c.at = moved(t, p.c.at, begins.Round(0).Add(-every).Sub(p.c.at.Round(0)), 0)
				} else if c.others > 0 && !came && ran >= 5*time.Minute {
					came = true
					room.take(uploads[:c.others], 0)
				}
				pass(every)
			}
			if lost < 2 || p.commits[lost-1] != p.commits[0] || e.personal.Head != nil {
				t.Fatalf("it did not lose its place: sent %v, the head is %+v", p.commits, e.personal.Head)
			}
			t.Logf("sent %d times, and not found %s after the first try", lost, p.c.at.Sub(begins))
			if l := e.ledger(e.personal); l.RefusedProposal != nil {
				t.Errorf("written down as refused: %+v", l.RefusedProposal)
			}
			pass(every)
			if h := e.personal.Head; len(p.commits) != lost+1 || h == nil || h.Seq != 1 || h.GitCommit != p.commits[lost] || h.GitCommit == p.commits[0] {
				t.Errorf("sent %v, the head is %+v", p.commits[lost-1:], h)
			}
			if l := e.ledger(e.personal); len(l.Conflicts) != 0 || l.Proposed != nil || l.RefusedProposal != nil || e.syncer.failed[e.personal.ID].said != "" {
				t.Errorf("the record: %+v, and %v is remembered", l, e.syncer.failed)
			}
			e.wantFiles(map[string]string{"personal/notes.md": "mine\n"})
		})
	}
}

// Only a commit that was sent before is sent as another one when the Control Plane
// does not find it, and only once: when it does not find that one either, that is a
// refusal. It is asked no more than that when the scope is gone, over one connection
// or more, until the hour of a refusal is over. Any other refusal is one at once.
func TestWhatIsNotFoundIsAskedOnceMore(t *testing.T) {
	t.Parallel()
	forbidden := Published{Violations: []Violation{{Rule: "publish.forbidden"}}}
	const every = time.Minute
	server := func(_ *env, p *tries) { p.judge = always(errServerFault) }
	for name, c := range map[string]struct {
		fault  func(*env, *tries) // before that answer, and for so long
		lasts  time.Duration
		answer Published
		cut    bool // the connection ends with each answer
		asks   int
	}{
		"after a fault of three minutes":   {server, 3 * time.Minute, notFound, false, 2},
		"after a fault of twenty minutes":  {server, 20 * time.Minute, notFound, false, 2},
		"and each connection ends with it": {server, 3 * time.Minute, notFound, true, 2},
		"at the first try":                 {nil, 0, notFound, false, 1},
		"at the first try of the commit after fifty minutes": {func(_ *env, p *tries) {
			p.judge = func([]byte) error {
				if p.commits[len(p.commits)-1] != p.commits[0] {
					p.judge, p.answer = nil, &notFound
					return configrepo.ErrUnknownCommit
				}
				return errServerFault
			}
		}, 56 * time.Minute, notFound, false, 1},
		"when the PC's own git had failed": {func(e *env, _ *tries) {
			e.syncer.git.Path, _ = killedWhenAsked(e.t, e.syncer.git.Path)
		}, 3 * time.Minute, notFound, false, 1},
		"when the PC's own git failed since": {func(e *env, p *tries) {
			p.judge = func([]byte) error {
				e.syncer.git.Path, _ = killedWhenAsked(e.t, e.syncer.git.Path)
				return errServerFault
			}
		}, 3 * time.Minute, notFound, false, 2},
		"it may not publish, after a fault": {server, 3 * time.Minute, forbidden, false, 1},
		"a rule is broken, after a fault":   {server, 3 * time.Minute, Published{Violations: []Violation{{Rule: "tree.too_large"}}}, false, 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e, _ := changed(t)
			git := e.syncer.git.Path
			p, pass := e.tried(every)
			if c.fault != nil {
				c.fault(e, p)
			}
			pass(c.lasts)
			n := len(p.at)
			// In the row with fifty minutes that answer began in that time, with the
			// second commit, and each try since then counts.
			if i := slices.IndexFunc(p.commits, func(commit string) bool { return commit != p.commits[0] }); i >= 0 {
				n = i
			}
			if c.fault != nil && n == 0 && e.syncer.git.Path == git {
				t.Fatal("nothing was sent during the fault")
			}
			e.syncer.git.Path = git
			p.judge, p.answer = func([]byte) error {
				if c.cut {
					p.cut()
				}
				return nil
			}, &c.answer
			pass(50 * time.Minute)
			if got := len(p.at) - n; got != c.asks {
				t.Errorf("sent %d times, want %d: %v", got, c.asks, p.commits[n:])
			}
			next := every
			if c.cut {
				next *= 2 // the next connection's Syncer looks twice before it sends
			}
			for i := max(n, 1) + 1; i < len(p.at); i++ {
				if p.commits[i] == p.commits[i-1] || p.at[i].Sub(p.at[i-1]) != next {
					t.Errorf("after %s it was sent as %s, after %s as %s", p.at[i-1].Sub(p.at[0]), p.commits[i-1], p.at[i].Sub(p.at[0]), p.commits[i])
				}
			}
			if l := e.ledger(e.personal); l.RefusedProposal == nil || l.RefusedProposal.Rule != c.answer.Violations[0].Rule || e.syncer.failed[e.personal.ID].said != "" {
				t.Errorf("the record: %+v, and %v is remembered", l.RefusedProposal, e.syncer.failed)
			}
			// It is judged again when the hour is over, as any refusal: once.
			n = len(p.at)
			pass(20 * time.Minute)
			if got := len(p.at) - n; got != 1 {
				t.Errorf("after the hour it was sent %d times", got)
			}
		})
	}
}

// A server that does not find what was sent before, and takes nothing new either,
// is not asked at the interval again: each try that is not taken is followed by the
// wait that was due, and only what is not found by one interval. So it is asked twice
// where it was asked once, and never more; and the time in which that is done at the
// interval is as long as without.
func TestThePaceGoesOnWhenItIsNotFound(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ from, every, lasts time.Duration }{
		{0, eightSeconds, 80 * time.Minute},
		{20 * time.Minute, time.Minute, 100 * time.Minute},
	} {
		t.Run(fmt.Sprintf("from %s on", c.from), func(t *testing.T) {
			t.Parallel()
			e, _ := changed(t)
			p, pass := e.tried(c.every)
			was, lost := map[string]bool{}, map[int]bool{}
			p.judge = func([]byte) error {
				n := len(p.commits) - 1
				defer func() { was[p.commits[n]] = true }()
				if was[p.commits[n]] && p.at[n].Sub(p.at[0]) >= c.from {
					lost[n] = true
					return configrepo.ErrUnknownCommit
				}
				return errServerFault
			}
			// The time at the interval counts what a look waits at least, 80 % of it.
			const steady = steadyRetries * 5 / 4
			pass(c.lasts)
			var waits []time.Duration // after what was not taken
			for i := 1; i < len(p.at); i++ {
				wait, after := p.at[i].Sub(p.at[i-1]), p.at[i-1].Sub(p.at[0])
				if lost[i-1] {
					if wait != c.every {
						t.Errorf("after %s it was not found, and sent anew %s later", after, wait)
					}
					continue
				}
				if n := len(waits); n > 0 && wait < waits[n-1] || wait > 5*time.Minute || after > steady && wait == c.every {
					t.Errorf("after %s it waited %s; before that, %v", after, wait, waits)
				}
				waits = append(waits, wait)
			}
			t.Logf("sent %d times in %s, %d times not found, after waits of %v", len(p.at), c.lasts, len(lost), waits)
			if len(lost) < 10 || len(lost) > len(waits)+1 || len(waits) > 70 {
				t.Errorf("sent %d times, %d times not found", len(p.at), len(lost))
			}
			if l := e.ledger(e.personal); l.RefusedProposal != nil {
				t.Errorf("written down as refused: %+v", l.RefusedProposal)
			}
			seq := e.personal.Head.Seq
			p.judge = nil
			pass(5 * time.Minute)
			if len(p.published) != 1 || e.personal.Head.Seq != seq+1 {
				t.Errorf("published %d times, the head is revision %d", len(p.published), e.personal.Head.Seq)
			}
		})
	}
}

// An earlier call goes on at the Control Plane, and publishes the commit that this
// one does not find: before the Worker looks again, or as it sends the other one.
// There is one revision. The Worker finds its own changes at the head, sends nothing
// again and has no conflict with itself.
func TestWhatIsNotFoundWasPublished(t *testing.T) {
	t.Parallel()
	for name, anew := range map[string]bool{"before the next look": false, "as the other one comes": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e, other := changed(t)
			seq, want := e.personal.Head.Seq, 2
			p, pass := e.tried(eightSeconds)
			publishes := func(bundle []byte) {
				if late, err := p.plane.Publish(context.Background(), e.personal.ID, e.personal.Head.ID, bundle); err != nil || late.Revision == nil {
					t.Errorf("the earlier call: %+v, %v", late, err)
				}
			}
			var first []byte
			p.judge = func(bundle []byte) error {
				switch len(p.commits) {
				case 1:
					first = bundle
					return errServerFault
				case 2:
					if !anew {
						publishes(first)
					}
					return configrepo.ErrUnknownCommit
				}
				publishes(first)
				return nil
			}
			if anew {
				want = 3
			}
			pass(10 * time.Minute)
			if len(p.commits) != want || p.commits[1] != p.commits[0] || e.personal.Head.Seq != seq+1 || e.personal.Head.GitCommit != p.commits[0] {
				t.Errorf("sent %v, the head is %+v", p.commits, e.personal.Head)
			}
			if l := e.ledger(e.personal); len(l.Conflicts) != 0 || l.Proposed != nil || l.RefusedProposal != nil || e.syncer.failed[e.personal.ID].said != "" {
				t.Errorf("the record: %+v, and %v is remembered", l, e.syncer.failed)
			}
			files := map[string]string{"personal/notes.md": "v2\n"}
			e.wantFiles(files)
			other.mustOnce()
			other.wantFiles(files)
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
	p, pass := e.tried(eightSeconds)
	p.judge = always(errServerFault)
	pass(3 * eightSeconds)
	p.judge, p.loseAnswer = nil, true
	pass(eightSeconds)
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
