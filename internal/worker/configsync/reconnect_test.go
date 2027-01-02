package configsync

import (
	"context"
	"errors"
	"math"
	"os"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// streams is a plane that a Worker follows as its client does: over one
// connection after another, a second apart, each with a Syncer of its own that is
// handed what the one before remembers. In a bubble of synctest nothing but a wait
// takes time, so what Run does is known to the nanosecond.
type streams struct {
	*plane
	e        *env
	began    time.Time
	remember Unpublished
	// tries is when each publication came, and looks, for each connection, when its
	// looks began.
	tries []time.Duration
	looks [][]time.Duration
	// meets is what the n-th try meets. It may cut the connection.
	meets func(n int) error
	cut   context.CancelFunc
	// away is when no heads are told any more, if that is ever.
	away time.Duration
}

func (s *streams) List(ctx context.Context) (Listing, error) {
	if s.away > 0 && time.Since(s.began) >= s.away {
		return Listing{}, errors.New("the heads cannot be read")
	}
	return s.plane.List(ctx)
}

func (s *streams) Publish(ctx context.Context, scopeID, parentID string, bundle []byte) (Published, error) {
	s.tries = append(s.tries, time.Since(s.began))
	if err := s.meets(len(s.tries) - 1); err != nil {
		return Published{}, err
	}
	return s.plane.Publish(ctx, scopeID, parentID, bundle)
}

// connect follows over the next connection, for so long at most, and then until
// another can be there.
func (s *streams) connect(lives time.Duration) {
	s.e.t.Helper()
	syncer, err := New(Options{StateDir: s.e.stateDir, SyncDir: s.e.syncDir, TenantID: s.tenant, Source: s, Interval: eightSeconds, Unpublished: s.remember})
	if err != nil {
		s.e.t.Fatal(err)
	}
	// A file that is put is waited for as a removal is: how long that takes is no
	// matter of the waits here.
	syncer.timing.unsure = syncer.timing.quiet
	n := len(s.looks)
	s.looks = append(s.looks, nil)
	syncer.begun = func(at time.Time) { s.looks[n] = append(s.looks[n], at.Sub(s.began)) }
	ctx, cut := context.WithTimeout(context.Background(), lives)
	defer cut()
	s.cut = cut
	syncer.Run(ctx)
	time.Sleep(time.Second)
}

// overStreams is a PC with a change that no look found yet.
func overStreams(t *testing.T) *streams {
	e, _ := changed(t)
	return &streams{plane: e.plane, e: e, began: time.Now(), remember: Unpublished{}}
}

// A try waits as long when the connection is lost as when it is not, and no longer:
// the next one looks at the end of that wait, whatever of it is left, however long it
// is, and however many connections it takes.
func TestTheWaitGoesOnOverTheNextConnection(t *testing.T) {
	t.Parallel()
	const (
		s     = time.Second
		wait  = eightSeconds * 4 / 5
		first = 2 * s // the look that finds the change, and the one that sends it
	)
	forGood := time.Hour
	other := func(until time.Duration) func(*streams) {
		return func(p *streams) {
			p.remember["another scope"] = failedProposal{said: "other", until: p.began.Add(until)}
		}
	}
	for name, c := range map[string]struct {
		// lives has how long each connection lasts that begins after the first was
		// lost in the first try; the last is there for good.
		lives []time.Duration
		// also is what else is there or happens.
		also func(*streams)
		// looks has those of each of them, up to the one that tries again, counted
		// from the first try.
		looks [][]time.Duration
	}{
		"which stays":                      {[]time.Duration{forGood}, nil, [][]time.Duration{{1 * s, 3 * s, wait}}},
		"which is lost before that":        {[]time.Duration{4 * s, forGood}, nil, [][]time.Duration{{1 * s, 3 * s}, {6 * s, 8 * s}}},
		"which is lost at once":            {[]time.Duration{s / 2, s / 2, forGood}, nil, [][]time.Duration{{1 * s}, {5 * s / 2}, {4 * s, 6 * s, 8 * s}}},
		"and another scope's wait is over": {[]time.Duration{forGood}, other(0), [][]time.Duration{{1 * s, 3 * s, wait}}},
		"and another scope's ends sooner":  {[]time.Duration{forGood}, other(first + 4*s), [][]time.Duration{{1 * s, 3 * s, wait}}},
		"and something else calls for a look": {[]time.Duration{forGood}, func(p *streams) {
			time.AfterFunc(first+7*s/2, func() {
				if err := os.MkdirAll(p.e.path("shared/more"), 0o700); err != nil {
					t.Error(err)
				}
			})
		}, [][]time.Duration{{1 * s, 3 * s, 5 * s, 7 * s}}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				p := overStreams(t)
				p.meets = func(n int) error {
					if p.cut(); n == 0 {
						return errServerFault
					}
					return nil
				}
				if c.also != nil {
					c.also(p)
				}
				p.connect(forGood)
				for _, lives := range c.lives {
					p.connect(lives)
				}
				last := c.looks[len(c.looks)-1]
				if want := []time.Duration{first, first + last[len(last)-1]}; !slices.Equal(p.tries, want) {
					t.Errorf("tried at %v, not at %v", p.tries, want)
				}
				for i, want := range c.looks {
					var got []time.Duration
					for _, at := range p.looks[i+1] {
						got = append(got, at-first)
					}
					if !slices.Equal(got, want) {
						t.Errorf("connection %d looked %v after the first try, not %v", i+1, got, want)
					}
				}
			})
		})
	}
}

// Three connections that are lost in a publication, each in the next try, keep a
// change for three waits: it goes 21.2 seconds after the look that finds it.
func TestThreeLostConnectionsKeepAChangeForThreeWaits(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		p := overStreams(t)
		head := p.e.personal.Head.Seq
		p.meets = func(n int) error {
			if n < 3 {
				p.cut()
				return errServerFault
			}
			return nil
		}
		for range 4 {
			p.connect(30 * time.Second)
		}
		const wait = eightSeconds * 4 / 5
		if want := []time.Duration{2 * time.Second, 2*time.Second + wait, 2*time.Second + 2*wait, 2*time.Second + 3*wait}; !slices.Equal(p.tries, want) {
			t.Errorf("tried at %v, not at %v", p.tries, want)
		}
		if seq := p.e.personal.Head.Seq; seq != head+1 {
			t.Errorf("%d revisions of it", seq-head)
		}
	})
}

// A fault that lasts for hours. As long as the connection is there the looks come at
// the interval and the tries with them, 48 times before the wait grows. Then it is
// lost while the wait is at its longest, early, late and as it ends. On the next one
// the looks come at the interval too, but for one at the end of the wait, or a quiet
// time after the look before when that is later.
func TestTheLongestWaitGoesOnOverTheNextConnection(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		const (
			least = eightSeconds * 4 / 5
			fault = 62 // tries on the first connection
		)
		most := spread(eightSeconds, math.Nextafter(1, 0))
		p := overStreams(t)
		// How long after the last try of a connection it is lost.
		lost := []time.Duration{0, time.Minute, slowestRetry - 5*time.Second, slowestRetry - 2*time.Second}
		p.meets = func(n int) error {
			if i := n + 1 - fault; i >= 0 && i < len(lost) {
				if lost[i] == 0 {
					p.cut()
				} else {
					time.AfterFunc(lost[i], p.cut)
				}
			}
			return errServerFault
		}
		atTheInterval := func(looks []time.Duration) {
			t.Helper()
			for i := 1; i < len(looks); i++ {
				if gap := looks[i] - looks[i-1]; gap < least || gap > most {
					t.Errorf("a look comes %s after the one before", gap)
				}
			}
		}

		p.connect(2 * time.Hour)
		if len(p.tries) != fault {
			t.Fatalf("tried %d times", len(p.tries))
		}
		atTheInterval(p.looks[0][1:]) // the first of all is confirmed by the next
		wait := least
		for i := 1; i < fault; i++ {
			if i >= 48 {
				wait = min(2*wait, slowestRetry)
			}
			if gap := p.tries[i] - p.tries[i-1]; gap < wait || gap > wait+most {
				t.Errorf("try %d comes %s after the one before, the wait is %s", i+1, gap, wait)
			}
		}
		t.Logf("48 tries in %s, %d in %s, with %d looks", p.tries[47]-p.tries[0], fault, p.tries[fault-1]-p.tries[0], len(p.looks[0]))

		for i, after := range lost {
			p.connect(9 * time.Minute)
			last, looks := p.tries[fault-1+i], p.looks[i+1]
			next := p.tries[fault+i]
			at := slices.Index(looks, next)
			if at < 1 || looks[0] != last+after+time.Second || looks[1] != looks[0]+defaultTiming.quiet {
				t.Fatalf("lost %s after the try: %s after it the next one, and looks at %v", after, next-last, looks)
			}
			if want := max(last+slowestRetry, looks[at-1]+defaultTiming.quiet); next != want {
				t.Errorf("lost %s after the try: the next one comes %s after it, not %s", after, next-last, want-last)
			}
			atTheInterval(looks[1:at])
			if gap := next - looks[at-1]; gap > most {
				t.Errorf("no look for %s before that one", gap)
			}
			atTheInterval(looks[at:])
		}
		// This one is there still, and the next try is one at the interval again.
		n := len(p.tries)
		if gap := p.tries[n-1] - p.tries[n-2]; n != fault+len(lost)+1 || gap <= slowestRetry || gap > slowestRetry+most {
			t.Errorf("tried %d times, the last %s after the one before", n, gap)
		}
	})
}

// No heads are told when the wait ends, or something is applied that cannot be: the
// changes cannot be sent then, and the looks go on at the interval.
func TestAWaitThatEndsForNothingCallsForNoLook(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		p := overStreams(t)
		p.meets = func(int) error { p.cut(); return errServerFault }
		p.connect(time.Hour)
		p.away = time.Since(p.began) + 4*time.Second
		p.connect(5 * time.Minute)
		looks := p.looks[1]
		if len(looks) < 30 || looks[2] != p.tries[0]+eightSeconds*4/5 {
			t.Fatalf("tried at %v, looked at %v", p.tries, looks)
		}
		for i := 3; i < len(looks); i++ {
			if gap := looks[i] - looks[i-1]; gap < eightSeconds*4/5 {
				t.Errorf("look %d comes %s after the one before", i+1, gap)
			}
		}
		if len(p.tries) != 1 {
			t.Errorf("tried at %v", p.tries)
		}
	})
}

// Of several scopes the one that may be sent first counts, and only those whose
// failure is of a connection before.
func TestTheFirstWaitThatEndsCounts(t *testing.T) {
	t.Parallel()
	now := time.Now()
	in := func(d time.Duration) failedProposal { return failedProposal{until: now.Add(d)} }
	s := &Syncer{failed: Unpublished{"a": in(3), "b": in(2), "c": in(4), "here": in(1)}, handed: map[string]bool{"a": true, "b": true, "c": true}}
	for _, scope := range []string{"here", "a", "b", "c", "here"} {
		s.keptBack(scope)
	}
	if got := s.resume.Sub(now); got != 2 {
		t.Errorf("it looks after %d", got)
	}
}
