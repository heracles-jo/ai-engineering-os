package gateway

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
)

// updatingRegistry is a registry that keeps updates (ADR-031): it records
// every activation and exchange and answers with the updates it is given.
type updatingRegistry struct {
	fakeRegistry
	umu         sync.Mutex
	activated   int
	retired     bool
	activateErr error
	exchanges   []enrollment.Exchange
	updates     []enrollment.Update
	renewal     enrollment.Renewal
	err         error
}

func (u *updatingRegistry) Activate(context.Context, enrollment.Peer, int64) (bool, error) {
	u.umu.Lock()
	defer u.umu.Unlock()
	u.activated++
	return u.retired, u.activateErr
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

func (u *updatingRegistry) activations() int {
	u.umu.Lock()
	defer u.umu.Unlock()
	return u.activated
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
		EnableWSS: true,
		Registry:  reg, Lease: testLease, HelloTimeout: testLease, MinHeartbeatInterval: 1,
		GatewayPin: pin, NextGatewayPin: next,
		Logger: slog.New(slog.NewJSONHandler(h.logs, &slog.HandlerOptions{Level: slog.LevelDebug})),
	})
	if err != nil {
		t.Fatal(err)
	}
	h.serve(gw, nil)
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

func wantPins(t *testing.T, s stream, current, next string) {
	t.Helper()
	msg, err := s.Recv()
	if err != nil {
		t.Fatalf("Recv: %v, want pins", err)
	}
	if p := msg.GetGatewayPins(); p == nil || p.GetCurrent() != current || p.GetNext() != next {
		t.Fatalf("got %v, want pins %s %s", msg, current, next)
	}
}

// A stream of a Worker that keeps updates: opened, it is activated before
// the Hello's ack; the pins of the loaded certificates follow, then the
// updates after what the Worker kept, in order and once per stream; an ack
// of one sent is taken, any other ends the stream.
func TestUpdatesFollowTheHello(t *testing.T) {
	bothTransports(t, updatesFollowHello)
}

func updatesFollowHello(t *testing.T, wss bool) {
	reg := &updatingRegistry{updates: []enrollment.Update{
		{Seq: 2, Certificate: []byte{0x30, 0x01}},
		{Seq: 5, Certificate: []byte{0x30, 0x02}},
	}}
	h := startUpdating(t, reg, testPin, testNext)
	h.wss = wss
	s := h.worker()
	send(t, s, resumingHello(1))
	wantAck(t, s, 1, 1)
	if n := reg.activations(); n != 1 {
		t.Fatalf("%d activations before the Hello's ack", n)
	}
	wantPins(t, s, testPin, testNext)
	if got := wantUpdate(t, s, 2).GetRenewedCertificate().GetCertificate(); string(got) != "\x30\x01" {
		t.Fatalf("certificate: %x", got)
	}
	wantUpdate(t, s, 5)
	x := reg.seen()
	if len(x) != 1 || x[0].Acked != 1 || x[0].CSR != "" {
		t.Fatalf("the exchange of the Hello: %+v", x)
	}
	// An update never sent on this stream (3 and 4 were skipped) is not
	// acknowledged.
	send(t, s, workerAck(2, 3))
	wantEnd(t, s, codes.InvalidArgument)

	// Kept 2: taken, and 5 is not sent again on this stream.
	s = h.worker()
	send(t, s, resumingHello(1))
	wantAck(t, s, 1, 1)
	wantPins(t, s, testPin, testNext)
	wantUpdate(t, s, 2)
	wantUpdate(t, s, 5)
	send(t, s, workerAck(2, 2))
	send(t, s, heartbeat(3))
	wantAck(t, s, 3, 5)
	waitFor(t, "the exchange of the ack", func() bool { x := reg.seen(); return len(x) == 3 && x[2].Acked == 2 })
	// A renewal request rides on a heartbeat and is exchanged.
	reg.setUpdates(func(u *updatingRegistry) { u.renewal = enrollment.RenewalIssued })
	send(t, s, &workerv1.WorkerEnvelope{Scope: testScope, Seq: 4, Payload: &workerv1.WorkerEnvelope_Heartbeat{Heartbeat: &workerv1.Heartbeat{RenewalCsr: "csr"}}})
	wantAck(t, s, 4, 6)
	waitFor(t, "the renewal exchange", func() bool { x := reg.seen(); return len(x) == 4 && x[3].CSR == "csr" && x[3].Acked == 2 })
	waitFor(t, "the log of the renewal", func() bool { return strings.Contains(h.logs.String(), "certificate renewed") })
	if strings.Contains(h.logs.String(), "csr") {
		t.Errorf("the log of a renewal quotes the request:\n%s", h.logs.String())
	}
	// 2 again: the stream ends.
	send(t, s, workerAck(5, 2))
	wantEnd(t, s, codes.InvalidArgument)
	// Acknowledging 5 alone takes what came before it.
	s = h.worker()
	send(t, s, resumingHello(1))
	wantAck(t, s, 1, 1)
	wantPins(t, s, testPin, testNext)
	wantUpdate(t, s, 2)
	wantUpdate(t, s, 5)
	send(t, s, workerAck(2, 5))
	waitFor(t, "the exchange of the ack of 5", func() bool { x := reg.seen(); return x[len(x)-1].Acked == 5 })
	send(t, s, workerAck(3, 2))
	wantEnd(t, s, codes.InvalidArgument)
}

// A gateway whose certificate is not pinned tells no pins.
func TestNoPinsFromAnOperatorCertificate(t *testing.T) {
	reg := &updatingRegistry{updates: []enrollment.Update{{Seq: 1, Certificate: []byte{0x30}}}}
	h := startUpdating(t, reg, "", "")
	s := h.worker()
	send(t, s, resumingHello(0))
	wantAck(t, s, 1, 1)
	wantUpdate(t, s, 1)
}

// A Worker that does not keep updates is activated as well, before the
// Hello's ack: a Worker of an older build that opens with a renewed
// certificate retires the old one too. It is sent no updates and no pins,
// and what it acks or asks for is not taken to the registry.
func TestNoUpdatesWithoutResume(t *testing.T) {
	bothTransports(t, noUpdatesWithoutResume)
}

func noUpdatesWithoutResume(t *testing.T, wss bool) {
	reg := &updatingRegistry{updates: []enrollment.Update{{Seq: 1, Certificate: []byte{0x30}}}, retired: true}
	h := startUpdating(t, reg, testPin, testNext)
	h.wss = wss
	s := h.worker()
	send(t, s, hello(workerproto.Version))
	wantAck(t, s, 1, 1)
	if n := reg.activations(); n != 1 {
		t.Fatalf("%d activations of a Worker that keeps no updates", n)
	}
	waitFor(t, "the log of the retirement", func() bool { return strings.Contains(h.logs.String(), "renewed certificate in use") })
	send(t, s, workerAck(2, 1))
	send(t, s, &workerv1.WorkerEnvelope{Scope: testScope, Seq: 3, Payload: &workerv1.WorkerEnvelope_Heartbeat{Heartbeat: &workerv1.Heartbeat{RenewalCsr: "csr"}}})
	wantAck(t, s, 3, 2)
	if x := reg.seen(); len(x) != 0 {
		t.Fatalf("exchanges without resume: %+v", x)
	}
	// And a registry that keeps none sends none, to a Worker that would.
	h = start(t, nil)
	h.wss = wss
	s = h.worker()
	send(t, s, resumingHello(0))
	wantAck(t, s, 1, 1)
	send(t, s, heartbeat(2))
	wantAck(t, s, 2, 2)
}

// A stream whose activation fails is not acknowledged: the Worker does not
// remove the key of the certificate it replaced.
func TestActivationFailureEndsTheStream(t *testing.T) {
	bothTransports(t, activationFailure)
}

func activationFailure(t *testing.T, wss bool) {
	for _, c := range []struct {
		err  error
		code codes.Code
	}{
		{enrollment.ErrCertificateRejected, codes.Unauthenticated},
		{enrollment.ErrSessionReplaced, codes.Aborted},
		{context.DeadlineExceeded, codes.Unavailable},
	} {
		reg := &updatingRegistry{activateErr: c.err}
		h := startUpdating(t, reg, testPin, "")
		h.wss = wss
		s := h.worker()
		send(t, s, hello(workerproto.Version))
		// The end is the first thing the Worker reads: nothing, an ack
		// least of all, comes before it.
		if msg, err := s.Recv(); err == nil || status.Code(err) != c.code {
			t.Fatalf("%v: the first answer is %v, %v; want the end with %v", c.err, msg, err, c.code)
		}
	}
}

// B-M3 and A-N3 of the second review: the answer to a heartbeat that
// carried a renewal request says whether the registry found its key spent,
// and comes after the updates that request made. Nothing else says it: a
// refusal that may pass, a request answered, a heartbeat that asked for
// nothing.
func TestTheAnswerSaysASpentKey(t *testing.T) {
	bothTransports(t, answerSaysASpentKey)
}

func answerSaysASpentKey(t *testing.T, wss bool) {
	reg := &updatingRegistry{}
	h := startUpdating(t, reg, "", "")
	h.wss = wss
	s := h.worker()
	send(t, s, resumingHello(0))
	wantAck(t, s, 1, 1)
	ask := func(seq uint64, csr string) *workerv1.WorkerEnvelope {
		return &workerv1.WorkerEnvelope{Scope: testScope, Seq: seq, Payload: &workerv1.WorkerEnvelope_Heartbeat{Heartbeat: &workerv1.Heartbeat{RenewalCsr: csr}}}
	}
	answer := func(seq uint64) *workerv1.Ack {
		t.Helper()
		msg, err := s.Recv()
		if err != nil || msg.GetAck() == nil || msg.GetAck().GetSeq() != seq {
			t.Fatalf("got %v, %v; want the ack of %d", msg, err, seq)
		}
		return msg.GetAck()
	}
	seq := uint64(1)
	for _, c := range []struct {
		renewal enrollment.Renewal
		csr     string
		spent   bool
	}{
		{enrollment.RenewalSpent, "csr", true},
		{enrollment.RenewalRefused, "csr", false},
		{enrollment.RenewalEarly, "csr", false},
		{enrollment.RenewalPending, "csr", false},
		{enrollment.RenewalSpent, "", false},
	} {
		reg.setUpdates(func(u *updatingRegistry) { u.renewal = c.renewal })
		seq++
		send(t, s, ask(seq, c.csr))
		if got := answer(seq).GetRenewalKeySpent(); got != c.spent {
			t.Fatalf("%q with %q: spent %v, want %v", c.renewal, c.csr, got, c.spent)
		}
	}
	// An issued certificate comes before the answer to its request.
	reg.setUpdates(func(u *updatingRegistry) {
		u.renewal = enrollment.RenewalIssued
		u.updates = []enrollment.Update{{Seq: 1, Certificate: []byte{0x30}}}
	})
	seq++
	send(t, s, ask(seq, "csr"))
	wantUpdate(t, s, 1)
	if answer(seq).GetRenewalKeySpent() {
		t.Fatal("an issued certificate's request said spent")
	}
}

// What the registry says of an exchange is the status the stream ends
// with.
func TestExchangeErrors(t *testing.T) {
	bothTransports(t, exchangeErrors)
}

func exchangeErrors(t *testing.T, wss bool) {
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
		h.wss = wss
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

// A Worker that takes nothing it is sent does not hold its stream, and
// what the gateway does for it, past the lease: the write that it holds
// is cut and the session closes.
func TestAWorkerThatTakesNothingLosesItsStream(t *testing.T) {
	bothTransports(t, stalledWorker)
}

func stalledWorker(t *testing.T, wss bool) {
	big := make([]byte, 8192)
	var updates []enrollment.Update
	for i := range 4000 {
		updates = append(updates, enrollment.Update{Seq: uint64(i + 1), Certificate: big})
	}
	reg := &updatingRegistry{updates: updates}
	h := startUpdating(t, reg, "", "")
	h.wss = wss
	s := h.worker()
	send(t, s, resumingHello(0))
	// Nothing is read from here on.
	deadline := time.Now().Add(2*testLease + 3*time.Second)
	for {
		if _, _, _, closed := reg.snapshot(); len(closed) == 1 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the session of a Worker that takes nothing is still open")
		}
		time.Sleep(20 * time.Millisecond)
	}
}
