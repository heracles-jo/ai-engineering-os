package configsync

import (
	"bytes"
	"context"
	"math"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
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
			if _, whole := q.syncer.whole["notes.md"]; !whole {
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
			if _, whole := q.syncer.whole["notes.md"]; whole {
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
	if _, whole := q.syncer.whole["notes.md"]; whole {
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
	q.syncer.saw = q.was.view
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

// A file saved again while its change waits is looked at within deferMost
// quiet times of that save (foundAt), not once the change it replaces is
// ripe: the unsure time of the new content begins then.
func TestRunLooksAtASaveOfAWaitingFileSoon(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	tm := testTiming
	tm.unsure = 8 * time.Second
	r := e.run("deaf", never, func(s *served) { s.tm = &tm })
	r.settle(t)
	looks := r.looked()
	writeInPlace(t, e.path("personal/notes.md"), "v2\n")
	waitFor(t, "the look that finds the first save", func() bool { return r.looked() > looks })
	looks = r.looked()
	saved := time.Now()
	writeInPlace(t, e.path("personal/notes.md"), "v3, longer\n")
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

// AT-008 with the product's own pace (ADR-037 C), the jitter of both PCs
// at its worst (the latest look at the interval, the latest wait): a file
// saved in place on one PC is applied on the other, and the other has
// said so (its report names a revision that holds the save, and the file
// holds it), within its row of the bound table of ADR-037 and within
// thirty seconds of the save. The save comes right after a look of the
// first PC; where the other looks fall is as the two PCs run (the table,
// TestTheProductsPace, takes the worst of that from Run's own times). The rows: the other PC's wait never
// answers (a lost word: it looks at the interval); its Control Plane does
// not wait; another file of the scope saved the whole time, and the word
// lost; a glance that stops before the file (its limit), and the word
// lost; and that with another file saved from just before the save
// ripens. Each takes up to half a minute.
func TestTheProductsPaceAcrossTwoPCs(t *testing.T) {
	if testing.Short() {
		t.Skip("runs at the product's pace")
	}
	t.Parallel()
	most := math.Nextafter(1, 0)
	for _, c := range []struct {
		name, how string
		truncated bool
		busyFrom  time.Duration // when another file is saved from, after the save; 0 for never
		bound     time.Duration // the row of ADR-037's table, with the work
	}{
		{"a lost word", "deaf", false, 0, 22800 * time.Millisecond},
		{"a Control Plane that does not wait", "none", false, 0, 22800 * time.Millisecond},
		{"another file saved the whole time, a lost word", "deaf", false, time.Nanosecond, 24800 * time.Millisecond},
		{"a glance that stops first, a lost word", "deaf", true, 0, 25600 * time.Millisecond},
		{"a glance that stops first, another file saved near the ripening, a lost word", "deaf", true, 14 * time.Second, 27600 * time.Millisecond},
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
			first := e.run("deaf", DefaultInterval, func(s *served) {
				s.tm, s.mu, s.chance = &tm, mu, func() float64 { return most }
				if c.truncated {
					// busy.md, and no further: notes.md is not known.
					s.glanceLimit = 1
				}
			})
			second := other.run(c.how, DefaultInterval, func(s *served) {
				s.tm, s.mu, s.chance = &tm, mu, func() float64 { return most }
			})
			first.settle(t)
			second.settle(t)
			// Saved right after a look of the first PC ended: the look that
			// finds it, where no glance does, is the latest one.
			looks := first.looked()
			waitFor(t, "a look of the first PC", func() bool { return first.looked() > looks })
			writeInPlace(t, e.path("personal/notes.md"), "v2\n")
			saved := time.Now()
			if c.busyFrom > 0 {
				ctx, stop := context.WithCancel(context.Background())
				done := make(chan struct{})
				go func() {
					// The other file's saves: the load the test runs
					// under, not a way to order it.
					defer close(done)
					select {
					case <-ctx.Done():
						return
					case <-time.After(c.busyFrom):
					}
					for i := 0; ctx.Err() == nil; i++ {
						writeInPlace(t, e.path("personal/busy.md"), string(rune('a'+i%26)))
						time.Sleep(300 * time.Millisecond)
					}
				}()
				defer func() { stop(); <-done }()
			}
			want := sha256Hex([]byte("v2\n"))
			for {
				got, err := os.ReadFile(other.path("personal/notes.md"))
				if err == nil && string(got) == "v2\n" {
					l := other.ledger(other.personal)
					said := second.count(func() int {
						for i := len(other.plane.reports) - 1; i >= 0; i-- {
							if r := other.plane.reports[i]; r.ScopeID == other.personal.ID {
								if r.AppliedRevisionID == l.RevisionID && !r.Failed {
									return 1
								}
								return 0
							}
						}
						return 0
					})
					if said == 1 && l.Files["notes.md"] == want {
						break
					}
				}
				if time.Since(saved) > 30*time.Second {
					t.Fatal("not applied and reported on the other PC thirty seconds after the save")
				}
				time.Sleep(10 * time.Millisecond)
			}
			took := time.Since(saved)
			t.Logf("saved to applied and reported on the other PC in %s (bound %s)", took.Round(10*time.Millisecond), c.bound)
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

// A glance that stopped at its limit does not know the path a file was
// seen at before: that is no evidence the file moved. A hard link made to
// a file of the scope, seen by such a glance at its new path only, waits
// the unsure time (it may still be being written through the old one).
func TestAnUnknownPathIsNoEvidenceOfAMove(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	writeInPlace(t, q.path("personal/z.md"), "half")
	for range int(defaultTiming.unsure/time.Second) + 3 {
		q.after(time.Second)
	}
	q.wantSent("z.md", "half")
	if err := os.Link(q.path("personal/z.md"), q.path("personal/a.md")); err != nil {
		t.Fatal(err)
	}
	// The glances see a.md and stop: notes.md and z.md are not known.
	q.syncer.glanceLimit = 1
	for range 4 {
		q.after(time.Second)
	}
	if n := len(q.plane.published); n != 1 {
		t.Fatalf("a.md was published %d s after it was found: %q", 4, q.plane.sentFiles(t, n-1)["a.md"])
	}
}

// Nor is a path the glance before did not know: a file there may have been
// there all along (here, a second name of it) and written in place.
func TestAPathNotKnownBeforeIsNoEvidenceOfAMove(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	writeInPlace(t, q.path("personal/z.md"), "half")
	for range int(defaultTiming.unsure/time.Second) + 3 {
		q.after(time.Second)
	}
	q.wantSent("z.md", "half")
	if err := os.Link(q.path("personal/z.md"), q.path("personal/a.md")); err != nil {
		t.Fatal(err)
	}
	// The glances see a.md and stop: z.md is not known.
	q.syncer.glanceLimit = 1
	for range 2 {
		q.after(time.Second)
	}
	// Written in place through the other name, size and time kept, and
	// that name removed; the glances see all of the directory again.
	info, err := os.Stat(q.path("personal/z.md"))
	if err != nil {
		t.Fatal(err)
	}
	writeInPlace(t, q.path("personal/a.md"), "HALF")
	if err := os.Chtimes(q.path("personal/z.md"), info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	q.remove("personal/a.md")
	q.syncer.glanceLimit = maxScanned
	sent := len(q.plane.published)
	for range 5 {
		q.after(time.Second)
	}
	if n := len(q.plane.published); n != sent {
		t.Fatalf("z.md was published within 5 s of the write: %q", q.plane.sentFiles(t, n-1)["z.md"])
	}
}

// Each ripe change goes alone by its own time: one found long before the
// rest does not take with it a removal whose new file, found with it, is
// not ripe yet.
func TestAChangeFoundEarlierDoesNotTakeTheRestWithIt(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	q.plane.publish(q.personal, map[string]string{"notes.md": "v1\n", "gone.md": "g\n"})
	q.after(time.Second)
	q.after(time.Second)
	q.wantSent("notes.md")
	writeInPlace(t, q.path("personal/early.md"), "e\n")
	q.after(time.Second) // early.md is found
	for range 7 {
		q.after(time.Second)
	}
	q.remove("personal/gone.md")
	writeInPlace(t, q.path("personal/new.md"), "n\n")
	q.after(time.Second) // 8 s on: the removal and new.md are found together
	for range 6 {
		q.after(time.Second)
	}
	// 14 s on: early.md has waited for the rest as long as it does.
	if len(q.plane.published) != 1 {
		t.Fatalf("%d publications", len(q.plane.published))
	}
	first := q.plane.sentFiles(t, 0)
	if first["early.md"] != "e\n" || first["gone.md"] != "g\n" || first["new.md"] != "" {
		t.Fatalf("the first publication holds early.md %q, gone.md %q, new.md %q; want early.md alone", first["early.md"], first["gone.md"], first["new.md"])
	}
	for range 7 {
		q.after(time.Second)
	}
	if len(q.plane.published) != 2 {
		t.Fatalf("%d publications once new.md is ripe", len(q.plane.published))
	}
	second := q.plane.sentFiles(t, 1)
	if _, there := second["gone.md"]; there || second["new.md"] != "n\n" {
		t.Fatalf("the second publication holds gone.md %v, new.md %q", there, second["new.md"])
	}
}

// Codex M1: a file a glance saw arrive whole, then written in place before
// the next look, did not arrive whole: what the look finds waits the quiet
// time of a file being written, though the glances after it stop before
// the path.
func TestAWriteInPlaceAfterAWholeArrivalIsNotTakenAsWhole(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	writeInPlace(t, q.path("personal/temp.md"), "v2\n")
	q.glance()
	if err := os.Rename(q.path("personal/temp.md"), q.path("personal/notes.md")); err != nil {
		t.Fatal(err)
	}
	q.glance()
	if _, whole := q.syncer.whole["notes.md"]; !whole {
		t.Fatal("the file that was moved is not taken as one that arrived whole")
	}
	// Before the next look: entries that sort first, and a write in place.
	if err := os.MkdirAll(q.path("personal/a/b/c"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeInPlace(t, q.path("personal/notes.md"), "half written")
	q.c.pass(time.Second)
	q.mustOnce()
	q.syncer.glanceLimit = 2
	for range 4 {
		q.after(time.Second)
	}
	for i := range q.plane.published {
		if got := q.plane.sentFiles(t, i)["notes.md"]; got == "half written" {
			t.Fatalf("published %q within 5 s of the write", got)
		}
	}
}

// Codex M2: a removal and a new file found in the same look go together,
// though a change found later keeps the rest from going all at once: the
// later one does not split them.
func TestALaterChangeDoesNotSplitWhatWasFoundTogether(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	q.remove("personal/notes.md")
	writeInPlace(t, q.path("personal/new.md"), "n\n")
	q.after(time.Second) // 0 s: found together
	for range 7 {
		q.after(time.Second)
	}
	writeInPlace(t, q.path("personal/busy.md"), "b\n")
	q.after(time.Second) // 8 s: an unrelated change is found
	for range 12 {
		q.after(time.Second)
		for i := range q.plane.published {
			sent := q.plane.sentFiles(t, i)
			_, notes := sent["notes.md"]
			if !notes && sent["new.md"] == "" {
				t.Fatalf("publication %d removes notes.md without new.md", i)
			}
		}
	}
	if len(q.plane.published) == 0 {
		t.Fatal("nothing was published")
	}
	first := q.plane.sentFiles(t, 0)
	if _, notes := first["notes.md"]; notes || first["new.md"] != "n\n" {
		t.Fatalf("the first publication holds notes.md %v, new.md %q", notes, first["new.md"])
	}
}

// Claude N6: what a glance saw arrive whole is of that arrival: once the
// change is published, it is not carried to the next save at the path.
func TestWhatArrivedWholeIsForgottenOncePublished(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	writeInPlace(t, q.path("personal/draft.md"), "v2\n")
	q.glance()
	if err := os.Rename(q.path("personal/draft.md"), q.path("personal/notes.md")); err != nil {
		t.Fatal(err)
	}
	q.glance()
	if _, whole := q.syncer.whole["notes.md"]; !whole {
		t.Fatal("the file that was moved is not taken as one that arrived whole")
	}
	for range 4 {
		q.after(time.Second)
	}
	q.wantSent("notes.md", "v2\n")
	if _, whole := q.syncer.whole["notes.md"]; whole {
		t.Fatal("what arrived whole is kept after it was published")
	}
}

// Codex R9-M3, "rename": a glance sees a draft, whole. It is moved into
// place and, before the next glance, written again there to the same
// length, its modification time set back. Nothing the file system tells
// of the file without reading it tells this from the move alone (a move
// changes the inode's time too). What the look reads is not what the
// glance read in the draft: the file did not arrive whole, and waits as a
// file that is being written.
func TestAFileWrittenAgainRightAfterItsMoveDidNotArriveWhole(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	draft, notes := q.path("personal/draft.md"), q.path("personal/notes.md")
	writeInPlace(t, draft, "done")
	info, err := os.Stat(draft)
	if err != nil {
		t.Fatal(err)
	}
	q.glance()
	if err := os.Rename(draft, notes); err != nil {
		t.Fatal(err)
	}
	writeInPlace(t, notes, "half")
	if err := os.Chtimes(notes, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if now, err := os.Stat(notes); err != nil || now.Size() != info.Size() || !now.ModTime().Equal(info.ModTime()) || !os.SameFile(now, info) {
		t.Fatalf("the file is not the draft with its size and time: the test does not run what it names (%v)", err)
	}
	q.glance()
	q.mustOnce() // the content is found
	for i := range 11 {
		q.after(time.Second)
		if n := len(q.plane.published); n != 0 {
			t.Fatalf("published %q %d s after it was found", q.plane.sentFiles(t, 0)["notes.md"], i+1)
		}
	}
	for range 4 {
		q.after(time.Second)
	}
	q.wantSent("notes.md", "half")
}

// A draft the glances saw while it was written is read again when it is
// seen with another size or time: once it is complete and moved into
// place, it arrived whole, and goes after the quiet time.
func TestADraftSeenWhileItWasWrittenArrivesWholeOnceItIsMoved(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	draft := q.path("personal/draft.md")
	writeInPlace(t, draft, "v")
	q.glance()
	writeInPlace(t, draft, "v2\n")
	q.glance()
	if err := os.Rename(draft, q.path("personal/notes.md")); err != nil {
		t.Fatal(err)
	}
	q.glance()
	q.mustOnce()
	if a := q.syncer.ages[q.personal.ID]["notes.md"]; !a.whole {
		t.Fatalf("the draft that was moved is not taken as one that arrived whole: %+v", a)
	}
	for range 4 {
		q.after(time.Second)
	}
	q.wantSent("notes.md", "v2\n")
}

// A draft no glance could read where it was, moved into place and
// written again to the same length with its time set back: the glance
// that sees it in place reads it there, and that is not what it held
// before the move. It did not arrive whole.
func TestADraftNoGlanceReadDidNotArriveWhole(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	q := newQuietEnv(t)
	draft, notes := q.path("personal/draft.md"), q.path("personal/notes.md")
	writeInPlace(t, draft, "done")
	info, err := os.Stat(draft)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(draft, 0o000); err != nil {
		t.Fatal(err)
	}
	q.glance()
	if o, seen := q.was.view.seen["draft.md"]; !seen || o.sum != "" {
		t.Fatalf("the glance read the draft (%v, %q): the test does not run what it names", seen, o.sum)
	}
	if err := os.Rename(draft, notes); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(notes, 0o644); err != nil {
		t.Fatal(err)
	}
	writeInPlace(t, notes, "half")
	if err := os.Chtimes(notes, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	q.glance()
	if o := q.was.view.seen["notes.md"]; o.sum == "" {
		t.Fatal("the glance did not read the file in place: the test does not run what it names")
	}
	if _, whole := q.syncer.whole["notes.md"]; whole {
		t.Fatal("a file no glance read before it was moved is taken as one that arrived whole")
	}
	q.mustOnce()
	for i := range 11 {
		q.after(time.Second)
		if n := len(q.plane.published); n != 0 {
			t.Fatalf("published %q %d s after it was found", q.plane.sentFiles(t, 0)["notes.md"], i+1)
		}
	}
}

// What the reading costs: a glance reads a file when it sees it for the
// first time and when it sees it with another stamp (its size, its
// times, its inode change time), and not otherwise. What the Syncer keeps
// of the first reading is changed here by the test: a glance that sees
// the file as it was gives that back, so it did not read. A change of the
// file's mode alone gives it another stamp, and it is read again (until
// 2026-12-27 a reading was kept for the size and the modification time,
// and this test said that a mode changed is no reason to read); so is
// the file written again.
func TestAGlanceReadsAFileOnceUntilItIsWrittenAgain(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	notes := q.path("personal/notes.md")
	writeInPlace(t, notes, "one\n")
	q.glance()
	seen := q.was.view.seen["notes.md"]
	if seen.sum != sha256Hex([]byte("one\n")) {
		t.Fatalf("the glance read %q in a file it saw for the first time", seen.sum)
	}
	q.syncer.read[seen.id] = readAt{sum: "kept", stamp: seen.stamp}
	q.glance()
	if got := q.was.view.seen["notes.md"].sum; got != "kept" {
		t.Fatalf("a glance read the file again though nobody touched it (it knows %q of it now)", got)
	}
	if err := os.Chmod(notes, 0o600); err != nil {
		t.Fatal(err)
	}
	q.glance()
	if got := q.was.view.seen["notes.md"].sum; got != seen.sum {
		t.Fatalf("a glance did not read a file whose stamp is another (it knows %q of it)", got)
	}
	writeInPlace(t, notes, "two!\n")
	q.glance()
	if got := q.was.view.seen["notes.md"].sum; got != sha256Hex([]byte("two!\n")) {
		t.Fatalf("a glance did not read the file that was written again (it knows %q of it)", got)
	}
}

// A glance reads no file larger than a revision takes: such a file is
// never published, and reading it would cost every glance that sees it
// written. One of exactly that size is read.
func TestAGlanceDoesNotReadAFileLargerThanARevisionTakes(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	most := bytes.Repeat([]byte("x"), configspec.MaxFileBytes)
	for name, data := range map[string][]byte{"most.md": most, "more.md": append(most[:len(most):len(most)], 'x')} {
		if err := os.WriteFile(q.path("personal/"+name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	q.glance()
	if got := q.was.view.seen["most.md"].sum; got != sha256Hex(most) {
		t.Fatalf("the glance read %q in a file of the largest size a revision takes", got)
	}
	if o, seen := q.was.view.seen["more.md"]; !seen || o.sum != "" {
		t.Fatalf("the glance read a file larger than a revision takes (seen %v, %q)", seen, o.sum)
	}
}
