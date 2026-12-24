package testdb

import (
	"context"
	"testing"
	"time"
)

type timedTest struct {
	testing.TB
	end time.Time
}

func (t timedTest) Deadline() (time.Time, bool) { return t.end, true }

func TestSetupBudget(t *testing.T) {
	now := time.Now()
	for _, earlier := range []bool{true, false} {
		testEnd, parentEnd := now.Add(time.Hour), now.Add(-time.Hour)
		if earlier {
			testEnd, parentEnd = parentEnd, testEnd
		}
		parent, stop := context.WithDeadline(t.Context(), parentEnd)
		ctx, cancel := setupContext(timedTest{t, testEnd}, parent)
		end, ok := ctx.Deadline()
		err := ctx.Err()
		cancel()
		stop()
		if !ok || !end.Equal(now.Add(-time.Hour)) || err != context.DeadlineExceeded {
			t.Errorf("test deadline first=%t: deadline %v, error %v", earlier, end, err)
		}
	}
}
