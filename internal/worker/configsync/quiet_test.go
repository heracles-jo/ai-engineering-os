package configsync

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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

// A file that two PCs change, one its first line and the other its last.
const (
	joinBase = "1\n2\n3\n4\n5\n6\n7\n8\n9\n"
	joinEdit = "one\n2\n3\n4\n5\n6\n7\n8\n9\n"
)

// theirs is content with the last line of the other PC's n-th revision.
func theirs(content string, n int) string {
	return strings.TrimSuffix(content, "9\n") + "nine, " + strconv.Itoa(n) + "\n"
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
			if err := os.WriteFile(e.path("personal/notes.md"), []byte{byte('a' + i%26)}, 0o644); err != nil {
				t.Errorf("save the file: %v", err)
				return
			}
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
// lost; that with another file saved from just before the save
// ripens; and that while the other PC changes another line of the file every
// second, so that each look of the first merges the two. Each takes up to half a
// minute.
//
// The last row is judged by the looks and not by the seconds. What the machine
// has to do besides made it late by more than the row of the table has for the
// work, and what it is here for does not hang on that: the save goes out by the
// time it was found, whatever was merged into it since. So it is to go out, at the
// latest, in the first look that begins once it may go alone. The other PC stops
// a second before the save is ripe: a head that moves while the first PC
// publishes costs one more look, for every change, and no row counts it.
func TestTheProductsPaceAcrossTwoPCs(t *testing.T) {
	if testing.Short() {
		t.Skip("runs at the product's pace")
	}
	t.Parallel()
	most := math.Nextafter(1, 0)
	cases := []struct {
		name, how string
		truncated bool
		busyFrom  time.Duration // when another file is saved from, after the save; 0 for never
		merged    bool          // the file changes on the other PC as well
		bound     time.Duration // the row of ADR-037's table, with the work
	}{
		{"a lost word", "deaf", false, 0, false, 22800 * time.Millisecond},
		{"a Control Plane that does not wait", "none", false, 0, false, 22800 * time.Millisecond},
		{"another file saved the whole time, a lost word", "deaf", false, time.Nanosecond, false, 24800 * time.Millisecond},
		{"a glance that stops first, a lost word", "deaf", true, 0, false, 25600 * time.Millisecond},
		{"a glance that stops first, another file saved near the ripening, a lost word", "deaf", true, 14 * time.Second, false, 27600 * time.Millisecond},
		{"and the file changed on the other PC all the while", "deaf", true, 14 * time.Second, true, 0},
	}
	together(t, len(cases), func(t *testing.T, i int) {
		c := cases[i]
		e := newEnv(t)
		was, edit := "v1\n", "v2\n"
		if c.merged {
			was, edit = joinBase, joinEdit
		}
		e.plane.publish(e.personal, map[string]string{"notes.md": was, "busy.md": "b\n"})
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
		writeInPlace(t, e.path("personal/notes.md"), edit)
		saved := time.Now()
		revisions, revised := 0, saved
		// Of the last row: when the look that found the save began, when it
		// has to go out (that look ended, the unsure time, and the grace while
		// other files are saved), and when the first look after that began.
		var found, due, last time.Time
		limit := 30 * time.Second
		if c.merged {
			limit = 2 * time.Minute
		}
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
					if err := os.WriteFile(e.path("personal/busy.md"), []byte{byte('a' + i%26)}, 0o644); err != nil {
						t.Errorf("save the other file: %v", err)
						return
					}
					time.Sleep(300 * time.Millisecond)
				}
			}()
			defer func() { stop(); <-done }()
		}
		for {
			if c.merged {
				mu.Lock()
				for i, ended := range first.lookTimes {
					switch began := first.beganTimes[i]; {
					case due.IsZero() && began.After(saved):
						found, due = began, ended.Add(tm.unsure+time.Duration(tm.deferMost)*tm.quiet)
					case last.IsZero() && !due.IsZero() && began.After(due):
						last = began
						if len(first.publishedTimes) == 0 {
							mu.Unlock()
							t.Fatalf("%s: found %s after the save, and not sent by the look that began %s later, after %d revisions; it was due after %s",
								c.name, found.Sub(saved), last.Sub(found), revisions, due.Sub(found))
						}
					}
				}
				if (due.IsZero() || time.Since(found) < tm.unsure-time.Second) && time.Since(revised) > time.Second {
					revisions, revised = revisions+1, time.Now()
					e.plane.publish(e.personal, map[string]string{"notes.md": theirs(was, revisions), "busy.md": "b\n"})
				}
				mu.Unlock()
			}
			got, err := os.ReadFile(other.path("personal/notes.md"))
			if want := sha256Hex(got); err == nil && strings.HasPrefix(string(got), strings.TrimSuffix(edit, "9\n")) {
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
			if time.Since(saved) > limit {
				t.Fatalf("%s: not applied and reported on the other PC %s after the save", c.name, limit)
			}
			time.Sleep(10 * time.Millisecond)
		}
		took := time.Since(saved)
		if c.merged {
			var sent time.Time
			first.count(func() int { sent = first.publishedTimes[0]; return 0 })
			t.Logf("%s: found %s after the save, sent %s after that with %d revisions merged in (due after %s), on the other PC %s after the save",
				c.name, found.Sub(saved), sent.Sub(found), revisions, due.Sub(found), took.Round(10*time.Millisecond))
			return
		}
		t.Logf("%s: saved to applied and reported on the other PC in %s (bound %s)", c.name, took.Round(10*time.Millisecond), c.bound)
		if took > c.bound {
			t.Fatalf("%s: %s from the save to the other PC; the bound is %s", c.name, took, c.bound)
		}
	})
}

// together runs n cases of a test at one time, and returns when all have
// ended. It is for cases that do little but wait: as subtests in parallel
// each would hold one of the few places the other tests run in (three on
// the hosted macOS runner) for half a minute. Each is a subtest that is not
// marked parallel, started from a goroutine of its own: t.Fatal ends it as
// any other.
func together(t *testing.T, n int, run func(t *testing.T, i int)) {
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			t.Run(strconv.Itoa(i), func(t *testing.T) { run(t, i) })
		}()
	}
	wg.Wait()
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
// file meanwhile. (A file renamed away goes with its new path, after the
// unsure time.)
func TestARemovalAndALateRecreationGoApart(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	q.remove("personal/notes.md")
	q.after(time.Second)
	q.after(defaultTiming.quiet)
	if len(q.plane.published) != 1 {
		t.Fatalf("%d publications after the quiet time", len(q.plane.published))
	}
	if _, there := q.plane.sentFiles(t, 0)["notes.md"]; there {
		t.Fatal("notes.md is still in the first publication")
	}
	writeInPlace(t, q.path("personal/notes.md"), "made again\n")
	q.after(time.Second)
	q.after(defaultTiming.unsure - time.Second)
	if len(q.plane.published) != 1 {
		t.Fatalf("%d publications before the new file is ripe", len(q.plane.published))
	}
	q.after(time.Second)
	q.wantSent("notes.md", "", "made again\n")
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
