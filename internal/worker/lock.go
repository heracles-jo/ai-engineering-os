package worker

import (
	"context"
	"errors"
	"os"
	"time"
)

// ErrStateBusy says another command holds the state directory: one that
// changes the enrollment (enroll, trust-server), or one that reads it while
// this one changes it.
var ErrStateBusy = errors.New("worker: another command is using this state directory (enroll or trust-server); try again when it is done")

// Every command that reads worker.json together with what it names, or
// changes either, does it holding the lock of the state directory (the
// fifth review's M-12): enroll and trust-server hold it exclusively from
// their reading of worker.json to their last write or removal, and what
// reads an enrollment to use or show it (run, the config commands,
// status) holds it shared while it reads. So no command writes back a
// worker.json it read before another command changed the enrollment, and
// none reads a worker.json and then finds its key or certificate removed
// under it.
var (
	// stateLockWait is how long a command waits for another to be done.
	// Tests shorten it.
	stateLockWait = 20 * time.Second
	// stateLockBusy is called each time the lock is found held. Tests put
	// their own here, to know that a command waits; nothing else writes it.
	stateLockBusy = func() {}
)

// withStateLock runs fn holding the lock of the state directory dir. A
// directory that does not exist holds no enrollment: ErrNotEnrolled.
func withStateLock(ctx context.Context, dir string, exclusive bool, fn func() error) error {
	until := time.Now().Add(stateLockWait)
	for {
		unlock, err := lockState(dir, exclusive)
		if err == nil {
			defer unlock()
			return fn()
		}
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotEnrolled
		}
		if !errors.Is(err, ErrStateBusy) || time.Now().After(until) {
			return err
		}
		stateLockBusy()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}
