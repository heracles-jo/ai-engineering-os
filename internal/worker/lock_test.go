//go:build unix

package worker

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// The fifth review's M-12, as a kind: every command that reads worker.json
// with what it names, or changes either, goes through the lock of the
// state directory. While a command holds it exclusively (enroll,
// trust-server), every other one waits and then gives up with
// ErrStateBusy, having sent nothing and changed nothing. While one holds
// it shared (a reader), the readers go on and the writers wait.
func TestEveryCommandOfAStateDirectoryTakesItsLock(t *testing.T) {
	p := startPlane(t)
	dir := p.enroll()
	wait := stateLockWait
	stateLockWait = 200 * time.Millisecond
	t.Cleanup(func() { stateLockWait = wait })

	for _, exclusive := range []bool{true, false} {
		held := map[bool]string{true: "held by a writer", false: "held by a reader"}[exclusive]
		unlock, err := lockState(dir, exclusive)
		if err != nil {
			t.Fatal(err)
		}
		record, before, sent := readFile(t, filepath.Join(dir, stateFile)), files(t, dir), len(p.seen())
		readers := map[bool]error{true: ErrStateBusy, false: nil}[exclusive]

		if _, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile, Replace: true}); !errors.Is(err, ErrStateBusy) {
			t.Errorf("%s: enroll --replace: %v, want ErrStateBusy", held, err)
		}
		if _, err := TrustServer(ctx, dir, ""); !errors.Is(err, ErrStateBusy) {
			t.Errorf("%s: trust-server: %v, want ErrStateBusy", held, err)
		}
		if _, err := ReadStatus(ctx, dir); !errors.Is(err, readers) {
			t.Errorf("%s: status: %v, want %v", held, err, readers)
		}
		if _, _, _, err := enrolled(ctx, dir, time.Now); !errors.Is(err, readers) {
			t.Errorf("%s: what run and the config commands read: %v, want %v", held, err, readers)
		}
		if exclusive {
			// A run that does not wait for the lock would connect and go
			// on: give it a deadline, so that is a failure and not a hang.
			bounded, cancel := context.WithTimeout(ctx, 10*time.Second)
			err := Run(bounded, RunOptions{StateDir: dir})
			cancel()
			if !errors.Is(err, ErrStateBusy) {
				t.Errorf("%s: run: %v, want ErrStateBusy", held, err)
			}
			if _, err := ReadConfigHistory(ctx, dir, false, 1); !errors.Is(err, ErrStateBusy) {
				t.Errorf("%s: config history: %v, want ErrStateBusy", held, err)
			}
		}
		if len(p.seen()) != sent || readFile(t, filepath.Join(dir, stateFile)) != record || !reflect.DeepEqual(files(t, dir), before) {
			t.Errorf("%s: the commands sent %d requests and left %v (was %v)", held, len(p.seen())-sent, files(t, dir), before)
		}
		unlock()
	}

	// Once it is let go, they go on.
	if _, err := TrustServer(ctx, dir, ""); err != nil {
		t.Fatalf("trust-server once the lock is free: %v", err)
	}
	if _, err := ReadStatus(ctx, dir); err != nil {
		t.Fatalf("status once the lock is free: %v", err)
	}
}
