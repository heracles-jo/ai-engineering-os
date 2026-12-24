package configsync

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// quietEnv is an env whose looks keep the product's ages (ADR-034,
// ADR-037 C) on a clock the test moves, and glance between them when the
// test says so, as Run does.
type quietEnv struct {
	*env
	c   *clock
	was glimpse
}

func newQuietEnv(t *testing.T) *quietEnv {
	t.Helper()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	e.looks(2)
	c := &clock{at: time.Now()}
	e.syncer.now = c.now
	e.syncer.confirmAge, e.syncer.groupWait = defaultTiming.quiet, time.Duration(defaultTiming.deferMost)*defaultTiming.quiet
	e.syncer.unsureAge = defaultTiming.unsure
	q := &quietEnv{env: e, c: c}
	q.was = e.syncer.glance()
	q.glance()
	return q
}

// glance glances at the directories and tells the Syncer what changed, as
// Run does between looks.
func (q *quietEnv) glance() {
	q.t.Helper()
	g := q.syncer.glance()
	q.syncer.observed(g, g.ownChanges(q.was))
	q.was = g
}

// after looks the time d after the look before: it moves the clock on by
// d, glances, and looks.
func (q *quietEnv) after(d time.Duration) {
	q.t.Helper()
	q.c.pass(d)
	q.glance()
	q.mustOnce()
}

// wantSent says what has been published, in order: each the content of
// notes.md (or of the path named) in it.
func (q *quietEnv) wantSent(path string, want ...string) {
	q.t.Helper()
	if len(q.plane.published) != len(want) {
		q.t.Fatalf("%d publications, want %d (%q)", len(q.plane.published), len(want), want)
	}
	for i, w := range want {
		if got := q.plane.sentFiles(q.t, i)[path]; got != w {
			q.t.Fatalf("publication %d holds %q at %s, want %q", i, got, path, w)
		}
	}
}

func appendTo(t *testing.T, path, content string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(content); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// ADR-034 limit 2, closed by ADR-037 C: a program that writes a file in
// place and pauses in the middle, for longer than the quiet time, does not
// get its half written content published. Its change becomes ripe only
// once the glances have found it unchanged for the unsure time.
func TestAFileWrittenInPlaceWithAPauseIsNotPublishedHalfWritten(t *testing.T) {
	t.Parallel()
	for _, pause := range []time.Duration{5 * time.Second, 11 * time.Second} {
		t.Run(pause.String(), func(t *testing.T) {
			t.Parallel()
			q := newQuietEnv(t)
			notes := q.path("personal/notes.md")
			writeInPlace(t, notes, "the first half")
			q.after(time.Second)
			q.after(pause)
			q.wantSent("notes.md")
			appendTo(t, notes, ", and the rest\n")
			q.after(time.Second)
			q.after(defaultTiming.unsure - time.Second)
			q.wantSent("notes.md")
			q.after(time.Second)
			q.wantSent("notes.md", "the first half, and the rest\n")
		})
	}
}

// What ADR-037 C does not close (its limit 6): a pause as long as the
// unsure time, or longer, still gets the half published, as a pause
// longer than the quiet time did before ADR-034.
func TestAPauseAsLongAsTheUnsureTimeStillPublishesTheHalf(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	writeInPlace(t, q.path("personal/notes.md"), "the first half")
	q.after(time.Second)
	q.after(defaultTiming.unsure)
	q.wantSent("notes.md", "the first half")
}

// A new path is published after the unsure time: its file may still be
// being written.
func TestANewFileWaitsTheUnsureTime(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	writeInPlace(t, q.path("personal/new.md"), "new\n")
	q.after(time.Second)
	q.after(defaultTiming.quiet)
	q.after(defaultTiming.unsure - defaultTiming.quiet - time.Second)
	q.wantSent("new.md")
	q.after(time.Second)
	q.wantSent("new.md", "new\n")
}

// A removal is published after the quiet time, as before: nothing of it
// can be half done.
func TestARemovalWaitsTheQuietTime(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	q.remove("personal/notes.md")
	q.after(time.Second)
	q.after(defaultTiming.quiet)
	if len(q.plane.published) != 1 {
		t.Fatalf("%d publications", len(q.plane.published))
	}
	if _, there := q.plane.sentFiles(t, 0)["notes.md"]; there {
		t.Fatal("the removed file was published")
	}
}

// A save that writes another file whole and renames it over the one it
// saves is published after the quiet time, when a glance saw that other
// file first; and so is a file moved from another path. Every other way a
// file comes to a path waits the unsure time.
func TestWhatArrivesWholeWaitsTheQuietTime(t *testing.T) {
	t.Parallel()
	type step func(q *quietEnv)
	at := func(q *quietEnv, rel string) string { return q.path("personal/" + rel) }
	for _, c := range []struct {
		name string
		// save makes the change of notes.md (or of path, when it is
		// set), glancing where it says.
		save  step
		path  string
		whole bool
	}{
		{"by rename, its other file seen first", func(q *quietEnv) {
			writeInPlace(t, at(q, "draft.md"), "v2\n")
			q.glance()
			if err := os.Rename(at(q, "draft.md"), at(q, "notes.md")); err != nil {
				t.Fatal(err)
			}
		}, "", true},
		{"moved from a path seen before", func(q *quietEnv) {
			if err := os.Rename(at(q, "notes.md"), at(q, "moved.md")); err != nil {
				t.Fatal(err)
			}
		}, "moved.md", true},
		{"by rename, its other file never seen", func(q *quietEnv) {
			saveByRename(t, at(q, "notes.md"), "v2\n")
		}, "", false},
		{"by rename, its other file written on after it was seen", func(q *quietEnv) {
			writeInPlace(t, at(q, "draft.md"), "v")
			q.glance()
			appendTo(t, at(q, "draft.md"), "2\n")
			if err := os.Rename(at(q, "draft.md"), at(q, "notes.md")); err != nil {
				t.Fatal(err)
			}
		}, "", false},
		{"in place, after a file that arrived whole", func(q *quietEnv) {
			writeInPlace(t, at(q, "draft.md"), "v2\n")
			q.glance()
			if err := os.Rename(at(q, "draft.md"), at(q, "notes.md")); err != nil {
				t.Fatal(err)
			}
			q.glance()
			if !q.syncer.whole["notes.md"] {
				t.Fatal("the file that was moved is not taken as one that arrived whole")
			}
			writeInPlace(t, at(q, "notes.md"), "v3\n")
		}, "", false},
		{"in place", func(q *quietEnv) {
			writeInPlace(t, at(q, "notes.md"), "v2\n")
		}, "", false},
		{"removed and made again", func(q *quietEnv) {
			if err := os.Remove(at(q, "notes.md")); err != nil {
				t.Fatal(err)
			}
			writeInPlace(t, at(q, "notes.md"), "v2\n")
		}, "", false},
		{"a hard link to a file that stays", func(q *quietEnv) {
			writeInPlace(t, at(q, "draft.md"), "v2\n")
			q.glance()
			if err := os.Remove(at(q, "notes.md")); err != nil {
				t.Fatal(err)
			}
			if err := os.Link(at(q, "draft.md"), at(q, "notes.md")); err != nil {
				t.Fatal(err)
			}
			q.glance()
			if q.syncer.whole["notes.md"] {
				t.Fatal("a hard link to a file that stays is taken as one that arrived whole")
			}
		}, "", false},
		{"a copy", func(q *quietEnv) {
			writeInPlace(t, at(q, "draft.md"), "v2\n")
			q.glance()
			data, err := os.ReadFile(at(q, "draft.md"))
			if err != nil {
				t.Fatal(err)
			}
			saveByRename(t, at(q, "notes.md"), string(data))
		}, "", false},
		{"by rename, where the inode of a file seen before is given again", func(q *quietEnv) {
			// A file the glance saw is removed, and a new one, written in
			// place, gets its inode (as a file system may give it): the
			// glance is made to see that.
			writeInPlace(t, at(q, "draft.md"), "draft\n")
			q.glance()
			reused := q.was.view.seen["draft.md"].id
			if err := os.Remove(at(q, "draft.md")); err != nil {
				t.Fatal(err)
			}
			writeInPlace(t, at(q, "notes.md"), "v2\n")
			q.syncer.glanced = func(g *glimpse) {
				if o, ok := g.view.seen["notes.md"]; ok {
					o.id = reused
					g.view.seen["notes.md"] = o
				}
			}
		}, "", false},
		{"by rename, where files cannot be told apart", func(q *quietEnv) {
			q.syncer.glanced = func(g *glimpse) {
				for p, o := range g.view.seen {
					o.id = ""
					g.view.seen[p] = o
				}
			}
			q.glance()
			writeInPlace(t, at(q, "draft.md"), "v2\n")
			q.glance()
			if err := os.Rename(at(q, "draft.md"), at(q, "notes.md")); err != nil {
				t.Fatal(err)
			}
		}, "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			q := newQuietEnv(t)
			path := c.path
			if path == "" {
				path = "notes.md"
			}
			c.save(q)
			q.after(time.Second)
			q.syncer.glanced = nil
			q.after(defaultTiming.quiet)
			if c.whole {
				if len(q.plane.published) != 1 {
					t.Fatalf("%d publications after the quiet time", len(q.plane.published))
				}
				if _, there := q.plane.sentFiles(t, 0)[path]; !there {
					t.Fatalf("%s is not in the publication", path)
				}
				return
			}
			if len(q.plane.published) != 0 {
				t.Fatalf("published after the quiet time: %v", q.plane.sentFiles(t, 0))
			}
			q.after(defaultTiming.unsure - defaultTiming.quiet)
			if len(q.plane.published) != 1 {
				t.Fatalf("%d publications after the unsure time", len(q.plane.published))
			}
			if _, there := q.plane.sentFiles(t, 0)[path]; !there {
				t.Fatalf("%s is not in the publication", path)
			}
		})
	}
}

// A file the Worker put in place itself, from a revision, is no file that
// arrived whole for the glances, nor the reverse: a save after it is
// taken as any other.
func TestAFilePutInPlaceByTheWorkerIsNoSaveThatArrivedWhole(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	q.plane.publish(q.personal, map[string]string{"notes.md": "v2\n"})
	q.after(time.Second)
	q.wantFiles(map[string]string{"personal/notes.md": "v2\n"})
	q.glance()
	if q.syncer.whole["notes.md"] {
		t.Fatal("the file the Worker put in place is taken as one that arrived whole")
	}
	writeInPlace(t, q.path("personal/notes.md"), "v3\n")
	q.after(time.Second)
	q.after(defaultTiming.quiet)
	if len(q.plane.published) != 0 {
		t.Fatal("a save in place after the Worker's own was published after the quiet time")
	}
	writeInPlace(t, q.path("personal/draft.md"), "v4\n")
	q.glance()
	if err := os.Rename(q.path("personal/draft.md"), q.path("personal/notes.md")); err != nil {
		t.Fatal(err)
	}
	q.after(time.Second)
	q.after(defaultTiming.quiet)
	q.wantSent("notes.md", "v4\n")
}

// After a restart nothing is known of where a file came from: the first
// change waits the unsure time, though its other file was seen before.
func TestAfterARestartTheFirstChangeWaitsTheUnsureTime(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	writeInPlace(t, q.path("personal/draft.md"), "v2\n")
	q.glance()
	if err := os.Rename(q.path("personal/draft.md"), q.path("personal/notes.md")); err != nil {
		t.Fatal(err)
	}
	// The Worker starts again: its first glance is all it knows (Run).
	q.syncer = q.newSyncer()
	q.syncer.now = q.c.now
	q.syncer.confirmAge, q.syncer.groupWait, q.syncer.unsureAge = defaultTiming.quiet, 2*defaultTiming.quiet, defaultTiming.unsure
	q.was = q.syncer.glance()
	q.syncer.seen = q.was.view.seen
	q.after(time.Second)
	q.after(defaultTiming.quiet)
	q.wantSent("notes.md")
	q.after(defaultTiming.unsure - defaultTiming.quiet)
	q.wantSent("notes.md", "v2\n")
}

// The unsure time and groupWait overlap: a change waits for the rest of
// its scope as long after it is ripe as groupWait leaves after the quiet
// time, not groupWait again; and a file saved once goes, by itself, while
// another keeps being saved.
func TestAChangeWaitsForTheRestAsLongAfterItIsRipeAsBefore(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	writeInPlace(t, q.path("personal/once.md"), "once\n")
	busy := filepath.Join(q.path("personal"), "busy.md")
	grace := q.syncer.groupWait - q.syncer.confirmAge
	// One look a second, the busy file saved before each. The first finds
	// once.md; it goes the unsure time and the grace after that look.
	looks := int((defaultTiming.unsure+grace)/time.Second) + 1
	for i := range looks {
		writeInPlace(t, busy, string(rune('a'+i)))
		q.after(time.Second)
		if i < looks-1 && len(q.plane.published) != 0 {
			t.Fatalf("published %v %s after the first look found it", q.plane.sentFiles(t, 0), time.Duration(i)*time.Second)
		}
	}
	if len(q.plane.published) != 1 {
		t.Fatalf("%d publications once once.md has waited for the rest", len(q.plane.published))
	}
	sent := q.plane.sentFiles(t, 0)
	if sent["once.md"] != "once\n" {
		t.Fatalf("once.md not published by itself: %v", sent)
	}
	if _, there := sent["busy.md"]; there {
		t.Fatal("the file that keeps being saved went with it")
	}
}

// Run keeps its unsure time: a file saved in place is published no sooner
// than that after the save, and one saved by rename at the same time,
// whose other file a glance saw, goes with it (they were saved together).
func TestRunKeepsTheUnsureTime(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n", "other.md": "o1\n"})
	tm := testTiming
	tm.unsure = 5 * time.Second
	r := e.run("deaf", never, func(s *served) { s.tm = &tm })
	r.settle(t)
	writeInPlace(t, e.path("personal/draft.md"), "o2\n")
	seen := r.count(func() int { return r.glances })
	waitFor(t, "a glance", func() bool { return r.count(func() int { return r.glances }) >= seen+2 })
	saved := time.Now()
	writeInPlace(t, e.path("personal/notes.md"), "v2\n")
	if err := os.Rename(e.path("personal/draft.md"), e.path("personal/other.md")); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the publication", func() bool { return r.count(func() int { return len(e.plane.published) }) >= 1 })
	if took := time.Since(saved); took < tm.unsure {
		t.Fatalf("published %s after the save", took)
	}
	if n := r.count(func() int { return len(e.plane.published) }); n != 1 {
		t.Fatalf("%d publications", n)
	}
	if sent := e.plane.sentFiles(t, 0); sent["other.md"] != "o2\n" || sent["notes.md"] != "v2\n" {
		t.Fatalf("the publication holds %v", sent)
	}
}

// A look that finds a file before a glance has seen it arrive whole takes
// it as one that may still be being written; the glance after it, that
// sees it arrived whole and holding what the look found, makes it ripe
// after the quiet time.
func TestAGlanceAfterTheLookSeesAFileArriveWhole(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	writeInPlace(t, q.path("personal/draft.md"), "v2\n")
	q.glance()
	if err := os.Rename(q.path("personal/draft.md"), q.path("personal/notes.md")); err != nil {
		t.Fatal(err)
	}
	q.mustOnce()
	if q.syncer.ages[q.personal.ID]["notes.md"].whole {
		t.Fatal("taken as whole before a glance saw it")
	}
	q.after(defaultTiming.quiet)
	q.wantSent("notes.md", "v2\n")
}

// A file a glance saw at two paths (hard links) is no file that may have
// been moved from either.
func TestAFileSeenAtTwoPathsIsAtNone(t *testing.T) {
	t.Parallel()
	ids := idsOf(map[string]observation{
		"a.md": {regular: true, id: "1:7"},
		"b.md": {regular: true, id: "1:7"},
		"c.md": {regular: true, id: "1:8"},
		"d":    {id: "1:9"},
		"e.md": {regular: true},
	})
	want := map[string]string{"1:7": "", "1:8": "c.md"}
	if len(ids) != len(want) || ids["1:7"] != "" || ids["1:8"] != "c.md" {
		t.Fatalf("idsOf: %v, want %v", ids, want)
	}
}

// A save made while another change waits its unsure time is looked at
// soon, not once that one is ripe: its own unsure time begins then.
func TestRunLooksAtASaveMadeWhileAnotherWaits(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n", "other.md": "o1\n"})
	tm := testTiming
	tm.unsure = 8 * time.Second
	r := e.run("deaf", never, func(s *served) { s.tm = &tm })
	r.settle(t)
	looks := r.looked()
	writeInPlace(t, e.path("personal/notes.md"), "v2\n")
	waitFor(t, "the look that finds the first save", func() bool { return r.looked() > looks })
	looks = r.looked()
	saved := time.Now()
	writeInPlace(t, e.path("personal/other.md"), "o2\n")
	waitFor(t, "a look after the second save", func() bool { return r.looked() > looks })
	if took := time.Since(saved); took >= tm.unsure/2 {
		t.Fatalf("the second save was looked at %s after it", took)
	}
}

// While a change waits and another file of the scope keeps being saved, a
// save at a path where nothing waits is looked at a quiet time after the
// look before, not deferMost quiet times later (ADR-037 C, option 1).
func TestRunLooksAtANewSaveSoonWhileAnotherFileKeepsBeingSaved(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n", "other.md": "o1\n"})
	tm := testTiming
	tm.unsure, tm.deferMost = 8*time.Second, 10
	r := e.run("deaf", never, func(s *served) { s.tm = &tm })
	r.settle(t)
	looks := r.looked()
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		// Another program saves notes.md again and again: the load the
		// test runs under, not a way to order it.
		defer close(done)
		for i := 0; ctx.Err() == nil; i++ {
			writeInPlace(t, e.path("personal/notes.md"), string(rune('a'+i%26)))
			time.Sleep(20 * time.Millisecond)
		}
	}()
	defer func() { stop(); <-done }()
	waitFor(t, "the look that finds notes.md", func() bool { return r.looked() > looks })
	looks = r.looked()
	saved := time.Now()
	writeInPlace(t, e.path("personal/other.md"), "o2\n")
	waitFor(t, "a look after the save of other.md", func() bool { return r.looked() > looks })
	if took := time.Since(saved); took >= time.Duration(tm.deferMost)*tm.quiet/2 {
		t.Fatalf("other.md was looked at %s after its save", took)
	}
}

// A Control Plane that does not wait: what another PC published is
// applied at the poll time, not at the interval (an hour here).
func TestRunAsksForTheHeadsAtThePollTimeWithoutAWait(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	tm := testTiming
	tm.poll = 200 * time.Millisecond
	r := e.run("none", never, func(s *served) { s.tm = &tm })
	r.settle(t)
	r.count(func() int {
		e.plane.publish(e.personal, map[string]string{"notes.md": "v2, from the other PC\n"})
		return 0
	})
	waitFor(t, "the revision of the other PC", func() bool {
		got, err := os.ReadFile(e.path("personal/notes.md"))
		return err == nil && string(got) == "v2, from the other PC\n"
	})
}

// AT-008 with the product's own pace (ADR-037 C): a file saved in place on
// one PC is applied on the other within thirty seconds of its save when
// the other PC's wait never answers (a lost word: it looks at the
// interval), when its Control Plane does not wait (it asks for the heads
// at the poll time), and when another file of the scope is saved the
// whole time on the first PC. Each takes up to about half a minute.
func TestTheProductsPaceAcrossTwoPCs(t *testing.T) {
	if testing.Short() {
		t.Skip("runs at the product's pace")
	}
	t.Parallel()
	for _, c := range []struct {
		name, how string
		busy      bool
		bound     time.Duration // from the bound table of ADR-037, with the work
	}{
		{"a lost word", "deaf", false, 26 * time.Second},
		{"a Control Plane that does not wait", "none", false, 21 * time.Second},
		{"another file saved the whole time", "", true, 21 * time.Second},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n", "busy.md": "b\n"})
			other := e.peer()
			tm := defaultTiming
			// The two PCs' Control Plane is one: what they ask of it is
			// kept apart by one lock.
			mu := &sync.Mutex{}
			first := e.run("deaf", DefaultInterval, func(s *served) { s.tm, s.mu = &tm, mu })
			second := other.run(c.how, DefaultInterval, func(s *served) { s.tm, s.mu = &tm, mu })
			first.settle(t)
			second.settle(t)
			if c.busy {
				ctx, stop := context.WithCancel(context.Background())
				done := make(chan struct{})
				go func() {
					// The other file's saves: the load the test runs
					// under, not a way to order it.
					defer close(done)
					for i := 0; ctx.Err() == nil; i++ {
						writeInPlace(t, e.path("personal/busy.md"), string(rune('a'+i%26)))
						time.Sleep(300 * time.Millisecond)
					}
				}()
				defer func() { stop(); <-done }()
			}
			writeInPlace(t, e.path("personal/notes.md"), "v2\n")
			saved := time.Now()
			for {
				got, err := os.ReadFile(other.path("personal/notes.md"))
				if err == nil && string(got) == "v2\n" {
					break
				}
				if time.Since(saved) > 30*time.Second {
					t.Fatal("not applied on the other PC thirty seconds after the save")
				}
				time.Sleep(10 * time.Millisecond)
			}
			took := time.Since(saved)
			t.Logf("saved to applied on the other PC in %s (bound %s)", took.Round(10*time.Millisecond), c.bound)
			if took > c.bound {
				t.Fatalf("%s from the save to the other PC; the bound is %s", took, c.bound)
			}
		})
	}
}

// Changes saved together go together, though one of them could go after
// the quiet time: a removal and a file written in place, found by one
// look, are published as one revision once the file is ripe.
func TestARemovalGoesWithAFileSavedWithIt(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	q.plane.publish(q.personal, map[string]string{"notes.md": "v1\n", "gone.md": "g\n"})
	q.after(time.Second)
	q.after(time.Second)
	q.wantSent("notes.md")
	q.remove("personal/gone.md")
	writeInPlace(t, q.path("personal/notes.md"), "v2\n")
	q.after(time.Second)
	for range int(defaultTiming.unsure/time.Second) - 1 {
		q.after(time.Second)
	}
	q.wantSent("notes.md")
	q.after(time.Second)
	q.wantSent("notes.md", "v2\n")
	if _, there := q.plane.sentFiles(t, 0)["gone.md"]; there {
		t.Fatal("the removal did not go with it")
	}
}

// ADR-037 limit 12, as it is: a save that removes a file and makes it
// again only after the removal was found and is ripe (a gap of a few
// seconds) publishes the removal by itself, after the quiet time, and the
// new file the unsure time after it appears: the other PC is without the
// file meanwhile. The same holds for a file renamed away and made again
// at its old path later.
func TestARemovalAndALateRecreationGoApart(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		away func(q *quietEnv)
		sent string // a path the first publication holds, "" for none
	}{
		{"removed", func(q *quietEnv) { q.remove("personal/notes.md") }, ""},
		{"renamed away", func(q *quietEnv) {
			if err := os.Rename(q.path("personal/notes.md"), q.path("personal/moved.md")); err != nil {
				t.Fatal(err)
			}
		}, "moved.md"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			q := newQuietEnv(t)
			c.away(q)
			q.after(time.Second)
			q.after(defaultTiming.quiet)
			if len(q.plane.published) != 1 {
				t.Fatalf("%d publications after the quiet time", len(q.plane.published))
			}
			first := q.plane.sentFiles(t, 0)
			if _, there := first["notes.md"]; there {
				t.Fatal("notes.md is still in the first publication")
			}
			if _, there := first[c.sent]; c.sent != "" && !there {
				t.Fatalf("%s is not in the first publication", c.sent)
			}
			writeInPlace(t, q.path("personal/notes.md"), "made again\n")
			q.after(time.Second)
			q.after(defaultTiming.unsure - time.Second)
			if len(q.plane.published) != 1 {
				t.Fatalf("%d publications before the new file is ripe", len(q.plane.published))
			}
			q.after(time.Second)
			q.wantSent("notes.md", "", "made again\n")
		})
	}
}
