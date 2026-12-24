package testdb

import (
	"context"
	"testing"
	"time"
)

// testing.TB includes benchmarks, which do not expose T.Deadline.
// T.Context alone is canceled at cleanup and has no test timeout.
func setupContext(t testing.TB, parent context.Context) (context.Context, context.CancelFunc) {
	if timed, ok := t.(interface{ Deadline() (time.Time, bool) }); ok {
		if end, ok := timed.Deadline(); ok {
			return context.WithDeadline(parent, end)
		}
	}
	return context.WithCancel(parent)
}
