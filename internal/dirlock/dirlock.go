// Package dirlock is the advisory lock of a directory that cooperating
// processes hold while they read, decide and write what is in it
// (ADR-031): the Worker's state directory, the gateway's certificate
// directory. Waiting for it ends with the context.
package dirlock

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// ErrBusy is returned by Lock when ctx ended before the lock was free.
var ErrBusy = errors.New("dirlock: another process holds the lock of the directory")

// retry is how long Lock waits between two tries. Tests shorten it.
var retry = 20 * time.Millisecond

// Dir is the directory a command was given, as the command uses it from
// then on: cleaned, and nothing else (the fourth review's A-N14, A-N15,
// B-M5, B-M13–M15). Every command of aeos-worker and aeos-controlplane
// that takes a directory calls it once, where it reads its arguments, and
// the code below names the lock and every file in the directory from what
// it returns. Symbolic links are not resolved: a file is filepath.Join of
// the directory and its name, which is cleaned the same way, so "d/link/.."
// is d for the lock as for the files, as it was for the files before the
// lock existed. Links are followed where the system follows them, at each
// opening.
func Dir(arg string) string { return filepath.Clean(arg) }

// Lock takes the lock of dir and returns what releases it. It tries
// without blocking and tries again until it has the lock or ctx ends, so
// that waiting for a process that holds it for long ends when the caller
// stops. A lock that becomes free once ctx ended is not taken. dir is
// taken as Dir has it: the directory the files filepath.Join names in it
// are in. A directory that does not exist is os.ErrNotExist, and what is
// no directory is refused without waiting for it. On Windows, where a
// directory cannot be locked, the lock is that of the empty file file in
// dir, which stays; elsewhere file is not used.
func Lock(ctx context.Context, dir, file string) (unlock func(), err error) {
	l, err := open(Dir(dir), file)
	if err != nil {
		return nil, err
	}
	return l.take(ctx)
}

// Try is Lock without waiting: a lock that is not free is ErrBusy at once.
func Try(dir, file string) (unlock func(), err error) {
	l, err := open(Dir(dir), file)
	if err != nil {
		return nil, err
	}
	ok, err := l.try()
	if err == nil && ok {
		return l.release, nil
	}
	l.close()
	if err == nil {
		err = ErrBusy
	}
	return nil, err
}

// LockOpen is Lock for a directory the caller has open. The lock is that of
// d itself: no name is opened again, and what has d's name by now does not
// matter. d stays open and the caller's, and is closed after unlock. On
// Windows the lock is that of the file file in the directory that has d's
// name, and whether that still is d is for the caller to see.
func LockOpen(ctx context.Context, d *os.File, file string) (unlock func(), err error) {
	l, err := of(d, file)
	if err != nil {
		return nil, err
	}
	return l.take(ctx)
}

// take waits for the lock as Lock says.
func (l *lock) take(ctx context.Context) (unlock func(), err error) {
	for {
		ok, err := l.try()
		if err != nil {
			l.close()
			return nil, err
		}
		if ok {
			// Waiting may have outlasted the caller (the fourth review's
			// B-L12): what it would do now is for no one.
			if ctx.Err() != nil {
				l.release()
				return nil, ErrBusy
			}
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
