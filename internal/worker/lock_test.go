package worker

import (
	"errors"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

// meanwhile has, at the n-th reading of worker.json, run start on a
// goroutine and given it a moment to finish before the reading returns.
// It returns what says whether it is over.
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
			select {
			case <-done:
			case <-time.After(200 * time.Millisecond):
			}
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
