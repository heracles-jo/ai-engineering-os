package worker

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
)

// lockFile is the file whose lock is the state directory's on Windows,
// where a directory cannot be locked. Elsewhere no file is left.
const lockFile = "worker.lock"

// ErrStateBusy says another aeos-worker process held the state directory
// for longer than a command waits for it.
var ErrStateBusy = errors.New("worker: another aeos-worker process holds the state directory; try again when it is done")

// commandLockWait is how long a command (enroll, trust-server) waits for
// the lock of the state directory. Tests shorten it.
var commandLockWait = time.Minute

// lockState waits for the lock of the state directory dir until ctx ends,
// and returns what releases it. Every process that writes worker.json
// holds it while it reads, decides and writes (ADR-031): the running
// Worker, trust-server and enroll. A running Worker reads worker.json,
// its certificate and its key under it too, so that what it reads is
// one enrollment. The lock is of the directory the files filepath.Join
// names in dir are in (dirlock.Dir).
func lockState(ctx context.Context, dir string) (unlock func(), err error) {
	unlock, err = dirlock.Lock(ctx, dir, lockFile)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil, ErrNotEnrolled
	case errors.Is(err, dirlock.ErrBusy):
		if ctx.Err() != nil && !errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, ctx.Err()
		}
		return nil, ErrStateBusy
	case err != nil:
		return nil, err
	}
	return unlock, nil
}

// lockForCommand is lockState for a command, which waits commandLockWait
// at most.
func lockForCommand(ctx context.Context, dir string) (func(), error) {
	ctx, cancel := context.WithTimeout(ctx, commandLockWait)
	defer cancel()
	return lockState(ctx, dir)
}
