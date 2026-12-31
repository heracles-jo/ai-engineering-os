package configsync

import (
	"testing"
	"time"
)

// The pace at the interval of the product. What the Control Plane does not take is
// sent at the interval for about five minutes, then more and more rarely, and never
// less often than once in five minutes, whatever becomes of the interval's 20 %.
func TestThePaceAtTheInterval(t *testing.T) {
	t.Parallel()
	for _, f := range []float64{0, 0.5, 0.999} {
		start := time.Now()
		at := start
		s := &Syncer{failed: Unpublished{}, retryAfter: DefaultInterval * 4 / 5, now: func() time.Time { return at }}
		var gaps []time.Duration
		for at.Sub(start) < 3*time.Hour {
			s.began = at
			s.notTaken("s", proposed{At: start.Unix()})
			s.sendLater("s", "said")
			was := at
			for at.Before(s.failed["s"].until) || at.Equal(was) {
				at = at.Add(spread(DefaultInterval, f))
			}
			gaps = append(gaps, at.Sub(was))
		}
		since, steady := time.Duration(0), 0
		for i, gap := range gaps {
			if gap > 5*time.Minute || i > 0 && gap < gaps[i-1] {
				t.Errorf("%s after the first try it waited %s, after %s", since, gap, gaps[max(i-1, 0)])
			}
			if since < steadyRetries && gap > DefaultInterval*6/5 {
				t.Errorf("%s after the first try it waited %s", since, gap)
			}
			if gap <= DefaultInterval*6/5 {
				steady++
			}
			since += gap
		}
		if last := gaps[len(gaps)-1]; last < slowestRetry {
			t.Errorf("at the end it waits %s", last)
		}
		t.Logf("%d tries at the interval, %d in three hours", steady, len(gaps))
	}
}
