package worker

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/zalando/go-keyring"
	"golang.org/x/net/http2"
	"google.golang.org/grpc"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/gateway"
	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/workertransport"
)

func TestMain(m *testing.M) {
	// Never the keychain of whoever runs the tests.
	keyring.MockInit()
	os.Exit(m.Run())
}

const (
	testCode = "aaaa-bbbb-cccc-dddd-eeee-ffff-gggg-hhhh"
	// Short enough for a test, long enough that a loaded machine keeps up.
	testInterval = 100 * time.Millisecond
)

var (
	ctx        = context.Background()
	testTenant = tenant.ID{0x01, 0x90, 0xa1, 0xb2, 0, 0, 0x70, 0, 0x80, 0, 0, 0, 0, 0, 0, 0x0a}
	testWorker = tenant.ID{0x01, 0x90, 0xa1, 0xb2, 0, 0, 0x70, 0, 0x80, 0, 0, 0, 0, 0, 0, 0x0b}
)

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

// waitFor waits for ok, up to thirty seconds: a file saved in place takes
// about fifteen to cross (ADR-037 C). It is patience, not a bound: the
// tests that hold the time to a bound say so themselves.
func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

type testCA struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
}

func newKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func newTestCA(t *testing.T) *testCA {
	t.Helper()
	key := newKey(t)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return &testCA{cert: cert, key: key}
}

func (ca *testCA) pool() *x509.CertPool {
	pool := x509.NewCertPool()
	pool.AddCert(ca.cert)
	return pool
}

// sign returns the PEM of a certificate for public that is valid for
// lifetime from an hour ago.
func (ca *testCA) sign(template *x509.Certificate, public any, lifetime time.Duration) ([]byte, error) {
	serial, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return nil, err
	}
	template.SerialNumber = serial
	template.NotBefore, template.NotAfter = time.Now().Add(-time.Hour), time.Now().Add(lifetime)
	der, err := x509.CreateCertificate(rand.Reader, template, ca.cert, public, ca.key)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), nil
}

// fakeRegistry stands in for the Worker registry. It accepts every
// certificate as the test Worker until told otherwise.
type fakeRegistry struct {
	mu        sync.Mutex
	verifyErr error
	verified  int
	opened    []enrollment.Hello
	// sessions are the fingerprints of the certificates sessions were
	// opened with, in order.
	sessions   [][32]byte
	heartbeats int
	closed     int
}

func (f *fakeRegistry) set(fn func(*fakeRegistry)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

func (f *fakeRegistry) counts() (verified, opened, heartbeats, closed int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.verified, len(f.opened), f.heartbeats, f.closed
}

// openedWith says whether a session was opened with the certificate der.
func (f *fakeRegistry) openedWith(der []byte) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Contains(f.sessions, sha256.Sum256(der))
}

func (f *fakeRegistry) hello(i int) enrollment.Hello {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.opened[i]
}

func (f *fakeRegistry) VerifyPeer(_ context.Context, cert *x509.Certificate) (enrollment.Peer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.verified++
	if f.verifyErr != nil {
		return enrollment.Peer{}, f.verifyErr
	}
	return enrollment.Peer{
		Identity: enrollment.Identity{TenantID: testTenant, WorkerID: testWorker}, Fingerprint: sha256.Sum256(cert.Raw), NotAfter: cert.NotAfter,
	}, nil
}

func (f *fakeRegistry) OpenSession(_ context.Context, p enrollment.Peer, h enrollment.Hello) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.opened = append(f.opened, h)
	f.sessions = append(f.sessions, p.Fingerprint)
	return int64(len(f.opened)), nil
}

func (f *fakeRegistry) Heartbeat(context.Context, enrollment.Peer, int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.heartbeats++
	return nil
}

func (f *fakeRegistry) CloseSession(context.Context, enrollment.Peer, int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed++
	return nil
}

// plane is a Control Plane as a Worker sees it: the real gateway in front
// of a registry that accepts the test Worker, and an enrollment API that
// signs whatever comes with any code.
type plane struct {
	t    *testing.T
	ca   *testCA // signs Worker certificates
	dir  string
	addr string
	pin  string // empty for a certificate an authority signed
	reg  *fakeRegistry

	// script, when set, serves the stream in place of the gateway.
	script workerv1.WorkerGatewayServer
	// config, when set, is the gateway's configuration store.
	config gateway.Config
	lease  time.Duration

	mu                        sync.Mutex
	srv                       *http.Server
	gw                        *gateway.Server
	blockH2                   bool
	h2Attempts, http1Attempts int
	requests                  []map[string]string
	// attempts are the Worker's streams in the order they reached the
	// listener, each by its transport: a gRPC Connect, or a WSS upgrade
	// (refused or not). wssRefused, when set, refuses the upgrade that
	// would be attempt n.
	attempts   []attempt
	wssRefused func(n int) bool
	// wssDone ends the upgraded connections of a scripted plane.
	wssDone context.Context
	// What the enrollment API does in place of signing.
	refuse   int           // answer this status with a refusal
	redirect string        // redirect to this URL
	otherKey bool          // certify a key the Worker does not hold
	lifetime time.Duration // of the certificate; zero means an hour
	flood    bool          // answer more than a Worker reads
	// What the answer names in place of the Worker and the tenant.
	answerWorker, answerTenant string
}

func (p *plane) set(fn func(*plane)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	fn(p)
}

func (p *plane) seen() []map[string]string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]map[string]string(nil), p.requests...)
}

// ServeHTTP is the enrollment API.
func (p *plane) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req map[string]string
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	p.mu.Lock()
	p.requests = append(p.requests, req)
	refuse, redirect, otherKey, lifetime, flood := p.refuse, p.redirect, p.otherKey, p.lifetime, p.flood
	worker, tenantID := tenant.FormatID(testWorker), tenant.FormatID(testTenant)
	if p.answerWorker != "" {
		worker = p.answerWorker
	}
	if p.answerTenant != "" {
		tenantID = p.answerTenant
	}
	p.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	switch {
	case redirect != "":
		http.Redirect(w, r, redirect, http.StatusTemporaryRedirect)
		return
	case refuse != 0:
		w.WriteHeader(refuse)
		_ = json.NewEncoder(w).Encode(map[string]any{"code": "invalid_enrollment_code", "message": "The code is not valid."})
		return
	case flood:
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write(bytes.Repeat([]byte(" "), maxResponseBytes+1))
		return
	}
	block, _ := pem.Decode([]byte(req["csr"]))
	if block == nil {
		http.Error(w, "no csr", http.StatusBadRequest)
		return
	}
	csr, err := x509.ParseCertificateRequest(block.Bytes)
	if err != nil || csr.CheckSignature() != nil {
		http.Error(w, "bad csr", http.StatusBadRequest)
		return
	}
	public := csr.PublicKey
	if otherKey {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			http.Error(w, "key", http.StatusInternalServerError)
			return
		}
		public = &key.PublicKey
	}
	if lifetime == 0 {
		lifetime = time.Hour
	}
	cert, err := p.ca.sign(&x509.Certificate{
		Subject:     pkix.Name{CommonName: "worker"},
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}, public, lifetime)
	if err != nil {
		http.Error(w, "sign", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"worker":      map[string]string{"id": worker, "tenantId": tenantID, "name": "laptop"},
		"certificate": string(cert),
	})
}

// startPlane runs a Control Plane whose gateway made its own certificate,
// so that Workers trust it by p.pin.
func startPlane(t *testing.T) *plane {
	t.Helper()
	return startConfigPlane(t, nil)
}

// startConfigPlane runs a Control Plane with a configuration store.
func startConfigPlane(t *testing.T, config gateway.Config) *plane {
	t.Helper()
	return startConfigPlaneWithLease(t, config, 0)
}

func startConfigPlaneWithLease(t *testing.T, config gateway.Config, lease time.Duration) *plane {
	t.Helper()
	p := &plane{t: t, ca: newTestCA(t), reg: &fakeRegistry{}, dir: filepath.Join(t.TempDir(), "ca"), config: config, lease: lease}
	if err := keyfile.MakeDir(p.dir); err != nil {
		t.Fatal(err)
	}
	id, err := gateway.InitIdentity(p.dir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	p.serve(id)
	return p
}

// startOperatorPlane runs a Control Plane whose gateway presents a
// certificate for 127.0.0.1 that the returned authority signed.
func startOperatorPlane(t *testing.T) (*plane, *x509.CertPool) {
	t.Helper()
	p := &plane{t: t, ca: newTestCA(t), reg: &fakeRegistry{}, dir: t.TempDir()}
	public := newTestCA(t)
	key := newKey(t)
	certPEM, err := public.sign(&x509.Certificate{
		Subject:     pkix.Name{CommonName: "gateway.test"},
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}, &key.PublicKey, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	certFile, keyFile := filepath.Join(p.dir, "tls.crt"), filepath.Join(p.dir, "tls.key")
	if err := os.WriteFile(certFile, certPEM, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := keyfile.Replace(keyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8})); err != nil {
		t.Fatal(err)
	}
	id, err := gateway.LoadOperatorIdentity(certFile, keyFile, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	p.serve(id)
	return p, public.pool()
}

// serve starts the listener with id, on the address it had before if it
// had one.
func (p *plane) serve(id *gateway.Identity) {
	p.t.Helper()
	addr := p.addr
	if addr == "" {
		addr = "127.0.0.1:0"
	}
	var ln net.Listener
	var err error
	// The port of a listener that was just closed may take a moment.
	for attempt := 0; ; attempt++ {
		if ln, err = net.Listen("tcp", addr); err == nil {
			break
		}
		if attempt == 100 {
			p.t.Fatal(err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	lease := p.lease
	if lease == 0 {
		lease = 5 * time.Second
	}
	gw, err := gateway.New(gateway.Options{
		EnableWSS: true,
		Registry:  p.reg, Lease: lease, HelloTimeout: 5 * time.Second, MinHeartbeatInterval: time.Nanosecond, Config: p.config,
	})
	if err != nil {
		p.t.Fatal(err)
	}
	srv := gw.HTTPServer(ln.Addr().String(), id, p.ca.pool(), p)
	srv.TLSConfig.GetConfigForClient = func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
		p.mu.Lock()
		defer p.mu.Unlock()
		if slices.Contains(hello.SupportedProtos, "h2") {
			p.h2Attempts++
			if p.blockH2 {
				return nil, errors.New("h2 blocked")
			}
		} else {
			p.http1Attempts++
		}
		return nil, nil
	}
	if p.script != nil {
		scripted := grpc.NewServer()
		workerv1.RegisterWorkerGatewayServer(scripted, p.script)
		srv.Handler = p.scriptedWSS(gateway.Handler(scripted, p), gateway.Handler(scripted, nil))
	}
	srv.Handler = p.record(srv.Handler)
	srv.ErrorLog = slog.NewLogLogger(slog.DiscardHandler, slog.LevelDebug)
	p.mu.Lock()
	p.srv, p.addr, p.pin = srv, ln.Addr().String(), id.Pin()
	p.gw = gw
	p.mu.Unlock()
	go func() { _ = srv.ServeTLS(ln, "", "") }()
	p.t.Cleanup(func() { _ = srv.Close(); gw.CloseWSS() })
}

// attempt is one stream of the Worker as the listener saw it.
type attempt struct {
	transport Transport
	at        time.Time
}

// record notes each stream the Worker opens, by transport, before the
// gateway (or the script) sees it.
func (p *plane) record(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var tr Transport
		switch {
		case r.URL.Path == workertransport.Path:
			tr = WSS
		case r.ProtoMajor == 2 && r.URL.Path == workerv1.WorkerGateway_Connect_FullMethodName:
			tr = GRPC
		}
		if tr != "" {
			p.mu.Lock()
			p.attempts = append(p.attempts, attempt{tr, time.Now()})
			refuse := tr == WSS && p.wssRefused != nil && p.wssRefused(len(p.attempts))
			p.mu.Unlock()
			if refuse {
				http.Error(w, "refused", http.StatusServiceUnavailable)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// transportsSeen returns the transports of the Worker's streams so far.
func (p *plane) transportsSeen() []Transport {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]Transport, len(p.attempts))
	for i, a := range p.attempts {
		out[i] = a.transport
	}
	return out
}

func (p *plane) attemptTimes() []time.Time {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]time.Time, len(p.attempts))
	for i, a := range p.attempts {
		out[i] = a.at
	}
	return out
}

type transportKey struct{}

// scriptedWSS serves the script over WSS as the gateway would: binary
// WebSocket messages carrying HTTP/2 on the same TLS connection. It is
// the script's endpoint, not the gateway's (whose WSS is tested in
// internal/gateway); what is tested here is which transport the Worker
// chooses.
func (p *plane) scriptedWSS(direct, inner http.Handler) http.Handler {
	if p.wssDone == nil {
		var cancel context.CancelFunc
		p.wssDone, cancel = context.WithCancel(context.Background())
		p.t.Cleanup(cancel)
	}
	done := p.wssDone
	tagged := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inner.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), transportKey{}, WSS)))
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != workertransport.Path {
			direct.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), transportKey{}, GRPC)))
			return
		}
		ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{workertransport.Subprotocol}})
		if err != nil {
			return
		}
		conn := workertransport.BinaryConn(ws, *r.TLS)
		defer conn.Close()
		stop := context.AfterFunc(done, func() { _ = conn.Close() })
		defer stop()
		(&http2.Server{}).ServeConn(conn, &http2.ServeConnOpts{Context: done, Handler: tagged})
	})
}

// serveSame starts the listener again with the certificate it has.
func (p *plane) serveSame() {
	p.t.Helper()
	id, err := gateway.LoadIdentity(p.dir, time.Now())
	if err != nil {
		p.t.Fatal(err)
	}
	p.serve(id)
}

// stop closes the listener and every connection.
func (p *plane) stop() {
	p.mu.Lock()
	srv, gw := p.srv, p.gw
	p.mu.Unlock()
	_ = srv.Close()
	gw.CloseWSS()
}

// rotate replaces the gateway certificate, as `gateway rotate` and a
// restart do, and returns the new pin.
func (p *plane) rotate() string {
	p.t.Helper()
	p.stop()
	id, _, err := gateway.RotateIdentity(p.dir, time.Now)
	if err != nil {
		p.t.Fatal(err)
	}
	p.serve(id)
	return id.Pin()
}

// enroll enrolls a Worker with its key in a file and returns its state
// directory.
func (p *plane) enroll() string {
	p.t.Helper()
	dir := filepath.Join(p.t.TempDir(), "state")
	if _, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile}); err != nil {
		p.t.Fatalf("Enroll: %v", err)
	}
	return dir
}

// running is a Run in progress.
type running struct {
	t      *testing.T
	cancel context.CancelFunc
	done   chan error
	logs   *syncBuffer
}

func start(t *testing.T, dir string, change func(*RunOptions)) *running {
	t.Helper()
	r := &running{t: t, done: make(chan error, 1), logs: &syncBuffer{}}
	o := RunOptions{
		StateDir: dir, Version: "1.2.3", Logger: slog.New(slog.NewJSONHandler(r.logs, nil)),
		HeartbeatInterval: testInterval, MinBackoff: 10 * time.Millisecond, MaxBackoff: 40 * time.Millisecond,
	}
	if change != nil {
		change(&o)
	}
	var runCtx context.Context
	runCtx, r.cancel = context.WithCancel(ctx)
	go func() { r.done <- Run(runCtx, o) }()
	t.Cleanup(r.cancel)
	return r
}

// wait returns what Run returned.
func (r *running) wait() error {
	r.t.Helper()
	select {
	case err := <-r.done:
		return err
	case <-time.After(10 * time.Second):
		r.t.Fatalf("Run did not return; its log:\n%s", r.logs)
		return nil
	}
}

// stillRunning fails the test if Run has returned.
func (r *running) stillRunning() {
	r.t.Helper()
	select {
	case err := <-r.done:
		r.t.Fatalf("Run returned %v; its log:\n%s", err, r.logs)
	default:
	}
}

// stop ends Run as a signal does and requires it to return nil.
func (r *running) stop() {
	r.t.Helper()
	r.cancel()
	if err := r.wait(); err != nil {
		r.t.Fatalf("Run after its context ended: %v, want nil", err)
	}
}

func rejected(reason string) error {
	return fmt.Errorf("%w: %s", enrollment.ErrCertificateRejected, reason)
}

// scripted is a gateway that answers every stream the same way.
type scripted struct {
	workerv1.UnimplementedWorkerGatewayServer
	mu       sync.Mutex
	attempts []time.Time
	serve    func(attempt int, stream grpc.BidiStreamingServer[workerv1.WorkerEnvelope, workerv1.ControlEnvelope]) error
	// serveBy, when set, is told the transport the stream came by.
	serveBy func(attempt int, tr Transport, stream grpc.BidiStreamingServer[workerv1.WorkerEnvelope, workerv1.ControlEnvelope]) error
}

func (s *scripted) Connect(stream grpc.BidiStreamingServer[workerv1.WorkerEnvelope, workerv1.ControlEnvelope]) error {
	s.mu.Lock()
	s.attempts = append(s.attempts, time.Now())
	attempt := len(s.attempts)
	serveBy := s.serveBy
	s.mu.Unlock()
	hello, err := stream.Recv()
	if err != nil {
		return err
	}
	if hello.GetHello() == nil {
		return errors.New("the first message is no Hello")
	}
	if serveBy != nil {
		tr, _ := stream.Context().Value(transportKey{}).(Transport)
		return serveBy(attempt, tr, stream)
	}
	return s.serve(attempt, stream)
}

func (s *scripted) times() []time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]time.Time(nil), s.attempts...)
}

// startScriptedBy runs a Control Plane whose stream is served by serve
// on either transport.
func startScriptedBy(t *testing.T, serve func(attempt int, tr Transport, stream grpc.BidiStreamingServer[workerv1.WorkerEnvelope, workerv1.ControlEnvelope]) error) *plane {
	t.Helper()
	p, s := startScripted(t, nil)
	s.mu.Lock()
	s.serveBy = serve
	s.mu.Unlock()
	return p
}

// startScripted runs a Control Plane whose stream is served by serve.
func startScripted(t *testing.T, serve func(attempt int, stream grpc.BidiStreamingServer[workerv1.WorkerEnvelope, workerv1.ControlEnvelope]) error) (*plane, *scripted) {
	t.Helper()
	s := &scripted{serve: serve}
	p := &plane{t: t, ca: newTestCA(t), reg: &fakeRegistry{}, dir: filepath.Join(t.TempDir(), "ca"), script: s}
	if err := keyfile.MakeDir(p.dir); err != nil {
		t.Fatal(err)
	}
	id, err := gateway.InitIdentity(p.dir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	p.serve(id)
	return p, s
}
