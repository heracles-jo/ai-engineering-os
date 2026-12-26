package configsync

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
)

// timing is how Run paces its looks (ADR-034).
type timing struct {
	// quiet is how long the changes of the owner's own scope must have
	// been what they are before they are published (Syncer.confirmAge),
	// how long the glances must find that scope unchanged before the look
	// that confirms them, and the least time between a look and one for a
	// change of the directories.
	quiet time.Duration
	// glance is the least time between two glances. Each waits glanceCost
	// times what the one before took, and never more than the interval:
	// a large directory is not walked over and over.
	glance time.Duration
	// hint is the least time between two looks for what an Awaiter said:
	// one that says "changed" at every call does not make the Worker ask
	// for the heads without pause. It is also how soon a wait the Control
	// Plane refused for the moment is asked for again.
	hint time.Duration
	// shortWait: an Awaiter that says "not changed" sooner than this is
	// taken as one that failed, and is not asked again before the
	// interval.
	shortWait time.Duration
	// unsure is how long a change of the owner's own scope must have been
	// what it is before it is published when it may still be being
	// written: one written where it is (in place), a new path, or one
	// whose file came from nowhere a glance saw (ADR-037 C). Only a file
	// a glance saw arrive whole, moved there from another path it saw
	// (wholeAt), is published after the quiet time. A writer that pauses
	// longer than this in the middle of a file still gets it published
	// half written (ADR-037, limit 3 of what remains).
	unsure time.Duration
	// poll is how often the heads are asked for (List, and a look when
	// they moved) while the Control Plane does not wait (ErrNoAwait: an
	// older one), ±20%, where the interval is longer: what another PC
	// published is known that soon, not at the interval (ADR-037 C). At
	// the default interval (as long) the look at the interval asks for
	// them as often, and there is no poll besides.
	poll time.Duration
	// deferMost bounds how long saves that go on in the owner's own
	// scope put off the look that confirms its changes: a look comes at
	// least every deferMost quiet times. Putting it off is an economy,
	// not the rule that keeps a half written file from being published
	// (that is Syncer.settled, at every look): a few quiet times keep a
	// directory that some program writes to all the time from being read
	// in full at every quiet time, and keep a save that ended among such
	// writes within seconds of being published, not an interval.
	deferMost int
}

const (
	glanceCost = 20
	// awaitRetries is how many waits in a row the Control Plane may
	// refuse for the moment (one of a certificate is still held, or it is
	// asked too often): after each refusal before that the next wait is
	// asked for in the hint time, after that many at the interval.
	awaitRetries = 3
	// mismatchRetries is how many looks in a row whose publication, made
	// on the same revision as the one before, met a head that had moved on
	// are followed by one a quiet time after them rather than at the
	// interval. (The first on a revision is followed by one at once.)
	mismatchRetries = 2
	// offFactor: a Control Plane that does not wait is asked again this
	// many intervals later, so that a Worker that runs on across an
	// upgrade of the Control Plane comes to use the wait.
	offFactor = 20
)

var defaultTiming = timing{quiet: 2 * time.Second, unsure: 12 * time.Second, poll: 4 * time.Second, glance: time.Second, hint: time.Second, shortWait: time.Second, deferMost: 2}

// Run looks at the heads now and then until ctx ends. A look is Once; one
// that fails is logged and a later one tries again.
//
// Between looks Run glances at the directories (names, kinds, sizes,
// modes and modification times; no content is read, but for a path a look
// found changed whose metadata changed and whose size stayed: observed
// reads it) and, where the Source is
// an Awaiter, holds one wait for the heads to move (ADR-034). It looks
//   - at the interval (±20%; twenty times it while the Control Plane has no
//     configuration store), counted from the start of the look before,
//     but not sooner after its end than it took, or the quiet time;
//   - when a glance found the directories changed, at once, but not
//     sooner than the quiet time after the look before;
//   - when the look before left changes to be confirmed, once they are old
//     enough and the glances found nothing new in the owner's own scope
//     for the quiet time; saves that go on there put it off, but for no
//     more than deferMost (2) quiet times after the look before;
//   - when the Awaiter says a head moved, at most once in the hint time.
//
// Whatever the look is for, Once publishes only changes that the look
// before found too and that are at least the quiet time old: a look for
// a hint applies a new revision at once and leaves a change of this PC
// to its time.
//
// What a look did itself is no change to look at again: where it wrote
// (applied a revision, placed or undid files: by path in the owner's own
// scope, by scope elsewhere) one more look follows, and a change after
// that one, or where it wrote nothing, is somebody's and is looked at
// soon. Where an application failed and was undone, its writes call for
// nothing: the head is tried again at the interval. A look
// that failed is followed by none of these but a new change or a new
// word of the Awaiter. While another process holds the state directory,
// or there is no store, and until the first look that follows, Run looks
// at the interval only, and neither glances nor waits.
func (s *Syncer) Run(ctx context.Context) {
	tm := s.timing
	s.confirmAge, s.unsureAge, s.groupWait = tm.quiet, tm.unsure, time.Duration(tm.deferMost)*tm.quiet
	// What the Syncer before this one, in this process, found (N4).
	if kept := s.o.Memory.take(s.o); kept != nil {
		s.ages = kept
	}
	defer func() { s.o.Memory.give(s.o, s.ages) }()
	awaiter, _ := s.o.Source.(Awaiter)
	var (
		busy, unavailable bool
		next              time.Time // the look at the interval: at once, at first
		last              time.Time // when the last look ended
		mark              glimpse   // the directories at the last glance
		glanceAt          time.Time // when the next glance is due
		dirty             bool      // a glance found a change since the last look began
		echo              bool      // dirty is only for what changed while a look ran
		changedAt         time.Time // when a glance last found the owner's own scope changed
		fresh             bool      // a glance found changed a path of it with no change waiting
		glancedFresh      bool      // the last glance did
		pollAt            time.Time // when the heads are asked for, while the Control Plane does not wait
		hinted            bool      // the Awaiter said a head moved
		hintKey           string    // the heads it was asked on
		hintAt            time.Time // when the last look for a hint began
		call              *awaitCall
		callAt            time.Time // no wait begins before this
		callOff           bool      // the Control Plane did not wait at the last call
		refused           int       // waits refused for the moment, in a row
		mismatches        int       // looks in a row whose publication on mismatchOn met a moved head
		mismatchOn        string    // the revision those publications were made on
	)
	defer func() {
		if call != nil {
			call.stop()
		}
	}()
	// glance takes a new glimpse and returns what changed in the owner's
	// own scope since the one before, by path, and whether anything did.
	// Changes found that the owner's scope had are found anew by the next
	// look (Syncer.observed): what a look found, then saw change, is not
	// the same content when a look finds it again.
	glance := func() (own map[string]string, other bool) {
		began := time.Now()
		was := mark
		mark = s.glance()
		own = mark.ownChanges(was)
		glancedFresh = s.freshIn(own)
		s.observed(mark, own)
		end := time.Now()
		glanceAt = end.Add(min(max(glanceCost*end.Sub(began), tm.glance), s.o.Interval))
		return own, mark.other != was.other
	}
	// The glances begin with the first look that follows: a Worker that
	// starts while another process holds the state directory, or without
	// a store, does not walk the directories. That look takes what is
	// there as the directories once it holds the state directory and has
	// the heads, before it looks at them: what changes after, while it
	// runs or later, is found by the glance after it. What was found
	// before, while nothing watched the directories (another process held
	// them, or there was no store), is not old: its age begins again.
	baseline := false
	s.following = func() {
		if !baseline {
			// Where a look's stamp tells a file written again (stampsTell),
			// the age of a change found before stays: a look that finds it
			// under the same stamp found a file nobody wrote since.
			if !stampsTell() {
				clear(s.ages)
			}
			clear(s.whole)
			mark = s.glance()
			s.saw = mark.view
			glanceAt = time.Now().Add(tm.glance)
			baseline = true
		}
	}
	defer func() { s.following = nil }()
	for {
		now := time.Now()
		calm := busy || unavailable || !baseline
		// When changes left to be confirmed may be looked at: old enough,
		// a quiet time after the look before, and either the owner's
		// scope quiet for that long or put off for long enough.
		confirmAt := tm.confirmAt(s.ripe, s.alone, last, changedAt)
		switch {
		case fresh:
			// A change at a path where none waits is looked at as soon
			// as one in a directory that holds none: a quiet time after
			// the look before. Its own age begins at that look, not once
			// the changes left are ripe (the unsure time, ADR-037 C).
			confirmAt = earlier(confirmAt, last.Add(tm.quiet))
		case dirty:
			// Changes of the paths that wait: a look within deferMost
			// quiet times, as saves that go on put it off.
			confirmAt = earlier(confirmAt, tm.foundAt(last, changedAt))
		}
		due := !now.Before(next) ||
			(hinted && !now.Before(hintAt.Add(tm.hint))) ||
			(!calm && dirty && !s.unconfirmed && !now.Before(last.Add(tm.quiet))) ||
			(!calm && s.unconfirmed && !now.Before(confirmAt))
		if due {
			started, forHint, wasEcho := now, hinted, dirty && echo
			if forHint {
				hintAt = now
			}
			hinted, dirty, echo, fresh = false, false, false, false
			err := s.Once(ctx)
			if s.looked != nil {
				s.looked(err)
			}
			if ctx.Err() != nil {
				return
			}
			if busy && !errors.Is(err, ErrBusy) {
				s.log.Info("the other Worker process is gone; configuration is followed again")
			}
			switch {
			case errors.Is(err, ErrBusy):
				// Said once, not at every look for as long as it lasts.
				if !busy {
					s.log.Warn("configuration is not followed while another process works with this state directory")
				}
			case errors.Is(err, ErrUnavailable):
				// Nothing to follow. Ask again, but rarely.
				s.log.Info("the Control Plane has no configuration store; configuration is not followed")
			case err != nil:
				s.log.Warn("configuration was not followed this time", "errorClass", telemetry.Class(err))
			}
			busy, unavailable = errors.Is(err, ErrBusy), errors.Is(err, ErrUnavailable)
			last = time.Now()
			if callOff {
				pollAt = last.Add(s.jitter(tm.poll))
			}
			switch {
			case busy || unavailable:
				// No glances while only the interval makes the Worker look,
				// and what was found is not watched: it is not old.
				baseline = false
				if !stampsTell() {
					clear(s.ages)
				}
			case !baseline:
				// The look did not come to the directories: the next takes
				// what is there then.
			default:
				// What changed while the look ran. Every change in the
				// owner's own scope begins the age of the changes it touches
				// again, whoever made it. A change the look did not make
				// (a path of the owner's scope it did not write; a scope it
				// did not write to) is somebody's: a look soon, as for any
				// glance. One it may have made gets one more look, but not
				// after a look that was itself that one more look, nor after
				// an application that failed and was undone, which is tried
				// again at the interval.
				own, other := glance()
				prompt, again := false, false
				judge := func(name string, theirs bool) {
					switch {
					case theirs:
						prompt = true
					case s.undone[name] || wasEcho:
					default:
						again = true
					}
				}
				if len(own) > 0 {
					changedAt = last
					mine := s.wrote[kindDirs["user"]]
					for p := range own {
						judge(kindDirs["user"], !mine[p])
					}
				}
				for kind, name := range kindDirs {
					if kind != "user" && other {
						judge(name, len(s.wrote[name]) == 0)
					}
				}
				switch {
				case prompt:
					dirty, echo, fresh = true, false, glancedFresh
				case again:
					dirty, echo = true, true
				}
			}
			wait := s.o.Interval
			if unavailable {
				wait *= 20
			}
			next = tm.nextLook(started, last, wait, s.chance())
			// A publication that met a head that moved on is tried again
			// on the head as it is then. Made on another revision than the
			// one before it that met a moved head (the head moved: another
			// PC published), at once: the next look begins as this one
			// ended, the one exception to a quiet time between looks
			// (nextLook). Each look at once needs a newer head than the
			// last mismatch was made on (another PC published in between)
			// and costs one look; nothing here bounds how many come in a
			// row while other PCs keep publishing (two PCs by turns can
			// each have a new one every quiet time and look). Made on the
			// same revision again, a quiet
			// time later, twice in a row at most, then at the interval: a
			// Control Plane that always says so, with no head to follow,
			// is not asked at once, nor every quiet time.
			switch {
			case !s.mismatched:
				mismatches, mismatchOn = 0, ""
			case mismatches > 0 && s.mismatchedOn == mismatchOn:
				mismatches++
			default:
				mismatches, mismatchOn = 1, s.mismatchedOn
			}
			switch {
			case mismatches == 1:
				next = last
			case mismatches > 1 && mismatches <= 1+mismatchRetries:
				next = earlier(next, last.Add(tm.quiet))
			}
			if call != nil && (busy || unavailable || call.key != headsKey(s.heads)) {
				// The wait is on heads that are not the ones seen now, or
				// nothing but the interval is to make the Worker look.
				call.stop()
				call = nil
			}
			if busy || unavailable {
				hinted = false
			}
			if forHint && (err != nil || headsKey(s.heads) == hintKey) {
				// The word led to no new head: the next wait begins at the
				// interval.
				callAt = last.Add(s.jitter(s.o.Interval))
			}
			continue
		}
		mayWait := awaiter != nil && call == nil && !calm && !hinted && s.heads != nil
		if mayWait && !now.Before(callAt) {
			call = s.await(ctx, awaiter)
		}
		// A Control Plane that does not wait: the heads are asked for at
		// the poll time, and a look follows when they moved, as for a
		// word of the Awaiter.
		polls := callOff && tm.poll > 0 && tm.poll < s.o.Interval && call == nil && !calm && !hinted && s.heads != nil
		if polls && !now.Before(pollAt) {
			key := headsKey(s.heads)
			if moved, err := s.headsMoved(ctx, key); err == nil && moved {
				hinted, hintKey = true, key
			} else if err != nil && ctx.Err() == nil {
				s.log.Debug("the heads could not be asked for", "errorClass", telemetry.Class(err))
			}
			pollAt = time.Now().Add(s.jitter(tm.poll))
			continue
		}

		wake := next
		soonest := func(t time.Time) {
			if t.Before(wake) {
				wake = t
			}
		}
		if hinted {
			soonest(hintAt.Add(tm.hint))
		}
		if !calm {
			soonest(glanceAt)
			switch {
			case s.unconfirmed:
				soonest(confirmAt)
			case dirty:
				soonest(last.Add(tm.quiet))
			}
			if mayWait && call == nil {
				soonest(callAt)
			}
			if polls {
				soonest(pollAt)
			}
		}
		var answers <-chan awaitAnswer
		if call != nil {
			answers = call.done
		}
		timer := time.NewTimer(max(time.Until(wake), 0))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case a := <-answers:
			timer.Stop()
			call.cancel()
			end := time.Now()
			if !errors.Is(a.err, ErrAwaitRefused) {
				// An answer, or another error, ends the run of refusals.
				refused = 0
			}
			if a.err == nil && callOff {
				callOff = false
				s.log.Info("the Control Plane says when the configuration changes again")
			}
			switch {
			case errors.Is(a.err, ErrNoAwait):
				// An older Control Plane: asked at the interval, as before,
				// and asked to wait again rarely, as it may be upgraded.
				if !callOff {
					callOff = true
					pollAt = end.Add(s.jitter(tm.poll))
					s.log.Info("the Control Plane does not say when the configuration changes; it is asked at the interval")
				}
				callAt = end.Add(s.jitter(offFactor * s.o.Interval))
			case errors.Is(a.err, ErrAwaitRefused):
				// Most likely the wait this one replaces is not over at the
				// Control Plane yet. From the awaitRetries-th refusal in a
				// row on, until a wait is answered, the next is asked for
				// at the interval.
				refused++
				if refused < awaitRetries {
					callAt = end.Add(tm.hint)
				} else {
					callAt = end.Add(s.jitter(s.o.Interval))
				}
			case a.err != nil:
				s.log.Debug("the wait for a new revision failed", "errorClass", telemetry.Class(a.err))
				callAt = end.Add(s.jitter(s.o.Interval))
			case a.changed:
				hinted, hintKey = true, call.key
			case end.Sub(call.began) < tm.shortWait:
				callAt = end.Add(s.jitter(s.o.Interval))
			}
			call = nil
		case <-timer.C:
			if !calm && !time.Now().Before(glanceAt) {
				if own, other := glance(); len(own) > 0 || other {
					dirty, echo = true, false
					fresh = fresh || glancedFresh
					if len(own) > 0 {
						changedAt = time.Now()
					}
				}
			}
		}
	}
}

// jitter is 80% to 120% of d, so that many Workers do not ask at once.
func (s *Syncer) jitter(d time.Duration) time.Duration { return spread(d, s.chance()) }

// chance is where the jitter is in its range, in [0, 1): random, but for
// a test that sets Syncer.chanceOf.
func (s *Syncer) chance() float64 {
	if s.chanceOf != nil {
		return s.chanceOf()
	}
	return rand.Float64()
}

// spread is d scaled by 80% plus 40% of f, f in [0, 1).
func spread(d time.Duration, f float64) time.Duration {
	return time.Duration(float64(d) * (0.8 + 0.4*f))
}

// nextLook is when the look at the interval (wait, spread by f) after a
// look that began at started and ended at ended comes. The interval runs
// from when the look began, so that the time a look takes does not add
// to it; but a look is followed by a pause as long as it took, and at
// least the quiet time: one that takes longer than the interval does not
// make the Worker look all the time.
func (tm timing) nextLook(started, ended time.Time, wait time.Duration, f float64) time.Time {
	return later(started.Add(spread(wait, f)), ended.Add(max(tm.quiet, ended.Sub(started))))
}

// confirmAt is when changes left to be confirmed may be looked at, a
// quiet time after the look before ended (last) at the soonest: when a
// ripe change may go alone (alone, when it is not zero), whatever is
// saved meanwhile; or when all are old enough (ripe), with either the
// owner's scope quiet for a quiet time since a glance last found it
// changed, or put off for deferMost quiet times after that look.
func (tm timing) confirmAt(ripe, alone, last, changedAt time.Time) time.Time {
	all := later(later(ripe, last.Add(tm.quiet)), earlier(changedAt.Add(tm.quiet), last.Add(time.Duration(tm.deferMost)*tm.quiet)))
	if alone.IsZero() {
		return all
	}
	return earlier(all, later(alone, last.Add(tm.quiet)))
}

// headsMoved asks the Source for the heads and says whether they are not
// key (headsKey of the heads the last look listed).
func (s *Syncer) headsMoved(ctx context.Context, key string) (bool, error) {
	listing, err := s.o.Source.List(ctx)
	if err != nil {
		return false, err
	}
	heads := map[string]string{}
	for _, sc := range listing.Scopes {
		heads[sc.ID] = ""
		if sc.Head != nil {
			heads[sc.ID] = sc.Head.ID
		}
	}
	return headsKey(heads) != key, nil
}

// freshIn says whether changed, what a glance found changed in the owner's
// own scope, holds a path where the last look found no change (found): a
// new change, not one more save of one that waits. (Its age, a glance may
// have forgotten: the path is still one that waits.)
func (s *Syncer) freshIn(changed map[string]string) bool {
	for p := range changed {
		if !strings.HasPrefix(p, notPath) && !s.found[p] {
			return true
		}
	}
	return false
}

// foundAt is when a look for what a glance found changed comes, while
// changes are left to be confirmed: a quiet time after the look before at
// the soonest, and once the owner's scope has been quiet for a quiet time
// or deferMost quiet times have passed since that look.
func (tm timing) foundAt(last, changedAt time.Time) time.Time {
	return later(last.Add(tm.quiet), earlier(changedAt.Add(tm.quiet), last.Add(time.Duration(tm.deferMost)*tm.quiet)))
}

func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func earlier(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

// awaitCall is the one wait for the heads to move that Run holds.
type awaitCall struct {
	// key is the heads it waits on (headsKey).
	key    string
	began  time.Time
	cancel context.CancelFunc
	done   chan awaitAnswer
}

type awaitAnswer struct {
	changed bool
	err     error
}

// await begins a wait on the heads of the last listing.
func (s *Syncer) await(ctx context.Context, a Awaiter) *awaitCall {
	seen := maps.Clone(s.heads)
	ctx, cancel := context.WithCancel(ctx)
	c := &awaitCall{key: headsKey(seen), began: time.Now(), cancel: cancel, done: make(chan awaitAnswer, 1)}
	go func() {
		changed, err := a.Await(ctx, seen)
		c.done <- awaitAnswer{changed: changed, err: err}
	}()
	return c
}

// stop ends the wait and returns once it has ended: there is never more
// than one.
func (c *awaitCall) stop() {
	c.cancel()
	<-c.done
}

// headsKey says heads as one text, to tell whether two are the same.
func headsKey(heads map[string]string) string {
	if heads == nil {
		return ""
	}
	sum := sha256.New()
	for _, id := range slices.Sorted(maps.Keys(heads)) {
		fmt.Fprintf(sum, "%d:%s %s\n", len(id), id, heads[id])
	}
	return hex.EncodeToString(sum.Sum(nil))
}

// glimpse is what a glance found: of the directory of the owner's own
// scope, what each path was as text, for what changed (and what could not
// be looked at, under keys that are no path), and what it knows of each
// path (view); and a digest of the rest.
type glimpse struct {
	own   map[string]string
	view  view
	other string
}

// view is what a glance knows of the paths of the owner's own scope:
// what it saw at each path it could tell of (seen), every name it found
// in a directory and whether it is a directory, as the directory says of
// it (entries: every name, whatever it is called and whether or not it
// was told of further), the directories it listed to their end (listed:
// it read them and was not stopped before their last entry by the
// limit), and the entries it found but could not tell of (unseen).
type view struct {
	seen    map[string]observation
	entries map[string]entry
	listed  map[string]bool
	unseen  map[string]bool
}

// entry is what a directory says of a name in it.
type entry int

const (
	noEntry     entry = iota
	aDirectory        // a directory (not a link to one)
	noDirectory       // anything else: nothing is under it
)

func newView() view {
	return view{seen: map[string]observation{}, entries: map[string]entry{}, listed: map[string]bool{}, unseen: map[string]bool{}}
}

// presence is what a glance knows of whether something is at a path.
type presence int

const (
	notKnown presence = iota
	nothing
	something
)

// at says what the glance knows to be at path p. The directories on its
// way decide first, from the top: an entry at one of them that is no
// directory (however it is named, and whether or not it was told of
// further), or one missing from a directory listed to its end, says
// nothing is at p; one missing from a directory not listed to its end
// says it is not known. Past them, p
// itself: what the glance saw there (an observation), something that is
// not a file it could tell of (no observation: a directory), not known
// (its entry could not be told of), nothing (its directory was listed to
// its end without it), or not known (its directory was not listed to its
// end: it could not be listed, or the glance stopped first).
func (v view) at(p string) (observation, presence) {
	dir := "."
	for i := 0; ; {
		next := strings.IndexByte(p[i:], '/')
		if next < 0 {
			break
		}
		child := p[:i+next]
		switch v.entries[child] {
		case noEntry:
			if v.listed[dir] {
				return observation{}, nothing
			}
			return observation{}, notKnown
		case noDirectory:
			return observation{}, nothing
		}
		dir, i = child, i+next+1
	}
	if o, ok := v.seen[p]; ok {
		return o, something
	}
	switch {
	case v.unseen[p]:
		return observation{}, notKnown
	case v.entries[p] != noEntry:
		return observation{}, something
	case v.listed[dir]:
		return observation{}, nothing
	}
	return observation{}, notKnown
}

// observation is what a glance saw at a path: an ordinary file as the
// look takes it (Mode().IsRegular: the setuid, setgid and sticky bits do
// not matter) and its size, or something else; and which file it is (id:
// its device and inode, "" where the Worker cannot tell) and its
// modification time.
type observation struct {
	regular bool
	size    int64
	id      string
	mtime   int64
	// stamp is the file's stamp (stampOf, all of it), as a look takes it.
	stamp string
	// sum is the SHA-256 of what a glance read in the file, as a look
	// measures it (readAt); "" where none did.
	sum string
}

// readAt is what a glance read in a file, and the stamp the file had then
// (stampOf, all of it). A glance reads a file of the owner's own scope
// when it sees it for the first time, or with another stamp than it had
// when it was read: a file it can tell from others, ordinary, and no
// larger than a revision takes (measure reads no other). What a glance
// read in a file where it was before it was moved is what the file is
// held against once it is seen in place (wholeAt, arrived). The reading
// holds for that stamp only, the inode change time included: a file
// written again to the same size with its modification time set back has
// another, and is read again (Codex round 10, R9-M3: kept for its size
// and time, a reading of half a draft passed for what the whole draft
// held). So is a file that was only moved, since a move changes the
// inode change time too: it is read where it is, and that is held
// against what it held where it was.
type readAt struct {
	sum, stamp string
}

// reading returns what glanceScope calls for every file it sees in the
// owner's own scope: it fills in what a glance read in the file, reading
// it where no glance did since it was written (readAt), and keeps that
// for the next glance.
func (s *Syncer) reading() (read func(root *os.Root, name string, o *observation), done func()) {
	next := map[string]readAt{}
	read = func(root *os.Root, name string, o *observation) {
		if !o.regular || o.id == "" {
			return
		}
		had, ok := next[o.id]
		if !ok {
			had, ok = s.read[o.id]
		}
		if !ok || had.stamp != o.stamp {
			had = readAt{stamp: o.stamp}
			if sum, _, err := (tree{root: root}).measure(name); err == nil && sum != unsafe && sum != absent {
				had.sum = sum
			}
		}
		if had.sum != "" {
			next[o.id] = had
		}
		o.sum = had.sum
	}
	return read, func() { s.read = next }
}

// ownChanges returns the keys of the owner's own scope that are not what
// they were in was, with what g found there ("" for nothing).
func (g glimpse) ownChanges(was glimpse) map[string]string {
	out := map[string]string{}
	for k, v := range g.own {
		if w, ok := was.own[k]; !ok || w != v {
			out[k] = v
		}
	}
	for k := range was.own {
		if _, ok := g.own[k]; !ok {
			out[k] = ""
		}
	}
	return out
}

func (g glimpse) same(o glimpse) bool {
	return g.other == o.other && maps.Equal(g.own, o.own)
}

// notPath begins every key of a glimpse that is no path: a path never
// does.
const notPath = "\x00"

// glance returns what the directories of the scopes hold as the names,
// kinds, sizes, modes, modification times and, where the system tells
// them, inode numbers and inode change times of what is in them tell:
// nothing is read. A write that keeps the size, the mode and the
// modification time of a file still changes its inode change time, or
// its inode when it replaces the file; a read changes neither. It walks
// as walk does and leaves out what walk leaves out, and every path no
// revision may hold (configspec.CheckPath): a change there is nothing a
// look could publish, and an application that keeps its own files there
// does not make the Worker look again and again. What cannot be opened or
// listed is in the glimpse as such.
//
// It keeps to the directory to apply to as a look does: the directory
// and the directory of each scope are opened only when they are
// directories and no links, and are the directories that were checked
// (os.SameFile), so that one swapped for a link meanwhile is not walked
// either. A link at the place of either is nothing to glance at.
func (s *Syncer) glance() (out glimpse) {
	if s.glanced != nil {
		defer s.glanced(&out)
	}
	out = glimpse{own: map[string]string{}, view: newView()}
	top, err := openReal(nil, s.o.SyncDir)
	if top != nil {
		defer top.Close()
	}
	for _, name := range slices.Sorted(maps.Values(kindDirs)) {
		if name == kindDirs["user"] {
			emit := func(k, v string) { out.own[k] = v }
			if err != nil {
				emit(notPath+"directory", "none")
			} else {
				read, done := s.reading()
				glanceScope(emit, &out.view, top, name, s.glanceLimit, read)
				done()
			}
			continue
		}
		sum := sha256.New()
		emit := func(k, v string) { fmt.Fprintf(sum, "%d:%s %s\n", len(k), k, v) }
		if err != nil {
			emit(notPath+"directory", "none")
		} else {
			glanceScope(emit, nil, top, name, s.glanceLimit, nil)
		}
		out.other += hex.EncodeToString(sum.Sum(nil))
	}
	return out
}

// openReal opens dir, under parent when it is given, as a root, when it
// is a directory and no link, and is the very directory that was looked
// at. Otherwise it returns nil and why.
func openReal(parent *os.Root, dir string) (*os.Root, error) {
	lstat, open := os.Lstat, os.OpenRoot
	if parent != nil {
		lstat, open = parent.Lstat, parent.OpenRoot
	}
	info, err := lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("configsync: not a directory")
	}
	root, err := open(dir)
	if err != nil {
		return nil, err
	}
	if opened, err := root.Stat("."); err != nil || !os.SameFile(info, opened) {
		root.Close()
		return nil, errors.New("configsync: the directory was replaced while it was opened")
	}
	return root, nil
}

// glanceScope glances at the directory of one scope, name under top: it
// emits what it finds and, with v, records what it knows of each path. It
// looks at limit entries at most (Syncer.glanceLimit). read, when given,
// is told every file recorded, to fill in what a glance read in it
// (Syncer.reading).
func glanceScope(emit func(key, value string), v *view, top *os.Root, name string, limit int, read func(*os.Root, string, *observation)) {
	root, err := openReal(top, name)
	if err != nil {
		emit(notPath+"unopened", fmt.Sprint(errors.Is(err, fs.ErrNotExist)))
		return
	}
	defer root.Close()
	n := 0
	var walk func(dir string) bool
	walk = func(dir string) bool {
		entries, err := fs.ReadDir(root.FS(), dir)
		if err != nil {
			emit(notPath+"unlisted "+dir, "")
			return true
		}
		for _, e := range entries {
			name := e.Name()
			if dir != "." {
				name = dir + "/" + name
			} else if ownName(name) {
				continue
			}
			if n++; n > limit {
				// The glance stops: this directory, and every one it is
				// in, is not listed to its end. (The look counts files
				// only: it may see further.)
				emit(notPath+"more", "")
				return false
			}
			if v != nil {
				v.entries[name] = noDirectory
				if e.IsDir() {
					v.entries[name] = aDirectory
				}
			}
			if e.IsDir() {
				// Nothing under it can be in a revision: its name, or one
				// deeper than a path may be.
				if configspec.CheckPath(name+"/x") != "" {
					continue
				}
				if !walk(name) {
					return false
				}
				continue
			}
			if configspec.CheckPath(name) != "" {
				continue
			}
			info, err := e.Info()
			if err != nil {
				// Listed, and gone or not to be told of by now: this
				// entry is not known, nothing else.
				if v != nil {
					v.unseen[name] = true
				}
				emit(notPath+"gone "+name, "")
				continue
			}
			if v != nil {
				o := observation{regular: info.Mode().IsRegular(), size: info.Size(), id: fileID(info), mtime: info.ModTime().UnixNano(), stamp: stampOf(info).all}
				if read != nil {
					read(root, name, &o)
				}
				v.seen[name] = o
			}
			emit(name, fmt.Sprintf("%v %d %d%s", info.Mode(), info.Size(), info.ModTime().UnixNano(), inode(info)))
		}
		if v != nil {
			v.listed[dir] = true
		}
		return true
	}
	walk(".")
}
