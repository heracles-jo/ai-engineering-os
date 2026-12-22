package gateway

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
	"github.com/heracles-jo/ai-engineering-os/internal/workertransport"
)

const testLease = 400 * time.Millisecond

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type harness struct {
	ln   *bufconn.Listener
	wss  bool
	t    *testing.T
	ca   *testCA
	id   *Identity
	reg  *fakeRegistry
	gw   *Server
	srv  *http.Server
	addr string
	logs *syncBuffer
}

// start runs a gateway with short timeouts.
func start(t *testing.T, api http.Handler) *harness {
	t.Helper()
	return startWith(t, api, time.Nanosecond)
}

// startWith starts a gateway that refuses heartbeats closer together than
// minBeat. The other tests send theirs as fast as they like.
func startWith(t *testing.T, api http.Handler, minBeat time.Duration) *harness {
	t.Helper()
	return startConfig(t, api, minBeat, nil)
}

// startConfig starts a gateway with a configuration store, or with none.
func startConfig(t *testing.T, api http.Handler, minBeat time.Duration, config Config) *harness {
	return startGateway(t, api, minBeat, config, true)
}

func startGateway(t *testing.T, api http.Handler, minBeat time.Duration, config Config, enableWSS bool) *harness {
	t.Helper()
	h := &harness{t: t, ca: newTestCA(t), reg: &fakeRegistry{}, logs: &syncBuffer{}}
	var err error
	if h.id, err = InitIdentity(caDir(t), testNow); err != nil {
		t.Fatal(err)
	}
	gw, err := New(Options{
		EnableWSS: enableWSS,
		Registry:  h.reg, Lease: testLease, HelloTimeout: testLease, MinHeartbeatInterval: minBeat, Config: config,
		Logger: slog.New(slog.NewJSONHandler(h.logs, &slog.HandlerOptions{Level: slog.LevelDebug})),
	})
	if err != nil {
		t.Fatal(err)
	}
	h.serve(gw, api)
	return h
}

// Exercise the production TLS listener over buffered in-memory sockets.
func (h *harness) serve(gw *Server, api http.Handler) {
	h.addr = "127.0.0.1:443"
	h.ln = bufconn.Listen(256 << 10)
	srv := gw.HTTPServer(h.addr, h.id, h.ca.pool(), api)
	h.gw, h.srv = gw, srv
	go func() { _ = srv.ServeTLS(tlsListener{h.ln}, "", "") }()
	h.t.Cleanup(func() { _ = srv.Close(); gw.CloseWSS() })
}

// net/http interrupts its pending read on Hijack and clears the deadline.
// bufconn's timeout is permanent to crypto/tls (Temporary is false).
// Give TLS the same recoverable deadline error as a TCP socket.
type tlsListener struct{ net.Listener }
type testSocket struct{ net.Conn }

func (l tlsListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return testSocket{conn}, nil
}

func (c testSocket) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	if e, ok := err.(net.Error); ok && e.Timeout() {
		return n, os.ErrDeadlineExceeded
	}
	return n, err
}

func (h *harness) dial(ctx context.Context, _, _ string) (net.Conn, error) {
	return h.ln.DialContext(ctx)
}

func (h *harness) channel(cert *tls.Certificate) (*grpc.ClientConn, error) {
	return grpc.NewClient(h.addr, grpc.WithTransportCredentials(workertransport.Credentials(h.clientTLS(cert), h.wss)),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return h.ln.DialContext(ctx) }))
}

// clientTLS trusts the gateway by its pin, as a Worker does.
func (h *harness) clientTLS(cert *tls.Certificate) *tls.Config {
	cfg := &tls.Config{
		MinVersion:         tls.VersionTLS13,
		InsecureSkipVerify: true,
		VerifyConnection: func(cs tls.ConnectionState) error {
			if Pin(cs.PeerCertificates[0]) != h.id.Pin() {
				return errors.New("not the gateway")
			}
			return nil
		},
	}
	if cert != nil {
		cfg.Certificates = []tls.Certificate{*cert}
	}
	return cfg
}

type stream = grpc.BidiStreamingClient[workerv1.WorkerEnvelope, workerv1.ControlEnvelope]

// connect opens a stream with cert, or with no certificate.
func (h *harness) connect(cert *tls.Certificate) stream {
	h.t.Helper()
	s, err := h.tryConnect(cert)
	if err != nil {
		h.t.Fatalf("Connect: %v (log: %s)", err, h.logs)
	}
	return s
}

func (h *harness) tryConnect(cert *tls.Certificate) (stream, error) {
	h.t.Helper()
	conn, err := h.channel(cert)
	if err != nil {
		h.t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	h.t.Cleanup(func() { cancel(); _ = conn.Close() })
	return workerv1.NewWorkerGatewayClient(conn).Connect(ctx)
}

func (h *harness) worker() stream {
	h.t.Helper()
	cert := h.ca.client(h.t)
	return h.connect(&cert)
}

var testScope = &workerv1.Scope{TenantId: tenant.FormatID(testTenant), WorkerId: tenant.FormatID(testWorker)}

func hello(version string) *workerv1.WorkerEnvelope {
	return &workerv1.WorkerEnvelope{Scope: testScope, Seq: 1, Payload: &workerv1.WorkerEnvelope_Hello{Hello: &workerv1.Hello{
		ProtocolVersion: version, WorkerVersion: "1.2.3", OsArch: "linux/amd64",
		CapabilityIds: []string{workerproto.CapabilityKeyWeak},
	}}}
}

func heartbeat(seq uint64) *workerv1.WorkerEnvelope {
	return &workerv1.WorkerEnvelope{Scope: testScope, Seq: seq, Payload: &workerv1.WorkerEnvelope_Heartbeat{Heartbeat: &workerv1.Heartbeat{}}}
}

func send(t *testing.T, s stream, msg *workerv1.WorkerEnvelope) {
	t.Helper()
	if err := s.Send(msg); err != nil {
		t.Fatalf("Send: %v", err)
	}
}

// wantAck reads the next message and requires it to acknowledge seq.
func wantAck(t *testing.T, s stream, seq, controlSeq uint64) {
	t.Helper()
	msg, err := s.Recv()
	if err != nil {
		t.Fatalf("Recv: %v, want an ack of %d", err, seq)
	}
	if msg.GetAck() == nil || msg.GetAck().GetSeq() != seq || msg.GetSeq() != controlSeq {
		t.Fatalf("got %v, want control message %d acknowledging %d", msg, controlSeq, seq)
	}
}

// wantEnd reads until the stream ends and requires it to end with code.
func wantEnd(t *testing.T, s stream, code codes.Code) string {
	t.Helper()
	for {
		_, err := s.Recv()
		if err == nil {
			continue
		}
		if errors.Is(err, io.EOF) {
			if code != codes.OK {
				t.Fatalf("the stream ended cleanly, want %s", code)
			}
			return ""
		}
		if status.Code(err) != code {
			t.Fatalf("the stream ended with %v, want %s", err, code)
		}
		return status.Convert(err).Message()
	}
}

func rejected(reason string) error {
	return fmt.Errorf("%w: %s", enrollment.ErrCertificateRejected, reason)
}

// AT-004, mTLS 없는 접속 거부: without a client certificate there is no
// stream, and the registry is not even asked.
func TestConnectRequiresAClientCertificate(t *testing.T) {
	h := start(t, nil)
	s := h.connect(nil)
	_ = s.Send(hello(workerproto.Version))
	wantEnd(t, s, codes.Unauthenticated)

	// A certificate of an authority the gateway does not know fails the
	// TLS handshake. In TLS 1.3 the client has finished its side of the
	// handshake before the gateway reads the certificate, so what the
	// client sees depends on timing: the gateway's alert, or a write to a
	// connection the gateway has already closed. Either way there is no
	// connection, and the gateway's own log says where it refused.
	stranger := newTestCA(t).client(t)
	if s, err := h.tryConnect(&stranger); err == nil {
		_ = s.Send(hello(workerproto.Version))
		wantEnd(t, s, codes.Unavailable)
	} else if status.Code(err) != codes.Unavailable {
		t.Fatalf("a certificate of another authority: %v, want no connection", err)
	}
	waitFor(t, "the gateway to refuse the certificate in the handshake", func() bool {
		logs := h.logs.String()
		return strings.Contains(logs, "TLS handshake error") && strings.Contains(logs, "unknown authority")
	})

	if verified, _, opened, _ := h.reg.snapshot(); verified != 0 || len(opened) != 0 {
		t.Fatalf("the registry was asked %d times and %d sessions were opened", verified, len(opened))
	}
}

// 폐기 후 접속 실패: what the registry refuses gets no stream. The Worker
// is not told why; the log is.
func TestConnectRefusesWhatTheRegistryRefuses(t *testing.T) {
	bothTransports(t, connectRefused)
}

func connectRefused(t *testing.T, wss bool) {
	h := start(t, nil)
	h.wss = wss
	h.reg.set(func(f *fakeRegistry) { f.verifyErr = rejected("it is revoked") })
	s := h.worker()
	// The gateway refuses before it reads anything. A Hello that is
	// sent after the refusal has arrived is not sent at all (Send says
	// EOF): which comes first is a matter of timing, and how the stream
	// ended is what Recv says.
	_ = s.Send(hello(workerproto.Version))
	if msg := wantEnd(t, s, codes.Unauthenticated); strings.Contains(msg, "revoked") {
		t.Errorf("the Worker was told why: %q", msg)
	}
	// The log says which certificate, and of the reason only a sentence
	// the registry wrote itself (enrollment.RejectionReason): the text of
	// any other error is not repeated. The real sentences are checked
	// against the real registry (TestWorkerConnectsThroughTheGateway).
	logs := h.logs.String()
	if !strings.Contains(logs, `"msg":"certificate refused","reason":"rejected","fingerprint":"sha256:`) || strings.Contains(logs, "it is revoked") {
		t.Errorf("the log of the refusal:\n%s", logs)
	}

	// A registry that cannot answer is not a refusal: the Worker may try
	// again. It still gets no stream.
	h.reg.set(func(f *fakeRegistry) { f.verifyErr = errors.New("connection refused to 10.0.0.5") })
	s = h.worker()
	_ = s.Send(hello(workerproto.Version))
	if msg := wantEnd(t, s, codes.Unavailable); strings.Contains(msg, "10.0.0.5") {
		t.Errorf("the Worker was shown an internal error: %q", msg)
	}
	if _, _, opened, _ := h.reg.snapshot(); len(opened) != 0 {
		t.Fatalf("%d sessions were opened", len(opened))
	}
}

func TestHelloIsCheckedBeforeASessionOpens(t *testing.T) {
	bothTransports(t, checkHello)
}

func checkHello(t *testing.T, wss bool) {
	otherTenant := &workerv1.Scope{TenantId: tenant.FormatID(testWorker), WorkerId: tenant.FormatID(testWorker)}
	otherWorker := &workerv1.Scope{TenantId: tenant.FormatID(testTenant), WorkerId: tenant.FormatID(testTenant)}
	with := func(change func(*workerv1.WorkerEnvelope)) *workerv1.WorkerEnvelope {
		msg := hello(workerproto.Version)
		change(msg)
		return msg
	}
	for name, tt := range map[string]struct {
		first *workerv1.WorkerEnvelope
		want  codes.Code
	}{
		"nothing is sent":               {nil, codes.DeadlineExceeded},
		"the first message is no Hello": {heartbeat(1), codes.InvalidArgument},
		"no scope":                      {with(func(m *workerv1.WorkerEnvelope) { m.Scope = nil }), codes.PermissionDenied},
		"the scope of another tenant":   {with(func(m *workerv1.WorkerEnvelope) { m.Scope = otherTenant }), codes.PermissionDenied},
		"the scope of another worker":   {with(func(m *workerv1.WorkerEnvelope) { m.Scope = otherWorker }), codes.PermissionDenied},
		"seq 0":                         {with(func(m *workerv1.WorkerEnvelope) { m.Seq = 0 }), codes.InvalidArgument},
		"a protocol version not spoken": {hello("2"), codes.FailedPrecondition},
		"no protocol version":           {hello(""), codes.FailedPrecondition},
		"a message larger than allowed": {with(func(m *workerv1.WorkerEnvelope) {
			m.GetHello().WorkerVersion = strings.Repeat("v", maxMessageBytes)
		}), codes.ResourceExhausted},
	} {
		t.Run(name, func(t *testing.T) {
			h := start(t, nil)
			h.wss = wss
			s := h.worker()
			if tt.first != nil {
				send(t, s, tt.first)
			}
			msg := wantEnd(t, s, tt.want)
			if tt.want == codes.FailedPrecondition && !strings.Contains(msg, "speaks "+workerproto.Version) {
				t.Errorf("the refusal does not say which version the gateway speaks: %q", msg)
			}
			// The gateway's deadline, not the test client's.
			if tt.want == codes.DeadlineExceeded && !strings.Contains(msg, "no Hello arrived in time") {
				t.Errorf("the stream was not ended by the gateway's Hello timeout: %q", msg)
			}
			if _, _, opened, closed := h.reg.snapshot(); len(opened) != 0 || len(closed) != 0 {
				t.Fatalf("%d sessions were opened, %d closed", len(opened), len(closed))
			}
		})
	}

	// A Worker that hangs up before it says Hello.
	h := start(t, nil)
	h.wss = wss
	quiet := h.worker()
	if err := quiet.CloseSend(); err != nil {
		t.Fatal(err)
	}
	wantEnd(t, quiet, codes.InvalidArgument)

	// What the registry finds wrong with a Hello is the Worker's mistake.
	h = start(t, nil)
	h.wss = wss
	h.reg.set(func(f *fakeRegistry) {
		f.openErr = &tenant.InputError{Field: "os_arch", Reason: "must be a short platform string"}
	})
	s := h.worker()
	send(t, s, hello(workerproto.Version))
	if msg := wantEnd(t, s, codes.InvalidArgument); !strings.Contains(msg, "os_arch") {
		t.Errorf("the refusal does not name the field: %q", msg)
	}
	h.reg.set(func(f *fakeRegistry) { f.openErr = errors.New("database is down at 10.0.0.5") })
	s = h.worker()
	send(t, s, hello(workerproto.Version))
	if msg := wantEnd(t, s, codes.Unavailable); strings.Contains(msg, "10.0.0.5") {
		t.Errorf("the Worker was shown an internal error: %q", msg)
	}
}

// heartbeat: each one is acknowledged, recorded, and the certificate is
// judged again.
func TestHeartbeatsAreAcknowledged(t *testing.T) {
	h := start(t, nil)
	s := h.worker()
	send(t, s, hello(workerproto.Version))
	wantAck(t, s, 1, 1)
	send(t, s, heartbeat(2))
	wantAck(t, s, 2, 2)
	// An ack of the Worker needs no answer, and a gap in seq is allowed:
	// the Worker counts every message it sends.
	send(t, s, &workerv1.WorkerEnvelope{Scope: testScope, Seq: 3, Payload: &workerv1.WorkerEnvelope_Ack{Ack: &workerv1.Ack{Seq: 2}}})
	send(t, s, heartbeat(7))
	wantAck(t, s, 7, 3)

	verified, heartbeats, opened, closed := h.reg.snapshot()
	if verified != 3 || heartbeats != 2 || len(closed) != 0 {
		t.Fatalf("verified %d times, %d heartbeats, closed %v; want 3, 2, none", verified, heartbeats, closed)
	}
	want := enrollment.Hello{ProtocolVersion: workerproto.Version, WorkerVersion: "1.2.3", OSArch: "linux/amd64", CapabilityIDs: []string{workerproto.CapabilityKeyWeak}}
	if len(opened) != 1 || fmt.Sprint(opened[0]) != fmt.Sprint(want) {
		t.Fatalf("sessions opened with %+v, want %+v", opened, want)
	}

	// The Worker closes: the stream ends cleanly and the session is closed.
	if err := s.CloseSend(); err != nil {
		t.Fatal(err)
	}
	wantEnd(t, s, codes.OK)
	waitFor(t, "the session to be closed", func() bool {
		_, _, _, closed := h.reg.snapshot()
		return len(closed) == 1 && closed[0] == 1
	})
	if !strings.Contains(h.logs.String(), "worker connected") || !strings.Contains(h.logs.String(), "closed by the worker") {
		t.Errorf("the log does not tell the connection's story:\n%s", h.logs.String())
	}
	// What the Worker says of itself in Hello is its own text: it is kept
	// with the session and not put in the log.
	for _, said := range []string{"1.2.3", "linux/amd64"} {
		if strings.Contains(h.logs.String(), said) {
			t.Errorf("the log repeats the Worker's Hello (%q):\n%s", said, h.logs.String())
		}
	}
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// heartbeat 끊김 감지: a stream without heartbeats ends when the lease
// does, and heartbeats keep it open past the lease.
func TestLease(t *testing.T) {
	h := start(t, nil)
	s := h.worker()
	send(t, s, hello(workerproto.Version))
	wantAck(t, s, 1, 1)
	opened := time.Now()
	for seq := uint64(2); time.Since(opened) < 2*testLease; seq++ {
		time.Sleep(testLease / 4)
		send(t, s, heartbeat(seq))
		wantAck(t, s, seq, seq)
	}
	last := time.Now()
	if msg := wantEnd(t, s, codes.DeadlineExceeded); !strings.Contains(msg, "lease") {
		t.Errorf("the refusal does not mention the lease: %q", msg)
	}
	if silent := time.Since(last); silent < testLease/2 || silent > 4*testLease {
		t.Errorf("the stream ended %s after the last heartbeat; the lease is %s", silent, testLease)
	}
	waitFor(t, "the session to be closed", func() bool {
		_, _, _, closed := h.reg.snapshot()
		return len(closed) == 1
	})
}

func TestStreamEndsOnAProtocolViolationOrARefusal(t *testing.T) {
	bothTransports(t, streamViolations)
}

func streamViolations(t *testing.T, wss bool) {
	otherWorker := &workerv1.Scope{TenantId: tenant.FormatID(testTenant), WorkerId: tenant.FormatID(testTenant)}
	for name, tt := range map[string]struct {
		registry func(*fakeRegistry)
		msg      *workerv1.WorkerEnvelope
		want     codes.Code
	}{
		"seq does not increase": {nil, heartbeat(1), codes.InvalidArgument},
		"a second Hello":        {nil, func() *workerv1.WorkerEnvelope { m := hello(workerproto.Version); m.Seq = 2; return m }(), codes.InvalidArgument},
		"a result with no attempt": {nil, &workerv1.WorkerEnvelope{Scope: testScope, Seq: 2,
			Payload: &workerv1.WorkerEnvelope_Result{Result: &workerv1.Result{AttemptId: "a", Status: "succeeded"}}}, codes.InvalidArgument},
		"no payload":           {nil, &workerv1.WorkerEnvelope{Scope: testScope, Seq: 2}, codes.InvalidArgument},
		"another scope":        {nil, &workerv1.WorkerEnvelope{Scope: otherWorker, Seq: 2, Payload: heartbeat(2).Payload}, codes.PermissionDenied},
		"no scope":             {nil, &workerv1.WorkerEnvelope{Seq: 2, Payload: heartbeat(2).Payload}, codes.PermissionDenied},
		"revoked since":        {func(f *fakeRegistry) { f.verifyErr = rejected("it is revoked") }, heartbeat(2), codes.Unauthenticated},
		"replaced by a newer":  {func(f *fakeRegistry) { f.heartbeatErr = enrollment.ErrSessionReplaced }, heartbeat(2), codes.Aborted},
		"the registry is down": {func(f *fakeRegistry) { f.heartbeatErr = errors.New("database is down at 10.0.0.5") }, heartbeat(2), codes.Unavailable},
	} {
		t.Run(name, func(t *testing.T) {
			h := start(t, nil)
			h.wss = wss
			s := h.worker()
			send(t, s, hello(workerproto.Version))
			wantAck(t, s, 1, 1)
			if tt.registry != nil {
				h.reg.set(tt.registry)
			}
			send(t, s, tt.msg)
			if msg := wantEnd(t, s, tt.want); strings.Contains(msg, "10.0.0.5") || strings.Contains(msg, "revoked") {
				t.Errorf("the Worker was told too much: %q", msg)
			}
			// However a stream ends, its session is closed.
			waitFor(t, "the session to be closed", func() bool {
				_, _, _, closed := h.reg.snapshot()
				return len(closed) == 1
			})
			if _, heartbeats, _, _ := h.reg.snapshot(); heartbeats != 0 {
				t.Errorf("%d heartbeats were recorded", heartbeats)
			}
		})
	}
}

// The listener speaks TLS 1.3 and nothing older.
func TestListenerRefusesOldTLS(t *testing.T) {
	h := start(t, nil)
	for version, want := range map[uint16]bool{tls.VersionTLS12: false, tls.VersionTLS13: true} {
		raw, err := h.ln.DialContext(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		conn := tls.Client(raw, &tls.Config{InsecureSkipVerify: true, MaxVersion: version})
		err = conn.HandshakeContext(t.Context())
		_ = conn.Close()
		if (err == nil) != want {
			t.Errorf("a handshake limited to TLS %#x: %v", version, err)
		}
	}
}

// Each heartbeat costs the gateway a look at the registry, so a stream that
// sends them faster than a Worker on time would is ended before the next
// one costs anything.
func TestHeartbeatsThatFloodEndTheStream(t *testing.T) {
	const minBeat = 150 * time.Millisecond
	h := startWith(t, nil, minBeat)
	s := h.worker()
	send(t, s, hello(workerproto.Version))
	wantAck(t, s, 1, 1)
	// On time: accepted, each one.
	for seq := uint64(2); seq <= 3; seq++ {
		time.Sleep(minBeat + 20*time.Millisecond)
		send(t, s, heartbeat(seq))
		wantAck(t, s, seq, seq)
	}
	verified, beats, _, _ := h.reg.snapshot()
	// Too soon after the last one.
	send(t, s, heartbeat(4))
	if msg := wantEnd(t, s, codes.ResourceExhausted); !strings.Contains(msg, "too often") {
		t.Errorf("the stream ended with %q", msg)
	}
	if v, b, _, _ := h.reg.snapshot(); v != verified || b != beats || beats != 2 {
		t.Errorf("the heartbeat that came too soon reached the registry: %d checks, %d heartbeats; before it %d, %d", v, b, verified, beats)
	}
	waitFor(t, "the session to be closed", func() bool { _, _, _, closed := h.reg.snapshot(); return len(closed) == 1 })

	// The first heartbeat is measured from Hello.
	s = h.worker()
	send(t, s, hello(workerproto.Version))
	wantAck(t, s, 1, 1)
	send(t, s, heartbeat(2))
	wantEnd(t, s, codes.ResourceExhausted)
}

// A fault of the listener itself reaches the log as an error; what a
// client does wrong in the handshake does not.
func TestErrorLog(t *testing.T) {
	var logs syncBuffer
	w := errorLog{slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelInfo}))}
	for _, line := range []string{
		"http: TLS handshake error from 127.0.0.1:1: remote error: tls: bad certificate\n",
		"http2: server: error reading preface from client 127.0.0.1:1: bogus greeting \"secret\"\n",
	} {
		if n, err := w.Write([]byte(line)); n != len(line) || err != nil {
			t.Fatalf("Write = %d, %v", n, err)
		}
	}
	if logs.String() != "" {
		t.Fatalf("a client's handshake error is logged above debug:\n%s", logs.String())
	}
	_, _ = w.Write([]byte("http: panic serving 127.0.0.1:1: boom\ngoroutine 1 [running]:\n"))
	if got := logs.String(); !strings.Contains(got, `"level":"ERROR"`) || !strings.Contains(got, "panic serving") {
		t.Fatalf("a panic in a handler is not logged as an error:\n%s", got)
	}

	// What net/http wrote is not repeated at any level: a line quotes what
	// the peer sent and where it came from. The log keeps a fixed message
	// and, for a certificate of an unknown authority, a fixed reason.
	var all syncBuffer
	w = errorLog{slog.New(slog.NewJSONHandler(&all, &slog.HandlerOptions{Level: slog.LevelDebug}))}
	for _, line := range []string{
		"http: TLS handshake error from 127.0.0.1:1: tls: failed to verify certificate: x509: certificate signed by unknown authority (\"private-fixture\")\n",
		"http: TLS handshake error from 127.0.0.1:1: remote error: tls: bad certificate private-fixture\n",
		"http2: server: error reading preface from client 127.0.0.1:1: bogus greeting \"private-fixture\"\n",
		"http: panic serving 127.0.0.1:1: private-fixture\ngoroutine 1 [running]:\n",
		"http: Accept error: private-fixture; retrying in 5ms\n",
	} {
		_, _ = w.Write([]byte(line))
	}
	got := all.String()
	if strings.Count(got, "\n") != 5 || !strings.Contains(got, `"msg":"TLS handshake error","reason":"unknown authority"`) {
		t.Fatalf("five lines were written:\n%s", got)
	}
	for _, raw := range []string{"private-fixture", "127.0.0.1", "goroutine", "preface", "Accept"} {
		if strings.Contains(got, raw) {
			t.Errorf("the log repeats what net/http wrote (%q):\n%s", raw, got)
		}
	}
}

// A server that stops waits for its streams to record that they ended:
// without that a Worker would be shown as connected until its lease ran out.
func TestDrain(t *testing.T) {
	h := start(t, nil)
	if err := h.gw.Drain(context.Background()); err != nil {
		t.Fatalf("Drain with no stream: %v", err)
	}
	first, second := h.worker(), h.worker()
	for _, s := range []stream{first, second} {
		send(t, s, hello(workerproto.Version))
		wantAck(t, s, 1, 1)
	}
	// While a stream is open Drain waits, and gives up when told to.
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	err := h.gw.Drain(ctx)
	cancel()
	if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "2 streams") {
		t.Fatalf("Drain with two streams open: %v", err)
	}
	if _, _, _, closed := h.reg.snapshot(); len(closed) != 0 {
		t.Fatalf("Drain closed sessions itself: %v", closed)
	}
	// The listener's connections are closed: the streams end and Drain
	// returns once both sessions are closed.
	_ = h.srv.Close()
	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := h.gw.Drain(ctx); err != nil {
		t.Fatalf("Drain after the listener closed: %v", err)
	}
	if _, _, _, closed := h.reg.snapshot(); len(closed) != 2 {
		t.Fatalf("after Drain %d sessions are closed, want 2", len(closed))
	}
}

// The gateway listener serves the stream and enrollment, nothing else.
func TestHandlerServesEnrollmentOnly(t *testing.T) {
	var mu sync.Mutex
	var seen []string
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		seen = append(seen, r.Method+" "+r.URL.Path+" "+string(body))
		mu.Unlock()
		w.WriteHeader(http.StatusCreated)
	})
	h := start(t, api)
	client := &http.Client{Transport: &http.Transport{DialContext: h.dial, TLSClientConfig: h.clientTLS(nil), ForceAttemptHTTP2: true}}
	defer client.CloseIdleConnections()
	request := func(method, path string) int {
		t.Helper()
		req, err := http.NewRequest(method, "https://"+h.addr+path, strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		_, _ = io.Copy(io.Discard, resp.Body)
		return resp.StatusCode
	}
	if got := request(http.MethodPost, EnrollPath); got != http.StatusCreated {
		t.Fatalf("POST %s = %d, want the API's answer", EnrollPath, got)
	}
	for _, r := range [][2]string{
		{http.MethodGet, EnrollPath}, {http.MethodPost, "/v1/auth/login"}, {http.MethodPost, "/v1/auth/setup"},
		{http.MethodGet, "/v1/workers"}, {http.MethodPost, "/v1/workers/enrollment-codes"}, {http.MethodGet, "/v1/session"},
		{http.MethodPost, EnrollPath + "/"}, {http.MethodPost, "/v1/workers/enroll/../enrollment-codes"},
		{http.MethodGet, "/healthz"}, {http.MethodGet, "/"},
	} {
		if got := request(r[0], r[1]); got != http.StatusNotFound {
			t.Errorf("%s %s = %d, want 404", r[0], r[1], got)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if len(seen) != 1 || seen[0] != "POST "+EnrollPath+" {}" {
		t.Fatalf("the API saw %q, want the one enrollment request", seen)
	}

	// Without an API the listener serves the stream only.
	bare := start(t, nil)
	client2 := &http.Client{Transport: &http.Transport{DialContext: bare.dial, TLSClientConfig: bare.clientTLS(nil), ForceAttemptHTTP2: true}}
	defer client2.CloseIdleConnections()
	resp, err := client2.Post("https://"+bare.addr+EnrollPath, "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("enrollment without an API = %d, want 404", resp.StatusCode)
	}
}

func TestNewRequiresARegistry(t *testing.T) {
	if _, err := New(Options{}); err == nil {
		t.Fatal("a gateway without a registry was made")
	}
	gw, err := New(Options{Registry: &fakeRegistry{}})
	if err != nil {
		t.Fatal(err)
	}
	if gw.lease != workerproto.Lease || gw.helloTimeout != workerproto.HelloTimeout || gw.minBeat != workerproto.MinHeartbeatInterval {
		t.Errorf("defaults: lease %s, hello timeout %s", gw.lease, gw.helloTimeout)
	}
}
