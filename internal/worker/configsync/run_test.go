package configsync

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/configspec/spectest"
)

// The times of Run in these tests: short, so that a test takes a second
// or two, and far apart, so that a slow machine does not turn one rule
// into another. What the tests assert is what happened and in which
// order, with generous upper bounds, never a window of time.
var testTiming = timing{quiet: 300 * time.Millisecond, glance: 10 * time.Millisecond, hint: 100 * time.Millisecond, shortWait: 100 * time.Millisecond, deferMost: 2}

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
	// sentAt is what lists was at each bundle the plane took (published),
	// by the same index: not at the attempts that failed before it.
	sentAt []int
	// onList runs, with mu held, when the heads are asked for.
	onList func()
	// glanceLimit, when set, is the glance's limit of entries.
	glanceLimit int
	// How the wait is answered: "" as the gateway (wait for a head to
	// move, or for serverWait), "absent" (the Source is no Awaiter),
	// "none" (not served), "fail" (at once,
	// with an error), "quick" (at once, nothing changed), "always" (at
	// once, changed), "deaf" (only when the caller gives up).
	how        string
	serverWait time.Duration
	awaits     int
	awaitTimes []time.Time
	// refuse is how many waits to refuse for the moment, before the rest
	// are answered as how says.
	refuse int
	// tm, when set, is the timing of Run instead of testTiming; chance,
	// where its jitter falls (Syncer.chanceOf).
	tm     *timing
	chance func() float64
	// blind makes every glance find what the first blind one found;
	// fault is the Syncer's.
	blind  bool
	frozen *glimpse
	fault  func(step, path string) error
	// onLooked runs, with mu held, after the n-th look of Run ends and
	// before Run glances at what it left.
	onLooked func(n int)
	// reportFails is how many reports to fail.
	reportFails int
	// lookTimes is when each look of Run ended; listTimes, when each
	// asked for the heads (as it began).
	lookTimes []time.Time
	listTimes []time.Time
	// beganTimes is when each look of Run began, as the Syncer took it
	// (Syncer.began): what the memories of failures count from.
	beganTimes []time.Time
	// publishedTimes is when each publication arrived.
	publishedTimes []time.Time
	inFlight       int
	most           int
	cancelled      int
	seen           []map[string]string
}

func (s *served) List(ctx context.Context) (Listing, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lists++
	s.listTimes = append(s.listTimes, time.Now())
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
	if s.reportFails > 0 {
		s.reportFails--
		return errors.New("the gateway cannot be reached")
	}
	return s.p.Report(ctx, r)
}

func (s *served) Publish(ctx context.Context, scopeID, parentID string, bundle []byte) (Published, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.publishedAt = append(s.publishedAt, s.lists)
	s.publishedTimes = append(s.publishedTimes, time.Now())
	before := len(s.p.published)
	answer, err := s.p.Publish(ctx, scopeID, parentID, bundle)
	if len(s.p.published) > before {
		s.sentAt = append(s.sentAt, s.lists)
	}
	return answer, err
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
	s.awaitTimes = append(s.awaitTimes, time.Now())
	s.inFlight++
	s.most = max(s.most, s.inFlight)
	s.seen = append(s.seen, seen)
	how, wait := s.how, s.serverWait
	if s.refuse > 0 {
		s.refuse--
		how = "refuse"
	}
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
	case "refuse":
		return false, ErrAwaitRefused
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
	defer s.mu.Unlock()
	return s.p.sentFiles(t, i)
}

// sentFiles returns the content of every file of the commit of the i-th
// publication, by path, without the manifest.
func (p *plane) sentFiles(t *testing.T, i int) map[string]string {
	t.Helper()
	commit := p.published[i].commit
	var names []string
	var ask strings.Builder
	for _, line := range strings.Split(strings.TrimSpace(p.author.Git(nil, "ls-tree", "-r", "--name-only", commit)), "\n") {
		if line == "" || strings.HasPrefix(line, ".aeos/") {
			continue
		}
		names = append(names, line)
		ask.WriteString(commit + ":" + line + "\n")
	}
	// One git command gives them all (for each, a line of its id, kind
	// and size, its bytes, and a line feed): one command for each file
	// took eighteen seconds for a revision of as many files as one may
	// hold.
	cmd := exec.Command("git", "--git-dir", p.author.Dir(), "cat-file", "--batch")
	cmd.Stdin = strings.NewReader(ask.String())
	raw, err := cmd.Output()
	if err != nil {
		t.Fatalf("git cat-file --batch: %v", err)
	}
	out := map[string]string{}
	for _, name := range names {
		head, rest, _ := bytes.Cut(raw, []byte("\n"))
		var id, kind string
		var size int
		if n, _ := fmt.Sscanf(string(head), "%s %s %d", &id, &kind, &size); n != 3 || kind != "blob" || len(rest) < size+1 {
			t.Fatalf("git cat-file %s: %q", name, head)
		}
		out[name] = string(rest[:size])
		raw = rest[size+1:]
	}
	return out
}

// running is a Syncer of e on served that runs until the test ends, and
// counts its looks. Before it runs, it looks twice itself: what the
// directory holds then is not what a test is about.
type running struct {
	*served
	syncer  *Syncer
	logs    *lockedBuffer
	looks   int
	glances int
	errs    []error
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
	// The Worker as it runs: its records are flushed.
	e.flushes()
	srv := &served{mu: &sync.Mutex{}, p: e.plane, how: how}
	if set != nil {
		set(srv)
	}
	logs := &lockedBuffer{}
	var source Source = srv
	if srv.how == "absent" {
		source = noAwaiter{srv}
	}
	s, err := New(Options{StateDir: e.stateDir, SyncDir: e.syncDir, TenantID: e.plane.tenant, Source: source, Interval: interval,
		Logger: slog.New(slog.NewTextHandler(logs, nil))})
	if err != nil {
		e.t.Fatal(err)
	}
	s.timing = testTiming
	if srv.tm != nil {
		s.timing = *srv.tm
	}
	s.fault = srv.fault
	s.chanceOf = srv.chance
	if srv.glanceLimit > 0 {
		s.glanceLimit = srv.glanceLimit
	}
	r := &running{served: srv, syncer: s, logs: logs}
	s.glanced = func(g *glimpse) {
		srv.mu.Lock()
		r.glances++
		if srv.blind {
			if srv.frozen == nil {
				first := *g
				srv.frozen = &first
			} else {
				*g = *srv.frozen
			}
		}
		srv.mu.Unlock()
	}
	s.begun = func(at time.Time) {
		srv.mu.Lock()
		srv.beganTimes = append(srv.beganTimes, at)
		srv.mu.Unlock()
	}
	s.looked = func(err error) {
		srv.mu.Lock()
		r.looks++
		r.errs = append(r.errs, err)
		r.lookTimes = append(r.lookTimes, time.Now())
		if srv.onLooked != nil {
			srv.onLooked(r.looks)
		}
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

// noAwaiter is a Source that does not wait: what an older build of the
// gateway client is.
type noAwaiter struct{ s *served }

func (n noAwaiter) List(ctx context.Context) (Listing, error) { return n.s.List(ctx) }
func (n noAwaiter) Fetch(ctx context.Context, scopeID, commit string, limit int) ([]byte, error) {
	return n.s.Fetch(ctx, scopeID, commit, limit)
}
func (n noAwaiter) Report(ctx context.Context, r Report) error { return n.s.Report(ctx, r) }
func (n noAwaiter) Publish(ctx context.Context, scopeID, parentID string, bundle []byte) (Published, error) {
	return n.s.Publish(ctx, scopeID, parentID, bundle)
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

// settle waits until Run has made no look for a few quiet times, or, at
// an interval shorter than those, for most of the shortest interval.
func (r *running) settle(t *testing.T) {
	t.Helper()
	quiet := max(4*testTiming.quiet, 2*r.syncer.timing.quiet)
	quiet = min(quiet, r.syncer.o.Interval*3/4)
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
	if again := e.syncer.glance(); !again.same(before) {
		t.Fatal("two glances at the same directories differ")
	}
	same := func(what string) {
		t.Helper()
		if now := e.syncer.glance(); !now.same(before) {
			t.Fatalf("%s: the glance found a change", what)
		}
	}
	changed := func(what string) {
		t.Helper()
		now := e.syncer.glance()
		if now.same(before) {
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
	// A known mode first, whatever the umask made of the file.
	if err := os.Chmod(e.path("personal/new.md"), 0o644); err != nil {
		t.Fatal(err)
	}
	before = e.syncer.glance()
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
		// Both, to their end: on a busy machine one can still be going on
		// when the other's file is there.
		for _, dir := range []string{"personal", "shared"} {
			if _, err := os.Lstat(e.path(dir + "/" + tmpDir)); !errors.Is(err, fs.ErrNotExist) {
				return false
			}
		}
		raw, err := os.ReadFile(e.path("shared/team.md"))
		if err != nil || string(raw) != "t2\n" {
			return false
		}
		_, err = os.Lstat(e.path("personal/new/deep.md"))
		return err == nil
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

// A Control Plane that does not wait is asked to again only rarely; the
// Worker looks at its interval. Once it waits (it was upgraded), the
// Worker uses it. Each turn is logged once.
func TestAControlPlaneThatDoesNotWait(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	const interval = 100 * time.Millisecond
	r := e.run("none", interval, nil)
	waitFor(t, "looks at the interval", func() bool { return r.looked() >= 6 })
	// Asked again twenty intervals later, less the jitter. (Not: once in
	// the six looks. How long they take is the machine's.)
	waitFor(t, "a second wait", func() bool { return r.count(func() int { return r.awaits }) >= 2 })
	var gap time.Duration
	r.count(func() int { gap = r.awaitTimes[1].Sub(r.awaitTimes[0]); return 0 })
	if gap < 20*interval*8/10 {
		t.Fatalf("asked again %s later; a Control Plane that does not wait is asked twenty intervals later", gap)
	}
	if n := r.logs.count("does not say when the configuration changes"); n != 1 {
		t.Fatalf("said %d times that the Control Plane does not wait", n)
	}
	r.count(func() int { r.how, r.serverWait = "", 200*time.Millisecond; return 0 })
	waitFor(t, "waits that are answered", func() bool { return r.count(func() int { return r.awaits }) >= 5 })
	if n := r.logs.count("says when the configuration changes again"); n != 1 {
		t.Fatalf("said %d times that the Control Plane waits again", n)
	}
}

// A wait the Control Plane refuses for the moment (the one it replaces is
// still held there) is asked for again soon; the awaitRetries-th refusal
// in a row waits for the interval.
func TestAWaitRefusedForTheMoment(t *testing.T) {
	t.Parallel()
	t.Run("then taken", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t)
		r := e.run("", never, func(s *served) { s.refuse, s.serverWait = awaitRetries-1, 200*time.Millisecond })
		// Without the retry, the next wait would be an hour away.
		waitFor(t, "a wait that is taken", func() bool { return r.count(func() int { return r.awaits }) >= awaitRetries+1 })
	})
	t.Run("again and again", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t)
		// The interval is far from the hint time: each wait after the
		// awaitRetries-th refusal in a row comes an interval later.
		const interval = 600 * time.Millisecond
		r := e.run("", interval, func(s *served) { s.refuse = 1000 })
		waitFor(t, "six refusals", func() bool { return r.count(func() int { return r.awaits }) >= 6 })
		var times []time.Time
		r.count(func() int { times = slices.Clone(r.awaitTimes); return 0 })
		for i := 1; i < 6; i++ {
			gap := times[i].Sub(times[i-1])
			switch {
			case i < awaitRetries && gap >= interval*8/10:
				t.Fatalf("wait %d came %s after a refusal; soon after the first %d", i+1, gap, awaitRetries-1)
			case i >= awaitRetries && gap < interval*8/10:
				t.Fatalf("wait %d came %s after the %d-th refusal in a row; at the interval", i+1, gap, i)
			}
		}
	})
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
	if n := r.count(func() int { return r.glances }); n != 0 {
		t.Fatalf("%d glances while another process held the state directory", n)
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

// lockedBuffer is a log that Run writes and a test reads.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func (b *lockedBuffer) count(line string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.Count(b.buf.String(), line)
}

// clock is a time that a test moves.
type clock struct{ at time.Time }

func (c *clock) now() time.Time       { return c.at }
func (c *clock) pass(d time.Duration) { c.at = c.at.Add(d) }
func (e *env) clocked(age time.Duration) *clock {
	c := &clock{at: time.Now()}
	e.syncer.now, e.syncer.confirmAge, e.syncer.groupWait = c.now, age, 2*age
	return c
}

// Whatever made the Worker look, changes are published only when the look
// before found them too and they were first found at least the age ago:
// two looks in a row, closer than that, do not publish what is being
// written.
func TestChangesArePublishedOnlyWhenOldEnough(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	e.looks(2)
	c := e.clocked(time.Hour)
	e.write("personal/notes.md", "the first half")
	e.mustOnce()
	c.pass(time.Hour - time.Second)
	e.mustOnce()
	if len(e.plane.published) != 0 {
		t.Fatal("published before the changes were old enough")
	}
	if !e.syncer.unconfirmed || !e.syncer.ripe.Equal(c.at.Add(time.Second)) {
		t.Fatalf("left to be confirmed: %v, ripe at %s, want %s", e.syncer.unconfirmed, e.syncer.ripe, c.at.Add(time.Second))
	}
	// Another content: its age begins again.
	e.write("personal/notes.md", "the first half, and the rest\n")
	c.pass(time.Hour)
	e.mustOnce()
	c.pass(time.Hour - time.Second)
	e.mustOnce()
	if len(e.plane.published) != 0 {
		t.Fatal("published another content before it was old enough")
	}
	c.pass(time.Second)
	e.mustOnce()
	if len(e.plane.published) != 1 || e.syncer.unconfirmed {
		t.Fatalf("%d publications, left to be confirmed %v", len(e.plane.published), e.syncer.unconfirmed)
	}
	e.wantFiles(map[string]string{"personal/notes.md": "the first half, and the rest\n"})
}

// The age of a change, look by look: kept while it is the same, begun
// again when it is another, when its file was changing while it was read,
// when a glance saw its file change (or could not look), and not when a
// glance saw another file change.
func TestTheAgeOfChanges(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	s := e.syncer
	c := e.clocked(10 * time.Second)
	const scope = "scope"
	at := func(digest string) local {
		return local{changes: map[string]string{"notes.md": digest}, unsynced: map[string]reason{}}
	}
	moving := local{changes: map[string]string{}, unsynced: map[string]reason{"notes.md": reason(whyMoving)}}
	none := local{changes: map[string]string{}, unsynced: map[string]reason{}}
	first := c.at
	steps := []struct {
		what    string
		pass    time.Duration
		lc      local
		touched string
		want    bool
		since   time.Time // zero: not remembered
	}{
		{"first found", 0, at("a"), "", false, first},
		{"the same, young", 5 * time.Second, at("a"), "", false, first},
		{"the same, old enough", 5 * time.Second, at("a"), "", true, first},
		{"another content", time.Second, at("b"), "", false, first.Add(11 * time.Second)},
		{"the same again, old enough", 10 * time.Second, at("b"), "", true, first.Add(11 * time.Second)},
		{"changing while it was read", time.Second, moving, "", false, time.Time{}},
		{"after that, young", 5 * time.Second, at("a"), "", false, first.Add(27 * time.Second)},
		{"after that, old enough", 10 * time.Second, at("a"), "", true, first.Add(27 * time.Second)},
		// A glance saw another file change: nothing begins again.
		{"another file was seen to change", 0, at("a"), "other.md", true, first.Add(27 * time.Second)},
		// A glance saw its file change: the next look finds it anew,
		// though it is what the look before found.
		{"its file was seen to change", time.Second, at("a"), "notes.md", false, first.Add(38 * time.Second)},
		{"and then young", 5 * time.Second, at("a"), "", false, first.Add(38 * time.Second)},
		{"and then old enough", 5 * time.Second, at("a"), "", true, first.Add(38 * time.Second)},
		// What a glance did not see is left to the looks: the age stays.
		{"the directory could not be listed", 0, at("a"), notPath + "unlisted .", true, first.Add(38 * time.Second)},
		{"no changes", 0, none, "", false, time.Time{}},
	}
	for _, step := range steps {
		c.pass(step.pass)
		if step.touched != "" {
			// A glance that saw step.touched gone (or, for a key that is
			// no path, could not list the directory), and the rest as the
			// look found it.
			g := glimpse{view: newView()}
			g.view.listed["."] = !strings.HasPrefix(step.touched, notPath)
			for p, a := range s.ages[scope] {
				if p != step.touched {
					g.view.entries[p] = noDirectory
					g.view.seen[p] = observation{regular: true, size: a.size}
				}
			}
			s.observed(g, map[string]string{step.touched: ""})
		}
		s.unconfirmed = false
		// Each step is a look of its own (Once numbers them).
		s.look = looks.Add(1)
		got := s.settled(scope, ledger{}, step.lc, true)["notes.md"]
		if since := s.ages[scope]["notes.md"].since; got != step.want || !since.Equal(step.since) {
			t.Fatalf("%s: may be published %v (want %v), found first at %s (want %s)", step.what, got, step.want, since, step.since)
		}
		if pending := len(step.lc.changes) > 0 || len(step.lc.unsynced) > 0; s.unconfirmed != (pending && !got) {
			t.Fatalf("%s: left to be confirmed %v", step.what, s.unconfirmed)
		}
	}
	// Where the directory does not follow the head (an application
	// failed) a change keeps its age, but nothing is left to be
	// confirmed soon: nothing may be published there.
	s.unconfirmed = false
	c.pass(time.Second)
	s.look = looks.Add(1)
	s.settled(scope, ledger{}, at("b"), false)
	if s.unconfirmed || !s.ages[scope]["notes.md"].since.Equal(c.at) {
		t.Fatalf("not following: left to be confirmed %v, found first at %s", s.unconfirmed, s.ages[scope]["notes.md"].since)
	}
}

// What may be published of several changes: all of them when all are
// ripe; the ripe ones alone once one has waited groupWait for the rest
// (and when the rest is not what keeps the revision within the rules);
// nothing before.
func TestWhatIsRipeMayGoAlone(t *testing.T) {
	t.Parallel()
	look := func(s *Syncer, l ledger, changes map[string]string, moving ...string) []string {
		lc := local{changes: changes, unsynced: map[string]reason{}}
		for _, p := range moving {
			lc.unsynced[p] = reason(whyMoving)
		}
		// A look of its own, as Once numbers them.
		s.look = looks.Add(1)
		return slices.Sorted(maps.Keys(s.settled("scope", l, lc, true)))
	}
	start := func(t *testing.T) (*Syncer, *clock) {
		e := newEnv(t)
		c := e.clocked(2 * time.Second) // and groupWait 4 s
		return e.syncer, c
	}
	t.Run("all ripe go together", func(t *testing.T) {
		s, c := start(t)
		look(s, ledger{}, map[string]string{"a.md": "a", "b.md": "b"})
		c.pass(2 * time.Second)
		if got := look(s, ledger{}, map[string]string{"a.md": "a", "b.md": "b"}); !slices.Equal(got, []string{"a.md", "b.md"}) {
			t.Fatalf("published %v", got)
		}
	})
	t.Run("a ripe one waits for the rest, then goes alone", func(t *testing.T) {
		s, c := start(t)
		look(s, ledger{}, map[string]string{"a.md": "a", "b.md": "b1"})
		c.pass(2 * time.Second)
		if got := look(s, ledger{}, map[string]string{"a.md": "a", "b.md": "b2"}); len(got) != 0 {
			t.Fatalf("published %v before a.md waited for the rest", got)
		}
		// When the first may go: a.md once it waited 4 s.
		if want := c.at.Add(2 * time.Second); !s.unconfirmed || !s.ripe.Equal(want) {
			t.Fatalf("left to be confirmed %v, at %s (want %s)", s.unconfirmed, s.ripe, want)
		}
		c.pass(2 * time.Second)
		if got := look(s, ledger{}, map[string]string{"a.md": "a", "b.md": "b3"}); !slices.Equal(got, []string{"a.md"}) {
			t.Fatalf("published %v", got)
		}
	})
	t.Run("a file changing while it is read does not hold the rest for good", func(t *testing.T) {
		s, c := start(t)
		look(s, ledger{}, map[string]string{"a.md": "a"}, "b.md")
		c.pass(2 * time.Second)
		if got := look(s, ledger{}, map[string]string{"a.md": "a"}, "b.md"); len(got) != 0 {
			t.Fatalf("published %v at once beside a file being written", got)
		}
		c.pass(2 * time.Second)
		if got := look(s, ledger{}, map[string]string{"a.md": "a"}, "b.md"); !slices.Equal(got, []string{"a.md"}) {
			t.Fatalf("published %v", got)
		}
	})
	t.Run("not alone when the rest keeps the revision within the rules", func(t *testing.T) {
		s, c := start(t)
		// Foo.md renamed to foo.md: the new name is ripe, the removal of
		// the old one is not; alone, the new name would be one case apart
		// from the old.
		l := ledger{Files: map[string]string{"Foo.md": "f"}}
		look(s, l, map[string]string{"foo.md": "f"})
		c.pass(4 * time.Second)
		if got := look(s, l, map[string]string{"foo.md": "f", "Foo.md": ""}); len(got) != 0 {
			t.Fatalf("published %v without the removal", got)
		}
		c.pass(2 * time.Second)
		if got := look(s, l, map[string]string{"foo.md": "f", "Foo.md": ""}); !slices.Equal(got, []string{"Foo.md", "foo.md"}) {
			t.Fatalf("published %v", got)
		}
	})

	// N26: a part is held to the rule the whole is held to (leftOut),
	// addition by addition: what breaks it waits, the rest goes.
	t.Run("of additions, those that fit go", func(t *testing.T) {
		s, c := start(t)
		// One file less than a revision may hold; r1.md and r2.md are
		// removed by turns, so neither removal ripens.
		l := ledger{Files: map[string]string{"r1.md": "r1", "r2.md": "r2"}}
		for i := 0; len(l.Files) < configspec.MaxFiles-1; i++ {
			l.Files[fmt.Sprintf("f/%04d.md", i)] = "f"
		}
		changes := func(gone string) map[string]string {
			return map[string]string{"a.md": "a", "new.md": "n", gone: ""}
		}
		look(s, l, changes("r1.md"))
		c.pass(2 * time.Second)
		look(s, l, changes("r2.md"))
		c.pass(2 * time.Second)
		// a.md and new.md waited 4 s; with both and no removal the
		// revision would hold one file too many: new.md, the later,
		// waits.
		s.alone = time.Time{} // as Once does
		if got := look(s, l, changes("r1.md")); !slices.Equal(got, []string{"a.md"}) {
			t.Fatalf("published %v", got)
		}
		// new.md has no time of its own: the next look for it alone is
		// the removal's, found now.
		if want := c.at.Add(4 * time.Second); !s.alone.Equal(want) {
			t.Fatalf("the next look for a change alone at %s, want %s", s.alone, want)
		}
	})
	t.Run("of additions, one a case apart from a file still there waits", func(t *testing.T) {
		s, c := start(t)
		l := ledger{Files: map[string]string{"Foo.md": "f"}}
		look(s, l, map[string]string{"foo.md": "f", "bar.md": "b"})
		c.pass(4 * time.Second)
		if got := look(s, l, map[string]string{"foo.md": "f", "bar.md": "b", "Foo.md": ""}); !slices.Equal(got, []string{"bar.md"}) {
			t.Fatalf("published %v", got)
		}
	})
}

// A change made while a publication is sent is a new change: its age
// begins at the look that sends the other.
func TestAChangeMadeWhileAPublicationIsSent(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	e.looks(2)
	c := e.clocked(time.Minute)
	e.write("personal/notes.md", "v2\n")
	e.mustOnce()
	c.pass(time.Minute)
	e.plane.onPublish = func() {
		e.plane.onPublish = nil
		e.write("personal/other.md", "written meanwhile\n")
	}
	e.mustOnce()
	if len(e.plane.published) != 1 {
		t.Fatalf("%d publications", len(e.plane.published))
	}
	if got := e.syncer.ages[e.personal.ID]["other.md"].since; !e.syncer.unconfirmed || !got.Equal(c.at) {
		t.Fatalf("the new change: left to be confirmed %v, found first at %s", e.syncer.unconfirmed, got)
	}
	c.pass(time.Minute - time.Second)
	e.mustOnce()
	if len(e.plane.published) != 1 {
		t.Fatal("the change made meanwhile was published before it was old enough")
	}
	c.pass(time.Second)
	e.mustOnce()
	if len(e.plane.published) != 2 || e.personal.Head.Seq != 3 {
		t.Fatalf("%d publications, head %d", len(e.plane.published), e.personal.Head.Seq)
	}
}

// A publication that failed is not sent again before the interval, however
// often the Worker looks; what is new is applied all the same.
func TestAFailedPublicationWaitsForTheInterval(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	e.plane.publish(e.shared, map[string]string{"team.md": "t0\n"})
	const interval = time.Second
	// The interval looks go on: no waiting for Run to be still.
	r := e.run("", interval, nil)
	r.count(func() int { e.plane.publishErr = errors.New("the gateway cannot be reached"); return 0 })
	floor := interval * 4 / 5
	if r.syncer.retryAfter != floor {
		t.Fatalf("a failed publication waits %s; 80%% of the interval is %s", r.syncer.retryAfter, floor)
	}
	e.write("personal/notes.md", "v2\n")
	waitFor(t, "a publication that fails", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
	began := time.Now()
	// New revisions of the shared scope (each a word that a head moved)
	// and a program touching a shared file, for several intervals.
	n, last := 0, ""
	stop := activity(t, func() error {
		n++
		if n%5 == 0 {
			last = fmt.Sprintf("t%d\n", n)
			r.count(func() int { e.plane.publish(e.shared, map[string]string{"team.md": last}); return 0 })
			return nil
		}
		at := time.Now().Add(time.Duration(n) * time.Second)
		if err := os.Chtimes(e.path("shared/team.md"), at, at); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	})
	time.Sleep(4 * interval)
	if done := stop(); done < 5 {
		t.Fatalf("only %d steps of activity", done)
	}
	var times []time.Time
	r.count(func() int { times = startsOf(r.publishedTimes, r.beganTimes); return 0 })
	if len(times) < 2 {
		t.Fatalf("not sent again in %s (%d attempts)", time.Since(began), len(times))
	}
	for i := 1; i < len(times); i++ {
		if gap := times[i].Sub(times[i-1]); gap < floor {
			t.Fatalf("the look of attempt %d began %s after the one before; not before %s", i+1, gap, floor)
		}
	}
	// What is new was applied, at once: well before the interval would.
	waitFor(t, "the last shared revision", func() bool {
		raw, err := os.ReadFile(e.path("shared/team.md"))
		return err == nil && string(raw) == last
	})
}

// saved is what a test's writer wrote to one file, version after version
// (each another content), and how long each may have been there at the
// most: from before it was written to after the next was. The empty file
// every save passes through (os.WriteFile truncates, then writes) was
// there at the most as long as the longest of the saves took.
type saved struct {
	mu           sync.Mutex
	began, ended map[string]time.Time
	prev         string
	empty        time.Duration
}

// write saves content at p, as os.WriteFile does.
func (s *saved) write(p, content string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.began == nil {
		s.began, s.ended = map[string]time.Time{}, map[string]time.Time{}
	}
	before := time.Now()
	s.began[content] = before
	err := os.WriteFile(p, []byte(content), 0o644)
	after := time.Now()
	s.empty = max(s.empty, after.Sub(before))
	if s.prev != "" {
		s.ended[s.prev] = after
	}
	s.prev = content
	return err
}

// stayed is how long the version content was there at the most.
func (s *saved) stayed(content string) time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	if content == "" {
		return s.empty
	}
	began, known := s.began[content]
	if !known {
		return 0
	}
	ended, over := s.ended[content]
	if !over {
		ended = time.Now()
	}
	return ended.Sub(began)
}

// activity runs step every 20 ms until the returned function is called,
// which returns how many steps were taken. A step that fails fails the
// test.
func activity(t *testing.T, step func() error) func() int {
	t.Helper()
	stop, done := make(chan struct{}), make(chan int)
	go func() {
		n := 0
		for {
			select {
			case <-stop:
				done <- n
				return
			case <-time.After(20 * time.Millisecond):
			}
			if err := step(); err != nil {
				t.Errorf("activity: %v", err)
			}
			n++
		}
	}()
	var once sync.Once
	var steps int
	stopper := func() int {
		once.Do(func() { close(stop); steps = <-done })
		return steps
	}
	t.Cleanup(func() { stopper() })
	return stopper
}

// The reviewer's case: a look finds half a file, a new revision of the
// shared scope makes the Control Plane say a head moved, and the look for
// that comes a moment later and finds the same half. The revision is
// applied at once; the half is not published. Once the writer is done and
// the unsure time has passed, what it wrote is published, once.
func TestALookForAHintDoesNotPublishHalfAFile(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	// Far longer than a look for a hint takes to come, even on a loaded
	// machine; the test says so if it was not.
	tm := testTiming
	tm.unsure = 5 * time.Second
	r := e.run("", never, func(s *served) { s.tm = &tm })
	r.settle(t)
	looks := r.looked()
	e.write("personal/notes.md", "the first half")
	waitFor(t, "a look at the half", func() bool { return r.looked() > looks })
	sawHalf := time.Now()
	looks = r.looked()
	r.count(func() int { e.plane.publish(e.shared, map[string]string{"team.md": "t1\n"}); return 0 })
	// The look for the hint has ended (it applies the shared scope before
	// it looks at the owner's own).
	waitFor(t, "the look for the hint", func() bool {
		raw, err := os.ReadFile(e.path("shared/team.md"))
		return err == nil && string(raw) == "t1\n" && r.looked() > looks
	})
	if took := time.Since(sawHalf); took >= tm.unsure {
		t.Fatalf("the look for the hint came %s after the half was found; the test needs it within %s", took, tm.unsure)
	}
	if n := r.count(func() int { return len(r.publishedAt) }); n != 0 {
		t.Fatalf("the half was published by the look for the hint (%d publications)", n)
	}
	e.write("personal/notes.md", "the first half, and the rest\n")
	waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
	r.settle(t)
	if n := r.count(func() int { return len(r.publishedAt) }); n != 1 {
		t.Fatalf("%d publications", n)
	}
	if got := r.sentFiles(t, 0); got["notes.md"] != "the first half, and the rest\n" || len(got) != 1 {
		t.Fatalf("published %v", got)
	}
}

// Saves that go on put the publication off: it comes no sooner than the
// quiet time after the last save, and while they go on the Worker reads
// the directory in full only now and then.
func TestSavesThatGoOnPutOffTheLook(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	// Saves every 20 ms against a quiet time of 400 ms: a gap of twenty
	// times the usual between two saves would be needed for the quiet
	// time to pass while they go on.
	tm := testTiming
	tm.quiet = 400 * time.Millisecond
	r := e.run("", never, func(s *served) { s.tm = &tm })
	r.settle(t)
	looks := r.looked()
	var lastSave time.Time
	for began, i := time.Now(), 0; time.Since(began) < 10*tm.quiet; i++ {
		e.write("personal/notes.md", "draft "+strings.Repeat("x", i)+"\n")
		lastSave = time.Now()
		time.Sleep(20 * time.Millisecond)
	}
	during := r.looked() - looks
	waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
	r.settle(t)
	if n := r.count(func() int { return len(r.publishedAt) }); n != 1 {
		t.Fatalf("%d publications", n)
	}
	var published time.Time
	r.count(func() int { published = r.publishedTimes[0]; return 0 })
	if gap := published.Sub(lastSave); gap < tm.quiet {
		t.Fatalf("published %s after the last save; the quiet time is %s", gap, tm.quiet)
	}
	// The look the first save makes, and one at least every deferMost
	// quiet times: at most five in ten quiet times. Without putting off,
	// one every quiet time and a little more.
	if most := 2 + 10/tm.deferMost; during > most {
		t.Fatalf("%d looks while saves went on for ten quiet times; at most %d", during, most)
	}
}

// What changes in the shared scope does not put off the confirmation of a
// change in the owner's own: a program touching a shared file all the time
// does not keep a save from being published.
func TestActivityElsewhereDoesNotPutOffTheConfirmation(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	e.plane.publish(e.shared, map[string]string{"team.md": "t1\n"})
	e.looks(2)
	before := e.syncer.glance()
	if err := os.Chtimes(e.path("shared/team.md"), time.Now(), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if now := e.syncer.glance(); !maps.Equal(now.own, before.own) || now.other == before.other {
		t.Fatal("a change of the shared scope is not told apart from one of the owner's own")
	}

	// Saves in the owner's own scope would put the look off for good: only
	// they may.
	tm := testTiming
	tm.deferMost = 1000
	r := e.start("", never, func(s *served) { s.tm = &tm })
	r.settle(t)
	i := 0
	stop := activity(t, func() error {
		i++
		at := time.Now().Add(time.Duration(i) * time.Second)
		return os.Chtimes(e.path("shared/team.md"), at, at)
	})
	e.write("personal/notes.md", "v2\n")
	waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) == 1 })
	if n := stop(); n < 5 {
		t.Fatalf("only %d touches of the shared file", n)
	}
}

// A glance keeps to the directory to apply to: a scope directory, or the
// directory itself, that is a link is nothing to glance at, and where it
// leads is not walked: outside the directory, or the other scope's.
func TestGlanceDoesNotFollowALinkAtTheTop(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, link, to string }{
		{"personal, elsewhere", "personal", ""},
		{"shared, elsewhere", "shared", ""},
		{"personal, to the shared scope", "personal", "shared"},
		{"the directory itself", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.looks(2)
			// Where the link leads holds what a scope directory would.
			target, files := t.TempDir(), "personal/notes.md"
			if tc.to != "" {
				target, files = tc.to, "../shared/notes.md"
			}
			at := e.path(tc.link)
			if tc.link == "" {
				at = e.syncDir
				// The directory has another name now; a link is in its place.
				if err := os.Rename(at, at+".moved"); err != nil {
					t.Fatal(err)
				}
			} else if err := os.RemoveAll(at); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, at); err != nil {
				t.Fatal(err)
			}
			write := func(content string) {
				t.Helper()
				for _, rel := range []string{files, "notes.md", "shared/team.md"} {
					p := filepath.Join(target, filepath.FromSlash(rel))
					if tc.to != "" {
						p = filepath.Join(at, filepath.FromSlash(rel))
					}
					if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
			write("x\n")
			before := e.syncer.glance()
			for i := range 3 {
				write(strings.Repeat("y", i+2) + "\n")
				now := e.syncer.glance()
				if tc.to != "" {
					// The shared scope itself changed; the owner's own
					// scope is a link, and nothing.
					now.other, before.other = "", ""
				}
				if !now.same(before) {
					t.Fatalf("a change where the link leads changed the glance")
				}
			}
		})
	}
}

// A Worker that holds a wait when another process takes the state
// directory, or when the Control Plane loses its store, ends the wait: in
// either state only the interval makes it look.
func TestAWaitEndsWhenTheWorkerCannotFollow(t *testing.T) {
	t.Parallel()
	for _, state := range []string{"busy", "unavailable"} {
		t.Run(state, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
			r := e.run("deaf", never, nil)
			r.settle(t)
			waitFor(t, "a wait", func() bool { return r.count(func() int { return r.inFlight }) == 1 })
			looks := r.looked()
			if state == "busy" {
				unlock, err := lockDir(filepath.Join(e.stateDir, ledgerDir))
				if err != nil {
					t.Fatal(err)
				}
				defer unlock()
			} else {
				r.count(func() int { e.plane.listErr = ErrUnavailable; return 0 })
			}
			// A save makes the Worker look; the look cannot follow.
			e.write("personal/notes.md", "v2\n")
			waitFor(t, "a look that cannot follow", func() bool { return r.looked() > looks })
			waitFor(t, "the wait to end", func() bool { return r.count(func() int { return r.inFlight }) == 0 })
			awaits := r.count(func() int { return r.awaits })
			glances := r.count(func() int { return r.glances })
			// Neither new waits, nor glances, nor looks for saves.
			for i := range 20 {
				e.write("personal/notes.md", "v"+strings.Repeat("3", i)+"\n")
				time.Sleep(20 * time.Millisecond)
			}
			time.Sleep(4 * testTiming.quiet)
			if n := r.count(func() int { return r.awaits }); n != awaits {
				t.Fatalf("%d waits while the Worker cannot follow", n-awaits)
			}
			if n := r.looked() - looks; n != 1 {
				t.Fatalf("%d looks while the Worker cannot follow", n)
			}
			if n := r.count(func() int { return r.glances }) - glances; n != 0 {
				t.Fatalf("%d glances while the Worker cannot follow", n)
			}
		})
	}
}

// The reviewer's case for what a glance saw: a look finds the first part
// of a file; a glance sees it grow; another save puts the first part
// there again; a look for a hint comes before a glance or a look sees
// that. The first part is old enough by its first sighting, but it was
// seen to change since: it is not published.
func TestAChangeAGlanceSawBeginsTheAgeAgain(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	tm := testTiming
	tm.quiet = 5 * time.Second
	r := e.run("", never, func(s *served) { s.tm = &tm })
	r.settle(t)
	looks := r.looked()
	e.write("personal/notes.md", "the first part")
	waitFor(t, "a look at the first part", func() bool { return r.looked() > looks })
	sawFirst := time.Now()
	looks = r.looked()
	time.Sleep(tm.quiet / 2)
	e.write("personal/notes.md", "the first part, and more")
	glances := r.count(func() int { return r.glances })
	waitFor(t, "a glance at it", func() bool { return r.count(func() int { return r.glances }) > glances+1 })
	// Past the age of the first sighting, before the look that confirms.
	time.Sleep(time.Until(sawFirst.Add(tm.quiet)))
	e.write("personal/notes.md", "the first part")
	r.count(func() int { e.plane.publish(e.shared, map[string]string{"team.md": "t1\n"}); return 0 })
	waitFor(t, "the look for the hint", func() bool {
		raw, err := os.ReadFile(e.path("shared/team.md"))
		return err == nil && string(raw) == "t1\n" && r.looked() > looks
	})
	if n := r.count(func() int { return len(r.publishedAt) }); n != 0 {
		t.Fatalf("content seen to change was published as if it had not (%d publications)", n)
	}
}

// Saves that go on in the owner's own scope do not put off its looks
// without end: a look comes at least every deferMost quiet times.
func TestSavesThatGoOnDoNotPutOffLooksForGood(t *testing.T) {
	t.Parallel()
	t.Run("a file that keeps changing", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t)
		e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
		r := e.run("", never, nil)
		r.settle(t)
		looks := r.looked()
		i := 0
		var saves saved
		stop := activity(t, func() error {
			i++
			return saves.write(e.path("personal/notes.md"), strings.Repeat("x", i)+"\n")
		})
		// Without the bound, the first look and then none while it goes on.
		waitFor(t, "looks while the file keeps changing", func() bool { return r.looked() >= looks+4 })
		stop()
		// Nothing of it is published, unless the machine held the writer
		// up for the quiet time: what was there that long did stay (the
		// test's writer is at the mercy of the scheduler; the Worker is
		// judged by how long each version was there, not by the writer's
		// pace).
		r.count(func() int {
			for i := range e.plane.published {
				got, ok := e.plane.sentFiles(t, i)["notes.md"]
				if !ok {
					continue
				}
				if stayed := saves.stayed(got); stayed < testTiming.quiet {
					t.Errorf("a file that kept changing was published: publication %d has notes.md %q, a version that was there %s at the most", i, got, stayed)
				} else {
					t.Logf("publication %d has notes.md %q, a version that was there up to %s (the machine was slow)", i, got, stayed)
				}
			}
			return 0
		})
	})
	t.Run("a save beside a file that is not sent", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t)
		e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
		// Here before the Worker kept a record of the directory: held, not
		// sent, but seen by the glances.
		e.write("personal/held.md", "h\n")
		r := e.run("", never, nil)
		r.settle(t)
		if l := e.ledger(e.personal); !l.Held["held.md"] {
			t.Fatal("the file is not held")
		}
		i := 0
		stop := activity(t, func() error {
			i++
			return os.WriteFile(e.path("personal/held.md"), []byte(strings.Repeat("h", i)+"\n"), 0o644)
		})
		e.write("personal/notes.md", "v2\n")
		waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) == 1 })
		if n := stop(); n < 5 {
			t.Fatalf("only %d writes of the held file", n)
		}
		if got := r.sentFiles(t, 0); got["notes.md"] != "v2\n" || len(got) != 1 {
			t.Fatalf("published %v", got)
		}
	})
}

// A write that keeps the size, the mode and the modification time of a
// file is seen where the system tells the inode change time; a read is
// not seen.
func TestGlanceSeesAWriteThatKeepsSizeAndTime(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("the inode change time is read on darwin and linux only")
	}
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	e.looks(2)
	before := e.syncer.glance()
	if _, err := os.ReadFile(e.path("personal/notes.md")); err != nil {
		t.Fatal(err)
	}
	if now := e.syncer.glance(); !now.same(before) {
		t.Fatal("a read changed the glance")
	}
	info, err := os.Stat(e.path("personal/notes.md"))
	if err != nil {
		t.Fatal(err)
	}
	// Some file systems keep the change time in whole seconds or coarser.
	time.Sleep(1100 * time.Millisecond)
	if err := os.WriteFile(e.path("personal/notes.md"), []byte("v2\n"), info.Mode()); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(e.path("personal/notes.md"), info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(e.path("personal/notes.md"))
	if err != nil || after.Size() != info.Size() || !after.ModTime().Equal(info.ModTime()) || after.Mode() != info.Mode() {
		t.Fatalf("the test did not keep size, time and mode: %v", err)
	}
	if now := e.syncer.glance(); now.same(before) {
		t.Fatal("a write that kept size, time and mode was not seen")
	}
}

// The safety net (ADR-034): with glances that see nothing and no word of
// the Control Plane, a save is published by the look at the interval
// that first finds it and the look that confirms it, the quiet time
// after: not at the interval after that.
func TestWithoutGlancesAndWordsASaveIsPublishedAtTheIntervalAndTheQuietTime(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	const interval = 2 * time.Second
	r := e.run("absent", interval, func(s *served) { s.blind = true })
	// Right after a look ends: the next is an interval away.
	l0 := r.looked()
	waitFor(t, "a look at the interval", func() bool { return r.looked() > l0 })
	looks := r.looked()
	e.write("personal/notes.md", "v2\n")
	saved := time.Now()
	waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
	// Each look of Run asks for the heads once, as it begins.
	var p int
	var starts, ends []time.Time
	r.count(func() int {
		p, starts, ends = r.publishedAt[0], slices.Clone(r.listTimes), slices.Clone(r.lookTimes)
		return 0
	})
	if p != looks+2 {
		t.Fatalf("published at look %d; the save came after look %d, so at look %d", p, looks, looks+2)
	}
	// The look that found it came at the interval (from the start of
	// the look before), the one that published it the quiet time after
	// that one ended: measured to its start, whatever it took.
	if found := starts[looks].Sub(saved); found > interval*12/10+listSlack {
		t.Fatalf("the look that found the save began %s after it", found)
	}
	if gap := starts[p-1].Sub(ends[p-2]); gap >= interval*8/10 {
		t.Fatalf("the look that published began %s after the one before ended; the quiet time after", gap)
	}
	if got := r.sentFiles(t, 0); got["notes.md"] != "v2\n" {
		t.Fatalf("published %v", got)
	}
}

// A save made while the one more look after an application runs, after
// it looked at the owner's directory: that look wrote nothing, so what
// the glance after it finds is somebody's, and is published soon, not at
// the interval.
func TestASaveDuringTheLookAfterAnApplication(t *testing.T) {
	t.Parallel()
	for _, wrote := range []bool{false, true} {
		t.Run(fmt.Sprintf("that look wrote into the directory: %v", wrote), func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
			e.plane.publish(e.shared, map[string]string{"team.md": "t1\n"})
			r := e.run("absent", never, nil)
			r.settle(t)
			looks := r.looked()
			saved := false
			r.count(func() int {
				// A revision of the owner's own scope from another PC.
				e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n", "remote.md": "r1\n"})
				r.onLooked = func(n int) {
					switch n {
					case looks + 1:
						if wrote {
							// Another one, for the one more look to apply.
							e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n", "remote.md": "r2\n"})
						}
					case looks + 2:
						// The one more look: the save comes after it looked,
						// before the glance after it.
						e.write("personal/late.md", "late\n")
						saved = true
					}
				}
				return 0
			})
			// Without a word of the Control Plane, a glance at the shared
			// scope makes the Worker look, and the look applies the
			// revision.
			at := time.Now().Add(time.Hour)
			if err := os.Chtimes(e.path("shared/team.md"), at, at); err != nil {
				t.Fatal(err)
			}
			waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
			if r.count(func() int {
				if saved {
					return 1
				}
				return 0
			}) != 1 {
				t.Fatal("the save was never made")
			}
			want := "r1\n"
			if wrote {
				want = "r2\n"
			}
			if got := r.sentFiles(t, 0); got["late.md"] != "late\n" || got["remote.md"] != want {
				t.Fatalf("published %v", got)
			}
		})
	}
}

// The reviewer's case of round five: a look for a word of the Control
// Plane that is the one more look after an application applies another
// revision; after it read the first part A of a file the owner writes,
// the owner writes more; the glance after the look sees that; then the
// file is A again and no glance sees it before the confirming look. That
// look reads A, what the looks before read: but A was seen to change, so
// its age begins again there, and it is published only the unsure time
// after.
func TestAChangeSeenAfterALookThatWroteBeginsTheAgeAgain(t *testing.T) {
	t.Parallel()
	// Another size, or the same size: then only reading the file tells
	// the glance after the look that it holds something else.
	middles := []string{"A, and B", "B"}
	together(t, len(middles), func(t *testing.T, i int) { aChangeSeenAfterALookThatWrote(t, middles[i]) })
}

func aChangeSeenAfterALookThatWrote(t *testing.T, middle string) {
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	tm := testTiming
	tm.unsure = 5 * time.Second
	r := e.run("", never, func(s *served) { s.tm = &tm })
	r.settle(t)
	looks := r.looked()
	e.write("personal/notes.md", "A")
	waitFor(t, "the look that finds A", func() bool { return r.looked() > looks })
	// A revision from another PC: the look for the word applies it and
	// calls for one more look.
	r.count(func() int {
		e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n", "remote.md": "r1\n"})
		return 0
	})
	waitFor(t, "the look that applies it", func() bool { return r.looked() > looks+1 })
	var glancesAfter int
	r.count(func() int {
		r.onLooked = func(n int) {
			if n == looks+3 {
				// After the one more look (for the next word) read A.
				e.write("personal/notes.md", middle)
				glancesAfter = r.glances
			}
		}
		e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n", "remote.md": "r2\n"})
		return 0
	})
	waitFor(t, "the glance after that look", func() bool {
		return r.count(func() int {
			if r.looks >= looks+3 && r.glances > glancesAfter && glancesAfter > 0 {
				return 1
			}
			return 0
		}) == 1
	})
	// A comes back, in the next look, after it asked for the heads and
	// before it reads the directory: that look is the first after A came
	// back, and no look is half way when it does. (A glance that missed
	// it would have to see the size it has: one frozen at "A, and B"
	// would be no glance, and would take A's age away at every glance,
	// ADR-034 N20.)
	first := 0
	var backErr error
	r.count(func() int {
		if n := len(r.publishedAt); n != 0 {
			t.Errorf("published before A came back (%d)", n)
		}
		r.onList = func() {
			r.onList = nil
			backErr = os.WriteFile(e.path("personal/notes.md"), []byte("A"), 0o644)
			first = r.lists
		}
		return 0
	})
	waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
	// The first look after A came back finds it anew: the look that
	// publishes it is a later one, the unsure time after.
	var p int
	var starts []time.Time
	r.count(func() int { p, starts = r.publishedAt[0], slices.Clone(r.listTimes); return 0 })
	if backErr != nil || first == 0 {
		t.Fatalf("A came back in look %d: %v", first, backErr)
	}
	if p <= first {
		t.Fatalf("A was published by look %d, the first after it came back (%d); it was seen to change, so by a later one", p, first)
	}
	if age := starts[p-1].Sub(starts[first-1]); age < tm.unsure-listSlack {
		t.Fatalf("A was published %s after the look that found it again; not before %s", age, tm.unsure)
	}
	if got := r.sentFiles(t, 0); got["notes.md"] != "A\n" && got["notes.md"] != "A" {
		t.Fatalf("published %v", got)
	}
}

// An application that fails and is undone, again and again (here: the
// record cannot be written), is tried at the interval, not at every quiet
// time: what it wrote and undid is no change to look at. The owner's
// change survives each time, and once the record can be written the
// directory follows and the change is published.
func TestAnApplicationThatFailsIsTriedAtTheInterval(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"poem.md": poemBase, "x.md": "x1\n"})
	e.plane.publish(e.shared, map[string]string{"team.md": "t0\n", "saved.md": "s\n"})
	e.looks(2)
	other := e.peer()
	other.mustOnce()
	other.write("personal/poem.md", poemTop)
	other.looks(2)
	e.write("personal/poem.md", poemBottom)
	var (
		mu       sync.Mutex
		tries    []time.Time
		failedIt atomic.Bool
		broken   atomic.Bool
		lost     []int
		shared   = map[string]bool{}
	)
	broken.Store(true)
	const interval = time.Second
	floor := interval * 4 / 5
	began := time.Now()
	r := e.start("absent", interval, func(s *served) {
		s.fault = func(step, path string) error {
			// The merged poem is put in place; reading it back fails, and
			// the application is undone.
			if step == "held" && path == "poem.md" {
				mu.Lock()
				tries = append(tries, time.Now())
				mu.Unlock()
				if broken.Load() {
					failedIt.Store(true)
					return os.ErrPermission
				}
			}
			return nil
		}
		s.onLooked = func(n int) {
			// After every look that failed, before anything else: the
			// owner's change is there.
			if failedIt.Swap(false) {
				if raw, err := os.ReadFile(e.path("personal/poem.md")); err != nil || string(raw) != poemBottom {
					lost = append(lost, n)
				}
			}
			if raw, err := os.ReadFile(e.path("shared/team.md")); err == nil {
				shared[string(raw)] = true
			}
		}
	})
	// Saves in the shared scope, and new revisions of it, all the while:
	// each makes the Worker look, and none tries the failed head again. What is
	// saved is not the file the revisions change: one that is touched between the
	// reading and the exchange is not replaced (apply.changed_meanwhile), and a
	// disk that takes as long to flush in between as a save is apart from the next
	// lets none of them be applied. It is this test that saves that often.
	step, last := 0, ""
	stop := activity(t, func() error {
		step++
		if step%25 == 0 {
			last = fmt.Sprintf("t%d\n", step)
			r.count(func() int { e.plane.publish(e.shared, map[string]string{"team.md": last, "saved.md": "s\n"}); return 0 })
			return nil
		}
		at := time.Now().Add(time.Duration(step) * time.Second)
		if err := os.Chtimes(e.path("shared/saved.md"), at, at); err != nil {
			return err
		}
		return nil
	})
	time.Sleep(5 * interval)
	// The activity goes on until the looks have seen three revisions of the
	// shared scope: how many looks end in five intervals is the machine's
	// affair, and what is asked below is that they followed that scope
	// while the application failed, not how fast.
	waitFor(t, "three shared revisions seen by the looks while the application fails", func() bool {
		return r.count(func() int { return len(shared) }) >= 3
	})
	if n := stop(); n < 5 {
		t.Fatalf("only %d steps of activity", n)
	}
	mu.Lock()
	tried := slices.Clone(tries)
	mu.Unlock()
	var times []time.Time
	r.count(func() int { times = startsOf(tried, r.beganTimes); return 0 })
	if len(times) < 3 {
		t.Fatalf("tried %d times in %s", len(times), time.Since(began))
	}
	for i := 1; i < len(times); i++ {
		if gap := times[i].Sub(times[i-1]); gap < floor {
			t.Fatalf("the look that tried again began %s after the one before; not before %s", gap, floor)
		}
	}
	waitFor(t, "the last shared revision", func() bool {
		raw, err := os.ReadFile(e.path("shared/team.md"))
		return err == nil && string(raw) == last
	})
	r.count(func() int {
		if len(lost) > 0 {
			t.Errorf("the owner's change was not there after looks %v", lost)
		}
		if len(shared) < 3 {
			t.Errorf("the looks saw %d shared revisions while the application failed", len(shared))
		}
		return 0
	})
	broken.Store(false)
	waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
	if got := r.sentFiles(t, 0); got["poem.md"] != poemBoth {
		t.Fatalf("published %v", got)
	}
	// Run goes on and may fetch what it published: the Control Plane of the two
	// PCs is one, and what they ask of it is kept apart (served).
	r.count(func() int { other.mustOnce(); return 0 })
	other.wantFiles(map[string]string{"personal/poem.md": poemBoth, "personal/x.md": "x1\n", "shared/team.md": last, "shared/saved.md": "s\n"})
}

// The memory of a failed application, look by look: the same head is not
// tried again before the time, and is at it; a new head is tried at once.
func TestAFailedApplicationIsRemembered(t *testing.T) {
	t.Parallel()
	e, other := twoPCs(t, map[string]string{"poem.md": poemBase, "x.md": "x1\n"})
	other.write("personal/poem.md", poemTop)
	other.looks(2)
	e.write("personal/poem.md", poemBottom)
	c := e.clocked(0)
	e.syncer.retryAfter = time.Minute
	tries := 0
	e.syncer.fault = func(step, path string) error {
		if step == "held" && path == "poem.md" {
			tries++
			return os.ErrPermission
		}
		return nil
	}
	e.mustOnce()
	if tries != 1 {
		t.Fatalf("tried %d times", tries)
	}
	failed := e.last(e.personal)
	if !failed.Failed || failed.Reason != "apply.failed" {
		t.Fatalf("the report: %+v", failed)
	}
	c.pass(time.Minute - time.Nanosecond)
	e.looks(2)
	if tries != 1 {
		t.Fatal("tried again before the time")
	}
	if got := e.last(e.personal); !got.Failed || got.FailedRevisionID != failed.FailedRevisionID || got.Reason != failed.Reason {
		t.Fatalf("the report while it waits: %+v", got)
	}
	if raw, err := os.ReadFile(e.path("personal/poem.md")); err != nil || string(raw) != poemBottom {
		t.Fatalf("the owner's change: %q, %v", raw, err)
	}
	c.pass(time.Nanosecond)
	e.mustOnce()
	if tries != 2 {
		t.Fatalf("tried %d times at the time", tries)
	}
	// A new head is not tried before the time either (the memory is of
	// writing here, and ends by time alone); at the time it is.
	other.write("personal/x.md", "x2\n")
	other.looks(2)
	e.mustOnce()
	if tries != 2 {
		t.Fatalf("tried %d times on a new head before the time", tries)
	}
	c.pass(time.Minute)
	e.mustOnce()
	if tries != 3 {
		t.Fatalf("tried %d times on a new head at the time", tries)
	}
	e.syncer.fault = nil
	c.pass(time.Minute)
	e.mustOnce()
	e.wantFiles(map[string]string{"personal/poem.md": poemBoth, "personal/x.md": "x2\n"})
}

// The interval runs from the start of a look: the time a look takes does
// not add to it. A look that takes longer than the interval is followed
// by the quiet time, not at once.
func TestTheIntervalRunsFromTheStartOfALook(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name     string
		interval time.Duration
		takes    time.Duration
	}{
		{"a look shorter than the interval", 2 * time.Second, 1500 * time.Millisecond},
		{"a look longer than the interval", time.Second, 1500 * time.Millisecond},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			r := e.run("absent", tt.interval, func(s *served) {
				s.blind = true
				s.onList = func() { time.Sleep(tt.takes) }
			})
			waitFor(t, "four looks", func() bool { return r.looked() >= 4 })
			var starts, ends []time.Time
			r.count(func() int { starts, ends = slices.Clone(r.listTimes), slices.Clone(r.lookTimes); return 0 })
			// The shortest pause is what the pace says: a machine with much
			// to do makes any of them longer, by no bound a test knows.
			shortest := time.Duration(math.MaxInt64)
			for i := 1; i < 4; i++ {
				gap, after := starts[i].Sub(starts[i-1]), starts[i].Sub(ends[i-1])
				shortest = min(shortest, gap)
				// A pause as long as the look took, and at least the quiet time.
				if least := max(tt.takes, testTiming.quiet) - listSlack; after < least {
					t.Fatalf("look %d began %s after the one before ended; not before %s", i+1, after, least)
				}
			}
			if most := max(tt.interval*12/10, 2*tt.takes) + 300*time.Millisecond; shortest > most {
				t.Fatalf("no look of three began sooner than %s after the one before began; at most %s", shortest, most)
			}
		})
	}
}

// The pace of the product (ADR-034), as arithmetic: the interval of 8 s
// is 6.4 to 9.6 s from the start of the look before; the look that confirms
// comes the quiet time (2 s) after the look before ended, put off by
// saves for at most twice that.
func TestTheProductsPace(t *testing.T) {
	t.Parallel()
	tm := defaultTiming
	if DefaultInterval != 4*time.Second || tm.quiet != 2*time.Second || tm.deferMost != 2 {
		t.Fatalf("interval %s, quiet %s, deferMost %d", DefaultInterval, tm.quiet, tm.deferMost)
	}
	most := spread(DefaultInterval, math.Nextafter(1, 0))
	if lo := spread(DefaultInterval, 0); lo != 3200*time.Millisecond || most > 4800*time.Millisecond || most < 4800*time.Millisecond-time.Microsecond {
		t.Fatalf("the interval is %s to %s", lo, most)
	}
	start := time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Second)
	if got := tm.nextLook(start, end, DefaultInterval, math.Nextafter(1, 0)); got.Sub(start) != most {
		t.Fatalf("the latest look at the interval: %s after the start of the one before", got.Sub(start))
	}
	// A look longer than the interval is followed by a pause as long.
	if got := tm.nextLook(start, start.Add(12*time.Second), DefaultInterval, 0); got.Sub(start) != 24*time.Second {
		t.Fatalf("after a look of 12 s: %s", got.Sub(start))
	}
	if got := tm.nextLook(start, start.Add(time.Minute), DefaultInterval, 0); got.Sub(start) != 2*time.Minute {
		t.Fatalf("after a look of a minute: %s", got.Sub(start))
	}
	// Changes first found as the look began, nothing seen since.
	ripe := start.Add(tm.quiet)
	if got := tm.confirmAt(ripe, time.Time{}, end, time.Time{}); got.Sub(end) != 2*time.Second {
		t.Fatalf("the confirming look: %s after the look before ended", got.Sub(end))
	}
	// A save a second after: put off by the quiet time from it.
	if got := tm.confirmAt(ripe, time.Time{}, end, end.Add(time.Second)); got.Sub(end) != 3*time.Second {
		t.Fatalf("after a save: %s", got.Sub(end))
	}
	// Saves that go on: at most 4 s.
	if got := tm.confirmAt(ripe, time.Time{}, end, end.Add(time.Hour)); got.Sub(end) != 4*time.Second {
		t.Fatalf("while saves go on: %s", got.Sub(end))
	}
	// A change that may go alone 4 s after it was found: at that time,
	// whatever is saved meanwhile and however late the rest ripens; a
	// look that ended just before it puts it off by the quiet time only.
	found := start
	alone := found.Add(4 * time.Second)
	late := found.Add(time.Hour)
	for _, before := range []time.Time{found.Add(time.Second), alone.Add(-100 * time.Millisecond), alone.Add(-time.Nanosecond)} {
		got := tm.confirmAt(late, alone, before, before)
		if want := later(alone, before.Add(tm.quiet)); !got.Equal(want) {
			t.Fatalf("a look ended %s after it was found: confirmed %s after, want %s", before.Sub(found), got.Sub(found), want.Sub(found))
		}
		if got.Sub(found) > 4*time.Second+tm.quiet {
			t.Fatalf("confirmed %s after it was found", got.Sub(found))
		}
	}
	// The bound table of ADR-037 C, from the save of a file to its
	// application on the other PC, with 2 s for the work of the looks
	// (four pieces of at most 0.5 s each on the two Macs). The look that
	// finds a save: a quiet time after a glance (1 s) finds it at a path
	// where nothing waits (fresh); for a path whose earlier change waits,
	// a quiet time after the glance (3 s), or deferMost quiet times after
	// the look before while other files keep being saved (4 s: foundAt);
	// the look at the interval for a save no glance finds (a write the
	// glance misses, a glance that stops at its limit, an entry it cannot
	// tell of, a glance paced slower than the interval, ADR-034 limits 6
	// and 8). A file that may still be being written is ripe the unsure
	// time after, and a look that ended just before puts its look off by
	// a quiet time; while other files are saved it goes alone the
	// groupWait grace after that, and a quiet time after a look that ended
	// just before. The other PC: the word of the Control Plane (the hint
	// time), the look at the interval when the word is lost or the
	// Control Plane does not wait (the poll is not shorter).
	if tm.unsure != 12*time.Second || tm.poll != 4*time.Second || tm.poll < DefaultInterval {
		t.Fatalf("unsure %s, poll %s", tm.unsure, tm.poll)
	}
	// What is refused for who sends is sent again an hour on (ADR-037 B).
	if refusalRetry != time.Hour {
		t.Fatalf("refusalRetry %s", refusalRetry)
	}
	const work = 2 * time.Second
	// What Run's own times give, a look having ended just before (ε).
	const ε = time.Nanosecond
	save := start
	fresh := max(tm.glance, tm.quiet)
	again := tm.foundAt(save.Add(-ε), save.Add(tm.glance)).Sub(save)
	againBusy := tm.foundAt(save.Add(-ε), save.Add(time.Hour)).Sub(save)
	foundLate := most
	ripeAt := save.Add(tm.unsure)
	quiet := tm.confirmAt(ripeAt, time.Time{}, ripeAt.Add(-ε), save).Sub(save)
	s := &Syncer{confirmAge: tm.quiet, unsureAge: tm.unsure, groupWait: time.Duration(tm.deferMost) * tm.quiet}
	aloneAt := save.Add(s.aloneAfter(pathAge{digest: "x", since: save}))
	busy := tm.confirmAt(save.Add(time.Hour), aloneAt, aloneAt.Add(-ε), aloneAt.Add(-ε)).Sub(save)
	word, lost := tm.hint, most
	for _, d := range []*time.Duration{&again, &againBusy, &quiet, &busy} {
		*d = d.Round(time.Millisecond)
	}
	for _, row := range []struct {
		name string
		took time.Duration
		most time.Duration
	}{
		{"in place", fresh + quiet + word + work, 19 * time.Second},
		{"saved again while it waits", again + quiet + word + work, 20 * time.Second},
		{"other files saved", fresh + busy + word + work, 21 * time.Second},
		{"saved again while it waits, other files saved", againBusy + busy + word + work, 23 * time.Second},
		{"found late", foundLate + quiet + word + work, 21800 * time.Millisecond},
		{"a Control Plane that does not wait (or the word lost)", fresh + quiet + lost + work, 22800 * time.Millisecond},
		{"found late, other files saved", foundLate + busy + word + work, 23800 * time.Millisecond},
		{"other files saved, the word lost", fresh + busy + lost + work, 24800 * time.Millisecond},
		{"found late, the word lost", foundLate + quiet + lost + work, 25600 * time.Millisecond},
		{"saved again while it waits, other files saved, the word lost", againBusy + busy + lost + work, 26800 * time.Millisecond},
		{"found late, other files saved, the word lost", foundLate + busy + lost + work, 27600 * time.Millisecond},
	} {
		if row.took.Round(time.Millisecond) != row.most {
			t.Errorf("%s: %s, the table says %s", row.name, row.took, row.most)
		}
		if row.took > 28*time.Second {
			t.Errorf("%s: %s, over 28 s", row.name, row.took)
		}
	}
	// The interval that keeps the slowest row at 28 s: 4.17 s.
	if limit := time.Duration(float64(28*time.Second-busy-work) / 2 / 1.2); limit < DefaultInterval || limit > DefaultInterval+200*time.Millisecond {
		t.Errorf("the largest interval within 28 s is %s", limit)
	}
}

// What Run takes as the directories when it follows again is what is
// there then: a save made while another process held the state directory
// is found by the first look that follows and confirmed by the next. The
// glance after that first look does not find it once more, which would
// begin its age again and call for a third look.
func TestASaveWhileBusyIsFoundOnce(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	const interval = time.Second
	r := e.run("absent", interval, nil)
	unlock, err := lockDir(filepath.Join(e.stateDir, ledgerDir))
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, "a look that is refused", func() bool {
		return r.count(func() int {
			if len(r.errs) > 0 && errors.Is(r.errs[len(r.errs)-1], ErrBusy) {
				return 1
			}
			return 0
		}) == 1
	})
	e.write("personal/notes.md", "v2\n")
	lists := r.count(func() int { return r.lists })
	unlock()
	waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
	if at := r.count(func() int { return r.publishedAt[0] }); at != lists+2 {
		t.Fatalf("published at the %d-th look after the state directory was free; at the second", at-lists)
	}
}

// A publication that failed, for whatever reason that is not the end of
// the Worker (an operation that ran out of its own time too), is not
// sent again before the interval; changes that are others, or the same
// on another revision, are not held back by it.
func TestAFailedPublicationIsRemembered(t *testing.T) {
	t.Parallel()
	causes := map[string]error{
		"unreachable":                  errors.New("the gateway cannot be reached"),
		"an operation ran out of time": fmt.Errorf("configsync: build the proposal: %w", context.DeadlineExceeded),
	}
	for name, cause := range causes {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			start := func(t *testing.T) (*env, *clock) {
				e := newEnv(t)
				e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
				e.looks(2)
				c := e.clocked(0)
				e.syncer.retryAfter = time.Minute
				e.write("personal/notes.md", "v2\n")
				e.plane.publishErr = cause
				e.looks(2)
				if e.plane.attempts != 1 {
					t.Fatalf("%d attempts", e.plane.attempts)
				}
				e.plane.publishErr = nil
				return e, c
			}
			t.Run("the same", func(t *testing.T) {
				e, c := start(t)
				e.looks(2)
				if e.plane.attempts != 1 {
					t.Fatal("sent again at once")
				}
				// A revision that comes meanwhile is applied at once.
				e.plane.publish(e.shared, map[string]string{"team.md": "t1\n"})
				c.pass(time.Minute - time.Nanosecond)
				e.mustOnce()
				if raw, err := os.ReadFile(e.path("shared/team.md")); err != nil || string(raw) != "t1\n" {
					t.Fatalf("the shared revision was not applied during the wait: %q, %v", raw, err)
				}
				if e.plane.attempts != 1 {
					t.Fatal("sent again just before the time")
				}
				c.pass(time.Nanosecond)
				e.mustOnce()
				if e.plane.attempts != 2 || len(e.plane.published) != 1 {
					t.Fatalf("%d attempts, %d publications", e.plane.attempts, len(e.plane.published))
				}
			})
			t.Run("another change", func(t *testing.T) {
				e, _ := start(t)
				e.write("personal/notes.md", "v3\n")
				e.looks(2)
				if e.plane.attempts != 2 || len(e.plane.published) != 1 {
					t.Fatalf("%d attempts, %d publications", e.plane.attempts, len(e.plane.published))
				}
				if sent := e.plane.sentFiles(t, 0); sent["notes.md"] != "v3\n" {
					t.Fatalf("published %v", sent)
				}
			})
			t.Run("the same on another revision", func(t *testing.T) {
				e, _ := start(t)
				e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n", "other.md": "o\n"})
				e.looks(2)
				if e.plane.attempts != 2 || len(e.plane.published) != 1 {
					t.Fatalf("%d attempts, %d publications", e.plane.attempts, len(e.plane.published))
				}
			})
		})
	}
}

// A save made while the first look of Run runs, after it looked at the
// owner's directory (the look has reported what it applied, and the
// owner saves at once): the glances begin with what was there before the
// look looked, so the glance after it finds the save.
func TestASaveDuringTheFirstLook(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	e.looks(2)
	r := e.start("absent", never, func(s *served) {
		s.onLooked = func(n int) {
			if n == 1 {
				e.write("personal/late.md", "late\n")
			}
		}
	})
	waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
	if got := r.sentFiles(t, 0); got["late.md"] != "late\n" {
		t.Fatalf("published %v", got)
	}
}

// What an application wrote and undid calls for no look: with nothing
// else going on, the Worker looks at the interval only.
func TestAnUndoneApplicationCallsForNoLook(t *testing.T) {
	t.Parallel()
	e, other := twoPCs(t, map[string]string{"poem.md": poemBase, "x.md": "x1\n"})
	other.write("personal/poem.md", poemTop)
	other.looks(2)
	e.write("personal/poem.md", poemBottom)
	const interval = time.Second
	var tries atomic.Int32
	r := e.start("absent", interval, func(s *served) {
		s.fault = func(step, path string) error {
			if step == "held" && path == "poem.md" {
				tries.Add(1)
				return os.ErrPermission
			}
			return nil
		}
	})
	waitFor(t, "four looks", func() bool { return r.looked() >= 4 })
	if n := tries.Load(); n < 2 {
		t.Fatalf("tried %d times", n)
	}
	var starts []time.Time
	r.count(func() int { starts = slices.Clone(r.listTimes); return 0 })
	for i := 1; i < len(starts); i++ {
		if gap := starts[i].Sub(starts[i-1]); gap < interval*8/10-listSlack {
			t.Fatalf("look %d came %s after the one before; at the interval", i+1, gap)
		}
	}
}

// An application that succeeded is not undone because something after it
// failed (here: the report of it): what it wrote calls for one more look.
func TestAnApplicationIsNotUndoneByALaterError(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	e.plane.publish(e.shared, map[string]string{"team.md": "t1\n"})
	r := e.run("absent", never, nil)
	r.settle(t)
	looks := r.looked()
	r.count(func() int {
		e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n", "remote.md": "r\n"})
		r.reportFails = 1
		return 0
	})
	// A glance at the shared scope makes the Worker look; the look
	// applies the revision, and its report fails.
	at := time.Now().Add(time.Hour)
	if err := os.Chtimes(e.path("shared/team.md"), at, at); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the look that applies it, and one more", func() bool { return r.looked() >= looks+2 })
	if err := r.count(func() int {
		if r.errs[looks] == nil {
			return 1
		}
		return 0
	}); err != 0 {
		t.Fatal("the report of the application did not fail")
	}
}

// D2 (round six): stability is a matter of each path. The tests below
// look by calling Once with a clock the test moves: the quiet time is
// 2 s and a ripe change waits 4 s for the rest of its scope, as in the
// product.

// d2 is an owner's directory with a.md and b.md published, looked at
// twice, and the clock of the product's pace.
func d2(t *testing.T) (*env, *clock) {
	t.Helper()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"a.md": "a0\n", "b.md": "b0\n"})
	e.looks(2)
	e.applied(e.personal)
	e.holds("personal/a.md", "a0\n")
	e.holds("personal/b.md", "b0\n")
	return e, e.clocked(2 * time.Second)
}

// The reviewer's case: a.md is saved once while b.md is saved again and
// again. a.md is published alone within the quiet time, the wait for the
// rest and one look of its first sighting, as it was saved; b.md once it
// stops.
func TestAFileThatIsDoneIsNotHeldForOneThatKeepsChanging(t *testing.T) {
	t.Parallel()
	e, c := d2(t)
	other := e.peer()
	other.mustOnce()
	e.write("personal/a.md", "a1\n")
	found := c.at
	last := ""
	for i := 0; len(e.plane.published) == 0; i++ {
		if i == 20 {
			t.Fatal("a.md was not published while b.md kept changing")
		}
		last = fmt.Sprintf("b%d\n", i+1)
		e.write("personal/b.md", last)
		e.mustOnce()
		c.pass(time.Second)
	}
	if took := c.at.Sub(found) - time.Second; took > 2*time.Second+4*time.Second+time.Second {
		t.Fatalf("published %s after it was first found", took)
	}
	if got := e.plane.sentFiles(t, 0); got["a.md"] != "a1\n" || got["b.md"] != "b0\n" {
		t.Fatalf("published %v", got)
	}
	// b.md stops: it is published once it is ripe.
	e.looks(1)
	c.pass(2 * time.Second)
	e.mustOnce()
	if len(e.plane.published) != 2 {
		t.Fatalf("%d publications once b.md stopped", len(e.plane.published))
	}
	if got := e.plane.sentFiles(t, 1); got["a.md"] != "a1\n" || got["b.md"] != last {
		t.Fatalf("published %v; b.md was last saved as %q", got, last)
	}
	other.looks(2)
	for p, want := range map[string]string{"personal/a.md": "a1\n", "personal/b.md": last} {
		if raw, err := os.ReadFile(other.path(p)); err != nil || string(raw) != want {
			t.Fatalf("the other PC: %s is %q (%v), want %q", p, raw, err, want)
		}
	}
}

// Files written together, with a look between them, go in one revision:
// the first waits for the second to ripen.
func TestFilesWrittenTogetherGoTogether(t *testing.T) {
	t.Parallel()
	e, c := d2(t)
	e.write("personal/a.md", "a1\n")
	e.mustOnce()
	e.write("personal/b.md", "b1\n")
	for range 3 {
		c.pass(time.Second)
		e.mustOnce()
	}
	if len(e.plane.published) != 1 {
		t.Fatalf("%d publications", len(e.plane.published))
	}
	if got := e.plane.sentFiles(t, 0); got["a.md"] != "a1\n" || got["b.md"] != "b1\n" {
		t.Fatalf("published %v", got)
	}
}

// A rename (a removal and a new file) that ripens together goes together,
// also beside a file that keeps changing.
func TestARenameGoesWhole(t *testing.T) {
	t.Parallel()
	e, c := d2(t)
	if err := os.Rename(e.path("personal/a.md"), e.path("personal/c.md")); err != nil {
		t.Fatal(err)
	}
	for i := 0; len(e.plane.published) == 0; i++ {
		if i == 20 {
			t.Fatal("the rename was not published")
		}
		e.write("personal/b.md", fmt.Sprintf("b%d\n", i+1))
		e.mustOnce()
		c.pass(time.Second)
	}
	got := e.plane.sentFiles(t, 0)
	if _, old := got["a.md"]; old || got["c.md"] != "a0\n" || got["b.md"] != "b0\n" {
		t.Fatalf("published %v", got)
	}
}

// What protects a file being written protects it alone: a file a glance
// saw change, or that was changing while it was read, is not published,
// while another that is ripe is.
func TestAFileBeingWrittenDoesNotGoWithAnother(t *testing.T) {
	t.Parallel()
	t.Run("seen to change", func(t *testing.T) {
		e, c := d2(t)
		e.write("personal/a.md", "a1\n")
		e.write("personal/b.md", "the first part")
		e.mustOnce()
		for range 4 {
			c.pass(time.Second)
			// A glance saw b.md change each time, and read more than
			// the first part; it is the first part again when the look
			// reads it.
			e.write("personal/b.md", "the first part and more")
			e.syncer.sawChange(e.syncer.glance(), "b.md")
			e.write("personal/b.md", "the first part")
			e.mustOnce()
		}
		if len(e.plane.published) != 1 {
			t.Fatalf("%d publications", len(e.plane.published))
		}
		if got := e.plane.sentFiles(t, 0); got["a.md"] != "a1\n" || got["b.md"] != "b0\n" {
			t.Fatalf("published %v", got)
		}
	})
	t.Run("changing while it is read", func(t *testing.T) {
		e, c := d2(t)
		e.write("personal/a.md", "a1\n")
		e.write("personal/b.md", "being written 0\n")
		n := 0
		e.syncer.fault = func(step, path string) error {
			if step == "read" && path == "b.md" {
				n++
				e.write("personal/b.md", fmt.Sprintf("being written %d\n", n))
			}
			return nil
		}
		e.mustOnce()
		for range 4 {
			c.pass(time.Second)
			e.mustOnce()
		}
		if len(e.plane.published) != 1 {
			t.Fatalf("%d publications", len(e.plane.published))
		}
		if got := e.plane.sentFiles(t, 0); got["a.md"] != "a1\n" || got["b.md"] != "b0\n" {
			t.Fatalf("published %v", got)
		}
	})
}

// What is left when a part is published keeps its age, also when the
// look applies a revision from another PC: it is published when it is
// ripe, not a quiet time later.
func TestTheRestKeepsItsAge(t *testing.T) {
	t.Parallel()
	e, c := d2(t)
	other := e.peer()
	other.mustOnce()
	e.write("personal/a.md", "a1\n")
	for i := range 4 {
		e.write("personal/b.md", fmt.Sprintf("b%d\n", i+1))
		e.mustOnce()
		c.pass(time.Second)
	}
	// b.md is b4 since the last look; a.md has waited 4 s.
	b := e.syncer.ages[e.personal.ID]["b.md"]
	e.mustOnce()
	if len(e.plane.published) != 1 {
		t.Fatalf("%d publications", len(e.plane.published))
	}
	if got := e.syncer.ages[e.personal.ID]["b.md"]; got != b {
		t.Fatalf("b.md: %+v, was %+v", got, b)
	}
	// Another PC publishes; the next look applies that and publishes
	// b.md, which is ripe by then.
	other.mustOnce()
	other.write("personal/x.md", "x\n")
	other.looks(2)
	c.pass(time.Second)
	e.mustOnce()
	if len(e.plane.published) != 2 {
		t.Fatalf("%d publications", len(e.plane.published))
	}
	if got := e.plane.sentFiles(t, 1); got["b.md"] != "b4\n" || got["x.md"] != "x\n" {
		t.Fatalf("published %v", got)
	}
}

// A part that failed to be published waits like the whole: not sent again
// before the time, however the rest changes. While the directory does not
// follow its head (an application failed), no part is published.
func TestAPartThatFailed(t *testing.T) {
	t.Parallel()
	t.Run("publication", func(t *testing.T) {
		e, c := d2(t)
		e.syncer.retryAfter = 10 * time.Second
		e.plane.publishErr = errors.New("the gateway cannot be reached")
		e.write("personal/a.md", "a1\n")
		i := 0
		step := func() {
			i++
			e.write("personal/b.md", fmt.Sprintf("b%d\n", i))
			e.mustOnce()
			c.pass(time.Second)
		}
		for e.plane.attempts == 0 {
			if i == 20 {
				t.Fatal("a.md was not sent")
			}
			step()
		}
		e.plane.publishErr = nil
		for range 9 {
			step()
		}
		if e.plane.attempts != 1 {
			t.Fatalf("sent %d times before the time", e.plane.attempts)
		}
		step()
		if e.plane.attempts != 2 || len(e.plane.published) != 1 {
			t.Fatalf("%d attempts, %d publications", e.plane.attempts, len(e.plane.published))
		}
		if got := e.plane.sentFiles(t, 0); got["a.md"] != "a1\n" || got["b.md"] != "b0\n" {
			t.Fatalf("published %v", got)
		}
	})
	t.Run("application", func(t *testing.T) {
		e, c := d2(t)
		e.syncer.retryAfter = 10 * time.Second
		other := e.peer()
		other.mustOnce()
		other.write("personal/x.md", "x\n")
		other.looks(2)
		broken := true
		e.syncer.fault = func(step, path string) error {
			if broken && step == "commit" && path == "x.md" {
				return os.ErrPermission
			}
			return nil
		}
		e.write("personal/a.md", "a1\n")
		for i := range 8 {
			e.write("personal/b.md", fmt.Sprintf("b%d\n", i+1))
			e.mustOnce()
			c.pass(time.Second)
		}
		if n := len(e.plane.published); n != 0 {
			t.Fatalf("%d publications while the directory did not follow its head", n)
		}
		broken = false
		c.pass(2 * time.Second)
		e.mustOnce()
		if n := len(e.plane.published); n != 1 {
			t.Fatalf("%d publications once it followed again", n)
		}
		// b.md was last saved three seconds ago: ripe too, by now.
		if got := e.plane.sentFiles(t, 0); got["a.md"] != "a1\n" || got["b.md"] != "b8\n" || got["x.md"] != "x\n" {
			t.Fatalf("published %v", got)
		}
	})
}

// A file that never stops changing keeps nothing else back: the others
// are published, each when it is done; it is not.
func TestAFileThatNeverStopsChangingKeepsNothingBack(t *testing.T) {
	t.Parallel()
	e, c := d2(t)
	for i := range 20 {
		switch i {
		case 0:
			e.write("personal/a.md", "a1\n")
		case 8:
			e.write("personal/c.md", "c1\n")
		}
		e.write("personal/b.md", fmt.Sprintf("b%d\n", i+1))
		e.mustOnce()
		c.pass(time.Second)
	}
	if len(e.plane.published) != 2 {
		t.Fatalf("%d publications", len(e.plane.published))
	}
	for i, want := range []map[string]string{{"a.md": "a1\n", "b.md": "b0\n"}, {"a.md": "a1\n", "b.md": "b0\n", "c.md": "c1\n"}} {
		if got := e.plane.sentFiles(t, i); !maps.Equal(got, want) {
			t.Fatalf("publication %d: %v", i+1, got)
		}
	}
}

// Under Run: a file saved once is published while another keeps being
// saved, soon (a confirming look comes for it), and the other once it
// stops.
func TestRunPublishesWhatIsDoneBesideWhatIsNot(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"a.md": "a0\n", "b.md": "b0\n"})
	r := e.run("", never, nil)
	r.settle(t)
	i, writes, last := 0, 0, ""
	stop := activity(t, func() error {
		// b.md every 140 ms: never a quiet time old.
		i++
		if i%7 != 0 {
			return nil
		}
		content := fmt.Sprintf("b%d\n", i)
		if err := os.WriteFile(e.path("personal/b.md"), []byte(content), 0o644); err != nil {
			return err
		}
		writes, last = writes+1, content
		return nil
	})
	e.write("personal/a.md", "a1\n")
	saved := time.Now()
	waitFor(t, "a.md", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
	var at time.Time
	r.count(func() int { at = r.publishedTimes[0]; return 0 })
	if got := r.sentFiles(t, 0); got["a.md"] != "a1\n" || got["b.md"] != "b0\n" {
		t.Fatalf("published %v", got)
	}
	stop()
	if writes < 3 {
		t.Fatalf("only %d saves of b.md", writes)
	}
	// While b.md was being saved, a.md went alone: found within a
	// glance, alone deferMost quiet times later, the look a quiet time
	// after the one before at the latest. Ten quiet times is ample, and
	// far less than b.md's saves went on for.
	if took := at.Sub(saved); took > 10*testTiming.quiet {
		t.Fatalf("a.md was published %s after it was saved", took)
	}
	waitFor(t, "b.md", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 2 })
	if got := r.sentFiles(t, 1); got["b.md"] != last {
		t.Fatalf("published %v; b.md was last saved as %q", got, last)
	}
}

// The memories of failures count from the start of the look that failed,
// as the interval does: the look at the interval after it tries again,
// however long the look that failed took.
func TestARetryComesAtTheIntervalAfterALongLook(t *testing.T) {
	t.Parallel()
	t.Run("publication", func(t *testing.T) {
		e, c := d2(t)
		e.syncer.confirmAge, e.syncer.groupWait = 0, 0
		e.syncer.retryAfter = 8 * time.Second
		e.write("personal/a.md", "a1\n")
		e.mustOnce()
		e.plane.publishErr = errors.New("the gateway cannot be reached")
		// The look takes a second.
		e.syncer.fault = func(step, path string) error {
			if step == "read" {
				c.pass(time.Second)
			}
			return nil
		}
		began := c.at
		e.mustOnce()
		e.plane.publishErr, e.syncer.fault = nil, nil
		// The look at the shortest interval from its start.
		c.at = began.Add(8 * time.Second)
		e.mustOnce()
		if e.plane.attempts != 2 || len(e.plane.published) != 1 {
			t.Fatalf("%d attempts, %d publications", e.plane.attempts, len(e.plane.published))
		}
	})
	t.Run("application", func(t *testing.T) {
		e, c := d2(t)
		e.syncer.retryAfter = 8 * time.Second
		other := e.peer()
		other.mustOnce()
		other.write("personal/x.md", "x\n")
		other.looks(2)
		tries := 0
		e.syncer.fault = func(step, path string) error {
			if step == "commit" && path == "x.md" {
				tries++
				if tries == 1 {
					c.pass(time.Second)
					return os.ErrPermission
				}
			}
			return nil
		}
		e.mustOnce()
		c.pass(7 * time.Second)
		e.mustOnce()
		if tries != 2 {
			t.Fatalf("tried %d times", tries)
		}
		e.wantFiles(map[string]string{"personal/a.md": "a0\n", "personal/b.md": "b0\n", "personal/x.md": "x\n"})
	})
}

// startsOf returns, for each of times, when the look it fell in began:
// the last of starts before it. The memories of failures count from the
// start of a look, as the interval does.
func startsOf(times, starts []time.Time) []time.Time {
	out := make([]time.Time, 0, len(times))
	for _, at := range times {
		i, _ := slices.BinarySearchFunc(starts, at, func(a, b time.Time) int { return a.Compare(b) })
		if i > 0 {
			out = append(out, starts[i-1])
		}
	}
	return out
}

// N8: the application of the revision a publication became, when it
// fails, is remembered like any: the looks that follow at once (a hint,
// activity elsewhere) do not try it again, the look at the time does, and
// a newer head is tried at once. So is an application whose operation
// ran out of its own time (not the Worker's).
func TestEveryFailedApplicationIsRemembered(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name string
		// What fails: the application of the revision the owner's
		// change became ("published"), of a head of another PC
		// ("head"), or the writing of a file of the revision that was
		// never put here ("missing").
		how string
		err error
	}{
		{"the revision a publication became", "published", os.ErrPermission},
		{"a head, an operation out of its own time", "head", fmt.Errorf("git: %w", context.DeadlineExceeded)},
		{"a file never put here, an operation out of its own time", "missing", fmt.Errorf("git: %w", context.DeadlineExceeded)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e, c := d2(t)
			e.syncer.confirmAge, e.syncer.groupWait = 0, 0
			e.syncer.retryAfter = 8 * time.Second
			other := e.peer()
			other.mustOnce()
			tries := 0
			broken := false
			step := "record"
			if tt.how == "missing" {
				step = "commit"
			}
			e.syncer.fault = func(at, path string) error {
				if broken && at == step {
					tries++
					return tt.err
				}
				return nil
			}
			want := map[string]string{"personal/a.md": "a1\n", "personal/b.md": "b1\n"}
			switch tt.how {
			case "published":
				e.write("personal/a.md", "a1\n")
				e.mustOnce()
				e.plane.onPublish = func() { broken = true }
			case "head":
				other.write("personal/a.md", "a1\n")
				other.looks(2)
				broken = true
			case "missing":
				// a.md was never put here: the look writes it.
				e.remove("personal/a.md")
				dir := filepath.Join(e.stateDir, ledgerDir, e.personal.ID)
				l := e.ledger(e.personal)
				l.Unplaced = map[string]bool{"a.md": true}
				if err := l.forged(dir); err != nil {
					t.Fatal(err)
				}
				broken = true
				want = map[string]string{"personal/a.md": "a0\n", "personal/b.md": "b0\n"}
			}
			began := c.at
			e.mustOnce()
			if tries != 1 {
				t.Fatalf("tried %d times", tries)
			}
			if got := e.last(e.personal); !got.Failed || got.Reason != "apply.failed" {
				t.Fatalf("the report: %+v", got)
			}
			// A hint at once, and activity elsewhere, a second apart.
			for range 7 {
				e.write("shared/elsewhere.md", "x\n")
				e.mustOnce()
				c.pass(time.Second)
			}
			if tries != 1 {
				t.Fatalf("tried %d times before the time", tries)
			}
			if got := e.last(e.personal); !got.Failed || got.Reason != "apply.failed" {
				t.Fatalf("the report while it waits: %+v", got)
			}
			// The time counts from the start of the look that failed.
			c.at = began.Add(8 * time.Second)
			e.mustOnce()
			if tries != 2 {
				t.Fatalf("tried %d times at the time", tries)
			}
			if tt.how != "missing" {
				// A newer head is not tried before the time either: the
				// memory is of writing here, and ends by time alone. (One
				// that does not write a.md leaves nothing of the missing
				// file to try.)
				other.mustOnce()
				other.write("personal/b.md", "b1\n")
				other.looks(2)
				c.pass(time.Second)
				e.mustOnce()
				if tries != 2 {
					t.Fatalf("tried %d times on a newer head before the time", tries)
				}
				c.at = began.Add(16 * time.Second)
				e.mustOnce()
				if tries != 3 {
					t.Fatalf("tried %d times on a newer head at the time", tries)
				}
			}
			broken = false
			c.pass(8 * time.Second)
			e.mustOnce()
			for p, want := range want {
				if raw, err := os.ReadFile(e.path(p)); err != nil || string(raw) != want {
					t.Fatalf("%s: %q, %v", p, raw, err)
				}
			}
			if got := e.last(e.personal); got.Failed || got.AppliedRevisionID != e.personal.Head.ID {
				t.Fatalf("the report once applied: %+v", got)
			}
		})
	}
}

// N9: what a look found before the Worker could not follow (another
// process held the state directory, or there was no store) is not old
// when it can again: no glance watched it meanwhile. A file found half
// written, extended and then back to that half while nothing watched, is
// not published by the first look after: its age begins again there.
func TestWhatWasNotWatchedIsNotOld(t *testing.T) {
	t.Parallel()
	for _, state := range []string{"busy", "unavailable"} {
		t.Run(state, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
			var unlock func()
			stopped := make(chan struct{})
			// Without a store the Worker looks at twenty intervals.
			r := e.run("absent", 250*time.Millisecond, nil)
			r.count(func() int {
				r.onLooked = func(int) {
					// Run's own goroutine, right after the look that
					// found the half: the next cannot follow.
					if unlock != nil || len(r.syncer.ages[e.personal.ID]) == 0 {
						return
					}
					unlock = func() {}
					if state == "busy" {
						u, err := lockDir(filepath.Join(e.stateDir, ledgerDir))
						if err != nil {
							t.Error(err)
							return
						}
						unlock = u
					} else {
						e.plane.listErr = ErrUnavailable
					}
					close(stopped)
				}
				return 0
			})
			e.write("personal/notes.md", "the first half\n")
			select {
			case <-stopped:
			case <-time.After(20 * time.Second):
				t.Fatal("no look found the half")
			}
			waitFor(t, "a look that cannot follow", func() bool {
				return r.count(func() int {
					if n := len(r.errs); n > 0 && r.errs[n-1] != nil {
						return 1
					}
					return 0
				}) == 1
			})
			// No glance watches now.
			e.write("personal/notes.md", "the first half\nand the second\n")
			e.write("personal/notes.md", "the first half\n")
			time.Sleep(2 * testTiming.quiet)
			lists := r.count(func() int {
				if state == "busy" {
					unlock()
				} else {
					e.plane.listErr = nil
				}
				return r.lists
			})
			waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
			if at := r.count(func() int { return r.publishedAt[0] }); at < lists+2 {
				t.Fatalf("published at the %d-th look after the Worker could follow again; not before the second", at-lists)
			}
			if got := r.sentFiles(t, 0); got["notes.md"] != "the first half\n" {
				t.Fatalf("published %v", got)
			}
		})
	}
}

// M3-C(a): a glance that sees a change touched does not forget it when
// its file still holds what the look found and has the modification time
// it had: its mode alone changed (which is no part of a revision). It
// forgets it when that time is another (whatever the time is by the next
// look: Codex R9-M3 in round 12), when the file holds something else,
// cannot be read, was there when it was gone, or when what could not be
// looked at may be it.
func TestATouchedChangeKeepsItsAgeWhenItsFileHoldsTheSame(t *testing.T) {
	t.Parallel()
	e, c := d2(t)
	e.write("personal/a.md", "a1\n")
	if err := os.Remove(e.path("personal/b.md")); err != nil {
		t.Fatal(err)
	}
	e.mustOnce()
	s, scope := e.syncer, e.personal.ID
	first := c.at
	kept := func(p string) bool { return s.ages[scope][p].since.Equal(first) }
	c.pass(time.Second)
	touch := func(p string) { s.sawChange(s.glance(), p) }
	if err := os.Chmod(e.path("personal/a.md"), 0o600); err != nil {
		t.Fatal(err)
	}
	touch("a.md")
	touch("b.md")
	if !kept("a.md") || !kept("b.md") {
		t.Fatalf("the mode alone: %+v", s.ages[scope])
	}
	was, err := os.Stat(e.path("personal/a.md"))
	if err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Hour)
	for _, at := range []time.Time{later, was.ModTime()} {
		if err := os.Chtimes(e.path("personal/a.md"), at, at); err != nil {
			t.Fatal(err)
		}
		if at.Equal(later) {
			touch("a.md")
		}
	}
	if _, ok := s.ages[scope]["a.md"]; ok {
		t.Fatal("a file whose time a glance saw set kept its age")
	}
	e.mustOnce()
	if os.Geteuid() != 0 {
		if err := os.Chmod(e.path("personal/a.md"), 0); err != nil {
			t.Fatal(err)
		}
		touch("a.md")
		if _, ok := s.ages[scope]["a.md"]; ok {
			t.Fatal("a file that cannot be read kept its age")
		}
		if err := os.Chmod(e.path("personal/a.md"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	e.write("personal/b.md", "b0\n")
	touch("b.md")
	if _, ok := s.ages[scope]["b.md"]; ok {
		t.Fatal("a removal kept its age though the file is there")
	}
	e.mustOnce()
	e.write("personal/a.md", "a2\n")
	touch("a.md")
	if _, ok := s.ages[scope]["a.md"]; ok {
		t.Fatal("a file that holds something else kept its age")
	}
	e.mustOnce()
	// A glance that stopped before it came to a.md says nothing of it:
	// the age stays, unread (the looks read it again).
	g := s.glance()
	delete(g.view.listed, ".")
	delete(g.view.entries, "a.md")
	delete(g.view.seen, "a.md")
	g.own[notPath+"more"] = ""
	age := s.ages[scope]["a.md"]
	s.sawChange(g, notPath+"more")
	if got, ok := s.ages[scope]["a.md"]; !ok || got != age {
		t.Fatalf("what a glance did not see: %+v", s.ages[scope])
	}
}

// Under Run: a file whose times, or whose mode, a process sets a few times
// is published. (A process that sets the modification time puts the
// publication off for as long as it goes on: ADR-037 C 4. The rules
// themselves, on a clock of the test: TestTheAgeOfAFileThatWasOnlyTouched,
// TestR11AttributesDoNotHoldASavedFileBack.)
func TestTouchingAFileDoesNotPutItOff(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"times", "mode"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
			r := e.run("", never, nil)
			r.settle(t)
			e.write("personal/notes.md", "v2\n")
			var steps atomic.Int64
			stop := activity(t, func() error {
				i := int(steps.Add(1))
				p := e.path("personal/notes.md")
				if how == "times" {
					at := time.Now().Add(time.Duration(i) * time.Hour)
					return os.Chtimes(p, at, at)
				}
				return os.Chmod(p, os.FileMode(0o600+(i%2)*0o044))
			})
			defer stop()
			// It is touched a few times, and then no more.
			waitFor(t, "the file touched a few times", func() bool { return steps.Load() >= 5 })
			stop()
			waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
			if n := stop(); n < 3 {
				t.Fatalf("only %d steps of activity", n)
			}
			if got := r.sentFiles(t, 0); got["notes.md"] != "v2\n" {
				t.Fatalf("published %v", got)
			}
		})
	}
}

// listSlack is how far a time the test source takes when it is asked
// for the listing may be from the start of the look Run made it at: the
// look takes the state directory and glances first, and the goroutines
// are scheduled as the system will. Bounds on list times allow it, on
// either side; TestTheProductsPace checks the arithmetic exactly.
const listSlack = 50 * time.Millisecond

// K3: what is left when a part has been sent is asked once more by the
// look that sent it. A rest that is ripe by then goes at once, on the
// revision the part became; it did wait a quiet time after that look and
// a whole look more. One that is not ripe yet is left to be confirmed at
// its time, as before; a look publishes twice at most; and nothing more
// is sent by a look whose part was not taken.
//
// The look that asks again is not the look after itself (ADR-034,
// decisions 2 and 8: the look before found the same): what it found
// first, or found written again, is not sent by it, however long the
// part took.
func TestWhatIsLeftWhenAPartIsSent(t *testing.T) {
	t.Parallel()
	// a.md is saved once and b.md before each of four looks a second
	// apart: at 4 s a.md has waited for the rest and goes alone; b.md is
	// b4 since the look at 3 s, and ripe at 5 s.
	begin := func(t *testing.T) (*env, *clock, time.Time) {
		e, c := d2(t)
		began := c.at
		e.write("personal/a.md", "a1\n")
		for i := range 4 {
			e.write("personal/b.md", fmt.Sprintf("b%d\n", i+1))
			e.mustOnce()
			c.pass(time.Second)
		}
		return e, c, began
	}
	t.Run("ripe when the part is sent: it goes in the same look", func(t *testing.T) {
		t.Parallel()
		e, c, _ := begin(t)
		other := e.peer()
		var heads []string
		e.plane.onPublish = func() {
			heads = append(heads, e.personal.Head.ID)
			c.pass(2 * time.Second)
		}
		e.mustOnce()
		if len(e.plane.published) != 2 {
			t.Fatalf("%d publications by the look that sent the part", len(e.plane.published))
		}
		first, second := e.plane.sentFiles(t, 0), e.plane.sentFiles(t, 1)
		if first["a.md"] != "a1\n" || first["b.md"] != "b0\n" || second["a.md"] != "a1\n" || second["b.md"] != "b4\n" {
			t.Fatalf("published %v, then %v", first, second)
		}
		// The rest is made on the revision the part became.
		if heads[1] == heads[0] || e.plane.published[1].parentID != heads[1] {
			t.Fatalf("the rest was sent on %s; the part on %s, and it became %s", e.plane.published[1].parentID, e.plane.published[0].parentID, heads[1])
		}
		// Nothing is left: no look is made to confirm anything.
		if e.syncer.unconfirmed {
			t.Fatalf("left to be confirmed at %s though all was sent", e.syncer.ripe)
		}
		other.mustOnce()
		other.wantFiles(map[string]string{"personal/a.md": "a1\n", "personal/b.md": "b4\n"})
	})
	t.Run("not ripe when the part is sent: it is left for its time", func(t *testing.T) {
		t.Parallel()
		e, c, began := begin(t)
		e.plane.onPublish = func() { c.pass(500 * time.Millisecond) }
		e.mustOnce()
		if len(e.plane.published) != 1 {
			t.Fatalf("%d publications", len(e.plane.published))
		}
		if want := began.Add(5 * time.Second); !e.syncer.unconfirmed || !e.syncer.ripe.Equal(want) {
			t.Fatalf("left to be confirmed %v at %s; want at %s", e.syncer.unconfirmed, e.syncer.ripe, want)
		}
	})
	// b.md is saved once more before the look at 4 s, which sends a.md
	// alone and takes 2 s for it: at 6 s what it found of b.md is as old
	// as a change must be, and no look before this one found it.
	for name, save := range map[string]string{
		"found first by the look that sent the part: not sent by it": "b5\n",
		"found written again by the look that sent the part":         "b4\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e, c, began := begin(t)
			e.writeAnew("personal/b.md", save)
			e.plane.onPublish = func() { c.pass(2 * time.Second) }
			e.mustOnce()
			if len(e.plane.published) != 1 {
				t.Fatalf("%d publications by the look that sent the part", len(e.plane.published))
			}
			if want := began.Add(6 * time.Second); !e.syncer.unconfirmed || !e.syncer.ripe.Equal(want) || want.After(c.at) {
				t.Fatalf("left to be confirmed %v at %s; want at %s, which is now (%s)", e.syncer.unconfirmed, e.syncer.ripe, want, c.at)
			}
			// The look after it found the same: it goes.
			e.plane.onPublish = nil
			e.mustOnce()
			if len(e.plane.published) != 2 || e.plane.sentFiles(t, 1)["b.md"] != save {
				t.Fatalf("%d publications after the look that follows", len(e.plane.published))
			}
		})
	}
	t.Run("a look publishes twice at most", func(t *testing.T) {
		t.Parallel()
		e, c, began := begin(t)
		// c.md is saved while the part is sent, which takes 4 s: the
		// look finds it at 8 s, when b.md may go alone. b.md takes 4 s
		// too: c.md is ripe at 10 s, before the look ends at 12 s, and
		// waits for the next look.
		e.plane.onPublish = func() {
			if len(e.plane.published) == 0 {
				e.write("personal/c.md", "c1\n")
			}
			c.pass(4 * time.Second)
		}
		e.mustOnce()
		if len(e.plane.published) != 2 {
			t.Fatalf("%d publications", len(e.plane.published))
		}
		if got := e.plane.sentFiles(t, 1); got["b.md"] != "b4\n" || got["c.md"] != "" {
			t.Fatalf("the second publication holds %v", got)
		}
		if want := began.Add(10 * time.Second); !e.syncer.unconfirmed || !e.syncer.ripe.Equal(want) || want.After(c.at) {
			t.Fatalf("left to be confirmed %v at %s; want at %s, which is past (now is %s)", e.syncer.unconfirmed, e.syncer.ripe, want, c.at)
		}
		e.plane.onPublish = nil
		e.mustOnce()
		if len(e.plane.published) != 3 || e.plane.sentFiles(t, 2)["c.md"] != "c1\n" {
			t.Fatalf("%d publications after the look that follows", len(e.plane.published))
		}
	})
	// The bound itself. Since a look does not send what it found first
	// (above), the case before this one no longer tells a look that asks
	// once more from one that asks for as long as something went: there
	// the third publication would have been of c.md, which that look
	// found. Here every change was found by an earlier look. p.md, written
	// in place, needs 6 s and goes alone at 8 s; a.md, removed at 5 s, may
	// go alone at 9 s; b.md, removed at 7.5 s, is ripe at 9.5 s. The look
	// at 8 s sends p.md, which takes 1 s, then a.md, which takes 1 s: at
	// 10 s b.md is ripe, and it waits for the next look.
	t.Run("a rest that ripens while the second publication is sent waits for the next look", func(t *testing.T) {
		t.Parallel()
		e, c := d2(t)
		e.syncer.unsureAge = 6 * time.Second
		e.write("personal/p.md", "p1\n")
		e.mustOnce()
		c.pass(5 * time.Second)
		e.remove("personal/a.md")
		e.mustOnce()
		c.pass(2500 * time.Millisecond)
		e.remove("personal/b.md")
		e.mustOnce()
		if len(e.plane.published) != 0 {
			t.Fatalf("%d publications before any change may go alone", len(e.plane.published))
		}
		c.pass(500 * time.Millisecond)
		e.plane.onPublish = func() { c.pass(time.Second) }
		e.mustOnce()
		if len(e.plane.published) != 2 {
			t.Fatalf("%d publications by one look", len(e.plane.published))
		}
		first, second := e.plane.sentFiles(t, 0), e.plane.sentFiles(t, 1)
		if first["p.md"] != "p1\n" || first["a.md"] != "a0\n" || second["a.md"] != "" || second["b.md"] != "b0\n" {
			t.Fatalf("published %v, then %v", first, second)
		}
		if !e.syncer.unconfirmed || e.syncer.ripe.After(c.at) {
			t.Fatalf("left to be confirmed %v at %s; want at a time that is past (now is %s)", e.syncer.unconfirmed, e.syncer.ripe, c.at)
		}
		e.plane.onPublish = nil
		e.mustOnce()
		if got := e.plane.sentFiles(t, 2); len(e.plane.published) != 3 || got["b.md"] != "" || got["p.md"] != "p1\n" {
			t.Fatalf("%d publications after the look that follows; the last holds %v", len(e.plane.published), got)
		}
	})
	t.Run("a part that was not taken: nothing more is sent by that look", func(t *testing.T) {
		t.Parallel()
		e, c, _ := begin(t)
		e.plane.publishErr = errors.New("the gateway cannot be reached")
		e.plane.onAttempt = func() { c.pass(2 * time.Second) }
		_ = e.once()
		if e.plane.attempts != 1 || len(e.plane.published) != 0 {
			t.Fatalf("%d attempts, %d publications", e.plane.attempts, len(e.plane.published))
		}
	})
}

// N15: a publication that failed is not sent again before its time
// because, for a moment, nothing at all may be sent: the memory goes
// only at its time or when something else may be sent.
func TestAFailedPublicationOutlivesAMomentOfNothing(t *testing.T) {
	t.Parallel()
	e, c := d2(t)
	e.syncer.retryAfter = 8 * time.Second
	e.write("personal/a.md", "a1\n")
	e.mustOnce() // 0 s: a.md is found
	c.pass(2 * time.Second)
	e.plane.publishErr = errors.New("the gateway cannot be reached")
	failedAt := c.at
	e.mustOnce() // 2 s: a.md alone is the whole; sending it fails
	if e.plane.attempts != 1 {
		t.Fatalf("%d attempts", e.plane.attempts)
	}
	e.plane.publishErr = nil
	// 3 s: b.md changes; a.md is 3 s old, the rest is not ripe: nothing
	// may be sent. From 4 s a.md may go alone: the same as failed.
	for i := 1; c.at.Before(failedAt.Add(8 * time.Second)); i++ {
		c.pass(time.Second)
		if c.at.Equal(failedAt.Add(8 * time.Second)) {
			break
		}
		e.write("personal/b.md", fmt.Sprintf("b%d\n", i))
		e.mustOnce()
		if e.plane.attempts != 1 {
			t.Fatalf("sent again %s after it failed", c.at.Sub(failedAt))
		}
	}
	e.write("personal/b.md", "b-last\n")
	e.mustOnce()
	if e.plane.attempts != 2 || len(e.plane.published) != 1 {
		t.Fatalf("at the time: %d attempts, %d publications", e.plane.attempts, len(e.plane.published))
	}
	if got := e.plane.sentFiles(t, 0); got["a.md"] != "a1\n" || got["b.md"] != "b0\n" {
		t.Fatalf("published %v", got)
	}
}

// N14: while an application failure is remembered, whatever it was of,
// nothing is written in the scope (no file of the revision it follows
// either, which would put another memory in its place) and nothing is
// published there; after the time both are tried, and the change goes.
func TestOneApplicationFailureAtATime(t *testing.T) {
	t.Parallel()
	unplaced := func(e *env, p string) {
		t.Helper()
		e.remove("personal/" + p)
		l := e.ledger(e.personal)
		l.Unplaced = map[string]bool{p: true}
		if err := l.forged(filepath.Join(e.stateDir, ledgerDir, e.personal.ID)); err != nil {
			t.Fatal(err)
		}
	}
	for _, withHead := range []bool{true, false} {
		name := "a file of the revision alone"
		if withHead {
			name = "a newer head and a file of the revision"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e, c := d2(t)
			e.syncer.retryAfter = 8 * time.Second
			other := e.peer()
			other.mustOnce()
			// A change of the owner's, ripe at the look that fails.
			e.write("personal/a.md", "a1\n")
			e.mustOnce()
			c.pass(2 * time.Second)
			unplaced(e, "b.md")
			tries := map[string]int{}
			broken := true
			e.syncer.fault = func(step, path string) error {
				if broken && step == "commit" {
					tries[path]++
					return fmt.Errorf("git: %w", context.DeadlineExceeded)
				}
				return nil
			}
			if withHead {
				other.write("personal/x.md", "x\n")
				other.looks(2)
			}
			began := c.at
			e.mustOnce()
			// The head, when there is one, writes b.md too, first.
			want := map[string]int{"b.md": 1}
			if !maps.Equal(tries, want) {
				t.Fatalf("tried %v", tries)
			}
			if e.plane.attempts != 0 {
				t.Fatalf("%d attempts to publish in the look that failed", e.plane.attempts)
			}
			for range 7 {
				c.pass(time.Second)
				e.write("shared/elsewhere.md", "x\n")
				e.mustOnce()
				if !maps.Equal(tries, want) {
					t.Fatalf("tried %v before the time", tries)
				}
				if got := e.last(e.personal); !got.Failed || got.Reason != "apply.failed" {
					t.Fatalf("the report while it waits: %+v", got)
				}
				if n := len(e.plane.published); n != 0 {
					t.Fatalf("%d publications while an application failure is remembered", n)
				}
			}
			broken = false
			c.at = began.Add(8 * time.Second)
			e.mustOnce()
			c.pass(2 * time.Second)
			e.mustOnce()
			if len(e.plane.published) != 1 {
				t.Fatalf("%d publications after the time", len(e.plane.published))
			}
			got := e.plane.sentFiles(t, 0)
			if got["a.md"] != "a1\n" || got["b.md"] != "b0\n" || (withHead && got["x.md"] != "x\n") {
				t.Fatalf("published %v", got)
			}
			if raw, err := os.ReadFile(e.path("personal/b.md")); err != nil || string(raw) != "b0\n" {
				t.Fatalf("b.md: %q, %v", raw, err)
			}
		})
	}
}

// N12: the time at which a ripe change may go alone is kept to, however
// a look just before it and saves of another file go: the look at it
// (or a quiet time after a look that ended just before it) publishes it,
// not one deferMost quiet times later.
func TestTheTimeToGoAloneIsKept(t *testing.T) {
	t.Parallel()
	e, c := d2(t)
	tm := defaultTiming
	e.write("personal/a.md", "a1\n")
	found := c.at
	e.mustOnce()
	// A look 0.9 s before a.md may go alone; b.md is new there.
	c.at = found.Add(3100 * time.Millisecond)
	e.write("personal/b.md", "b1\n")
	e.mustOnce()
	if len(e.plane.published) != 0 {
		t.Fatal("published before the time")
	}
	last := c.at.Add(50 * time.Millisecond)
	// b.md keeps being saved: a glance found it changed just now.
	changedAt := last.Add(1900 * time.Millisecond)
	at := tm.confirmAt(e.syncer.ripe, e.syncer.alone, last, changedAt)
	if want := later(found.Add(4*time.Second), last.Add(tm.quiet)); !at.Equal(want) {
		t.Fatalf("the confirming look %s after a.md was found, want %s", at.Sub(found), want.Sub(found))
	}
	c.at = at
	e.write("personal/b.md", "b2\n")
	e.mustOnce()
	if len(e.plane.published) != 1 {
		t.Fatalf("%d publications at the time", len(e.plane.published))
	}
	if got := e.plane.sentFiles(t, 0); got["a.md"] != "a1\n" || got["b.md"] != "b0\n" {
		t.Fatalf("published %v", got)
	}
}

// N13: what a glance saw that cannot be what the look found (another
// size, nothing, something that is no ordinary file) begins the age
// again, whatever the file holds by the time it is read; a file that
// changes while it is read does too.
func TestWhatAGlanceSawIsNotReadAgain(t *testing.T) {
	t.Parallel()
	aged := func(e *env, when string) { // else there is nothing that a glance could end, or keep
		e.t.Helper()
		if _, ok := e.syncer.ages[e.personal.ID]["a.md"]; !ok {
			e.t.Fatalf("the test cannot go on: %s no look had begun the age of a.md; %+v; conflicts %v", when, e.last(e.personal), e.ledger(e.personal).Conflicts)
		}
	}
	t.Run("another size, then the first part again", func(t *testing.T) {
		e, _ := d2(t)
		e.write("personal/a.md", "the first part")
		e.mustOnce()
		aged(e, "after the first save")
		e.write("personal/a.md", "the first part and more")
		seen := e.syncer.glance()
		e.write("personal/a.md", "the first part")
		reads := 0
		e.syncer.fault = func(step, _ string) error {
			if step == "hold" {
				reads++
			}
			return nil
		}
		e.syncer.sawChange(seen, "a.md")
		if _, ok := e.syncer.ages[e.personal.ID]["a.md"]; ok {
			t.Fatal("the age was kept though the glance saw another size")
		}
		if reads != 0 {
			t.Fatalf("read %d times though the glance said enough", reads)
		}
	})
	t.Run("changed while it is read", func(t *testing.T) {
		e, _ := d2(t)
		e.write("personal/a.md", "the first part")
		e.mustOnce()
		aged(e, "after the first save")
		if err := os.Chmod(e.path("personal/a.md"), 0o600); err != nil {
			t.Fatal(err)
		}
		seen := e.syncer.glance()
		at, reads := time.Now(), 0
		e.syncer.fault = func(step, path string) error {
			if step == "hold" {
				reads++
				at = at.Add(time.Hour)
				if err := os.Chtimes(e.path("personal/a.md"), at, at); err != nil {
					t.Errorf("the file could not be changed while it is read: %v", err)
				}
			}
			return nil
		}
		e.syncer.sawChange(seen, "a.md")
		if reads == 0 {
			t.Error("the file was not read")
		}
		if _, ok := e.syncer.ages[e.personal.ID]["a.md"]; ok {
			t.Fatal("the age was kept though the file changed while it was read")
		}
		// Without the change while it is read, the mode alone: kept.
		e.syncer.fault = nil
		e.mustOnce()
		aged(e, "after it was changed while it was read")
		if err := os.Chmod(e.path("personal/a.md"), 0o644); err != nil {
			t.Fatal(err)
		}
		e.syncer.sawChange(e.syncer.glance(), "a.md")
		if _, ok := e.syncer.ages[e.personal.ID]["a.md"]; !ok {
			t.Fatal("the age was not kept though only the mode changed")
		}
	})
}

// caseBlind says whether the file system of dir takes two names one case
// apart for one.
func caseBlind(t *testing.T) bool {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "X"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := os.Lstat(filepath.Join(dir, "x"))
	return err == nil
}

// names returns the names of the files under dir, as the directory
// spells them, but for what the Worker took away (tookAway).
func names(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if rel, _ := filepath.Rel(dir, p); !d.IsDir() && !strings.HasPrefix(d.Name(), ".") && !tookAway(rel) {
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(out)
	return out
}

// N11 and N19: a ripe change goes alone at its time beside renames by
// case that are not ripe yet, one after another, while another file keeps
// being saved; the revision it makes does not strand the renames (the
// application keeps a file renamed here by case as the rename it is), and
// they go once they are ripe. Both PCs end with the new names, also after
// the Worker starts again.
func TestARenameByCaseIsNotLeftBehind(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"a.md": "a0\n", "b.md": "b0\n", "Foo.md": "foo\n", "Bar.md": "bar\n"})
	e.looks(2)
	c := e.clocked(2 * time.Second)
	other := e.peer()
	other.mustOnce()
	rename := func(from, to string) {
		t.Helper()
		if err := os.Rename(e.path("personal/"+from), e.path("personal/"+to)); err != nil {
			t.Fatal(err)
		}
	}
	e.write("personal/a.md", "a1\n")
	found := c.at
	last := ""
	for i := 0; i <= 10; i++ {
		switch i {
		case 4:
			rename("Foo.md", "foo.md")
		case 5:
			rename("Bar.md", "bar.md")
		}
		last = fmt.Sprintf("b%d\n", i+1)
		e.write("personal/b.md", last)
		e.mustOnce()
		if i == 4 {
			// a.md at its time: 4 s after it was found.
			if n := len(e.plane.published); n != 1 || c.at.Sub(found) != 4*time.Second {
				t.Fatalf("%d publications %s after a.md was found", n, c.at.Sub(found))
			}
			if got := e.plane.sentFiles(t, 0); !maps.Equal(got, map[string]string{"a.md": "a1\n", "b.md": "b0\n", "Foo.md": "foo\n", "Bar.md": "bar\n"}) {
				t.Fatalf("published %v", got)
			}
		}
		c.pass(time.Second)
	}
	n := len(e.plane.published)
	if got := e.plane.sentFiles(t, n-1); !maps.Equal(got, map[string]string{"a.md": "a1\n", "b.md": "b0\n", "foo.md": "foo\n", "bar.md": "bar\n"}) {
		t.Fatalf("publication %d: %v", n, got)
	}
	// The Worker starts again; b.md, done now, goes.
	e.syncer = e.newSyncer()
	c = e.clocked(2 * time.Second)
	e.mustOnce()
	c.pass(2 * time.Second)
	e.mustOnce()
	if got := e.plane.sentFiles(t, len(e.plane.published)-1); got["b.md"] != last {
		t.Fatalf("after the start: %v", got)
	}
	other.looks(2)
	want := []string{"a.md", "b.md", "bar.md", "foo.md"}
	for _, pc := range []*env{e, other} {
		if got := names(t, pc.path("personal")); !slices.Equal(got, want) {
			t.Fatalf("the names: %v", got)
		}
		l := pc.ledger(pc.personal)
		if !slices.Equal(slices.Sorted(maps.Keys(l.Files)), want) || len(l.Unplaced) != 0 {
			t.Fatalf("the ledger: files %v, not placed %v", slices.Sorted(maps.Keys(l.Files)), l.Unplaced)
		}
	}
	if raw, err := os.ReadFile(other.path("personal/b.md")); err != nil || string(raw) != last {
		t.Fatalf("the other PC: %q, %v", raw, err)
	}
}

// N11, without a part: a revision of another PC that leaves a file as it
// is, applied while that file is renamed here by case, does not take the
// file for one never put here; the rename is published after it.
func TestARenameByCaseOutlivesARevisionOfAnotherPC(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"a.md": "a0\n", "Foo.md": "foo\n"})
	e.looks(2)
	c := e.clocked(2 * time.Second)
	other := e.peer()
	other.mustOnce()
	other.write("personal/a.md", "a1\n")
	other.looks(2)
	if err := os.Rename(e.path("personal/Foo.md"), e.path("personal/foo.md")); err != nil {
		t.Fatal(err)
	}
	e.mustOnce() // applies a.md of the other PC, finds the rename
	c.pass(2 * time.Second)
	e.mustOnce()
	if n := len(e.plane.published); n != 1 {
		l := e.ledger(e.personal)
		t.Fatalf("%d publications; files %v, not placed %v", n, slices.Sorted(maps.Keys(l.Files)), l.Unplaced)
	}
	if got := e.plane.sentFiles(t, 0); !maps.Equal(got, map[string]string{"a.md": "a1\n", "foo.md": "foo\n"}) {
		t.Fatalf("published %v", got)
	}
	other.looks(2)
	want := []string{"a.md", "foo.md"}
	for _, pc := range []*env{e, other} {
		if got := names(t, pc.path("personal")); !slices.Equal(got, want) {
			t.Fatalf("the names: %v", got)
		}
		l := pc.ledger(pc.personal)
		if !slices.Equal(slices.Sorted(maps.Keys(l.Files)), want) || len(l.Unplaced) != 0 {
			t.Fatalf("the ledger: files %v, not placed %v", slices.Sorted(maps.Keys(l.Files)), l.Unplaced)
		}
	}
}

// N18: a file whose spelling cannot be known (its directory cannot be
// listed when the application asks) is not taken for a file renamed here.
// A revision of another PC applied then, that leaves it as it was, says
// nothing of it (round 14; until then it was taken for one not put in
// place, and written again after its owner had removed it): when the
// directory can be listed again and the file is not there, its removal is
// published. (Through
// os.Root a file in a directory that cannot be listed cannot be read
// either: the directory is made so between the read and the listing.)
func TestAFileWhoseSpellingIsNotKnownIsNoRename(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every directory can be listed")
	}
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"a.md": "a0\n", "dir/x.md": "x\n"})
	e.looks(2)
	other := e.peer()
	other.mustOnce()
	dir := e.path("personal/dir")
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	e.syncer.fault = func(step, path string) error {
		if step == "spell" && path == "dir/x.md" {
			return os.Chmod(dir, 0o311)
		}
		return nil
	}
	other.write("personal/a.md", "a1\n")
	other.looks(2)
	e.mustOnce()
	e.syncer.fault = nil
	if raw, err := os.ReadFile(e.path("personal/a.md")); err != nil || string(raw) != "a1\n" {
		t.Fatalf("a.md: %q, %v", raw, err)
	}
	if l := e.ledger(e.personal); len(l.Unplaced) != 0 {
		t.Fatalf("not placed: %v", l.Unplaced)
	}
	sent := len(e.plane.published)
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	e.remove("personal/dir/x.md")
	e.looks(3)
	if n := len(e.plane.published); n != sent+1 {
		t.Fatalf("%d publications, want one more than %d", n, sent)
	}
	if got := e.plane.sentFiles(t, sent); !maps.Equal(got, map[string]string{"a.md": "a1\n"}) {
		t.Fatalf("published %v", got)
	}
}

// N20: a glance that sees a change undone restarts its age, though the
// glance before saw the same: a look found it in between. Through Run: a
// file made during a look and gone before the glance after it, then made
// again with the same content during the look that would confirm it, is
// not published by that look; and so for a removal undone and done again.
func TestAChangeUndoneBetweenGlancesIsFoundAnew(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name            string
		removal, locked bool
		// fileForDir: the new file is d/new.md, and between the looks d
		// is a file, which the glance after the first look sees.
		fileForDir bool
	}{
		{"a new file", false, false, false},
		{"a removal", true, false, false},
		// N31: a directory the glance cannot list is no reason not to
		// know what is in one it listed.
		{"a new file beside a directory that cannot be listed", false, true, false},
		{"a removal beside a directory that cannot be listed", true, true, false},
		// N36: a file where a directory on the way was is no directory
		// that may hold the new file.
		{"a new file whose directory was a file meanwhile", false, false, true},
	} {
		removal := c.removal
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.publish(e.personal, map[string]string{"x.md": "x\n"})
			if c.locked {
				if os.Geteuid() == 0 {
					t.Skip("as root every directory can be listed")
				}
				e.looks(2)
				locked := e.path("personal/locked")
				e.write("personal/locked/y.md", "y\n")
				if err := os.Chmod(locked, 0); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
				if g := e.syncer.glance(); g.view.listed["locked"] || !g.view.listed["."] {
					t.Fatalf("listed: %v", g.view.listed)
				}
			}
			// Looks at the interval: the glances find nothing to look for.
			r := e.run("absent", time.Second, nil)
			rel := "x.md"
			if !removal {
				rel = "new.md"
			}
			if c.fileForDir {
				rel = "d/new.md"
			}
			p := e.path("personal/" + rel)
			d := e.path("personal/d")
			var errs []error
			do := func() {
				switch {
				case removal:
					errs = append(errs, os.Remove(p))
				case c.fileForDir:
					if err := os.Remove(d); err != nil && !errors.Is(err, fs.ErrNotExist) {
						errs = append(errs, err)
						return
					}
					errs = append(errs, errors.Join(os.Mkdir(d, 0o755), os.WriteFile(p, []byte("the first part"), 0o644)))
				default:
					errs = append(errs, os.WriteFile(p, []byte("the first part"), 0o644))
				}
			}
			undo := func() {
				switch {
				case removal:
					errs = append(errs, os.WriteFile(p, []byte("x\n"), 0o644))
				case c.fileForDir:
					errs = append(errs, errors.Join(os.RemoveAll(d), os.WriteFile(d, []byte("a file\n"), 0o644)))
				default:
					errs = append(errs, os.Remove(p))
				}
			}
			// The glances of the test see the directory as it is now:
			// neither the change nor its undoing, as one that comes too
			// soon or too late for either would.
			r.count(func() int { r.blind = true; return 0 })
			waitFor(t, "a glance", func() bool { return r.count(func() int { return btoi(r.frozen != nil) }) == 1 })
			step, again, established := 0, 0, false
			looks := 0
			if removal && c.locked {
				// What is gone in the first two looks of a Worker may be in that directory, and is
				// asked about (TestReport25WhatElseMayComeBetween, the prices): no change to find.
				looks = 2
			}
			r.count(func() int {
				r.onList = func() {
					switch step {
					case 0:
						if looks--; looks >= 0 {
							return
						}
						step = 1
						if c.fileForDir {
							// The glances see d as a file (as they would
							// between the first look and the next), and
							// the looks never do.
							if err := os.WriteFile(d, []byte("a file\n"), 0o644); err != nil {
								errs = append(errs, err)
							}
							g := e.syncer.glance()
							if o, is := g.view.at("d"); is != something || !o.regular {
								errs = append(errs, fmt.Errorf("the glance saw d as %+v, %d", o, is))
							}
							r.frozen = &g
						}
						do()
					case 2:
						step, again = 3, r.lists
						do()
					}
				}
				r.onLooked = func(int) {
					if step == 1 {
						// Run's goroutine, between the look and its glance.
						_, established = r.syncer.ages[e.personal.ID][rel]
						step = 2
						undo()
					}
				}
				return 0
			})
			waitFor(t, "the change made again", func() bool { return r.count(func() int { return step }) == 3 })
			waitFor(t, "the look that found it made again", func() bool { return r.looked() >= again })
			r.count(func() int {
				if !established {
					t.Errorf("the first look did not find %s changed", rel)
				}
				if err := errors.Join(errs...); err != nil || len(errs) != 3 {
					t.Errorf("the changes: %v", errs)
				}
				if err := r.errs[again-1]; err != nil {
					t.Errorf("look %d: %v", again, err)
				}
				if len(r.publishedAt) > 0 && r.publishedAt[0] <= again {
					t.Errorf("published by look %d, the one that found it made again (%d) or before", r.publishedAt[0], again)
				}
				return 0
			})
			if t.Failed() {
				t.FailNow()
			}
			// Glances that see the directory: it goes once it is ripe.
			r.count(func() int { r.blind, r.frozen = false, nil; return 0 })
			waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
			if at := r.count(func() int { return r.publishedAt[0] }); at <= again {
				t.Fatalf("published by look %d, the one that found it made again (%d) or before", at, again)
			}
			got := r.sentFiles(t, 0)
			if _, there := got["x.md"]; removal == there || (!removal && got[rel] != "the first part") {
				t.Fatalf("published %v", got)
			}
		})
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// N21: in the shared scope too, nothing is written while an application
// failure is remembered: not the file of the revision it follows that
// went missing either. The failure is reported at every look meanwhile,
// and the head is applied once its time has come and the fault is gone.
func TestNothingIsWrittenInTheSharedScopeWhileAFailureIsRemembered(t *testing.T) {
	t.Parallel()
	e, c := d2(t)
	e.syncer.retryAfter = 8 * time.Second
	e.plane.publish(e.shared, map[string]string{"x.md": "x0\n"})
	e.mustOnce()
	e.remove("shared/x.md")
	e.plane.publish(e.shared, map[string]string{"x.md": "x1\n"})
	tries, broken := 0, true
	e.syncer.fault = func(step, path string) error {
		if path == "x.md" && (step == "stage" || step == "commit") {
			tries++
			if broken {
				return os.ErrPermission
			}
		}
		return nil
	}
	began := c.at
	e.mustOnce()
	if tries != 1 {
		t.Fatalf("%d writes in the look that failed", tries)
	}
	for i := range 7 {
		c.pass(time.Second)
		e.write("personal/a.md", fmt.Sprintf("a%d\n", i+1))
		e.mustOnce()
		if tries != 1 {
			t.Fatalf("%d writes before the time", tries)
		}
		if got := e.last(e.shared); !got.Failed || got.Reason != "apply.failed" || got.FailedRevisionID != e.shared.Head.ID {
			t.Fatalf("the report of the shared scope while it waits: %+v", got)
		}
	}
	broken = false
	c.at = began.Add(8 * time.Second)
	e.mustOnce()
	if raw, err := os.ReadFile(e.path("shared/x.md")); err != nil || string(raw) != "x1\n" {
		t.Fatalf("shared/x.md: %q, %v", raw, err)
	}
	if got := e.last(e.shared); got.Failed || got.AppliedRevisionID != e.shared.Head.ID {
		t.Fatalf("the report once applied: %+v", got)
	}
}

// A file the Worker never put in place stays so though a later revision
// leaves it as it is: the owner's held foo.md is here, a revision brings
// Foo.md (not placed: this file system finds foo.md under that name); a
// later revision that leaves Foo.md as it is does not take foo.md for
// Foo.md renamed here, and no revision without Foo.md is published.
func TestAFileNeverPlacedIsNoRenameHere(t *testing.T) {
	t.Parallel()
	if !caseBlind(t) {
		t.Skip("the file system of the test takes names one case apart for two: the case it is about does not arise")
	}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/foo.md", "mine\n")
	e.looks(2)
	e.plane.publish(e.personal, map[string]string{"Foo.md": "theirs\n"})
	e.looks(2)
	if l := e.ledger(e.personal); !l.Unplaced["Foo.md"] {
		t.Fatalf("not placed: %v", l.Unplaced)
	}
	e.plane.publish(e.personal, map[string]string{"Foo.md": "theirs\n", "x.md": "x\n"})
	e.looks(3)
	if n := len(e.plane.published); n != 0 {
		t.Fatalf("%d publications: %v", n, e.plane.sentFiles(t, 0))
	}
	if l := e.ledger(e.personal); !l.Unplaced["Foo.md"] || l.Files["Foo.md"] == "" {
		t.Fatalf("files %v, not placed %v", slices.Sorted(maps.Keys(l.Files)), l.Unplaced)
	}
	if raw, err := os.ReadFile(e.path("personal/foo.md")); err != nil || string(raw) != "mine\n" {
		t.Fatalf("the owner's file: %q, %v", raw, err)
	}
}

// N24: a file with the setuid, setgid or sticky bit is an ordinary file
// to the glance as to the look: it ripens and goes, its bytes as they are.
func TestAFileWithSpecialModeBitsIsPublished(t *testing.T) {
	t.Parallel()
	for _, bit := range []fs.FileMode{fs.ModeSetgid, fs.ModeSticky, fs.ModeSetuid} {
		t.Run(bit.String(), func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.publish(e.personal, map[string]string{"x.md": "x\n"})
			r := e.run("absent", time.Second, nil)
			p := e.path("personal/s.md")
			if err := os.WriteFile(p, []byte("special\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(p, 0o644|bit); err != nil {
				t.Skipf("the system does not let this user set %v: %v", bit, err)
			}
			if info, err := os.Lstat(p); err != nil || info.Mode()&bit == 0 || !info.Mode().IsRegular() {
				t.Skipf("the system did not keep %v: %v, %v", bit, info, err)
			}
			waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
			if got := r.sentFiles(t, 0); got["s.md"] != "special\n" || got["x.md"] != "x\n" {
				t.Fatalf("published %v", got)
			}
		})
	}
}

// N25: a glance that did not see the whole scope does not take a path it
// did not see for one that is gone. (A) The sync directory can be passed
// through but not listed: the looks reach personal/ by its path, the
// glance cannot open the directory. (B) The glance stops at its limit of
// entries, empty directories counted, before the file; the look counts
// files. Either way the file goes.
func TestWhatAGlanceDidNotSeeIsNotGone(t *testing.T) {
	t.Parallel()
	t.Run("a sync directory that cannot be listed", func(t *testing.T) {
		t.Parallel()
		if os.Geteuid() == 0 {
			t.Skip("as root every directory can be listed")
		}
		e := newEnv(t)
		e.plane.publish(e.personal, map[string]string{"x.md": "x\n"})
		r := e.run("absent", time.Second, nil)
		t.Cleanup(func() { _ = os.Chmod(e.syncDir, 0o755) })
		if err := os.Chmod(e.syncDir, 0o311); err != nil {
			t.Fatal(err)
		}
		if f, err := os.Open(e.syncDir); err == nil {
			f.Close()
			t.Skip("the sync directory can still be opened")
		}
		e.write("personal/a.md", "a1\n")
		waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
		if got := r.sentFiles(t, 0); got["a.md"] != "a1\n" {
			t.Fatalf("published %v", got)
		}
	})
	t.Run("more entries than a glance looks at", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t)
		e.plane.publish(e.personal, map[string]string{"x.md": "x\n"})
		e.looks(2)
		// The limit of a glance, made small (it is maxScanned).
		const limit = 50
		for i := range limit + 1 {
			if err := os.Mkdir(e.path(fmt.Sprintf("personal/d%05d", i)), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		// The glance stops in the directories, before z.md comes.
		e.syncer.glanceLimit = limit
		if g := e.syncer.glance(); g.view.listed["."] {
			t.Fatal("the glance listed the whole directory")
		}
		r := e.run("absent", time.Second, func(s *served) { s.glanceLimit = limit })
		e.write("personal/z.md", "z\n")
		waitFor(t, "the publication", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
		if got := r.sentFiles(t, 0); got["z.md"] != "z\n" {
			t.Fatalf("published %v", got)
		}
	})
}

// N26: at a revision of as many files as one may hold, a.md changed once
// goes alone at its time though a new file, ripe beside it, would make one
// file too many without a removal, and the removals keep changing (r1.md
// and r2.md are removed by turns, the other put back). new.md goes once a
// removal ripens with it.
func TestAModificationIsNotHeldForAnAdditionThatDoesNotFit(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("a revision of as many files as one may hold takes a minute to make")
	}
	e := newEnv(t)
	files := map[string]string{"a.md": "a0\n", "r1.md": "r1\n", "r2.md": "r2\n"}
	for i := 0; len(files) < configspec.MaxFiles; i++ {
		files[fmt.Sprintf("f/%04d.md", i)] = "f\n"
	}
	e.plane.publish(e.personal, files)
	e.looks(2)
	c := e.clocked(2 * time.Second)
	e.write("personal/a.md", "a1\n")
	e.write("personal/new.md", "new\n")
	e.remove("personal/r1.md")
	found := c.at
	e.mustOnce()
	gone := "r1.md"
	for i := 0; len(e.plane.published) == 0; i++ {
		if i == 12 {
			t.Fatal("a.md was not published while the removals kept changing")
		}
		c.pass(time.Second)
		back := gone
		gone = map[string]string{"r1.md": "r2.md", "r2.md": "r1.md"}[gone]
		e.write("personal/"+back, files[back])
		e.remove("personal/" + gone)
		e.mustOnce()
	}
	if at := c.at.Sub(found); at != 4*time.Second {
		t.Fatalf("a.md went %s after it was found, not at its time (4s)", at)
	}
	got := e.plane.sentFiles(t, 0)
	if len(got) != configspec.MaxFiles || got["a.md"] != "a1\n" || got["r1.md"] != "r1\n" || got["r2.md"] != "r2\n" {
		t.Fatalf("published %d files, a.md %q, r1.md %q, r2.md %q, new.md %q", len(got), got["a.md"], got["r1.md"], got["r2.md"], got["new.md"])
	}
	if _, there := got["new.md"]; there {
		t.Fatal("new.md went beside both removals' files")
	}
	// The removal stays: new.md goes with it once it is ripe.
	for range 3 {
		c.pass(time.Second)
		e.mustOnce()
	}
	if n := len(e.plane.published); n != 2 {
		t.Fatalf("%d publications", n)
	}
	got = e.plane.sentFiles(t, 1)
	if _, there := got[gone]; there || got["new.md"] != "new\n" || len(got) != configspec.MaxFiles {
		t.Fatalf("published %d files, %s there %v, new.md %q", len(got), gone, there, got["new.md"])
	}
}

// N26 (Codex's reproduction): at a revision of one file less than one may
// hold, two new files ripe beside removals that keep changing (r1.md and
// r2.md removed by turns): a.md, which fits, goes at its time; new.md,
// which would make one file too many, waits, and goes once a removal
// ripens with it.
func TestOfTwoAdditionsTheOneThatFitsGoes(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("a revision of as many files as one may hold takes a minute to make")
	}
	e := newEnv(t)
	files := map[string]string{"r1.md": "r1\n", "r2.md": "r2\n"}
	for i := 0; len(files) < configspec.MaxFiles-1; i++ {
		files[fmt.Sprintf("f/%04d.md", i)] = "f\n"
	}
	e.plane.publish(e.personal, files)
	e.looks(2)
	c := e.clocked(2 * time.Second)
	e.write("personal/a.md", "a\n")
	e.write("personal/new.md", "new\n")
	e.remove("personal/r1.md")
	found := c.at
	e.mustOnce()
	gone := "r1.md"
	alternate := func() {
		c.pass(time.Second)
		back := gone
		gone = map[string]string{"r1.md": "r2.md", "r2.md": "r1.md"}[gone]
		e.write("personal/"+back, files[back])
		e.remove("personal/" + gone)
		e.mustOnce()
	}
	for i := 0; len(e.plane.published) == 0; i++ {
		if i == 12 {
			t.Fatal("a.md was not published while the removals kept changing")
		}
		alternate()
	}
	if at := c.at.Sub(found); at != 4*time.Second {
		t.Fatalf("a.md went %s after it was found, not at its time (4s)", at)
	}
	got := e.plane.sentFiles(t, 0)
	if _, there := got["new.md"]; there || len(got) != configspec.MaxFiles || got["a.md"] != "a\n" || got["r1.md"] != "r1\n" || got["r2.md"] != "r2\n" {
		t.Fatalf("published %d files, a.md %q, new.md there %v, r1.md %q, r2.md %q", len(got), got["a.md"], there, got["r1.md"], got["r2.md"])
	}
	// While the removals keep changing, new.md does not fit.
	for range 6 {
		alternate()
	}
	if n := len(e.plane.published); n != 1 {
		t.Fatalf("%d publications while no removal ripened", n)
	}
	// The removal stays: new.md goes with it once it is ripe.
	for range 3 {
		c.pass(time.Second)
		e.mustOnce()
	}
	if n := len(e.plane.published); n != 2 {
		t.Fatalf("%d publications", n)
	}
	got = e.plane.sentFiles(t, 1)
	if _, there := got[gone]; there || got["new.md"] != "new\n" || len(got) != configspec.MaxFiles {
		t.Fatalf("published %d files, %s there %v, new.md %q", len(got), gone, there, got["new.md"])
	}
}

// N27: a publication that meets a head that moved on (another PC published
// another file between the heads and the publication) is tried again at
// once, not at the interval, on the head as it is then: that look applies
// the other PC's file and sends a.md as old as it was. A Control Plane
// that answers so again and again on the same revision is asked at once,
// then twice a quiet time on, then at the interval.
//
// The bounds are of the clock: each attempt begins soon after the one
// before ended, and the attempts in a row are over within the interval,
// the waits inside the looks included (that is what tells "tried again at
// once" from "tried again at the interval", also where a look would wait
// inside). So the test is not run beside the package's other tests (no
// t.Parallel here; its own cases run beside each other): beside the
// placement matrix under the race detector the looks themselves took three
// times as long, and the same bound failed on the machine's time, not on
// the Worker's waits. The bounds are as they were.
func TestAPublicationOnAMovedHeadIsTriedAgainSoon(t *testing.T) {
	const interval = 10 * time.Second
	soon := testTiming.quiet + time.Second
	t.Run("another PC published meanwhile", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t)
		e.plane.publish(e.personal, map[string]string{"x.md": "x\n", "b.md": "b0\n"})
		r := e.run("absent", interval, nil)
		r.count(func() int {
			e.plane.onPublish = func() {
				e.plane.onPublish = nil
				e.plane.publish(e.personal, map[string]string{"x.md": "x\n", "b.md": "b1\n"})
			}
			return 0
		})
		e.write("personal/a.md", "a1\n")
		waitFor(t, "the second attempt", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 2 })
		var first, second int
		var ended, began time.Time
		waitFor(t, "the look of the second attempt", func() bool {
			return r.count(func() int {
				first, second = r.publishedAt[0], r.publishedAt[1]
				if len(r.lookTimes) < second {
					return 0
				}
				ended, began = r.lookTimes[first-1], r.listTimes[second-1]
				return 1
			}) == 1
		})
		if second != first+1 {
			t.Fatalf("tried again by look %d after look %d", second, first)
		}
		if d := began.Sub(ended); d > soon {
			t.Fatalf("the look that tried again began %s after the one that met the moved head ended", d)
		}
		if got := r.sentFiles(t, 1); got["a.md"] != "a1\n" || got["b.md"] != "b1\n" {
			t.Fatalf("published %v", got)
		}
		if raw, err := os.ReadFile(e.path("personal/b.md")); err != nil || string(raw) != "b1\n" {
			t.Fatalf("b.md: %q, %v", raw, err)
		}
	})
	// Codex's schedule of round nine: the other PC publishes another file
	// during each of three attempts in a row. Every attempt is made on the
	// revision the one before met, so each is tried again soon, and a.md
	// goes by the fourth look in a row, within the interval: no glance
	// and no word of the Control Plane calls for them.
	t.Run("another PC published three times in a row", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t)
		e.plane.publish(e.personal, map[string]string{"x.md": "x\n"})
		r := e.run("absent", interval, nil)
		others := 0
		r.count(func() int {
			e.plane.onPublish = func() {
				if others++; others == 3 {
					e.plane.onPublish = nil
				}
				files := map[string]string{"x.md": "x\n"}
				for i := 1; i <= others; i++ {
					files[fmt.Sprintf("b%d.md", i)] = "b\n"
				}
				e.plane.publish(e.personal, files)
			}
			return 0
		})
		e.write("personal/a.md", "a1\n")
		waitFor(t, "the publication", func() bool { return r.count(func() int { return len(e.plane.published) }) >= 4 })
		var at []int
		var starts, ends []time.Time
		waitFor(t, "the look of the fourth attempt", func() bool {
			return r.count(func() int {
				at, starts, ends = slices.Clone(r.publishedAt), slices.Clone(r.listTimes), slices.Clone(r.lookTimes)
				return btoi(len(at) >= 4 && len(ends) >= at[3])
			}) == 1
		})
		if len(at) != 4 {
			t.Fatalf("attempts by looks %v", at)
		}
		for i := 1; i < 4; i++ {
			if at[i] != at[i-1]+1 {
				t.Fatalf("attempts by looks %v", at)
			}
			if d := starts[at[i]-1].Sub(ends[at[i-1]-1]); d > soon {
				t.Fatalf("attempt %d began %s after the one before ended", i+1, d)
			}
		}
		if d := ends[at[3]-1].Sub(starts[at[0]-1]); d >= interval {
			t.Fatalf("a.md went %s after the first attempt began", d)
		}
		// The fourth attempt: a.md on the third of the other PC's.
		got := r.sentFiles(t, 3)
		if got["a.md"] != "a1\n" || got["b3.md"] != "b\n" {
			t.Fatalf("published %v", got)
		}
	})
	// At the product's pace (a quiet time of 2 s, the interval of 4 s): the
	// other PC publishes another file eight times in a row, each between
	// this PC's listing and its publication. Each attempt is made on the
	// revision the one before met: the next look begins as soon as the
	// one before ended, and a.md goes by the ninth attempt, in nine looks
	// and no pause.
	t.Run("another PC published eight times in a row, at the product's pace", func(t *testing.T) {
		t.Parallel()
		const others = 8
		tm := testTiming
		tm.quiet = 2 * time.Second
		e := newEnv(t)
		e.plane.publish(e.personal, map[string]string{"x.md": "x\n"})
		r := e.run("absent", DefaultInterval, func(s *served) { s.tm = &tm })
		n := 0
		r.count(func() int {
			e.plane.onPublish = func() {
				if n++; n == others {
					e.plane.onPublish = nil
				}
				files := map[string]string{"x.md": "x\n"}
				for i := 1; i <= n; i++ {
					files[fmt.Sprintf("b%d.md", i)] = "b\n"
				}
				e.plane.publish(e.personal, files)
			}
			return 0
		})
		e.write("personal/a.md", "a1\n")
		wrote := time.Now()
		// How long a look takes is the machine's, not the schedule's: under
		// the whole package with -race one took up to 2.6 s here, against
		// about 0.4 s alone, and nine of them in a row did not fit in one
		// patience. The schedule is what is asserted below (each attempt by
		// the next look, begun within a quarter of the quiet time of the
		// one before ending); the wait allows patience from the last
		// attempt, and no more than one look after it: attempts that stop
		// while the looks go on fail at once (Codex, round 2, section 7).
		var at []int
		var starts, ends []time.Time
		for until, seen := time.Now().Add(patience), 0; r.count(func() int {
			at, starts, ends = slices.Clone(r.publishedAt), slices.Clone(r.listTimes), slices.Clone(r.lookTimes)
			return btoi(len(at) > others && len(ends) >= at[others])
		}) == 0; {
			if len(at) > seen {
				until, seen = time.Now().Add(patience), len(at)
			}
			if len(at) > 0 && len(at) <= others && len(ends) > at[len(at)-1] {
				t.Fatalf("a look after the one of attempt %d made none: attempts by looks %v, %d looks ended", len(at), at, len(ends))
			}
			if time.Now().After(until) {
				since := func(ts []time.Time) []string {
					var out []string
					for _, x := range ts {
						out = append(out, x.Sub(wrote).Round(time.Millisecond).String())
					}
					return out
				}
				t.Fatalf("no look ended within %s, before the last attempt: attempts by looks %v, looks began %v, ended %v (after a.md was written); log:\n%s",
					patience, at, since(starts), since(ends), r.logs.String())
			}
			time.Sleep(5 * time.Millisecond)
		}
		for i := 1; i <= others; i++ {
			if at[i] != at[i-1]+1 {
				t.Fatalf("attempts by looks %v", at)
			}
			if d := starts[at[i]-1].Sub(ends[at[i-1]-1]); d > tm.quiet/4 {
				t.Fatalf("attempt %d began %s after the one before ended", i+1, d)
			}
		}
		t.Logf("%d attempts in %s", others+1, ends[at[others]-1].Sub(starts[at[0]-1]))
		if got := r.sentFiles(t, others); got["a.md"] != "a1\n" || got[fmt.Sprintf("b%d.md", others)] != "b\n" {
			t.Fatalf("published %v", got)
		}
	})
	t.Run("a Control Plane that always says the head moved", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t)
		e.plane.publish(e.personal, map[string]string{"x.md": "x\n"})
		r := e.run("absent", interval, nil)
		r.count(func() int { e.plane.answer = &Published{ParentMismatch: true}; return 0 })
		e.write("personal/a.md", "a1\n")
		waitFor(t, "four attempts", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 4 })
		var at []int
		var starts, ends []time.Time
		r.count(func() int {
			at, starts, ends = slices.Clone(r.publishedAt), slices.Clone(r.listTimes), slices.Clone(r.lookTimes)
			return 0
		})
		for i := 1; i < 4; i++ {
			if at[i] != at[i-1]+1 {
				t.Fatalf("attempts by looks %v", at)
			}
			d := starts[at[i]-1].Sub(ends[at[i-1]-1])
			// The second at once; the third and the fourth, made on the
			// same revision again, a quiet time later.
			if (i == 1 && d > testTiming.quiet/2) || (i > 1 && (d < testTiming.quiet-listSlack || d > soon)) {
				t.Fatalf("attempt %d began %s after the one before ended", i+1, d)
			}
		}
		fourth := at[3]
		waitFor(t, "the look after the fourth attempt", func() bool { return r.looked() > fourth })
		r.count(func() int { starts, ends = slices.Clone(r.listTimes), slices.Clone(r.lookTimes); return 0 })
		// The interval counts from when the fourth look began (nextLook):
		// what it took is not asked of the wait after it (under the whole
		// of make check a look here took more than a quiet time).
		took := ends[fourth-1].Sub(starts[fourth-1])
		if d := starts[fourth].Sub(ends[fourth-1]); d < interval*8/10-took-listSlack {
			t.Fatalf("the look after four attempts in a row began %s after the fourth, not at the interval", d)
		}
	})
}

// N28: files of the shared revision that cannot be written again are
// remembered on their own, by time alone: not tried before the time
// whatever head is listed, and not reported over a head refused in the
// same look. Whatever the error: a pack fetched again that is refused
// too is not fetched again before the time.
func TestAFailedRestorationIsRememberedOnItsOwn(t *testing.T) {
	t.Parallel()
	t.Run("beside a refused head", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t)
		c := e.clocked(2 * time.Second)
		e.syncer.retryAfter = 8 * time.Second
		e.plane.publish(e.shared, map[string]string{"x.md": "x0\n"})
		e.mustOnce()
		r0 := e.shared.Head.ID
		e.remove("shared/x.md")
		refused := e.plane.author.CommitEntries("", []spectest.Entry{{Path: "x.md", Content: "no manifest\n"}})
		e.plane.head(e.shared, refused, sha256Sum(""))
		r1 := e.shared.Head.ID
		tries := 0
		e.syncer.fault = func(step, path string) error {
			if path == "x.md" && (step == "stage" || step == "commit") {
				tries++
				return os.ErrPermission
			}
			return nil
		}
		began := c.at
		for i := range 8 {
			e.mustOnce()
			if tries != 1 {
				t.Fatalf("look %d: %d attempts to write x.md", i+1, tries)
			}
			if got := e.last(e.shared); !got.Failed || got.Reason != "manifest.missing" || got.FailedRevisionID != r1 || got.AppliedRevisionID != r0 {
				t.Fatalf("look %d: the report %+v", i+1, got)
			}
			c.pass(time.Second)
		}
		c.at = began.Add(8 * time.Second)
		e.syncer.fault = nil
		e.mustOnce()
		if raw, err := os.ReadFile(e.path("shared/x.md")); err != nil || string(raw) != "x0\n" {
			t.Fatalf("x.md: %q, %v", raw, err)
		}
		// The head is still the refused one: so says the report.
		if got := e.last(e.shared); !got.Failed || got.Reason != "manifest.missing" || got.FailedRevisionID != r1 || got.AppliedRevisionID != r0 {
			t.Fatalf("the retry: the report %+v", got)
		}
	})
	t.Run("a pack fetched again that is refused", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t)
		c := e.clocked(2 * time.Second)
		e.syncer.retryAfter = 8 * time.Second
		e.plane.publish(e.shared, map[string]string{"x.md": "x0\n"})
		e.mustOnce()
		applied := e.shared.Head
		if err := os.RemoveAll(filepath.Join(e.stateDir, ledgerDir, e.shared.ID, repoDir)); err != nil {
			t.Fatal(err)
		}
		good := e.plane.packs[applied.GitCommit]
		e.plane.packs[applied.GitCommit] = []byte("PACK, but not one")
		e.remove("shared/x.md")
		fetched := len(e.plane.fetched)
		began := c.at
		for i := range 8 {
			e.mustOnce()
			if n := len(e.plane.fetched) - fetched; n != 1 {
				t.Fatalf("look %d: fetched %d times", i+1, n)
			}
			// A failure to write the files of the revision followed,
			// whatever the error: not a refusal of the revision.
			if got := e.last(e.shared); !got.Failed || got.FailedRevisionID != applied.ID || got.Reason != "apply.failed" {
				t.Fatalf("look %d: the report %+v", i+1, got)
			}
			c.pass(time.Second)
		}
		// The retry, the pack still refused: the same failure.
		c.at = began.Add(8 * time.Second)
		e.mustOnce()
		if n := len(e.plane.fetched) - fetched; n != 2 {
			t.Fatalf("the retry: fetched %d times", n)
		}
		if got := e.last(e.shared); !got.Failed || got.FailedRevisionID != applied.ID || got.Reason != "apply.failed" {
			t.Fatalf("the retry: the report %+v", got)
		}
		e.plane.packs[applied.GitCommit] = good
		c.at = began.Add(16 * time.Second)
		e.mustOnce()
		if raw, err := os.ReadFile(e.path("shared/x.md")); err != nil || string(raw) != "x0\n" {
			t.Fatalf("x.md: %q, %v", raw, err)
		}
		if got := e.last(e.shared); got.Failed {
			t.Fatalf("the report once written: %+v", got)
		}
	})
}

// sawChange is a glance g that saw the paths change: Run's glance tells
// observed so.
func (s *Syncer) sawChange(g glimpse, paths ...string) {
	changed := map[string]string{}
	for _, p := range paths {
		changed[p] = g.own[p]
	}
	s.observed(g, changed)
}

// Liveness (round 9): a file of the owner's scope that is saved once and
// stays as it is goes, through Run, within a bounded number of looks and
// time, whatever else is going on: in each of the states that once held
// such a file back. (The interval is short, as a safety net: the bound
// is a few of them.)
func TestAFileThatStaysGoesWhateverElseIsGoingOn(t *testing.T) {
	t.Parallel()
	const interval = 3 * time.Second
	var failedOnce atomic.Bool
	type state struct {
		name string
		// files is the revision to begin with; live the file saved
		// once (a new one unless the revision holds it).
		files map[string]string
		live  string
		// before runs before Run starts; during, once it runs, and
		// returns what to stop: that says when it did what it does, and
		// what failed.
		before func(t *testing.T, e *env, srv *served)
		during func(t *testing.T, e *env, r *running) func() ([]time.Time, error)
		short  bool
		// beside is how many times at least what during does is done
		// before the look that publishes the file began.
		beside int
		// after checks what the looks found, once it is published.
		after func(t *testing.T, e *env, r *running, at int)
	}
	// capacityKept says, by look, whether new.md was a change of it
	// (the state at the file limit).
	capacityKept := map[int]bool{}
	// keepDoing does do every so often until it is stopped.
	keepDoing := func(every time.Duration, do func(i int) error) func() ([]time.Time, error) {
		stop := make(chan struct{})
		done := make(chan struct{})
		var times []time.Time
		var errs []error
		go func() {
			defer close(done)
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				case <-time.After(every):
				}
				if err := do(i); err != nil {
					errs = append(errs, err)
				} else {
					times = append(times, time.Now())
				}
			}
		}()
		return func() ([]time.Time, error) { close(stop); <-done; return times, errors.Join(errs...) }
	}
	keepWriting := func(path string, every time.Duration) func() ([]time.Time, error) {
		return keepDoing(every, func(i int) error { return os.WriteFile(path, []byte(fmt.Sprintf("%d\n", i)), 0o644) })
	}
	states := []state{
		{name: "ordinary", short: true},
		{name: "special mode bits", short: true, during: func(t *testing.T, e *env, r *running) func() ([]time.Time, error) {
			p := e.path("personal/live.md")
			if err := os.Chmod(p, 0o644|fs.ModeSetgid); err != nil {
				t.Skipf("setgid: %v", err)
			}
			if info, err := os.Lstat(p); err != nil || info.Mode()&fs.ModeSetgid == 0 {
				t.Skip("the system did not keep the setgid bit")
			}
			return nil
		}},
		{name: "a sync directory the glance cannot open", short: true, during: func(t *testing.T, e *env, r *running) func() ([]time.Time, error) {
			if os.Geteuid() == 0 {
				t.Skip("as root every directory can be listed")
			}
			t.Cleanup(func() { _ = os.Chmod(e.syncDir, 0o755) })
			if err := os.Chmod(e.syncDir, 0o311); err != nil {
				t.Fatal(err)
			}
			at := time.Now()
			return func() ([]time.Time, error) { return []time.Time{at}, os.Chmod(e.syncDir, 0o755) }
		}},
		{name: "more entries than a glance looks at", before: func(t *testing.T, e *env, s *served) {
			// The limit of a glance, made small (it is maxScanned).
			s.glanceLimit = 50
			for i := range s.glanceLimit + 1 {
				if err := os.MkdirAll(e.path(fmt.Sprintf("personal/d%05d", i)), 0o755); err != nil {
					t.Fatal(err)
				}
			}
		}},
		{name: "another file changing all the time", short: true, beside: 3, during: func(t *testing.T, e *env, r *running) func() ([]time.Time, error) {
			return keepWriting(e.path("personal/busy.md"), testTiming.quiet/3)
		}},
		{name: "a rename by case pending", short: true, beside: 3, files: map[string]string{"Foo.md": "foo\n"}, during: func(t *testing.T, e *env, r *running) func() ([]time.Time, error) {
			if !caseBlind(t) {
				t.Skip("names one case apart are two files here")
			}
			names := []string{"Foo.md", "foo.md"}
			return keepDoing(testTiming.quiet/3, func(i int) error {
				return os.Rename(e.path("personal/"+names[i%2]), e.path("personal/"+names[(i+1)%2]))
			})
		}},
		// A new file and a removal that changes at every look (one of two
		// files is gone, by turns, the other put back between looks, so
		// that every look sees one gone): the whole is within the rules,
		// the new file with the ripe changes alone is not. The look that
		// publishes the file kept new.md as a change (survey did not leave
		// it out) and did not send it: the part's rule left it out.
		{name: "a revision at the file limit with an addition pending", live: "f/0000.md", beside: 1, after: func(t *testing.T, e *env, r *running, at int) {
			r.count(func() int {
				if !capacityKept[at] {
					t.Errorf("the look that published (%d) did not keep new.md as a change: %v", at, capacityKept)
				}
				for i := range r.sentAt {
					if _, there := e.plane.sentFiles(t, i)["new.md"]; there {
						t.Errorf("new.md was sent in publication %d", i)
					}
				}
				return 0
			})
		}, during: func(t *testing.T, e *env, r *running) func() ([]time.Time, error) {
			e.remove("personal/f/0002.md")
			e.write("personal/new.md", "no room\n")
			pair := []string{"f/0002.md", "f/0003.md"}
			var flips []time.Time
			var errs []error
			dir := filepath.Join(e.stateDir, ledgerDir, e.personal.ID)
			r.count(func() int {
				r.onLooked = func(n int) {
					l, err := loadLedger(dir, e.personal.ID, e.personal.Kind)
					_, sent := l.Files["new.md"]
					capacityKept[n] = err == nil && l.Why["new.md"] == "" && !sent
					// Between looks: the one gone comes back, the other
					// goes.
					flips = append(flips, time.Now())
					errs = append(errs,
						os.WriteFile(e.path("personal/"+pair[(len(flips)+1)%2]), []byte("f\n"), 0o644),
						os.Remove(e.path("personal/"+pair[len(flips)%2])))
				}
				return 0
			})
			return func() ([]time.Time, error) {
				var n []time.Time
				var err error
				r.count(func() int { r.onLooked, n, err = nil, flips, errors.Join(errs...); return 0 })
				return n, err
			}
		}},
		{name: "after a failed publication", short: true, during: func(t *testing.T, e *env, r *running) func() ([]time.Time, error) {
			r.count(func() int {
				e.plane.publishErr = errors.New("unreachable")
				e.plane.onPublish = nil
				return 0
			})
			waitFor(t, "the failed publication", func() bool { return r.count(func() int { return e.plane.attempts }) >= 1 })
			r.count(func() int { e.plane.publishErr = nil; return 0 })
			at := time.Now()
			return func() ([]time.Time, error) { return []time.Time{at}, nil }
		}},
		{name: "after a failed application", short: true, before: func(t *testing.T, e *env, srv *served) {
			srv.fault = func(step, path string) error {
				if step == "held" && path == "other.md" && failedOnce.CompareAndSwap(false, true) {
					return os.ErrPermission
				}
				return nil
			}
		}, during: func(t *testing.T, e *env, r *running) func() ([]time.Time, error) {
			r.count(func() int {
				files := map[string]string{"x.md": "x\n", "other.md": "from another PC\n"}
				e.plane.publish(e.personal, files)
				return 0
			})
			waitFor(t, "the failed application", failedOnce.Load)
			at := time.Now()
			return func() ([]time.Time, error) { return []time.Time{at}, nil }
		}},
	}
	for _, st := range states {
		t.Run(st.name, func(t *testing.T) {
			t.Parallel()
			if testing.Short() && !st.short {
				t.Skip("it takes long to make")
			}
			e := newEnv(t)
			files := map[string]string{"x.md": "x\n"}
			maps.Copy(files, st.files)
			live := st.live
			if live == "" {
				live = "live.md"
			}
			if live == "f/0000.md" {
				for i := 0; len(files) < configspec.MaxFiles; i++ {
					files[fmt.Sprintf("f/%04d.md", i)] = "f\n"
				}
			}
			e.plane.publish(e.personal, files)
			r := e.run("absent", interval, func(srv *served) {
				if st.before != nil {
					st.before(t, e, srv)
				}
			})
			e.write("personal/"+live, "live\n")
			from := r.looked()
			began := time.Now()
			var stop func() ([]time.Time, error)
			if st.during != nil {
				// Stopped once: when the test ends however it ends, and
				// before what it did is counted.
				if f := st.during(t, e, r); f != nil {
					stop = sync.OnceValues(f)
					defer stop()
				}
			}
			var at int
			// Looks of a directory of thousands of entries take seconds
			// under the race detector: the bound for them is in looks.
			until := time.Now().Add(patience)
			if !st.short {
				until = time.Now().Add(5 * time.Minute)
			}
			for !(r.count(func() int {
				for i, look := range r.sentAt {
					if e.plane.sentFiles(t, i)[live] == "live\n" {
						at = look
						return 1
					}
				}
				return 0
			}) == 1) {
				if time.Now().After(until) {
					t.Fatalf("%s was not published", live)
				}
				time.Sleep(50 * time.Millisecond)
			}
			d := time.Since(began)
			waitFor(t, "the end of the look that published it", func() bool { return r.looked() >= at })
			// What else was going on went on while it waited: before the
			// look that published it began.
			if stop != nil {
				times, err := stop()
				var publishing time.Time
				r.count(func() int { publishing = r.listTimes[at-1]; return 0 })
				n := 0
				for _, done := range times {
					if done.Before(publishing) {
						n++
					}
				}
				if err != nil || n < max(st.beside, 1) {
					t.Fatalf("beside it: done %d times before the look that published it (%d in all), %v", n, len(times), err)
				}
				t.Logf("beside it: done %d times before the look that published it", n)
			}
			t.Logf("published by the %d-th look after it was saved, %s after", at-from, d)
			if st.after != nil {
				st.after(t, e, r, at)
			}
			if n := at - from; n > 12 {
				t.Fatalf("published by the %d-th look after it was saved", n)
			}
			if st.short && d > 5*interval {
				t.Fatalf("published %s after it was saved", d)
			}
		})
	}
}

// Safety (round 9): nothing is published that did not stay as it is for
// the quiet time. A writer saves version after version of a file, each
// for less than the quiet time (same size and other sizes by turns), then
// leaves the last: only the last is ever published, whatever the glances
// and looks saw in between.
func TestWhatDidNotStayIsNotPublished(t *testing.T) {
	t.Parallel()
	// Looks for glances only; at a short interval; and for words of the
	// Control Plane that the shared scope moved, all the time (looks closer
	// than the quiet time: two of them may find a version that did not
	// stay).
	for _, how := range []struct {
		name, how string
		interval  time.Duration
	}{{"glances", "absent", never}, {"a short interval", "absent", testTiming.quiet / 2}, {"the shared scope moving all the time", "", never}} {
		t.Run(how.name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.publish(e.personal, map[string]string{"x.md": "x\n"})
			r := e.run(how.how, how.interval, nil)
			p := e.path("personal/notes.md")
			// How long each version may have been there at the most: from
			// before it was written to after the next was (saved). On a
			// loaded machine a sleep may last longer than asked: a version
			// that did stay the quiet time may go. So may the empty file
			// each save passes through, when the machine holds the writer
			// up between its truncation and its write.
			var saves saved
			for i := range 40 {
				if how.how == "" {
					// A word of the Control Plane, and a look, soon.
					r.count(func() int {
						e.plane.publish(e.shared, map[string]string{"s.md": fmt.Sprintf("%d\n", i)})
						return 0
					})
				}
				content := fmt.Sprintf("v%02d\n", i)
				if i%3 == 0 {
					content = fmt.Sprintf("version %d\n", i)
				}
				if err := saves.write(p, content); err != nil {
					t.Fatal(err)
				}
				time.Sleep(testTiming.quiet / time.Duration(2+i%3))
			}
			if err := saves.write(p, "last\n"); err != nil {
				t.Fatal(err)
			}
			waitFor(t, "the publication", func() bool {
				return r.count(func() int {
					for i := range e.plane.published {
						if e.plane.sentFiles(t, i)["notes.md"] == "last\n" {
							return 1
						}
					}
					return 0
				}) == 1
			})
			r.count(func() int {
				for i := range e.plane.published {
					got, ok := e.plane.sentFiles(t, i)["notes.md"]
					if !ok || got == "last\n" {
						continue
					}
					if stayed := saves.stayed(got); stayed < testTiming.quiet {
						t.Errorf("publication %d has notes.md %q, a version that was there %s at the most", i, got, stayed)
					} else {
						t.Logf("publication %d has notes.md %q, a version that was there up to %s (the machine was slow)", i, got, stayed)
					}
				}
				return 0
			})
		})
	}
}

// N31: what a glance knows of a path is known of that path: nothing is at
// it when a directory on its way was listed to its end without its next
// name; it is not known only when no such directory is there (the one
// that would hold it could not be listed, or the glance stopped before its
// end), or when its own entry could not be told of.
func TestWhatAGlanceKnowsOfAPath(t *testing.T) {
	t.Parallel()
	// limit is the glance's, small for the test of it.
	const limit = 40
	glanced := func(t *testing.T, dir string) view {
		t.Helper()
		top, err := os.OpenRoot(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer top.Close()
		v := newView()
		glanceScope(func(string, string) {}, &v, top, "personal", limit)
		return v
	}
	mk := func(t *testing.T, dir string, files ...string) {
		t.Helper()
		for _, f := range files {
			p := filepath.Join(dir, "personal", filepath.FromSlash(f))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte("12345"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	type want struct {
		path string
		is   presence
	}
	check := func(t *testing.T, v view, wants ...want) {
		t.Helper()
		for _, w := range wants {
			if _, is := v.at(w.path); is != w.is {
				t.Errorf("%s: %d, want %d", w.path, is, w.is)
			}
		}
	}
	t.Run("listed directories", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		mk(t, dir, "f.md", "d/g.md", "d/sub/h.md")
		v := glanced(t, dir)
		if o, is := v.at("f.md"); is != something || !o.regular || o.size != 5 {
			t.Errorf("f.md: %+v %d", o, is)
		}
		if o, is := v.at("d"); is != something || o.regular {
			t.Errorf("d: %+v %d", o, is)
		}
		check(t, v,
			want{"d/sub/h.md", something},
			want{"x.md", nothing},
			// Its directory is gone from one listed to its end.
			want{"gone/x.md", nothing},
			want{"gone/deeper/x.md", nothing},
			want{"d/gone/x.md", nothing},
			want{"d/sub/x.md", nothing},
		)
	})
	t.Run("a directory that cannot be listed", func(t *testing.T) {
		t.Parallel()
		if os.Geteuid() == 0 {
			t.Skip("as root every directory can be listed")
		}
		dir := t.TempDir()
		mk(t, dir, "f.md", "locked/y.md", "d/g.md")
		locked := filepath.Join(dir, "personal", "locked")
		if err := os.Chmod(locked, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
		v := glanced(t, dir)
		check(t, v,
			want{"locked/y.md", notKnown},
			want{"locked/sub/z.md", notKnown},
			// Everything else as it is.
			want{"f.md", something},
			want{"x.md", nothing},
			want{"d/x.md", nothing},
			want{"gone/x.md", nothing},
		)
	})
	t.Run("an entry that could not be told of", func(t *testing.T) {
		t.Parallel()
		// What glanceScope records when Info fails: the name, unseen.
		v := newView()
		v.listed["."] = true
		v.entries["u.md"], v.unseen["u.md"] = noDirectory, true
		v.entries["f.md"], v.seen["f.md"] = noDirectory, observation{regular: true, size: 1}
		check(t, v, want{"u.md", notKnown}, want{"f.md", something}, want{"x.md", nothing})
	})
	t.Run("the limit of entries", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		// a/ comes first and is listed; the glance stops in the d…
		// directories, before m/ and z.md.
		mk(t, dir, "a/f.md", "m/f.md", "z.md")
		for i := range limit {
			if err := os.Mkdir(filepath.Join(dir, "personal", fmt.Sprintf("d%05d", i)), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		v := glanced(t, dir)
		if v.listed["."] {
			t.Fatal("the glance listed the whole directory")
		}
		check(t, v,
			want{"a/f.md", something},
			// After its directory was listed to its end.
			want{"a/x.md", nothing},
			// Before the glance came to it.
			want{"z.md", notKnown},
			want{"m/f.md", notKnown},
			want{"m/x.md", notKnown},
			want{"b.md", notKnown},
		)
	})
}

// What a glance knew of one directory on the way to a path (the
// ancestor), and of the path itself (the leaf): the rows of
// TestWhatAViewSaysOfAPath and TestWhatAGlanceSaysOfAPath.
type ancestor int

const (
	absentInListed ancestor = iota
	absentInUnlisted
	listedDir
	unlistedDir
	notWalkedDir // a directory whose name no revision may hold: entered, never listed
	fileSeen     // something seen that is no directory
	entryUnseen  // no directory, that could not be told of
	fileNotTold  // no directory, not told of further (its name is no path a revision may hold)
)

var ancestorNames = []string{"absent in a listed directory", "absent in a directory not listed", "a listed directory", "a directory not listed", "a directory not walked", "something seen that is no directory", "an entry not told of", "no directory, of a name not told of"}

type leaf int

const (
	leafFile leaf = iota
	leafOther
	leafUnseen
	leafAbsent
)

type viewRow struct {
	depth, at int // the ancestor is the at-th name of the path (0: the scope's directory)
	kind      ancestor
	want      [4]presence // file, other, unseen, absent
}

const (
	S = something
	N = nothing
	U = notKnown
)

var viewRows = []viewRow{
	{1, 0, listedDir, [4]presence{S, S, U, N}},
	{1, 0, unlistedDir, [4]presence{S, S, U, U}},

	{2, 1, absentInListed, [4]presence{N, N, N, N}},
	{2, 1, absentInUnlisted, [4]presence{U, U, U, U}},
	{2, 1, listedDir, [4]presence{S, S, U, N}},
	{2, 1, unlistedDir, [4]presence{S, S, U, U}},
	{2, 1, notWalkedDir, [4]presence{S, S, U, U}},
	{2, 1, fileSeen, [4]presence{N, N, N, N}},
	{2, 1, entryUnseen, [4]presence{N, N, N, N}},
	{2, 1, fileNotTold, [4]presence{N, N, N, N}},

	{3, 1, absentInListed, [4]presence{N, N, N, N}},
	{3, 1, absentInUnlisted, [4]presence{U, U, U, U}},
	{3, 1, listedDir, [4]presence{S, S, U, N}},
	// a was not listed to its end (the glance stopped in it), but
	// a/b, which it came to, was.
	{3, 1, unlistedDir, [4]presence{S, S, U, N}},
	{3, 1, notWalkedDir, [4]presence{U, U, U, U}},
	{3, 1, fileSeen, [4]presence{N, N, N, N}},
	{3, 1, entryUnseen, [4]presence{N, N, N, N}},
	{3, 1, fileNotTold, [4]presence{N, N, N, N}},

	{3, 2, absentInListed, [4]presence{N, N, N, N}},
	{3, 2, absentInUnlisted, [4]presence{U, U, U, U}},
	{3, 2, listedDir, [4]presence{S, S, U, N}},
	{3, 2, unlistedDir, [4]presence{S, S, U, U}},
	{3, 2, notWalkedDir, [4]presence{S, S, U, U}},
	{3, 2, fileSeen, [4]presence{N, N, N, N}},
	{3, 2, entryUnseen, [4]presence{N, N, N, N}},
	{3, 2, fileNotTold, [4]presence{N, N, N, N}},
}

// N36: what view.at says, of a view made by hand, of a path, by what the glance knew of one
// directory on its way (the ancestor) and of the path itself (the leaf),
// at every depth; every other directory on the way was listed to its end.
// Each row writes out what at says for the four leaves: a file seen, an
// entry seen that is no file, an entry that could not be told of, and
// nothing. Some pairs cannot come of a glance (a leaf seen under an
// ancestor that is absent): the ancestor decides them all the same.
func TestWhatAViewSaysOfAPath(t *testing.T) {
	t.Parallel()
	for _, row := range viewRows {
		parts := []string{"a", "b", "c"}[:row.depth]
		p := strings.Join(parts, "/")
		for lf := leafFile; lf <= leafAbsent; lf++ {
			v := newView()
			// Every directory on the way is listed, but the ancestor.
			dir := "."
			for i := 0; i < row.depth; i++ {
				if i > 0 {
					dir = strings.Join(parts[:i], "/")
					v.entries[dir] = aDirectory
				}
				v.listed[dir] = true
			}
			anc := "."
			if row.at > 0 {
				anc = strings.Join(parts[:row.at], "/")
			}
			parent := "."
			if row.at > 1 {
				parent = strings.Join(parts[:row.at-1], "/")
			}
			switch row.kind {
			case absentInListed:
				delete(v.entries, anc)
			case absentInUnlisted:
				delete(v.entries, anc)
				delete(v.listed, parent)
			case listedDir:
			case unlistedDir, notWalkedDir:
				delete(v.listed, anc)
			case fileSeen:
				delete(v.listed, anc)
				v.entries[anc], v.seen[anc] = noDirectory, observation{regular: true, size: 3}
			case fileNotTold:
				delete(v.listed, anc)
				v.entries[anc] = noDirectory
			case entryUnseen:
				delete(v.listed, anc)
				v.entries[anc], v.unseen[anc] = noDirectory, true
			}
			if row.at > 0 && (row.kind == absentInListed || row.kind == absentInUnlisted || row.kind == notWalkedDir) {
				// Nothing under a name that is not there, or under one the
				// glance did not enter, was seen as a directory.
				for i := row.at + 1; i < row.depth; i++ {
					d := strings.Join(parts[:i], "/")
					delete(v.entries, d)
					delete(v.listed, d)
				}
			}
			switch lf {
			case leafFile:
				v.entries[p], v.seen[p] = noDirectory, observation{regular: true, size: 5}
			case leafOther:
				v.entries[p], v.seen[p] = noDirectory, observation{}
			case leafUnseen:
				v.entries[p], v.unseen[p] = noDirectory, true
			}
			if _, got := v.at(p); got != row.want[lf] {
				t.Errorf("%s, the ancestor at %d %s, leaf %d: %d, want %d", p, row.at, ancestorNames[row.kind], lf, got, row.want[lf])
			}
		}
	}
}

// F3: the rows of TestWhatAViewSaysOfAPath, of a view a glance made of a
// real directory: every ancestor that can be made on disk (a link to a
// directory and a file of a secret's name among them), every leaf that
// can (a file, a link, nothing). What the glance cannot see under an
// ancestor it does not walk is, by the rows, as nothing at the leaf.
func TestWhatAGlanceSaysOfAPath(t *testing.T) {
	t.Parallel()
	type made struct {
		name string
		kind ancestor // the row it answers to
		make func(path string) error
		way  bool // something can be under it
	}
	mkdir := func(path string) error { return os.Mkdir(path, 0o755) }
	file := func(path string) error { return os.WriteFile(path, []byte("a file\n"), 0o644) }
	ancestors := []made{
		{"", absentInListed, nil, false},
		{"", listedDir, mkdir, true},
		{"with space", notWalkedDir, mkdir, true},
		{"", fileSeen, file, false},
		{"my.key", fileNotTold, file, false},
		{"id_rsa_keys", fileNotTold, file, false},
		{"", fileSeen, func(path string) error {
			// A link to a directory: no directory as the directory
			// says, and not followed.
			if err := os.Mkdir(path+".there", 0o755); err != nil {
				return err
			}
			return os.Symlink(filepath.Base(path)+".there", path)
		}, true},
	}
	leaves := []leaf{leafFile, leafOther, leafAbsent}
	for _, row := range viewRows {
		if row.at == 0 {
			continue
		}
		for ai, a := range ancestors {
			if a.kind != row.kind {
				continue
			}
			for _, lf := range leaves {
				t.Run(fmt.Sprintf("%d/%d %s %d leaf %d", row.depth, row.at, ancestorNames[a.kind], ai, lf), func(t *testing.T) {
					t.Parallel()
					e := newEnv(t)
					e.looks(1)
					parts := []string{"a", "b", "c"}[:row.depth]
					if a.name != "" {
						parts[row.at-1] = a.name
					}
					p := strings.Join(parts, "/")
					root := e.path("personal")
					// The directories above the ancestor, then it.
					for i := 1; i < row.at; i++ {
						if err := os.Mkdir(filepath.Join(root, filepath.FromSlash(strings.Join(parts[:i], "/"))), 0o755); err != nil {
							t.Fatal(err)
						}
					}
					anc := filepath.Join(root, filepath.FromSlash(strings.Join(parts[:row.at], "/")))
					if a.make != nil {
						if err := a.make(anc); err != nil {
							t.Fatal(err)
						}
					}
					// Under a directory, the way and the leaf.
					want := row.want[leafAbsent]
					if a.way {
						for i := row.at + 1; i < row.depth; i++ {
							if err := os.Mkdir(filepath.Join(root, filepath.FromSlash(strings.Join(parts[:i], "/"))), 0o755); err != nil {
								t.Fatal(err)
							}
						}
						leafPath := filepath.Join(root, filepath.FromSlash(p))
						var err error
						switch lf {
						case leafFile:
							err = os.WriteFile(leafPath, []byte("x\n"), 0o644)
						case leafOther:
							err = os.Symlink("elsewhere", leafPath)
						}
						if err != nil {
							t.Fatal(err)
						}
						if a.kind == listedDir {
							want = row.want[lf]
						}
					} else if lf != leafAbsent {
						t.Skip("nothing can be under it")
					}
					g := e.syncer.glance()
					if _, got := g.view.at(p); got != want {
						t.Errorf("%s: %d, want %d (the view: %+v)", p, got, want, g.view)
					}
				})
			}
		}
	}
}

// F3: an ancestor that is a file of a name no revision may hold as a
// file (a secret's name), though a directory may have it: the glance
// knows it is no directory, and a change under it is contradicted.
func TestAnAncestorThatIsAFileOfASecretName(t *testing.T) {
	t.Parallel()
	for _, dir := range []string{"d", "my.key", "id_rsa_keys", "auth.json", "certs.pem"} {
		rel := dir + "/new.md"
		if rule := configspec.CheckPath(rel); rule != "" {
			t.Fatalf("%s: %s", rel, rule)
		}
		e := newEnv(t)
		e.looks(1)
		if err := os.WriteFile(e.path("personal/"+dir), []byte("a file\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		g := e.syncer.glance()
		_, is := g.view.at(rel)
		verdict := pathAge{digest: "0", size: 14}.against(g, rel)
		if is != nothing || verdict != contradicts {
			t.Errorf("%s: the glance saw %s as a file and says %d of the path under it (%d against a change there)", rel, dir, is, verdict)
		}
	}
}

// F3 through Run: TestAChangeUndoneBetweenGlancesIsFoundAnew, "a new file
// whose directory was a file meanwhile", with the directory named d and
// named my.key.
func TestAnAncestorOfASecretNameThroughRun(t *testing.T) {
	t.Parallel()
	for _, dirName := range []string{"d", "my.key"} {
		t.Run(dirName, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.publish(e.personal, map[string]string{"x.md": "x\n"})
			r := e.run("absent", time.Second, nil)
			rel := dirName + "/new.md"
			p := e.path("personal/" + rel)
			d := e.path("personal/" + dirName)
			var errs []error
			do := func() {
				if err := os.Remove(d); err != nil && !errors.Is(err, fs.ErrNotExist) {
					errs = append(errs, err)
					return
				}
				errs = append(errs, errors.Join(os.Mkdir(d, 0o755), os.WriteFile(p, []byte("the first part"), 0o644)))
			}
			undo := func() {
				errs = append(errs, errors.Join(os.RemoveAll(d), os.WriteFile(d, []byte("a file\n"), 0o644)))
			}
			r.count(func() int { r.blind = true; return 0 })
			waitFor(t, "a glance", func() bool { return r.count(func() int { return btoi(r.frozen != nil) }) == 1 })
			step, again, established := 0, 0, false
			r.count(func() int {
				r.onList = func() {
					switch step {
					case 0:
						step = 1
						if err := os.WriteFile(d, []byte("a file\n"), 0o644); err != nil {
							errs = append(errs, err)
						}
						g := e.syncer.glance()
						r.frozen = &g
						do()
					case 2:
						step, again = 3, r.lists
						do()
					}
				}
				r.onLooked = func(int) {
					if step == 1 {
						_, established = r.syncer.ages[e.personal.ID][rel]
						step = 2
						undo()
					}
				}
				return 0
			})
			waitFor(t, "the change made again", func() bool { return r.count(func() int { return step }) == 3 })
			waitFor(t, "the look that found it made again", func() bool { return r.looked() >= again })
			r.count(func() int {
				if !established {
					t.Errorf("the first look did not find %s changed", rel)
				}
				if err := errors.Join(errs...); err != nil || len(errs) != 3 {
					t.Errorf("the changes: %v", errs)
				}
				if len(r.publishedAt) > 0 && r.publishedAt[0] <= again {
					t.Errorf("published by look %d, the one that found it made again (%d) or before", r.publishedAt[0], again)
				}
				return 0
			})
		})
	}
}

// Claude N6: where the Control Plane does not wait, the heads are polled
// besides the looks only when the poll is shorter than the interval; at
// the default interval (as long as the poll) the looks ask as often, and
// nothing else asks.
func TestThePollIsOffWhenItIsNotShorterThanTheInterval(t *testing.T) {
	t.Parallel()
	const interval = 400 * time.Millisecond
	for _, c := range []struct {
		name  string
		poll  time.Duration
		polls bool
	}{
		{"as long as the interval", interval, false},
		{"shorter", interval / 4, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.publish(e.personal, map[string]string{"x.md": "x\n"})
			tm := testTiming
			tm.poll = c.poll
			// A Control Plane that does not wait ("none"): the poll is
			// for it alone.
			r := e.run("none", interval, func(s *served) { s.tm = &tm })
			waitFor(t, "five looks", func() bool { return r.count(func() int { return len(r.lookTimes) }) >= 5 })
			var lists, looks int
			r.count(func() int { lists, looks = len(r.listTimes), len(r.lookTimes); return 0 })
			if extra := lists - looks; (extra > 1) != c.polls {
				t.Fatalf("%d asked for the heads besides %d looks", extra, looks)
			}
		})
	}
}
