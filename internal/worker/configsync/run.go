package configsync

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
)

// timing is how Run paces its looks (ADR-034).
type timing struct {
	// quiet is how long the glances must find the directories unchanged
	// before the look that confirms a change, and the least time between
	// a look and one for a change of the directories.
	quiet time.Duration
	// glance is the least time between two glances. Each waits glanceCost
	// times what the one before took, and never more than the interval:
	// a large directory is not walked over and over.
	glance time.Duration
	// hint is the least time between two looks for what an Awaiter said:
	// one that says "changed" at every call does not make the Worker ask
	// for the heads without pause.
	hint time.Duration
	// shortWait: an Awaiter that says "not changed" sooner than this is
	// taken as one that failed, and is not asked again before the
	// interval.
	shortWait time.Duration
}

const glanceCost = 20

var defaultTiming = timing{quiet: 2 * time.Second, glance: time.Second, hint: time.Second, shortWait: time.Second}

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
//   - when the look before left changes to be confirmed (Once publishes
//     only what two looks in a row found), once the glances found nothing
//     new for the quiet time: saves that go on put it off;
//   - when the Awaiter says a head moved, at most once in the hint time.
//
// A look that failed is followed by none of these but a new change or a
// new word of the Awaiter. While another process holds the state
// directory, or there is no store, Run looks at the interval only, and
// neither glances nor waits.
func (s *Syncer) Run(ctx context.Context) {
	tm := s.timing
	awaiter, _ := s.o.Source.(Awaiter)
	var (
		busy, unavailable bool
		next              time.Time // the look at the interval: at once, at first
		last              time.Time // when the last look ended
		mark              string    // the directories at the last glance
		glanceAt          time.Time // when the next glance is due
		dirty             bool      // a glance found a change since the last look began
		echo              bool      // dirty is only for what changed while a look ran
		changedAt         time.Time // when a glance last found a change
		hinted            bool      // the Awaiter said a head moved
		hintKey           string    // the heads it was asked on
		hintAt            time.Time // when the last look for a hint began
		call              *awaitCall
		callAt            time.Time // no wait begins before this
		callOff           bool      // the Control Plane does not wait
	)
	defer func() {
		if call != nil {
			call.stop()
		}
	}()
	glance := func() {
		began := time.Now()
		mark = s.glance()
		end := time.Now()
		glanceAt = end.Add(min(max(glanceCost*end.Sub(began), tm.glance), s.o.Interval))
	}
	glance()
	for {
		now := time.Now()
		calm := busy || unavailable
		due := !now.Before(next) ||
			(hinted && !now.Before(hintAt.Add(tm.hint))) ||
			(!calm && !now.Before(last.Add(tm.quiet)) &&
				((dirty && !s.unconfirmed) || (s.unconfirmed && !now.Before(changedAt.Add(tm.quiet)))))
		if due {
			forHint, wasEcho := hinted, dirty && echo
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
			was := mark
			glance()
			last = time.Now()
			if mark != was && !wasEcho {
				// Changed while the look ran: by the look itself (a revision
				// was applied), or by a save after it looked. One more look
				// tells, and the glances take what is there now as the
				// directories: what the look wrote is no change of theirs.
				// A look for that alone does not call for another.
				dirty, echo, changedAt = true, true, last
			}
			wait := s.o.Interval
			if unavailable {
				wait *= 20
			}
			next = last.Add(jitter(wait))
			if call != nil && call.key != headsKey(s.heads) {
				// The wait is on heads that are not the ones seen now.
				call.stop()
				call = nil
			}
			if forHint && (err != nil || headsKey(s.heads) == hintKey) {
				// The word led to no new head: the next wait begins at the
				// interval.
				callAt = last.Add(jitter(s.o.Interval))
			}
			continue
		}
		if awaiter != nil && call == nil && !callOff && !calm && !hinted && s.heads != nil && !now.Before(callAt) {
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
				soonest(later(last.Add(tm.quiet), changedAt.Add(tm.quiet)))
			case dirty:
				soonest(last.Add(tm.quiet))
			}
			if awaiter != nil && call == nil && !callOff && !hinted && s.heads != nil {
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
			switch {
			case errors.Is(a.err, ErrNoAwait):
				// An older Control Plane. Asked at the interval, as before.
				callOff = true
				s.log.Info("the Control Plane does not say when the configuration changes; it is asked at the interval")
			case a.err != nil:
				s.log.Debug("the wait for a new revision failed", "errorClass", telemetry.Class(a.err))
				callAt = end.Add(jitter(s.o.Interval))
			case a.changed:
				hinted, hintKey = true, call.key
			case end.Sub(call.began) < tm.shortWait:
				callAt = end.Add(jitter(s.o.Interval))
			}
			call = nil
		case <-timer.C:
			if !calm && !time.Now().Before(glanceAt) {
				was := mark
				glance()
				if mark != was {
					dirty, echo, changedAt = true, false, time.Now()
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

// glance returns a digest of the directories of the scopes as the names,
// kinds, sizes, modes and modification times of what is in them tell:
// nothing is read. It walks as walk does and leaves out what walk leaves
// out, and every path no revision may hold (configspec.CheckPath): a
// change there is nothing a look could publish, and an application that
// keeps its own files there does not make the Worker look again and again.
// What cannot be opened or listed is in the digest as such.
func (s *Syncer) glance() string {
	sum := sha256.New()
	for _, name := range slices.Sorted(maps.Values(kindDirs)) {
		fmt.Fprintf(sum, "scope %s\n", name)
		glanceDir(sum, filepath.Join(s.o.SyncDir, name))
	}
	return hex.EncodeToString(sum.Sum(nil))
}

func glanceDir(w io.Writer, dir string) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		fmt.Fprintf(w, "unopened %t\n", errors.Is(err, fs.ErrNotExist))
		return
	}
	defer root.Close()
	n := 0
	var walk func(dir string) bool
	walk = func(dir string) bool {
		entries, err := fs.ReadDir(root.FS(), dir)
		if err != nil {
			fmt.Fprintf(w, "unlisted %d:%s\n", len(dir), dir)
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
				fmt.Fprintln(w, "more")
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
				fmt.Fprintf(w, "gone %d:%s\n", len(name), name)
				continue
			}
			fmt.Fprintf(w, "%d:%s %v %d %d\n", len(name), name, info.Mode(), info.Size(), info.ModTime().UnixNano())
		}
		return true
	}
	walk(".")
}
