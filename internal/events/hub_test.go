package events

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

func told(ch <-chan struct{}) bool {
	select {
	case _, open := <-ch:
		return open
	default:
		return false
	}
}

func closed(ch <-chan struct{}) bool {
	select {
	case _, open := <-ch:
		return !open
	default:
		return false
	}
}

func TestTheHubTellsTheReadersOfATenant(t *testing.T) {
	h := NewHub()
	a, b := tenant.ID{1}, tenant.ID{2}
	first, leaveFirst := h.Subscribe(a)
	second, leaveSecond := h.Subscribe(a)
	other, leaveOther := h.Subscribe(b)
	if h.Readers() != 3 {
		t.Fatalf("%d readers, want 3", h.Readers())
	}

	// Nobody is told before anything happens.
	if told(first) || told(second) || told(other) {
		t.Fatal("a reader was told of nothing")
	}
	// Every reader of the tenant, and no reader of another.
	h.Notify(a)
	if !told(first) || !told(second) {
		t.Fatal("a reader of the tenant was not told")
	}
	if told(other) {
		t.Fatal("a reader of another tenant was told")
	}
	// Many notices that nobody took are one, and Notify never waits.
	for i := 0; i < 100; i++ {
		h.Notify(a)
	}
	if !told(first) || told(first) {
		t.Fatal("100 notices are not one")
	}
	told(second)
	// A tenant nobody reads.
	h.Notify(tenant.ID{3})

	h.NotifyAll()
	if !told(first) || !told(second) || !told(other) {
		t.Fatal("NotifyAll left a reader out")
	}

	// One that left is not told, and leaving twice is harmless.
	leaveSecond()
	leaveSecond()
	h.Notify(a)
	if told(second) || !told(first) || h.Readers() != 2 {
		t.Fatalf("after one left: %d readers", h.Readers())
	}
	leaveFirst()
	leaveOther()
	if h.Readers() != 0 || len(h.subs) != 0 {
		t.Fatalf("%d readers and %d tenants are left", h.Readers(), len(h.subs))
	}
}

func TestClosingTheHubStopsItsReaders(t *testing.T) {
	h := NewHub()
	a := tenant.ID{1}
	ch, leave := h.Subscribe(a)
	h.Notify(a) // a notice is waiting when the hub closes
	h.Close()
	if !told(ch) || !closed(ch) {
		t.Fatal("the reader's channel was not closed")
	}
	if h.Readers() != 0 {
		t.Fatalf("%d readers after Close", h.Readers())
	}
	// All of this is harmless afterwards.
	h.Close()
	h.Notify(a)
	h.NotifyAll()
	leave()
	late, leaveLate := h.Subscribe(a)
	if !closed(late) || h.Readers() != 0 {
		t.Fatal("a reader that came after Close was not stopped")
	}
	leaveLate()
}

func TestTheNoticeNamesATenant(t *testing.T) {
	want := tenant.ID{0x01, 0x90, 0xa1, 0xb2, 0, 0, 0x70, 0, 0x80, 0, 0, 0, 0, 0, 0, 0x01}
	if got, ok := parseTenant(tenant.FormatID(want)); !ok || got != want {
		t.Fatalf("parseTenant(%q) = %v, %v", tenant.FormatID(want), got, ok)
	}
	for _, payload := range []string{
		"", "x", "0190a1b200007000800000000000000", "0190a1b2000070008000000000000001",
		"0190a1b2-0000-7000-8000-00000000000g", "0190a1b2-0000-7000-8000-0000000000011",
		"0190a1b2-0000-7000-8000-000000000001; DROP", "----0190a1b2000070008000000000000001",
		"0190A1B2-0000-7000-8000-000000000001",
	} {
		if _, ok := parseTenant(payload); ok {
			t.Errorf("parseTenant(%q) was accepted", payload)
		}
	}
}

// A listener that cannot connect keeps trying until it is told to stop,
// and says so each time.
func TestTheListenerKeepsTrying(t *testing.T) {
	h := NewHub()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var attempts atomic.Int32
	refused := errors.New("refused")
	done := make(chan error, 1)
	go func() {
		done <- h.Listen(ctx, func(context.Context) (*pgx.Conn, error) {
			if attempts.Add(1) == 2 {
				cancel()
			}
			return nil, refused
		}, nil)
	}()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) || attempts.Load() != 2 {
			t.Fatalf("Listen = %v after %d attempts", err, attempts.Load())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the listener did not stop")
	}
}
