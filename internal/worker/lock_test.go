package worker

import (
	"errors"
	"log/slog"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// A running Worker has its own cancellation context and real sockets,
// so it cannot run in a synctest bubble. Observe the retry select in
// dirlock.Lock, not just entry to the command. These tests run serially
// and start one competing writer. Do not dump stacks or their arguments.
func waitForStateLock(t *testing.T) {
	t.Helper()
	// This helper also runs in a file-read hook on the Worker goroutine.
	// Report a missing waiter without calling FailNow there.
	deadline := time.Now().Add(5 * time.Second)
	for !stateLockWaiting() {
		if time.Now().After(deadline) {
			t.Error("no Worker blocked in the directory lock retry select")
			return
		}
		time.Sleep(time.Millisecond)
	}
}
func stateLockWaiting() bool {
	records := make([]runtime.StackRecord, runtime.NumGoroutine()+16)
	n, ok := runtime.GoroutineProfile(records)
	if !ok {
		return false
	}
	for _, record := range records[:n] {
		frames := runtime.CallersFrames(record.Stack())
		var waiting, locked bool
		for {
			frame, more := frames.Next()
			switch {
			case frame.Function == "runtime.selectgo":
				waiting = true
			case strings.HasSuffix(frame.Function, "/dirlock.Lock"):
				locked = waiting
			case strings.HasSuffix(frame.Function, "/worker.lockState") && locked:
				return true
			}
			if !more {
				break
			}
		}
	}
	return false
}

// meanwhile starts a competing writer at the n-th read and returns
// from that read only once the writer is waiting for the lock.
func meanwhile(t *testing.T, n int32, start func()) (done chan struct{}) {
	t.Helper()
	done = make(chan struct{})
	var reads atomic.Int32
	readStateFile = func(path string) ([]byte, error) {
		raw, err := keyfile.Read(path)
		if reads.Add(1) == n {
			go func() {
				defer close(done)
				start()
			}()
			waitForStateLock(t)
		}
		return raw, err
	}
	t.Cleanup(func() { readStateFile = keyfile.Read })
	return done
}

// B-M5 of the second review, and ADR-031: the running Worker, trust-server
// and enroll each read worker.json, decide and write it holding the lock
// of the state directory. One that comes while another holds it waits, and
// then reads what the other wrote: neither writes over the other, whatever
// the order.
func TestStateWritersTakeTurns(t *testing.T) {
	operator := "sha256:" + strings.Repeat("c", 64)
	session := func(dir string) *session {
		return &session{log: slog.New(slog.DiscardHandler), stateDir: dir, state: loadedState(t, dir), now: time.Now}
	}

	t.Run("trust-server while the Worker writes", func(t *testing.T) {
		p := startPlane(t)
		dir := p.enroll()
		s := session(dir)
		var trustErr error
		done := meanwhile(t, 1, func() { _, trustErr = TrustServer(dir, operator) })
		if err := s.change(func(next *State) error { next.ControlSeq = 5; return nil }); err != nil {
			t.Fatal(err)
		}
		<-done
		if trustErr != nil {
			t.Fatal(trustErr)
		}
		if got := loadedState(t, dir); got.ServerPin != operator || got.ControlSeq != 5 {
			t.Fatalf("worker.json after both: %+v", got)
		}
	})

	t.Run("the Worker while trust-server writes", func(t *testing.T) {
		p := startPlane(t)
		dir := p.enroll()
		s := session(dir)
		var changeErr error
		done := meanwhile(t, 1, func() {
			changeErr = s.change(func(next *State) error { next.ControlSeq = 7; return nil })
		})
		if _, err := TrustServer(dir, operator); err != nil {
			t.Fatal(err)
		}
		<-done
		got := loadedState(t, dir)
		if got.ServerPin != operator {
			t.Fatalf("worker.json after both: %+v", got)
		}
		// The Worker found worker.json changed and wrote nothing, or it
		// wrote first and trust-server kept what it wrote.
		switch {
		case errors.Is(changeErr, errStateChanged) && got.ControlSeq == 0:
		case changeErr == nil && got.ControlSeq == 7:
		default:
			t.Fatalf("the Worker's change: %v; worker.json: %+v", changeErr, got)
		}
	})

	t.Run("enroll --replace while the Worker writes", func(t *testing.T) {
		p := startPlane(t)
		dir := p.enroll()
		s := session(dir)
		var replaced State
		var enrollErr error
		done := meanwhile(t, 1, func() {
			replaced, enrollErr = Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile, Replace: true})
		})
		if err := s.change(func(next *State) error { next.ControlSeq = 5; return nil }); err != nil {
			t.Fatal(err)
		}
		<-done
		if enrollErr != nil {
			t.Fatal(enrollErr)
		}
		if got := loadedState(t, dir); got.KeyID != replaced.KeyID {
			t.Fatalf("worker.json names key %s; the enrollment that replaced it, %s", got.KeyID, replaced.KeyID)
		}
		if _, _, _, err := enrolled(ctx, dir, time.Now); err != nil {
			t.Fatalf("the enrollment that replaced the one in use: %v", err)
		}
	})
}

// A manual edit does not participate in the advisory lock. A session
// that read the previous version must notice the edit before it writes.
func TestManualStateEditSurvivesChange(t *testing.T) {
	dir := t.TempDir()
	original := State{Version: stateVersion, Server: "gateway.test:443", TenantID: tenant.FormatID(testTenant), WorkerID: tenant.FormatID(testWorker), Name: "before", KeyStorage: StorageFile, KeyID: strings.Repeat("a", 32)}
	if err := saveState(dir, original); err != nil {
		t.Fatal(err)
	}
	s := &session{stateDir: dir, state: loadedState(t, dir)}
	edited := original
	edited.Name = "edited"
	if err := saveState(dir, edited); err != nil {
		t.Fatal(err)
	}
	if !s.changedOutside() {
		t.Fatal("manual edit was not noticed")
	}
	err := s.change(func(next *State) error { t.Error("ran a change against stale state"); next.ControlSeq++; return nil })
	if !errors.Is(err, errStateChanged) || !loadedState(t, dir).equal(edited) {
		t.Fatalf("change after manual edit: %v, edit preserved=%t", err, loadedState(t, dir).equal(edited))
	}
}
