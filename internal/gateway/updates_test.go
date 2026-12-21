package gateway

import (
	"context"
	"log/slog"
	"net"
	"strings"
	"sync"
	"testing"

	"google.golang.org/grpc/codes"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
)

// updatingRegistry is a registry that keeps updates (ADR-031): it records
// every exchange and answers with the updates it is given.
type updatingRegistry struct {
	fakeRegistry
	umu       sync.Mutex
	exchanges []enrollment.Exchange
	updates   []enrollment.Update
	renewal   enrollment.Renewal
	err       error
}

func (u *updatingRegistry) Exchange(_ context.Context, _ enrollment.Peer, _ int64, x enrollment.Exchange) (enrollment.ExchangeResult, error) {
	u.umu.Lock()
	defer u.umu.Unlock()
	u.exchanges = append(u.exchanges, x)
	if u.err != nil {
		return enrollment.ExchangeResult{}, u.err
	}
	var out []enrollment.Update
	for _, up := range u.updates {
		if up.Seq > x.Acked {
			out = append(out, up)
		}
	}
	return enrollment.ExchangeResult{Updates: out, Renewal: u.renewal}, nil
}

func (u *updatingRegistry) seen() []enrollment.Exchange {
	u.umu.Lock()
	defer u.umu.Unlock()
	return append([]enrollment.Exchange(nil), u.exchanges...)
}

func (u *updatingRegistry) setUpdates(fn func(*updatingRegistry)) {
	u.umu.Lock()
	defer u.umu.Unlock()
	fn(u)
}

// startUpdating runs a gateway in front of reg that presents pin and
// tells next.
func startUpdating(t *testing.T, reg Registry, pin, next string) *harness {
	t.Helper()
	h := &harness{t: t, ca: newTestCA(t), logs: &syncBuffer{}}
	var err error
	if h.id, err = InitIdentity(caDir(t), testNow); err != nil {
		t.Fatal(err)
	}
	gw, err := New(Options{
		Registry: reg, Lease: testLease, HelloTimeout: testLease, MinHeartbeatInterval: 1,
		GatewayPin: pin, NextGatewayPin: next,
		Logger: slog.New(slog.NewJSONHandler(h.logs, &slog.HandlerOptions{Level: slog.LevelDebug})),
	})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	h.addr = ln.Addr().String()
	srv := gw.HTTPServer(h.addr, h.id, h.ca.pool(), nil)
	h.gw, h.srv = gw, srv
	go func() { _ = srv.ServeTLS(ln, "", "") }()
	t.Cleanup(func() { _ = srv.Close() })
	return h
}

func resumingHello(last uint64) *workerv1.WorkerEnvelope {
	env := hello(workerproto.Version)
	env.GetHello().ResumeUpdates, env.GetHello().LastControlSeq = true, last
	return env
}

func workerAck(seq, of uint64) *workerv1.WorkerEnvelope {
	return &workerv1.WorkerEnvelope{Scope: testScope, Seq: seq, Payload: &workerv1.WorkerEnvelope_Ack{Ack: &workerv1.Ack{Seq: of}}}
}

func wantUpdate(t *testing.T, s stream, seq uint64) *workerv1.ControlUpdate {
	t.Helper()
	msg, err := s.Recv()
	if err != nil {
		t.Fatalf("Recv: %v, want update %d", err, seq)
	}
	if msg.GetUpdate() == nil || msg.GetUpdate().GetSeq() != seq {
		t.Fatalf("got %v, want update %d", msg, seq)
	}
	return msg.GetUpdate()
}

const (
	testPin  = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	testNext = "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

// A stream of a Worker that keeps updates: opened, it exchanges with what
// the Worker kept; updates come after the Hello's ack, in order and once
// per stream; an ack of one sent is taken, any other ends the stream.
func TestUpdatesFollowTheHello(t *testing.T) {
	reg := &updatingRegistry{updates: []enrollment.Update{
		{Seq: 2, GatewayPin: testPin, NextGatewayPin: testNext},
		{Seq: 3, Certificate: []byte{0x30, 0x01}},
	}}
	h := startUpdating(t, reg, testPin, testNext)
	s := h.worker()
	send(t, s, resumingHello(1))
	wantAck(t, s, 1, 1)
	pins := wantUpdate(t, s, 2).GetGatewayPins()
	if pins.GetCurrent() != testPin || pins.GetNext() != testNext {
		t.Fatalf("pins: %v", pins)
	}
	if got := wantUpdate(t, s, 3).GetRenewedCertificate().GetCertificate(); string(got) != "\x30\x01" {
		t.Fatalf("certificate: %x", got)
	}
	x := reg.seen()
	if len(x) != 1 || !x[0].Opened || x[0].Acked != 1 || x[0].GatewayPin != testPin || x[0].NextGatewayPin != testNext || x[0].CSR != "" {
		t.Fatalf("the exchange of the Hello: %+v", x)
	}
	// Kept 2: taken, and 3 is not sent again on this stream.
	send(t, s, workerAck(2, 2))
	send(t, s, heartbeat(3))
	wantAck(t, s, 3, 4)
	if x := reg.seen(); len(x) != 2 || x[1].Acked != 2 || x[1].Opened {
		t.Fatalf("the exchange of the ack: %+v", x)
	}
	// A renewal request rides on a heartbeat and is exchanged.
	reg.setUpdates(func(u *updatingRegistry) { u.renewal = enrollment.RenewalIssued })
	send(t, s, &workerv1.WorkerEnvelope{Scope: testScope, Seq: 4, Payload: &workerv1.WorkerEnvelope_Heartbeat{Heartbeat: &workerv1.Heartbeat{RenewalCsr: "csr"}}})
	wantAck(t, s, 4, 5)
	waitFor(t, "the renewal exchange", func() bool { x := reg.seen(); return len(x) == 3 && x[2].CSR == "csr" && x[2].Acked == 2 })
	if !strings.Contains(h.logs.String(), "certificate renewed") || strings.Contains(h.logs.String(), "csr") {
		t.Errorf("the log of a renewal:\n%s", h.logs.String())
	}
	// 2 again, or 4 never sent: the stream ends.
	send(t, s, workerAck(5, 2))
	wantEnd(t, s, codes.InvalidArgument)

	// The next stream, after 2, gets 3 again.
	s = h.worker()
	send(t, s, resumingHello(2))
	wantAck(t, s, 1, 1)
	wantUpdate(t, s, 3)
	send(t, s, workerAck(2, 4))
	wantEnd(t, s, codes.InvalidArgument)
}

// A Worker that does not keep updates is sent none, and what it acks or
// asks for is not taken to the registry.
func TestNoUpdatesWithoutResume(t *testing.T) {
	reg := &updatingRegistry{updates: []enrollment.Update{{Seq: 1, GatewayPin: testPin}}}
	h := startUpdating(t, reg, testPin, testNext)
	s := h.worker()
	send(t, s, hello(workerproto.Version))
	wantAck(t, s, 1, 1)
	send(t, s, workerAck(2, 1))
	send(t, s, &workerv1.WorkerEnvelope{Scope: testScope, Seq: 3, Payload: &workerv1.WorkerEnvelope_Heartbeat{Heartbeat: &workerv1.Heartbeat{RenewalCsr: "csr"}}})
	wantAck(t, s, 3, 2)
	if x := reg.seen(); len(x) != 0 {
		t.Fatalf("exchanges without resume: %+v", x)
	}
	// And a registry that keeps none sends none, to a Worker that would.
	h = start(t, nil)
	s = h.worker()
	send(t, s, resumingHello(0))
	wantAck(t, s, 1, 1)
	send(t, s, heartbeat(2))
	wantAck(t, s, 2, 2)
}

// What the registry says of an exchange is the status the stream ends
// with.
func TestExchangeErrors(t *testing.T) {
	for _, c := range []struct {
		err  error
		code codes.Code
	}{
		{enrollment.ErrCursor, codes.OutOfRange},
		{enrollment.ErrSessionReplaced, codes.Aborted},
		{enrollment.ErrCertificateRejected, codes.Unauthenticated},
		{&tenant.InputError{Field: "csr", Reason: "cannot be parsed"}, codes.InvalidArgument},
		{context.DeadlineExceeded, codes.Unavailable},
	} {
		reg := &updatingRegistry{err: c.err}
		h := startUpdating(t, reg, "", "")
		s := h.worker()
		send(t, s, resumingHello(0))
		wantAck(t, s, 1, 1)
		if got := wantEnd(t, s, c.code); c.code == codes.Unavailable && strings.Contains(got, "deadline") {
			t.Errorf("the status quotes the registry's error: %q", got)
		}
	}
}

func TestNewRefusesANextPinWithoutAPin(t *testing.T) {
	if _, err := New(Options{Registry: &fakeRegistry{}, NextGatewayPin: testNext}); err == nil {
		t.Fatal("a next pin without a pin was taken")
	}
}
