//go:build integration

package controlplane_test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/controlplane"
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/gateway"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/testdb"
	"github.com/heracles-jo/ai-engineering-os/internal/worker"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
	"github.com/heracles-jo/ai-engineering-os/internal/workertransport"
)

// renewalPlane is a Control Plane over a real database whose gateway can be
// restarted on the same address with another certificate, as `gateway
// rotate` and a restart do.
type renewalPlane struct {
	config   gateway.Config
	t        *testing.T
	db       *testdb.DB
	caDir    string
	registry *enrollment.Service
	router   http.Handler
	owner    tenant.Scope
	logs     *syncBuffer
	addr     string

	mu  sync.Mutex
	srv *http.Server
	gw  *gateway.Server
	id  *gateway.Identity
}

// newRenewalPlane starts a Control Plane whose CA signs certificates valid
// for lifetime, or for enrollment.CertificateLifetime when it is zero.
func newRenewalPlane(t *testing.T, lifetime time.Duration) *renewalPlane {
	t.Helper()
	db := testdb.New(t)
	ids, err := identity.NewService(db.App, fastParams)
	if err != nil {
		t.Fatal(err)
	}
	caDir := filepath.Join(t.TempDir(), "ca")
	ca, err := enrollment.InitAuthority(caDir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if lifetime > 0 {
		if ca, err = ca.WithLifetime(lifetime); err != nil {
			t.Fatal(err)
		}
	}
	registry, err := enrollment.NewService(db.App, ca, authz.RolePolicy{})
	if err != nil {
		t.Fatal(err)
	}
	id, err := gateway.InitIdentity(caDir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	logs := &syncBuffer{}
	logger := slog.New(slog.NewJSONHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	router := controlplane.NewRouter(controlplane.Options{
		Identity: ids, Tenants: tenant.NewService(db.App, authz.RolePolicy{}), Workers: registry, GatewayPin: id.Pin(),
		Policy: authz.RolePolicy{}, Logger: logger,
	})
	owner, err := tenant.EnsurePersonalTenant(context.Background(), db.App, "local:alice", "alice")
	if err != nil {
		t.Fatal(err)
	}
	p := &renewalPlane{t: t, db: db, caDir: caDir, registry: registry, router: router, owner: owner, logs: logs}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p.addr = ln.Addr().String()
	p.serve(ln, id, "")
	t.Cleanup(p.stop)
	return p
}

func (p *renewalPlane) serve(ln net.Listener, id *gateway.Identity, nextPin string) {
	p.t.Helper()
	logger := slog.New(slog.NewJSONHandler(p.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	// No least time between heartbeats here (a nanosecond: zero means the
	// product's). The gateway counts it for the first heartbeat of a
	// stream from when its work of opening the stream is done, which is
	// after the last thing it sends (the pins), so a stream driven by hand
	// has nothing to wait for before its first heartbeat: one sent within
	// the least time of that moment is cut off as a flood
	// (ResourceExhausted; TestUpdatesReplayOverTheStream failed so once in
	// CI). The rule is not what these tests are about: it is tested in
	// internal/gateway.
	gw, err := gateway.New(gateway.Options{
		EnableWSS: true, Config: p.config,
		Registry: p.registry, Logger: logger, MinHeartbeatInterval: time.Nanosecond,
		GatewayPin: id.Pin(), NextGatewayPin: nextPin,
	})
	if err != nil {
		p.t.Fatal(err)
	}
	ca, err := enrollment.LoadAuthority(p.caDir, time.Now())
	if err != nil {
		p.t.Fatal(err)
	}
	srv := gw.HTTPServer(p.addr, id, ca.Pool(), p.router)
	go func() { _ = srv.ServeTLS(ln, "", "") }()
	p.mu.Lock()
	p.srv, p.gw, p.id = srv, gw, id
	p.mu.Unlock()
}

func (p *renewalPlane) stop() {
	p.mu.Lock()
	srv, gw := p.srv, p.gw
	p.srv = nil
	p.mu.Unlock()
	if srv == nil {
		return
	}
	_ = srv.Close()
	gw.CloseWSS()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = gw.Drain(ctx)
}

// restart serves id, telling Workers nextPin, on the same address.
func (p *renewalPlane) restart(id *gateway.Identity, nextPin string) {
	p.t.Helper()
	p.stop()
	var ln net.Listener
	var err error
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if ln, err = net.Listen("tcp", p.addr); err == nil || time.Now().After(deadline) {
			break
		}
	}
	if err != nil {
		p.t.Fatal(err)
	}
	p.serve(ln, id, nextPin)
}

func (p *renewalPlane) pin() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.id.Pin()
}

// enroll enrolls a Worker as the binary does, its key in a file.
func (p *renewalPlane) enroll(name string) *machine {
	p.t.Helper()
	code, err := p.registry.IssueCode(context.Background(), p.owner, name)
	if err != nil {
		p.t.Fatal(err)
	}
	dir := filepath.Join(p.t.TempDir(), "state")
	state, err := worker.Enroll(context.Background(), worker.EnrollOptions{
		StateDir: dir, Server: p.addr, ServerPin: p.pin(), Code: code.Code, KeyStorage: worker.StorageFile,
	})
	if err != nil {
		p.t.Fatalf("Enroll: %v", err)
	}
	return &machine{t: p.t, dir: dir, id: state.WorkerID}
}

// listed is the Worker as its owner sees it.
func (p *renewalPlane) listed(id string) enrollment.Worker {
	p.t.Helper()
	workers, _, err := p.registry.List(context.Background(), p.owner, tenant.ID{}, tenant.MaxPageSize)
	if err != nil {
		p.t.Fatal(err)
	}
	for _, w := range workers {
		if tenant.FormatID(w.ID) == id {
			return w
		}
	}
	p.t.Fatalf("worker %s is not listed", id)
	return enrollment.Worker{}
}

// asOwner runs fn as the table owner with row security lifted from tables.
func (p *renewalPlane) asOwner(tables []string, fn func(tx pgx.Tx) error) {
	p.t.Helper()
	err := pgx.BeginFunc(context.Background(), p.db.Owner, func(tx pgx.Tx) error {
		for _, table := range tables {
			if _, err := tx.Exec(context.Background(), "ALTER TABLE "+table+" NO FORCE ROW LEVEL SECURITY"); err != nil {
				return err
			}
		}
		if err := fn(tx); err != nil {
			return err
		}
		for _, table := range tables {
			if _, err := tx.Exec(context.Background(), "ALTER TABLE "+table+" FORCE ROW LEVEL SECURITY"); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		p.t.Fatalf("as owner: %v", err)
	}
}

func readCert(t *testing.T, dir, keyID string) *x509.Certificate {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, keyID+".crt"))
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		t.Fatal("no PEM certificate")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

func stopped(m *machine) (error, bool) {
	select {
	case err := <-m.done:
		return err, true
	default:
		return nil, false
	}
}

// AT-004 (P1-001D), with the real parts: a Worker renews its certificate
// with a key it makes, while connected, again and again, and outlives each
// certificate without enrolling again; it is told the gateway certificate
// that comes next and follows the gateway through its rotation without
// being given anything by hand.
//
// Seven days cannot pass in a test and the database clock cannot be
// moved, so the CA signs certificates of 30 seconds here: the Worker must
// outlive several of them. The renewal window is the same third of the
// lifetime as with seven days. (15 seconds left a window of five, which a
// loaded host missed: the fifth review's Claude L1.)
func TestWorkerRenewsAndFollowsTheGateway(t *testing.T) {
	transportContract(t, workerRenews)
}

func workerRenews(t *testing.T, tr worker.Transport) {
	const lifetime = 30 * time.Second
	p := newRenewalPlane(t, lifetime)
	// A rotation is prepared before the Worker enrolls; the server is
	// restarted to tell it.
	next, err := gateway.PrepareIdentity(p.caDir, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	current := p.id
	p.restart(current, next.Pin())

	m := p.enroll("laptop")
	m.transport = tr
	first, err := worker.LoadState(m.dir)
	if err != nil {
		t.Fatal(err)
	}
	firstCert := readCert(t, m.dir, first.KeyID)
	enrolledAt := time.Now()
	m.run()

	// The pins come on the stream.
	waitFor(t, 20*time.Second, "the next pin", func() bool {
		st, err := worker.LoadState(m.dir)
		return err == nil && st.NextServerPin == next.Pin() && st.ServerPin == current.Pin()
	}, m)

	// Renewal after renewal, the same Worker stays.
	keys := map[string]bool{first.KeyID: true}
	for deadline := time.Now().Add(3*lifetime + 120*time.Second); len(keys) < 4 || time.Since(enrolledAt) < 3*lifetime; time.Sleep(50 * time.Millisecond) {
		if err, done := stopped(m); done {
			t.Fatalf("the Worker stopped: %v\nworker:\n%s\ngateway:\n%s", err, m.logs, p.logs)
		}
		if time.Now().After(deadline) {
			t.Fatalf("after %s the Worker has had %d keys\nworker:\n%s\ngateway:\n%s", time.Since(enrolledAt), len(keys), m.logs, p.logs)
		}
		if st, err := worker.LoadState(m.dir); err == nil {
			keys[st.KeyID] = true
		}
	}
	if !firstCert.NotAfter.Before(time.Now()) {
		t.Fatalf("the first certificate is still valid: the test proves nothing")
	}
	st, err := worker.LoadState(m.dir)
	if err != nil {
		t.Fatal(err)
	}
	if st.WorkerID != first.WorkerID || st.TenantID != first.TenantID {
		t.Fatalf("the Worker became another: %+v", st)
	}
	// Connected through its newest certificate: the session holds it (the
	// list names the newest certificate issued, which need not be the one
	// a session holds). The first is refused.
	waitFor(t, 20*time.Second, "connected with the newest certificate", func() bool {
		st, _ := worker.LoadState(m.dir)
		cert := readCert(t, m.dir, st.KeyID)
		sum := sha256.Sum256(cert.Raw)
		w := p.listed(m.id)
		return w.Connected && bytes.Equal(p.sessionCert(t, w.ID), sum[:])
	}, m)
	if _, err := p.registry.VerifyPeer(context.Background(), firstCert); !errors.Is(err, enrollment.ErrCertificateRejected) {
		t.Fatalf("the first certificate: %v", err)
	}
	// Keys and certificates of retired certificates are gone from the
	// machine: at most the one in use and one being renewed are left.
	entries, err := os.ReadDir(m.dir)
	if err != nil {
		t.Fatal(err)
	}
	var keyFiles int
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".key") {
			keyFiles++
		}
	}
	if keyFiles < 1 || keyFiles > 2 {
		t.Fatalf("%d key files are left in the state directory", keyFiles)
	}
	if _, err := os.Stat(filepath.Join(m.dir, first.KeyID+".key")); !os.IsNotExist(err) {
		t.Fatalf("the first key is still there: %v", err)
	}
	// No private key or signing request is in the gateway's log.
	if logs := p.logs.String(); strings.Contains(logs, "PRIVATE KEY") || strings.Contains(logs, "CERTIFICATE REQUEST") {
		t.Fatal("the gateway logged a key or a request")
	}

	// The rotation: the prepared certificate takes its place. The Worker
	// trusts it already and makes it the one it pins.
	rotated, prepared, err := gateway.RotateIdentity(p.caDir, time.Now)
	if err != nil {
		t.Fatalf("rotate: %v", err)
	}
	if !prepared || rotated.Pin() != next.Pin() {
		t.Fatalf("rotate: prepared=%v, the prepared pin=%v", prepared, rotated.Pin() == next.Pin())
	}
	p.restart(rotated, "")
	waitFor(t, 30*time.Second, "the Worker to pin the rotated certificate", func() bool {
		st, err := worker.LoadState(m.dir)
		return err == nil && st.ServerPin == next.Pin() && st.NextServerPin == ""
	}, m)
	waitFor(t, 20*time.Second, "connected after the rotation", func() bool {
		w := p.listed(m.id)
		return w.Connected && w.LastSeenAt != nil && time.Since(*w.LastSeenAt) < 5*time.Second
	}, m)
	if err, done := stopped(m); done {
		t.Fatalf("the Worker stopped: %v\n%s", err, m.logs)
	}
	m.cancel()
	if err := m.wait(); err != nil {
		t.Fatalf("Run: %v", err)
	}
}

func waitFor(t *testing.T, limit time.Duration, what string, ok func() bool, m *machine) {
	t.Helper()
	deadline := time.Now().Add(limit)
	for !ok() {
		if err, done := stopped(m); done {
			t.Fatalf("waiting for %s, the Worker stopped: %v\n%s", what, err, m.logs)
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s\nworker:\n%s", what, m.logs)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// rawStream is a Worker stream driven message by message.
type rawStream struct {
	t      *testing.T
	conn   *grpc.ClientConn
	stream grpc.BidiStreamingClient[workerv1.WorkerEnvelope, workerv1.ControlEnvelope]
	scope  *workerv1.Scope
	seq    uint64
	inbox  chan received2
	cancel context.CancelFunc
	// pins are the GatewayPins messages read so far, and early the
	// updates read while waiting for them.
	pins  []*workerv1.GatewayPins
	early []*workerv1.ControlUpdate
}

type received2 struct {
	msg *workerv1.ControlEnvelope
	err error
}

type rawTransport worker.Transport

func (tr rawTransport) open(t *testing.T, addr string, cert tls.Certificate, scope *workerv1.Scope, hello *workerv1.Hello) *rawStream {
	t.Helper()
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(workertransport.Credentials(&tls.Config{
		InsecureSkipVerify: true, Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13,
	}, worker.Transport(tr) == worker.WSS)))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	stream, err := workerv1.NewWorkerGatewayClient(conn).Connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	r := &rawStream{t: t, conn: conn, stream: stream, scope: scope, inbox: make(chan received2, 16), cancel: cancel}
	go func() {
		for {
			msg, err := stream.Recv()
			r.inbox <- received2{msg, err}
			if err != nil {
				return
			}
		}
	}()
	t.Cleanup(r.close)
	hello.ProtocolVersion, hello.WorkerVersion, hello.OsArch = workerproto.Version, "1.2.3", "linux/amd64"
	r.send(&workerv1.WorkerEnvelope{Payload: &workerv1.WorkerEnvelope_Hello{Hello: hello}})
	return r
}

func (r *rawStream) close() { r.cancel(); _ = r.conn.Close() }

func (r *rawStream) send(env *workerv1.WorkerEnvelope) {
	r.t.Helper()
	r.seq++
	env.Scope, env.Seq = r.scope, r.seq
	if err := r.stream.Send(env); err != nil {
		r.t.Logf("send: %v", err)
	}
}

func (r *rawStream) heartbeat(csr string) {
	r.send(&workerv1.WorkerEnvelope{Payload: &workerv1.WorkerEnvelope_Heartbeat{Heartbeat: &workerv1.Heartbeat{RenewalCsr: csr}}})
}

func (r *rawStream) ack(seq uint64) {
	r.send(&workerv1.WorkerEnvelope{Payload: &workerv1.WorkerEnvelope_Ack{Ack: &workerv1.Ack{Seq: seq}}})
}

// next is the next message, or the error the stream ended with.
func (r *rawStream) next(within time.Duration) (*workerv1.ControlEnvelope, error, bool) {
	select {
	case got := <-r.inbox:
		return got.msg, got.err, true
	case <-time.After(within):
		return nil, nil, false
	}
}

// updates reads what the gateway sends within d and returns the updates
// among it, failing on an error.
func (r *rawStream) updates(d time.Duration) []*workerv1.ControlUpdate {
	r.t.Helper()
	var out []*workerv1.ControlUpdate
	for deadline := time.Now().Add(d); time.Now().Before(deadline); {
		msg, err, ok := r.next(time.Until(deadline))
		if !ok {
			break
		}
		if err != nil {
			r.t.Fatalf("the stream ended: %v", err)
		}
		if u := msg.GetUpdate(); u != nil {
			out = append(out, u)
		}
		if p := msg.GetGatewayPins(); p != nil {
			r.pins = append(r.pins, p)
		}
	}
	return out
}

// awaitUpdates reads until n updates came or within passed, then for a
// quiet spell more, and returns all the updates read.
func (r *rawStream) awaitUpdates(n int, within, quiet time.Duration) []*workerv1.ControlUpdate {
	r.t.Helper()
	var out []*workerv1.ControlUpdate
	for deadline := time.Now().Add(within); len(out) < n && time.Now().Before(deadline); {
		msg, err, ok := r.next(time.Until(deadline))
		if !ok {
			break
		}
		if err != nil {
			r.t.Fatalf("the stream ended: %v", err)
		}
		if u := msg.GetUpdate(); u != nil {
			out = append(out, u)
		}
		if p := msg.GetGatewayPins(); p != nil {
			r.pins = append(r.pins, p)
		}
	}
	return append(out, r.updates(quiet)...)
}

// untilPins reads what the gateway sends until pins came or d passed,
// failing on an error. Updates read meanwhile are kept in early.
func (r *rawStream) untilPins(d time.Duration) {
	r.t.Helper()
	for deadline := time.Now().Add(d); len(r.pins) == 0 && time.Now().Before(deadline); {
		msg, err, ok := r.next(time.Until(deadline))
		if !ok {
			return
		}
		if err != nil {
			r.t.Fatalf("the stream ended: %v", err)
		}
		if u := msg.GetUpdate(); u != nil {
			r.early = append(r.early, u)
		}
		if p := msg.GetGatewayPins(); p != nil {
			r.pins = append(r.pins, p)
		}
	}
}

// ended is the status the stream ends with.
func (r *rawStream) ended() codes.Code {
	r.t.Helper()
	for {
		_, err, ok := r.next(15 * time.Second)
		if !ok {
			r.t.Fatal("the stream did not end")
		}
		if err != nil {
			return status.Code(err)
		}
	}
}

func updateSeqs(us []*workerv1.ControlUpdate) []uint64 {
	out := []uint64{}
	for _, u := range us {
		out = append(out, u.GetSeq())
	}
	return out
}

func sameSeqs(got []uint64, want ...uint64) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func csrPEM(t *testing.T, key *ecdsa.PrivateKey) string {
	t.Helper()
	der, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{}, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: der}))
}

// renewalState is what an acknowledgement or a renewal changes for a
// Worker: the updates it has not acknowledged, its update cursor, and its
// certificates (fingerprint, renewed from, revoked).
type renewalState struct {
	updates      string
	controlSeq   int64
	certificates string
}

func (p *renewalPlane) renewalState(t *testing.T, workerID tenant.ID) renewalState {
	t.Helper()
	var st renewalState
	p.asOwner([]string{"worker_control_updates", "worker_sessions", "worker_certificates"}, func(tx pgx.Tx) error {
		ctx := context.Background()
		if err := tx.QueryRow(ctx, `SELECT coalesce(string_agg(seq::text, ',' ORDER BY seq), '') FROM worker_control_updates WHERE worker_id = $1`, workerID).Scan(&st.updates); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT control_seq FROM worker_sessions WHERE worker_id = $1`, workerID).Scan(&st.controlSeq); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT string_agg(encode(fingerprint, 'hex') || ':' || coalesce(encode(renewed_from, 'hex'), '-') || ':' || (revoked_at IS NOT NULL)::text, ',' ORDER BY issued_at, fingerprint)
			FROM worker_certificates WHERE worker_id = $1`, workerID).Scan(&st.certificates)
	})
	return st
}

// sessionCert is the fingerprint of the certificate the Worker's session
// row says the stream was opened with.
func (p *renewalPlane) sessionCert(t *testing.T, workerID tenant.ID) []byte {
	t.Helper()
	var fp []byte
	p.asOwner([]string{"worker_sessions"}, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), `SELECT cert_fingerprint FROM worker_sessions WHERE worker_id = $1`, workerID).Scan(&fp)
	})
	return fp
}

// AT-004 (P1-001D), on the wire: a Worker that keeps updates is told the
// pins of the certificates the gateway loaded on every stream; what it did
// not acknowledge comes again on its next stream, after what it
// acknowledged, in order and once; a Worker that does not keep updates is
// sent none; a Worker ahead of the registry is told OutOfRange; an ack of
// nothing sent ends the stream. A stream opened with a renewed certificate
// retires the old one before it is answered, whether or not the Worker
// keeps updates, and a stream of the old certificate still open loses it.
func TestUpdatesReplayOverTheStream(t *testing.T) {
	transportContract(t, updatesReplay)
}

func updatesReplay(t *testing.T, tr worker.Transport) {
	openRaw := rawTransport(tr).open
	other := worker.GRPC
	if tr == worker.GRPC {
		other = worker.WSS
	}
	p := newRenewalPlane(t, 0)
	next, err := gateway.PrepareIdentity(p.caDir, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	current := p.id
	p.restart(current, next.Pin())

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	code, err := p.registry.IssueCode(context.Background(), p.owner, "raw")
	if err != nil {
		t.Fatal(err)
	}
	enr, err := p.registry.Enroll(context.Background(), code.Code, csrPEM(t, key))
	if err != nil {
		t.Fatal(err)
	}
	cert := tls.Certificate{Certificate: [][]byte{enr.Certificate.DER}, PrivateKey: key}
	scope := &workerv1.Scope{TenantId: tenant.FormatID(enr.Worker.TenantID), WorkerId: tenant.FormatID(enr.Worker.ID)}
	const quiet = 700 * time.Millisecond
	// The pins are waited for, up to a deadline (the fifth review's
	// Claude L1: a fixed quiet spell missed them on a loaded host); a
	// quiet spell only shows that something does not come.
	wantPins := func(s *rawStream, what, current, next string) {
		t.Helper()
		s.untilPins(15 * time.Second)
		if len(s.pins) != 1 || s.pins[0].GetCurrent() != current || s.pins[0].GetNext() != next {
			t.Fatalf("%s: pins %v, want %s %s", what, s.pins, current, next)
		}
	}

	// The first stream gets the pins and no update, and acknowledges
	// something it was never sent: the stream ends.
	s := openRaw(t, p.addr, cert, scope, &workerv1.Hello{ResumeUpdates: true})
	wantPins(s, "the first stream", current.Pin(), next.Pin())
	if got := append(s.early, s.updates(quiet)...); len(got) != 0 {
		t.Fatalf("the first stream: %v", got)
	}
	// Once: the quiet spell brought no second announcement (the sixth
	// review's B-L19).
	wantPins(s, "the first stream, after the quiet spell", current.Pin(), next.Pin())
	s.ack(5)
	if c := s.ended(); c != codes.InvalidArgument {
		t.Fatalf("an ack of nothing sent: %v", c)
	}

	// Early, a renewal request gets nothing.
	s = openRaw(t, p.addr, cert, scope, &workerv1.Hello{ResumeUpdates: true})
	s.updates(quiet)
	s.heartbeat(csrPEM(t, key))
	if got := s.updates(quiet); len(got) != 0 {
		t.Fatalf("an early renewal: %v", got)
	}
	// Five days on it is in the window.
	fp := sha256.Sum256(enr.Certificate.DER)
	p.asOwner([]string{"worker_certificates"}, func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(),
			`UPDATE worker_certificates SET issued_at = issued_at - interval '5 days',
			   not_before = not_before - interval '5 days', not_after = not_after - interval '5 days'
			 WHERE fingerprint = $1`, fp[:])
		return err
	})
	// The same certificate opens a stream on the other transport: the
	// first stream's session is replaced. Its renewal request, in the
	// window, is refused and changes nothing (ADR-033 decision 8).
	before := p.renewalState(t, enr.Worker.ID)
	current2 := rawTransport(other).open(t, p.addr, cert, scope, &workerv1.Hello{ResumeUpdates: true})
	wantPins(current2, "the stream on the other transport", current.Pin(), next.Pin())
	staleKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	s.heartbeat(csrPEM(t, staleKey))
	if c := s.ended(); c != codes.Aborted {
		t.Fatalf("a renewal request of the replaced session: %v", c)
	}
	s.close()
	if after := p.renewalState(t, enr.Worker.ID); after != before {
		t.Fatalf("a refused renewal request changed the renewal state: %+v, was %+v", after, before)
	}
	s = current2
	nextKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	s.heartbeat(csrPEM(t, nextKey))
	// What is to come is waited for up to a deadline, and the quiet spell
	// after it shows that nothing more comes (the sixth review's B, on
	// positive observations in a fixed spell).
	got := s.awaitUpdates(1, 15*time.Second, quiet)
	if !sameSeqs(updateSeqs(got), 1) || got[0].GetRenewedCertificate() == nil {
		t.Fatalf("a renewal in the window: %v", got)
	}
	renewedDER := got[0].GetRenewedCertificate().GetCertificate()
	renewed, err := x509.ParseCertificate(renewedDER)
	if err != nil {
		t.Fatal(err)
	}
	if public, ok := renewed.PublicKey.(*ecdsa.PublicKey); !ok || !public.Equal(&nextKey.PublicKey) {
		t.Fatal("the renewed certificate is not for the requested key")
	}
	// The stream breaks before the Worker keeps it.
	s.close()

	// Not acknowledged, it comes again.
	s = openRaw(t, p.addr, cert, scope, &workerv1.Hello{ResumeUpdates: true})
	got = s.awaitUpdates(1, 15*time.Second, quiet)
	if !sameSeqs(updateSeqs(got), 1) || string(got[0].GetRenewedCertificate().GetCertificate()) != string(renewedDER) {
		t.Fatalf("after 0: %v", updateSeqs(got))
	}
	// Same certificate, different transport. The replacement gets the
	// identical unacknowledged update and fences the first stream's ACK.
	stale := s
	s = rawTransport(other).open(t, p.addr, cert, scope, &workerv1.Hello{ResumeUpdates: true})
	got = s.awaitUpdates(1, 15*time.Second, quiet)
	if !sameSeqs(updateSeqs(got), 1) || !bytes.Equal(got[0].GetRenewedCertificate().GetCertificate(), renewedDER) {
		t.Fatalf("cross-transport replay: %v", updateSeqs(got))
	}
	pending := p.renewalState(t, enr.Worker.ID)
	if pending.updates != "1" {
		t.Fatalf("before the stale acknowledgement the pending updates are %q, want 1", pending.updates)
	}
	stale.ack(1)
	if c := stale.ended(); c != codes.Aborted {
		t.Fatalf("stale acknowledgement: %v", c)
	}
	stale.close()
	// The refused acknowledgement removed nothing: update 1 is still
	// pending, and the cursor did not move.
	if after := p.renewalState(t, enr.Worker.ID); after != pending {
		t.Fatalf("a refused acknowledgement changed the state: %+v, was %+v", after, pending)
	}
	s.ack(1)
	s.heartbeat("")
	if got := s.updates(quiet); len(got) != 0 {
		t.Fatalf("after acknowledging 1: %v", got)
	}
	s.close()

	// After 1, nothing.
	s = openRaw(t, p.addr, cert, scope, &workerv1.Hello{ResumeUpdates: true, LastControlSeq: 1})
	if got := s.updates(quiet); len(got) != 0 {
		t.Fatalf("after 1: %v", got)
	}
	s.close()

	// Another rotation is prepared and the server restarted. A Worker that
	// does not keep updates is told nothing; one that does is told the
	// pins the gateway loaded now, not what it was told before.
	if err := os.Remove(filepath.Join(p.caDir, gateway.NextIdentityFile)); err != nil {
		t.Fatal(err)
	}
	third, err := gateway.PrepareIdentity(p.caDir, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	p.restart(current, third.Pin())
	s = openRaw(t, p.addr, cert, scope, &workerv1.Hello{})
	if got := s.updates(quiet); len(got) != 0 || len(s.pins) != 0 {
		t.Fatalf("a Worker that keeps no updates: %v, %v", got, s.pins)
	}
	s.close()
	s = openRaw(t, p.addr, cert, scope, &workerv1.Hello{ResumeUpdates: true, LastControlSeq: 1})
	wantPins(s, "the third rotation", current.Pin(), third.Pin())
	s.updates(quiet)
	wantPins(s, "the third rotation, after the quiet spell", current.Pin(), third.Pin())
	s.close()
	// Withdrawn, the next pin is told as none.
	p.restart(current, "")
	s = openRaw(t, p.addr, cert, scope, &workerv1.Hello{ResumeUpdates: true, LastControlSeq: 1})
	wantPins(s, "a withdrawn rotation", current.Pin(), "")
	s.updates(quiet)
	wantPins(s, "a withdrawn rotation, after the quiet spell", current.Pin(), "")
	s.close()

	// A Worker ahead of the registry is told so.
	s = openRaw(t, p.addr, cert, scope, &workerv1.Hello{ResumeUpdates: true, LastControlSeq: 99})
	if c := s.ended(); c != codes.OutOfRange {
		t.Fatalf("a Worker ahead: %v", c)
	}

	// A stream of the old certificate is open when a Worker that keeps no
	// updates (an older build) opens one with the renewed certificate:
	// the old certificate is retired before that stream is answered, and
	// the old stream loses it at its next heartbeat.
	oldStream := openRaw(t, p.addr, cert, scope, &workerv1.Hello{ResumeUpdates: true, LastControlSeq: 1})
	oldStream.updates(quiet)
	renewedCert := tls.Certificate{Certificate: [][]byte{renewedDER}, PrivateKey: nextKey}
	s = rawTransport(other).open(t, p.addr, renewedCert, scope, &workerv1.Hello{})
	if msg, err, ok := s.next(15 * time.Second); !ok || err != nil || msg.GetAck() == nil {
		t.Fatalf("the renewed certificate's stream: %v, %v, %v", msg, err, ok)
	}
	old, err := x509.ParseCertificate(enr.Certificate.DER)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.registry.VerifyPeer(context.Background(), old); !errors.Is(err, enrollment.ErrCertificateRejected) {
		t.Fatalf("the old certificate after the switch: %v", err)
	}
	renewedFP := sha256.Sum256(renewedDER)
	if got := p.sessionCert(t, enr.Worker.ID); string(got) != string(renewedFP[:]) {
		t.Fatalf("the session is of %x, want the renewed certificate", got)
	}
	oldStream.heartbeat("")
	if c := oldStream.ended(); c != codes.Unauthenticated && c != codes.Aborted {
		t.Fatalf("the old certificate's stream: %v", c)
	}
	s.close()
	s = openRaw(t, p.addr, cert, scope, &workerv1.Hello{ResumeUpdates: true, LastControlSeq: 1})
	if c := s.ended(); c != codes.Unauthenticated {
		t.Fatalf("the retired certificate: %v", c)
	}

	// Revoked, the Worker opens no stream and gets nothing.
	if _, _, err := p.registry.Revoke(context.Background(), p.owner, tenant.Mutation{
		Key: "revoke-raw-stream-0001", Method: "POST", Path: "/v1/workers/" + scope.WorkerId + "/revoke", BodyHash: sha256.Sum256(nil),
	}, enr.Worker.ID); err != nil {
		t.Fatal(err)
	}
	s = openRaw(t, p.addr, renewedCert, scope, &workerv1.Hello{ResumeUpdates: true, LastControlSeq: 1})
	if c := s.ended(); c != codes.Unauthenticated {
		t.Fatalf("a revoked Worker: %v", c)
	}
}
