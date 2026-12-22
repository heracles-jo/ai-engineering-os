package configsync

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// The times of Run in these tests: short, so that a test takes a second
// or two, and far apart, so that a slow machine does not turn one rule
// into another. What the tests assert is what happened and in which
// order, with generous upper bounds, never a window of time.
var testTiming = timing{quiet: 300 * time.Millisecond, glance: 10 * time.Millisecond, hint: 100 * time.Millisecond, shortWait: 100 * time.Millisecond}

// never is an interval that does not come in a test: what happens, happens
// for a change, a hint, or a look that is to be confirmed.
const never = time.Hour

// patience is how long a test waits for what should happen in about a
// second.
const patience = 20 * time.Second

// served is a Control Plane that Run may ask from its own goroutine while
// the test looks on: every call holds mu. It may also wait for the heads
// to move, as the gateway does (ADR-034), or answer the wait in other
// ways (how).
type served struct {
	mu *sync.Mutex
	p  *plane
	// lists counts the looks that asked for the heads; publishedAt is
	// what it was at each publication.
	lists       int
	publishedAt []int
	// onList runs, with mu held, when the heads are asked for.
	onList func()
	// How the wait is answered: "" as the gateway (wait for a head to
	// move, or for serverWait), "none" (not served), "fail" (at once,
	// with an error), "quick" (at once, nothing changed), "always" (at
	// once, changed), "deaf" (only when the caller gives up).
	how        string
	serverWait time.Duration
	awaits     int
	inFlight   int
	most       int
	cancelled  int
	seen       []map[string]string
}

func (s *served) List(ctx context.Context) (Listing, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lists++
	if s.onList != nil {
		s.onList()
	}
	return s.p.List(ctx)
}

func (s *served) Fetch(ctx context.Context, scopeID, commit string, limit int) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.p.Fetch(ctx, scopeID, commit, limit)
}

func (s *served) Report(ctx context.Context, r Report) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.p.Report(ctx, r)
}

func (s *served) Publish(ctx context.Context, scopeID, parentID string, bundle []byte) (Published, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.publishedAt = append(s.publishedAt, s.lists)
	return s.p.Publish(ctx, scopeID, parentID, bundle)
}

func (s *served) heads() map[string]string {
	out := map[string]string{}
	for _, sc := range s.p.scopes {
		out[sc.ID] = ""
		if sc.Head != nil {
			out[sc.ID] = sc.Head.ID
		}
	}
	return out
}

func (s *served) Await(ctx context.Context, seen map[string]string) (bool, error) {
	s.mu.Lock()
	s.awaits++
	s.inFlight++
	s.most = max(s.most, s.inFlight)
	s.seen = append(s.seen, seen)
	how, wait := s.how, s.serverWait
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.inFlight--
		if ctx.Err() != nil {
			s.cancelled++
		}
		s.mu.Unlock()
	}()
	switch how {
	case "none":
		return false, ErrNoAwait
	case "fail":
		return false, errors.New("the gateway cannot be reached")
	case "quick":
		return false, nil
	case "always":
		return true, nil
	case "deaf":
		<-ctx.Done()
		return false, ctx.Err()
	}
	if wait == 0 {
		wait = never
	}
	until := time.After(wait)
	for {
		s.mu.Lock()
		moved := headsKey(s.heads()) != headsKey(seen)
		s.mu.Unlock()
		if moved {
			return true, nil
		}
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-until:
			return false, nil
		case <-time.After(5 * time.Millisecond):
		}
	}
}

// count returns what f reads of s, with mu held.
func (s *served) count(f func() int) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return f()
}

// sentFiles returns the content of every file of the commit the i-th
// publication sent, by path, without the manifest.
func (s *served) sentFiles(t *testing.T, i int) map[string]string {
	t.Helper()
	s.mu.Lock()
	commit := s.p.published[i].commit
	s.mu.Unlock()
	out := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(s.p.author.Git(nil, "ls-tree", "-r", "--name-only", commit)), "\n") {
		if line == "" || strings.HasPrefix(line, ".aeos/") {
			continue
		}
		out[line] = s.p.author.Git(nil, "cat-file", "blob", commit+":"+line) + "\n"
	}
	return out
}

// running is a Syncer of e on served that runs until the test ends, and
// counts its looks. Before it runs, it looks twice itself: what the
// directory holds then is not what a test is about.
type running struct {
	*served
	syncer *Syncer
	looks  int
	errs   []error
}

func (r *running) looked() int { return r.count(func() int { return r.looks }) }

func (e *env) run(how string, interval time.Duration, set func(*served)) *running {
	e.t.Helper()
	e.looks(2)
	return e.start(how, interval, set)
}

// start is run without the looks before.
func (e *env) start(how string, interval time.Duration, set func(*served)) *running {
	e.t.Helper()
	srv := &served{mu: &sync.Mutex{}, p: e.plane, how: how}
	if set != nil {
		set(srv)
	}
	s, err := New(Options{StateDir: e.stateDir, SyncDir: e.syncDir, TenantID: e.plane.tenant, Source: srv, Interval: interval})
	if err != nil {
		e.t.Fatal(err)
	}
	s.timing = testTiming
	r := &running{served: srv, syncer: s}
	s.looked = func(err error) {
		srv.mu.Lock()
		r.looks++
		r.errs = append(r.errs, err)
		srv.mu.Unlock()
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.Run(ctx)
	}()
	e.t.Cleanup(func() {
		cancel()
		<-done
		// Nothing of Run is left: the wait it held ended before it
		// returned.
		if n := srv.count(func() int { return srv.inFlight }); n != 0 {
			e.t.Errorf("%d waits are left after Run returned", n)
		}
	})
	// Run looked once at the start.
	waitFor(e.t, "the first look", func() bool { return r.looked() >= 1 })
	return r
}

// waitFor waits until ok, for at most patience.
func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for until := time.Now().Add(patience); !ok(); {
		if time.Now().After(until) {
			t.Fatalf("%s did not happen within %s", what, patience)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// settle waits until Run has made no look for a few quiet times.
func (r *running) settle(t *testing.T) {
	t.Helper()
	quiet := 4 * testTiming.quiet
	for until := time.Now().Add(patience); ; {
		before := r.looked()
		time.Sleep(quiet)
		if r.looked() == before {
			return
		}
		if time.Now().After(until) {
			t.Fatal("Run did not stop looking")
		}
	}
}

func TestGlanceSeesWhatALookWouldAndNothingElse(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	e.looks(2)
	before := e.syncer.glance()
	if again := e.syncer.glance(); again != before {
		t.Fatal("two glances at the same directories differ")
	}
	same := func(what string) {
		t.Helper()
		if now := e.syncer.glance(); now != before {
			t.Fatalf("%s: the glance found a change", what)
		}
	}
	changed := func(what string) {
		t.Helper()
		now := e.syncer.glance()
		if now == before {
			t.Fatalf("%s: the glance found no change", what)
		}
		before = now
	}

	e.write("personal/new.md", "x\n")
	changed("a new file")
	e.write("personal/new.md", "y\n")
	// The same size: the time tells.
	if err := os.Chtimes(e.path("personal/new.md"), time.Now(), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	changed("a file written again")
	e.write("personal/new.md", "longer\n")
	changed("a file of another size")
	if err := os.Chmod(e.path("personal/new.md"), 0o600); err != nil {
		t.Fatal(err)
	}
	changed("another mode")
	if err := os.MkdirAll(e.path("personal/sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(e.path("personal/new.md"), e.path("personal/sub/renamed.md")); err != nil {
		t.Fatal(err)
	}
	changed("a rename")
	e.remove("personal/sub/renamed.md")
	changed("a removal")
	if err := os.Symlink("notes.md", e.path("personal/link.md")); err != nil {
		t.Fatal(err)
	}
	changed("a link")
	e.write("shared/other.md", "x\n")
	changed("a file of the shared scope")

	// What no look could publish.
	e.write("personal/.DS_Store", "x\n")
	same("a hidden file")
	e.write("personal/.hidden/inside.md", "x\n")
	same("a file in a hidden directory")
	e.write("personal/"+tmpDir+"/staged", "x\n")
	same("the staging directory")
	if err := os.WriteFile(e.path("personal/"+markFile), []byte("another\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	same("the mark")
	e.write("personal/a/b/c/d/e/f/g/h/i/j/k/l/m/n/o/p/q/r/s/t/u/v/w/x/y/z/deep.md", "x\n")
	same("a file deeper than a path may be")
	// An empty directory is nothing to publish either.
	if err := os.MkdirAll(e.path("personal/empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	same("an empty directory")
}

// A file that is saved is published soon, without waiting for the
// interval, and only after two looks found it the same.
func TestASaveIsPublishedSoonAfterTwoLooks(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	r := e.run("", never, nil)
	r.settle(t)
	looks := r.count(func() int { return r.lists })
	e.write("personal/notes.md", "v2\n")
	waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) == 1 })
	if at := r.count(func() int { return r.publishedAt[0] }); at-looks < 2 {
		t.Fatalf("published at the %d. look after the save; it is the second that finds it the same", at-looks)
	}
	if got := r.sentFiles(t, 0); got["notes.md"] != "v2\n" || len(got) != 1 {
		t.Fatalf("published %v", got)
	}
	r.settle(t)
	// The look that published, the one for what it applied, and few
	// more: not one at every glance.
	if n := r.count(func() int { return r.lists }) - looks; n > 6 {
		t.Fatalf("%d looks for one save", n)
	}
	if n := r.count(func() int { return len(r.publishedAt) }); n != 1 {
		t.Fatalf("%d publications for one save", n)
	}
}

// Saves that go on put the publication off; it is one revision of what
// was saved last.
func TestSavesThatGoOnArePublishedOnceAsTheLast(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	r := e.run("", never, nil)
	r.settle(t)
	// Far closer to each other than the quiet time.
	for i := range 40 {
		e.write("personal/notes.md", "draft "+strings.Repeat("x", i)+"\n")
		if i%3 == 0 {
			e.write("personal/other.md", "other "+strings.Repeat("y", i)+"\n")
		}
		time.Sleep(10 * time.Millisecond)
	}
	final := "draft " + strings.Repeat("x", 39) + "\n"
	waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
	r.settle(t)
	if n := r.count(func() int { return len(r.publishedAt) }); n != 1 {
		t.Fatalf("%d publications for one run of saves", n)
	}
	if got := r.sentFiles(t, 0); got["notes.md"] != final || got["other.md"] != "other "+strings.Repeat("y", 39)+"\n" || len(got) != 2 {
		t.Fatalf("published %v", got)
	}
}

// A save to another file that is then renamed (an atomic save) publishes
// what the file is after the rename, and only that.
func TestAnAtomicSaveIsPublishedAsItsEnd(t *testing.T) {
	t.Parallel()
	for name, temp := range map[string]string{"a hidden temporary file": ".notes.md.swp", "a temporary file": "notes.md.new"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
			r := e.run("", never, nil)
			r.settle(t)
			e.write("personal/"+temp, "v2\n")
			// Long enough for a glance, and a look, to find it.
			time.Sleep(testTiming.quiet / 2)
			if err := os.Rename(e.path("personal/"+temp), e.path("personal/notes.md")); err != nil {
				t.Fatal(err)
			}
			waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
			r.settle(t)
			if n := r.count(func() int { return len(r.publishedAt) }); n != 1 {
				t.Fatalf("%d publications", n)
			}
			if got := r.sentFiles(t, 0); got["notes.md"] != "v2\n" || len(got) != 1 {
				t.Fatalf("published %v", got)
			}
		})
	}
}

// A file that is another at every look is not published, however often
// Run looks.
func TestAFileBeingWrittenIsNotPublished(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	n := 0
	r := e.run("", 50*time.Millisecond, func(s *served) {
		s.onList = func() {
			n++
			if err := os.WriteFile(e.path("personal/notes.md"), []byte(strings.Repeat("more\n", n)), 0o644); err != nil {
				t.Error(err)
			}
		}
	})
	waitFor(t, "ten looks", func() bool { return r.count(func() int { return r.lists }) >= 10 })
	if n := r.count(func() int { return len(r.publishedAt) }); n != 0 {
		t.Fatalf("a file that changes at every look was published %d times", n)
	}
	// Once it stops, it is published.
	r.count(func() int { r.onList = nil; return 0 })
	waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) == 1 })
}

// The Worker's own application is no change of the directory: it is not
// published, and Run does not keep looking for it.
func TestAnApplicationIsNoChangeOfTheDirectory(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	e.plane.publish(e.shared, map[string]string{"team.md": "t1\n"})
	r := e.run("", never, nil)
	r.settle(t)
	looks := r.count(func() int { return r.lists })
	// Another PC published: the wait says so, and the revisions are
	// applied.
	r.count(func() int {
		e.plane.publish(e.personal, map[string]string{"notes.md": "v2\n", "new/deep.md": "d\n"})
		e.plane.publish(e.shared, map[string]string{"team.md": "t2\n"})
		return 0
	})
	waitFor(t, "the application", func() bool {
		raw, err := os.ReadFile(e.path("shared/team.md"))
		return err == nil && string(raw) == "t2\n"
	})
	r.settle(t)
	e.wantFiles(map[string]string{"personal/notes.md": "v2\n", "personal/new/deep.md": "d\n", "shared/team.md": "t2\n"})
	if n := r.count(func() int { return len(r.publishedAt) }); n != 0 {
		t.Fatalf("what was applied was published %d times", n)
	}
	// The look for the word, perhaps one for a second word, and one for
	// what the look wrote.
	if n := r.count(func() int { return r.lists }) - looks; n < 1 || n > 4 {
		t.Fatalf("%d looks for one application", n)
	}
}

// A word that a head moved makes the Worker look at once: without it, it
// would wait for the interval.
func TestAHintIsFollowedAtOnce(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	r := e.run("", never, func(s *served) { s.serverWait = 200 * time.Millisecond })
	// The wait is held, ends, and is held again.
	waitFor(t, "two waits", func() bool { return r.count(func() int { return r.awaits }) >= 2 })
	r.count(func() int { e.plane.publish(e.personal, map[string]string{"notes.md": "v2\n"}); return 0 })
	waitFor(t, "the application", func() bool {
		raw, err := os.ReadFile(e.path("personal/notes.md"))
		return err == nil && string(raw) == "v2\n"
	})
	head := r.count(func() int { return int(e.personal.Head.Seq) })
	// The next wait is on the new head.
	waitFor(t, "a wait on the new head", func() bool {
		return r.count(func() int {
			last := r.seen[len(r.seen)-1]
			if last[e.personal.ID] == e.personal.Head.ID {
				return 1
			}
			return 0
		}) == 1
	})
	if head != 2 || r.count(func() int { return r.most }) != 1 {
		t.Fatalf("head %d, %d waits at once", head, r.most)
	}
}

// A Control Plane that does not wait is not asked to again; the Worker
// looks at its interval.
func TestAControlPlaneThatDoesNotWait(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	r := e.run("none", 100*time.Millisecond, nil)
	waitFor(t, "looks at the interval", func() bool { return r.looked() >= 6 })
	if n := r.count(func() int { return r.awaits }); n != 1 {
		t.Fatalf("asked to wait %d times", n)
	}
}

// A wait that fails, or that ends at once with nothing, is not asked for
// again and again: the next is at the interval.
func TestAWaitThatFailsIsNotRepeatedAtOnce(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"fail", "quick"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			const interval = 300 * time.Millisecond
			r := e.run(how, interval, nil)
			began := time.Now()
			waitFor(t, "a few looks", func() bool { return r.looked() >= 4 })
			// At most one wait for each interval since, and the first.
			most := int(time.Since(began)/(interval*8/10)) + 2
			if n := r.count(func() int { return r.awaits }); n > most {
				t.Fatalf("%d waits in %s", n, time.Since(began))
			}
		})
	}
}

// A Control Plane that says "changed" at every call does not make the
// Worker ask for the heads without pause.
func TestAWaitThatAlwaysSaysChanged(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	r := e.run("always", never, nil)
	time.Sleep(20 * testTiming.hint)
	// The first word is looked at; it led to no new head, so the next
	// wait is at the interval (an hour).
	if n := r.count(func() int { return r.awaits }); n != 1 {
		t.Fatalf("%d waits", n)
	}
	if n := r.count(func() int { return r.lists }); n > 4 {
		t.Fatalf("%d looks", n)
	}
}

// When the heads the Worker has seen change, the wait on the old ones is
// ended and another is held on the new ones. There is never more than one.
func TestTheWaitFollowsTheHeads(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	r := e.run("deaf", never, nil)
	waitFor(t, "a wait", func() bool { return r.count(func() int { return r.awaits }) == 1 })
	// This PC publishes: the heads it has seen change.
	e.write("personal/notes.md", "v2\n")
	waitFor(t, "a wait on the new head", func() bool {
		return r.count(func() int {
			if len(r.seen) >= 2 && r.seen[len(r.seen)-1][e.personal.ID] == e.personal.Head.ID && e.personal.Head.Seq == 2 {
				return 1
			}
			return 0
		}) == 1
	})
	if c, m := r.count(func() int { return r.cancelled }), r.count(func() int { return r.most }); c < 1 || m != 1 {
		t.Fatalf("%d waits were ended, %d at once", c, m)
	}
}

// While another process holds the state directory, saves do not make the
// Worker try again and again: it tries at the interval.
func TestBusyLooksOnlyAtTheInterval(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.looks(2)
	unlock, err := lockDir(filepath.Join(e.stateDir, ledgerDir))
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	r := e.start("", never, nil)
	for i := range 30 {
		e.write("personal/notes.md", strings.Repeat("x", i)+"\n")
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(4 * testTiming.quiet)
	if n := r.looked(); n != 1 {
		t.Fatalf("%d looks while another process held the state directory", n)
	}
	if err := r.count(func() int {
		if errors.Is(r.errs[0], ErrBusy) {
			return 0
		}
		return 1
	}); err != 0 {
		t.Fatal("the look was not refused for the lock")
	}
	if n := r.count(func() int { return r.awaits }); n != 0 {
		t.Fatalf("%d waits without a listing", n)
	}
}

// A look that fails is not repeated at once; a new save makes another.
func TestAFailedLookIsNotRepeatedAtOnce(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	r := e.run("deaf", never, nil)
	r.settle(t)
	r.count(func() int { e.plane.publishErr = errors.New("the gateway cannot be reached"); return 0 })
	e.write("personal/notes.md", "v2\n")
	waitFor(t, "a publication that fails", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
	r.settle(t)
	if n := r.count(func() int { return len(r.publishedAt) }); n != 1 {
		t.Fatalf("tried %d times", n)
	}
	r.count(func() int { e.plane.publishErr = nil; return 0 })
	e.write("personal/other.md", "o\n")
	waitFor(t, "the publication", func() bool { return r.count(func() int { return len(e.plane.published) }) >= 1 })
}
