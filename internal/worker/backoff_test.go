package worker

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"google.golang.org/grpc/resolver"
)

// A dedicated target scheme lets the real Run loop fail before doing
// socket I/O. Resolver registration is only safe during initialization.
type downResolver struct{}

func (downResolver) Scheme() string { return "aeos-test-down" }
func (downResolver) Build(resolver.Target, resolver.ClientConn, resolver.BuildOptions) (resolver.Resolver, error) {
	return nil, errors.New("test gateway down")
}
func init() { resolver.Register(downResolver{}) }

// The test clock advances only while the Worker is blocked. Check the
// actual retry timer, including the upper bound, independently of the
// transport and scheduler overhead in the live test.
func checkRetryClock(t *testing.T, dir string, tr Transport) {
	st := loadedState(t, dir)
	st.Server = "aeos-test-down:1"
	if err := saveState(dir, st); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	synctest.Test(t, func(t *testing.T) {
		const min, max = 20 * time.Millisecond, 80 * time.Millisecond
		r := start(t, dir, func(o *RunOptions) {
			o.Now = func() time.Time { return now }
			o.Transport, o.MinBackoff, o.MaxBackoff = tr, min, max
		})
		defer r.cancel()
		for i, want := range []time.Duration{min, 2 * min, max, max, max, max, max} {
			synctest.Wait()
			waits := saidWaits(t, r.logs.String())
			if len(waits) != i+1 || waits[i] < want*8/10 || waits[i] > want*12/10 {
				t.Fatalf("retry %d: waits %v, want %v ±20%%", i+1, waits, want)
			}
			time.Sleep(waits[i] - time.Nanosecond)
			synctest.Wait()
			if len(saidWaits(t, r.logs.String())) != i+1 {
				t.Fatal("early retry")
			}
			time.Sleep(time.Nanosecond)
			synctest.Wait()
			if len(saidWaits(t, r.logs.String())) != i+2 {
				t.Fatal("late retry")
			}
		}
		r.stop()
	})
}
