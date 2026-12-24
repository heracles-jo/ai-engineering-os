package worker

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
)

// ADR-033 decision 6, as a running Worker with the default --transport
// auto does it: which transport each attempt takes, and what ends the
// Worker. The plane records every stream by transport as it reaches the
// listener; the script answers by attempt.
func TestAutoChoosesTheTransportOfEachAttempt(t *testing.T) {
	type step struct {
		tr     Transport // the transport this attempt must take
		answer func(serverStream) error
	}
	never := func(s serverStream) error { // no answer to the Hello
		for {
			if _, err := s.Recv(); err != nil {
				return err
			}
		}
	}
	ackThen := func(code codes.Code) func(serverStream) error {
		return func(s serverStream) error {
			if err := ack(s, 1); err != nil {
				return err
			}
			return status.Error(code, "after the ack")
		}
	}
	fail := func(code codes.Code) func(serverStream) error {
		return func(serverStream) error { return status.Error(code, "before the ack") }
	}
	steps := []step{
		{GRPC, fail(codes.Unavailable)},      // before the ack: the next one is WSS
		{WSS, ackThen(codes.Unavailable)},    // WSS ended: back to gRPC
		{GRPC, ackThen(codes.Unavailable)},   // after the ack: gRPC again
		{GRPC, fail(codes.Internal)},         // not a network status: gRPC again
		{GRPC, fail(codes.DeadlineExceeded)}, // the other status that falls back
		{WSS, nil},                           // the upgrade is refused: fallback exhausted
		{GRPC, never},                        // two silent intervals before the ack
		{WSS, fail(codes.PermissionDenied)},  // a refusal ends the Worker
	}
	var p *plane
	p = startScriptedBy(t, func(_ int, tr Transport, s serverStream) error {
		n := len(p.transportsSeen())
		if n > len(steps) || steps[n-1].answer == nil {
			return fmt.Errorf("attempt %d (%s) was not expected", n, tr)
		}
		return steps[n-1].answer(s)
	})
	p.set(func(p *plane) { p.wssRefused = func(n int) bool { return n == 6 } })
	r := start(t, p.enroll(), func(o *RunOptions) { o.MinBackoff, o.MaxBackoff = 5*time.Millisecond, 20*time.Millisecond })
	if err := r.wait(); !errors.Is(err, ErrRefused) {
		t.Fatalf("Run: %v, want ErrRefused; log:\n%s", err, r.logs)
	}
	var want []Transport
	for _, s := range steps {
		want = append(want, s.tr)
	}
	if got := p.transportsSeen(); !slices.Equal(got, want) {
		t.Fatalf("attempts by transport:\n got %v\nwant %v\nlog:\n%s", got, want, r.logs)
	}
}

// A refusal, or a gateway that speaks another version, ends the Worker on
// the transport it came by: auto does not try WSS after it.
func TestAutoEndsOnARefusalWithoutWSS(t *testing.T) {
	for code, want := range map[codes.Code]error{
		codes.Unauthenticated:    ErrRefused,
		codes.PermissionDenied:   ErrRefused,
		codes.FailedPrecondition: ErrIncompatible,
	} {
		t.Run(code.String(), func(t *testing.T) {
			p := startScriptedBy(t, func(int, Transport, serverStream) error {
				return status.Error(code, "the gateway speaks 9.9")
			})
			r := start(t, p.enroll(), nil)
			if err := r.wait(); !errors.Is(err, want) {
				t.Fatalf("Run: %v, want %v", err, want)
			}
			if got := p.transportsSeen(); !slices.Equal(got, []Transport{GRPC}) {
				t.Fatalf("attempts %v, want one gRPC", got)
			}
		})
	}
}

// Cancelled while it waits to try WSS, the Worker stops and tries nothing.
func TestAutoStopsWhileWaitingForWSS(t *testing.T) {
	p := startScriptedBy(t, func(int, Transport, serverStream) error { return status.Error(codes.Unavailable, "down") })
	r := start(t, p.enroll(), func(o *RunOptions) { o.MinBackoff, o.MaxBackoff = time.Hour, time.Hour })
	waitFor(t, "the wait after the first attempt", func() bool { return strings.Contains(r.logs.String(), "next attempt uses WSS") })
	r.stop()
	if got := p.transportsSeen(); !slices.Equal(got, []Transport{GRPC}) {
		t.Fatalf("attempts %v, want one gRPC", got)
	}
}

// The wait before every attempt, the one that falls back to WSS too,
// doubles up to its ceiling (ADR-033 decision 6 keeps the backoff). What
// the Worker says it waits is checked against the doubling, and what it
// did wait against the least of it: a slow machine only waits longer.
func TestAutoBacksOffAcrossTransports(t *testing.T) {
	const min, max = 20 * time.Millisecond, 80 * time.Millisecond
	p := startScriptedBy(t, func(int, Transport, serverStream) error { return status.Error(codes.Unavailable, "down") })
	p.set(func(p *plane) { p.wssRefused = func(int) bool { return true } })
	dir := p.enroll()
	r := start(t, dir, func(o *RunOptions) {
		beforeHeartbeats(o)
		o.MinBackoff, o.MaxBackoff = min, max
	})
	waitFor(t, "eight attempts", func() bool { return len(p.transportsSeen()) >= 8 })
	r.stop()
	got, times := p.transportsSeen(), p.attemptTimes()
	for i := range 8 {
		if want := []Transport{GRPC, WSS}[i%2]; got[i] != want {
			t.Fatalf("attempt %d took %s, want %s: %v", i+1, got[i], want, got)
		}
	}
	waits := saidWaits(t, r.logs.String())
	if len(waits) < 7 {
		t.Fatalf("the Worker said %d waits; log:\n%s", len(waits), r.logs)
	}
	for i, least := range []time.Duration{min, 2 * min, 4 * min, max, max, max, max} {
		if said := waits[i]; said < least*8/10 || said > least*12/10 {
			t.Errorf("wait %d said %s; want %s ±20%%", i+1, said, least)
		}
		if gap := times[i+1].Sub(times[i]); gap < least*8/10 {
			t.Errorf("attempt %d (%s) came %s after the one before; want at least %s", i+2, got[i+1], gap, least*8/10)
		}
	}
	checkRetryClock(t, dir, Auto)
}

// saidWaits are the waits the Worker logged before connecting again.
func saidWaits(t *testing.T, logs string) []time.Duration {
	t.Helper()
	var out []time.Duration
	sc := bufio.NewScanner(strings.NewReader(logs))
	for sc.Scan() {
		var line struct {
			Msg string `json:"msg"`
			In  string `json:"in"`
		}
		if json.Unmarshal(sc.Bytes(), &line) != nil || line.Msg != "disconnected; connecting again" {
			continue
		}
		d, err := time.ParseDuration(line.In)
		if err != nil {
			t.Fatalf("wait %q: %v", line.In, err)
		}
		out = append(out, d)
	}
	return out
}

// ADR-033 decision 7: a configuration command asks again over WSS only
// when the first read failed as a network fault; a refusal is final.
func TestConfigRefusalIsNotAskedAgainOverWSS(t *testing.T) {
	store := newConfigStore(t)
	p := startConfigPlane(t, store)
	dir := p.enroll()
	store.publish(configrepo.KindUser, map[string]string{"notes.md": "one\n"})
	p.reg.set(func(f *fakeRegistry) { f.verifyErr = rejected("revoked") })
	var before int
	p.set(func(p *plane) { before = p.http1Attempts })
	if _, err := ReadConfigHistory(ctx, dir, false, 10); err == nil {
		t.Fatal("a refused certificate read the history")
	}
	p.mu.Lock()
	after, h2 := p.http1Attempts, p.h2Attempts
	p.mu.Unlock()
	if after != before || h2 == 0 || slices.Contains(p.transportsSeen(), WSS) {
		t.Fatalf("HTTP/1.1 connections %d → %d, h2 %d, attempts %v: the refusal was asked again over WSS", before, after, h2, p.transportsSeen())
	}
}

// Every direct attempt fails before Hello. Alternating announcements
// over WSS must still exhaust the quick reconnect allowance, even with
// an intervening gRPC failure and its own backoff on every cycle.
func TestRapidReconnectsAcrossFallback(t *testing.T) {
	var p *plane
	p = startScriptedBy(t, func(attempt int, tr Transport, stream serverStream) error {
		if attempt > 2*(maxQuick+1) {
			return status.Error(codes.PermissionDenied, "stop")
		}
		if tr == GRPC {
			return status.Error(codes.Unavailable, "use WSS")
		}
		if err := ack(stream, helloSeq); err != nil {
			return err
		}
		pins := &workerv1.GatewayPins{Current: p.pin}
		if (attempt/2)%2 == 1 {
			pins.Next = "sha256:" + strings.Repeat("d", 64)
		}
		if err := stream.Send(&workerv1.ControlEnvelope{Seq: 2, Payload: &workerv1.ControlEnvelope_GatewayPins{GatewayPins: pins}}); err != nil {
			return err
		}
		_, err := stream.Recv()
		return err
	})
	r := start(t, p.enroll(), beforeHeartbeats)
	if err := r.wait(); !errors.Is(err, ErrRefused) {
		t.Fatalf("Run: %v", err)
	}
	got := p.transportsSeen()
	if len(got) != 2*(maxQuick+1)+1 {
		t.Fatalf("attempts %v", got)
	}
	for i, tr := range got {
		if tr != []Transport{GRPC, WSS}[i%2] {
			t.Fatalf("attempts %v", got)
		}
	}
	// Each failed gRPC attempt waits. Only the last WSS attempt waits.
	var waited []Transport
	for _, line := range strings.Split(strings.TrimSpace(r.logs.String()), "\n") {
		var entry struct {
			Msg       string
			Transport Transport
		}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatal(err)
		}
		if entry.Msg == "disconnected; connecting again" {
			waited = append(waited, entry.Transport)
		}
	}
	if !slices.Equal(waited, []Transport{GRPC, GRPC, GRPC, GRPC, WSS}) || strings.Count(r.logs.String(), "keeps changing before the gateway answers a heartbeat") != 1 {
		t.Fatalf("waits %v, log %s", waited, r.logs)
	}
}
