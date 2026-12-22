// Package dirlock is the advisory lock of a directory that cooperating
// processes hold while they read, decide and write what is in it
// (ADR-031): the Worker's state directory, the gateway's certificate
// directory. Waiting for it ends with the context.
package dirlock

import (
	"context"
	"errors"
	"time"
)

// ErrBusy is returned by Lock when ctx ended before the lock was free.
var ErrBusy = errors.New("dirlock: another process holds the lock of the directory")

// retry is how long Lock waits between two tries. Tests shorten it.
var retry = 20 * time.Millisecond

// Lock takes the lock of dir and returns what releases it. It tries
// without blocking and tries again until it has the lock or ctx ends, so
// that waiting for a process that holds it for long ends when the caller
// stops. A directory that does not exist is os.ErrNotExist. On Windows,
// where a directory cannot be locked, the lock is that of the empty file
// file in dir, which stays; elsewhere file is not used.
func Lock(ctx context.Context, dir, file string) (unlock func(), err error) {
	l, err := open(dir, file)
	if err != nil {
		return nil, err
	}
	for {
		ok, err := l.try()
		if err != nil {
			l.close()
			return nil, err
		}
		if ok {
			return l.release, nil
		}
		select {
		case <-ctx.Done():
			l.close()
			return nil, ErrBusy
		case <-time.After(retry):
		}
	}
}
