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
	// offFactor: a Control Plane that does not wait is asked again this
	// many intervals later, so that a Worker that runs on across an
	// upgrade of the Control Plane comes to use the wait.
	offFactor = 20
)

var defaultTiming = timing{quiet: 2 * time.Second, glance: time.Second, hint: time.Second, shortWait: time.Second, deferMost: 3}

// Run looks at the heads now and then until ctx ends. A look is Once; one
// that fails is logged and a later one tries again.
//
// Between looks Run glances at the directories (names, kinds, sizes,
// modes and modification times; nothing is read) and, where the Source is
// an Awaiter, holds one wait for the heads to move (ADR-034). It looks
//   - at the interval (±20%; twenty times it while the Control Plane has no
//     configuration store), counted from the end of the look before;
//   - when a glance found the directories changed, at once, but not
//     sooner than the quiet time after the look before;
//   - when the look before left changes to be confirmed, once they are old
//     enough and the glances found nothing new in the owner's own scope
//     for the quiet time; saves that go on there put it off, but for no
//     more than deferMost (3) quiet times after the look before;
//   - when the Awaiter says a head moved, at most once in the hint time.
//
// Whatever the look is for, Once publishes only changes that the look
// before found too and that are at least the quiet time old: a look for
// a hint applies a new revision at once and leaves a change of this PC
// to its time.
//
// A look that failed is followed by none of these but a new change or a
// new word of the Awaiter. While another process holds the state
// directory, or there is no store, Run looks at the interval only, and
// neither glances nor waits.
func (s *Syncer) Run(ctx context.Context) {
	tm := s.timing
	s.confirmAge = tm.quiet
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
		hinted            bool      // the Awaiter said a head moved
		hintKey           string    // the heads it was asked on
		hintAt            time.Time // when the last look for a hint began
		call              *awaitCall
		callAt            time.Time // no wait begins before this
		callOff           bool      // the Control Plane did not wait at the last call
		refused           int       // waits refused for the moment, in a row
	)
	defer func() {
		if call != nil {
			call.stop()
		}
	}()
	// glance takes a new glimpse and returns what changed in the owner's
	// own scope since the one before, by path, and whether anything did.
	// Changes found that the owner's scope had are found anew by the next
	// look (Syncer.touched): what a look found, then saw change, is not
	// the same content when a look finds it again.
	glance := func() (own map[string]bool, changed bool) {
		began := time.Now()
		was := mark
		mark = s.glance()
		end := time.Now()
		glanceAt = end.Add(min(max(glanceCost*end.Sub(began), tm.glance), s.o.Interval))
		own = mark.ownChanges(was)
		s.touched(own)
		return own, len(own) > 0 || mark.other != was.other
	}
	glance()
	for {
		now := time.Now()
		calm := busy || unavailable
		// When changes left to be confirmed may be looked at: old enough,
		// a quiet time after the look before, and either the owner's
		// scope quiet for that long or put off for long enough.
		confirmAt := later(later(s.ripe, last.Add(tm.quiet)), earlier(changedAt.Add(tm.quiet), last.Add(time.Duration(tm.deferMost)*tm.quiet)))
		due := !now.Before(next) ||
			(hinted && !now.Before(hintAt.Add(tm.hint))) ||
			(!calm && dirty && !s.unconfirmed && !now.Before(last.Add(tm.quiet))) ||
			(!calm && s.unconfirmed && !now.Before(confirmAt))
		if due {
			forHint, wasEcho, wasCalm := hinted, dirty && echo, calm
			if forHint {
				hintAt = now
			}
			hinted, dirty, echo = false, false, false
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
			var own map[string]bool
			changed := false
			switch {
			case busy || unavailable:
				// No glances while only the interval makes the Worker look.
			case wasCalm:
				// Following again: what is there now is the directories.
				// This look found what changed meanwhile.
				mark = s.glance()
				glanceAt = time.Now().Add(tm.glance)
			default:
				own, changed = glance()
			}
			last = time.Now()
			if changed && !wasEcho {
				// Changed while the look ran: by the look itself (a revision
				// was applied), or by a save after it looked. One more look
				// tells, and the glances take what is there now as the
				// directories: what the look wrote is no change of theirs.
				// A look for that alone does not call for another.
				dirty, echo = true, true
				if len(own) > 0 {
					changedAt = last
				}
			}
			wait := s.o.Interval
			if unavailable {
				wait *= 20
			}
			next = last.Add(jitter(wait))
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
				callAt = last.Add(jitter(s.o.Interval))
			}
			continue
		}
		mayWait := awaiter != nil && call == nil && !calm && !hinted && s.heads != nil
		if mayWait && !now.Before(callAt) {
			call = s.await(ctx, awaiter)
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
			if a.err == nil || !errors.Is(a.err, ErrAwaitRefused) {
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
					s.log.Info("the Control Plane does not say when the configuration changes; it is asked at the interval")
				}
				callAt = end.Add(jitter(offFactor * s.o.Interval))
			case errors.Is(a.err, ErrAwaitRefused) && refused+1 < awaitRetries:
				// Most likely the wait this one replaces is not over at the
				// Control Plane yet. The awaitRetries-th refusal in a row
				// waits for the interval.
				refused++
				callAt = end.Add(tm.hint)
			case a.err != nil:
				s.log.Debug("the wait for a new revision failed", "errorClass", telemetry.Class(a.err))
				refused = 0
				callAt = end.Add(jitter(s.o.Interval))
			case a.changed:
				hinted, hintKey = true, call.key
			case end.Sub(call.began) < tm.shortWait:
				callAt = end.Add(jitter(s.o.Interval))
			}
			call = nil
		case <-timer.C:
			if !calm && !time.Now().Before(glanceAt) {
				if own, changed := glance(); changed {
					dirty, echo = true, false
					if len(own) > 0 {
						changedAt = time.Now()
					}
				}
			}
		}
	}
}

// jitter is 80% to 120% of d, so that many Workers do not ask at once.
func jitter(d time.Duration) time.Duration {
	return time.Duration(float64(d) * (0.8 + 0.4*rand.Float64()))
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
// scope, what each path was (and what could not be looked at, under keys
// that are no path), and a digest of the rest.
type glimpse struct {
	own   map[string]string
	other string
}

// ownChanges returns the keys of the owner's own scope that are not what
// they were in was.
func (g glimpse) ownChanges(was glimpse) map[string]bool {
	out := map[string]bool{}
	for k, v := range g.own {
		if w, ok := was.own[k]; !ok || w != v {
			out[k] = true
		}
	}
	for k := range was.own {
		if _, ok := g.own[k]; !ok {
			out[k] = true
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
func (s *Syncer) glance() glimpse {
	if s.glanced != nil {
		s.glanced()
	}
	out := glimpse{own: map[string]string{}}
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
				glanceScope(emit, top, name)
			}
			continue
		}
		sum := sha256.New()
		emit := func(k, v string) { fmt.Fprintf(sum, "%d:%s %s\n", len(k), k, v) }
		if err != nil {
			emit(notPath+"directory", "none")
		} else {
			glanceScope(emit, top, name)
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

func glanceScope(emit func(key, value string), top *os.Root, name string) {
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
			} else if name == tmpDir || name == markFile {
				continue
			}
			if n++; n > maxScanned {
				// The look says there are too many.
				emit(notPath+"more", "")
				return false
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
				emit(name, "gone")
				continue
			}
			emit(name, fmt.Sprintf("%v %d %d%s", info.Mode(), info.Size(), info.ModTime().UnixNano(), inode(info)))
		}
		return true
	}
	walk(".")
}
