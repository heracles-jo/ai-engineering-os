package worker

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/gateway"
	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

// updateScript is a gateway that keeps every Hello, the certificate each
// stream was opened with and every message after it, and lets the test
// say what to send.
type updateScript struct {
	workerv1.UnimplementedWorkerGatewayServer
	mu      sync.Mutex
	hellos  []*workerv1.Hello
	certs   [][]byte
	got     []*workerv1.WorkerEnvelope
	streams int
	serve   func(attempt int, stream serverStream, hello *workerv1.Hello) error
}

func (s *updateScript) Connect(stream serverStream) error {
	first, err := stream.Recv()
	if err != nil {
		return err
	}
	var leaf []byte
	if p, ok := peer.FromContext(stream.Context()); ok {
		if info, ok := p.AuthInfo.(credentials.TLSInfo); ok && len(info.State.PeerCertificates) > 0 {
			leaf = info.State.PeerCertificates[0].Raw
		}
	}
	s.mu.Lock()
	s.hellos = append(s.hellos, first.GetHello())
	s.certs = append(s.certs, leaf)
	s.streams++
	attempt := s.streams
	s.mu.Unlock()
	return s.serve(attempt, stream, first.GetHello())
}

func (s *updateScript) record(msg *workerv1.WorkerEnvelope) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.got = append(s.got, msg)
}

func (s *updateScript) snapshot() (hellos []*workerv1.Hello, certs [][]byte, got []*workerv1.WorkerEnvelope) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*workerv1.Hello(nil), s.hellos...), append([][]byte(nil), s.certs...), append([]*workerv1.WorkerEnvelope(nil), s.got...)
}

func startUpdateScript(t *testing.T, serve func(attempt int, stream serverStream, hello *workerv1.Hello) error) (*plane, *updateScript) {
	t.Helper()
	s := &updateScript{serve: serve}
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

func ctlAck(seq uint64) *workerv1.ControlEnvelope {
	return &workerv1.ControlEnvelope{Seq: seq, Payload: &workerv1.ControlEnvelope_Ack{Ack: &workerv1.Ack{Seq: seq}}}
}

func update(u *workerv1.ControlUpdate) *workerv1.ControlEnvelope {
	return &workerv1.ControlEnvelope{Seq: 100 + u.GetSeq(), Payload: &workerv1.ControlEnvelope_Update{Update: u}}
}

// answer acknowledges what the Worker sends, keeps it, and calls then on
// each message.
func (s *updateScript) answer(stream serverStream, then func(*workerv1.WorkerEnvelope) error) error {
	if err := stream.Send(ctlAck(1)); err != nil {
		return err
	}
	for {
		msg, err := stream.Recv()
		if err != nil {
			return nil
		}
		s.record(msg)
		if msg.GetHeartbeat() != nil {
			if err := stream.Send(ctlAck(msg.GetSeq())); err != nil {
				return err
			}
		}
		if then != nil {
			if err := then(msg); err != nil {
				return err
			}
		}
	}
}

// csrKey is the public key of a signing request.
func csrKey(t *testing.T, text string) *ecdsa.PublicKey {
	t.Helper()
	block, _ := pem.Decode([]byte(text))
	if block == nil {
		t.Fatal("no PEM signing request")
	}
	csr, err := x509.ParseCertificateRequest(block.Bytes)
	if err != nil || csr.CheckSignature() != nil {
		t.Fatalf("the signing request: %v", err)
	}
	return csr.PublicKey.(*ecdsa.PublicKey)
}

func loadedState(t *testing.T, dir string) State {
	t.Helper()
	st, err := LoadState(dir)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// csrs are the renewal requests among what the Worker sent.
func csrs(got []*workerv1.WorkerEnvelope) []string {
	var out []string
	for _, m := range got {
		if c := m.GetHeartbeat().GetRenewalCsr(); c != "" {
			out = append(out, c)
		}
	}
	return out
}

// The Worker asks for its next certificate in the last third of the one in
// use, and not before: four days into a seven-day certificate it does not
// ask, five days in it does, for a key it made, kept and named, and the
// same key every time it asks.
func TestRenewalWaitsForTheWindow(t *testing.T) {
	p, script := startUpdateScript(t, nil)
	script.serve = func(_ int, stream serverStream, _ *workerv1.Hello) error { return script.answer(stream, nil) }
	p.set(func(p *plane) { p.lifetime = 7 * 24 * time.Hour })
	dir := p.enroll()
	enrolledState := loadedState(t, dir)
	var offset atomic.Int64
	offset.Store(int64(4 * 24 * time.Hour))
	clock := func() time.Time { return time.Now().Add(time.Duration(offset.Load())) }
	r := start(t, dir, func(o *RunOptions) { o.Now = clock })

	waitFor(t, "heartbeats on day 4", func() bool { _, _, got := script.snapshot(); return len(got) >= 5 })
	if _, _, got := script.snapshot(); len(csrs(got)) != 0 {
		t.Fatal("the Worker asked for a certificate on day 4")
	}
	if st := loadedState(t, dir); st.PendingKeyID != "" {
		t.Fatalf("a key was made on day 4: %+v", st)
	}

	offset.Store(int64(5 * 24 * time.Hour))
	waitFor(t, "two requests on day 5", func() bool { _, _, got := script.snapshot(); return len(csrs(got)) >= 2 })
	r.stop()
	_, _, got := script.snapshot()
	requests := csrs(got)
	first, second := csrKey(t, requests[0]), csrKey(t, requests[1])
	if !first.Equal(second) {
		t.Fatal("the Worker asked for two keys")
	}
	st := loadedState(t, dir)
	cert, err := loadCertificate(dir, st.KeyID)
	if err != nil {
		t.Fatal(err)
	}
	if cert.PublicKey.(*ecdsa.PublicKey).Equal(first) {
		t.Fatal("the Worker asked for the key it uses")
	}
	if st.KeyID != enrolledState.KeyID || st.PendingKeyID != keyIDOf(first) {
		t.Fatalf("the state after asking: %+v", st)
	}
	key, err := loadKey(st.KeyStorage, dir, st.PendingKeyID)
	if err != nil || !key.PublicKey.Equal(first) {
		t.Fatalf("the pending key is not kept: %v", err)
	}
	if strings.Contains(r.logs.String(), "PRIVATE KEY") || strings.Contains(r.logs.String(), "CERTIFICATE REQUEST") {
		t.Error("the Worker logged its key or request")
	}

	// Started again, it asks for the same key.
	r = start(t, dir, func(o *RunOptions) { o.Now = clock })
	waitFor(t, "a request after the restart", func() bool { _, _, got := script.snapshot(); return len(csrs(got)) > len(requests) })
	r.stop()
	_, _, got = script.snapshot()
	if again := csrs(got); !csrKey(t, again[len(again)-1]).Equal(first) {
		t.Fatal("after a restart the Worker asked for another key")
	}
}

// signFor signs what the gateway would for the key of a signing request:
// a certificate that names the Worker as the one in use does.
func signFor(t *testing.T, p *plane, csr string, in *x509.Certificate, lifetime time.Duration) []byte {
	t.Helper()
	certPEM, err := p.ca.sign(&x509.Certificate{
		Subject:     pkix.Name{CommonName: in.Subject.CommonName},
		URIs:        in.URIs,
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}, csrKey(t, csr), lifetime)
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(certPEM)
	return block.Bytes
}

// A renewed certificate is kept before it is acknowledged, and the next
// stream opens with it at once, after the last update kept; the key and
// certificate it replaced are removed then.
func TestRenewedCertificateIsTakenUp(t *testing.T) {
	var renewed atomic.Pointer[[]byte]
	p, script := startUpdateScript(t, nil)
	p.set(func(p *plane) { p.lifetime = 30 * time.Minute })
	dir := p.enroll()
	old := loadedState(t, dir)
	oldCert, err := loadCertificate(dir, old.KeyID)
	if err != nil {
		t.Fatal(err)
	}
	// The first stream answers a request with a certificate.
	script.serve = func(attempt int, stream serverStream, _ *workerv1.Hello) error {
		if attempt > 1 {
			return script.answer(stream, nil)
		}
		return script.answer(stream, func(msg *workerv1.WorkerEnvelope) error {
			csr := msg.GetHeartbeat().GetRenewalCsr()
			if csr == "" || renewed.Load() != nil {
				return nil
			}
			der := signFor(t, p, csr, oldCert, 2*time.Hour)
			renewed.Store(&der)
			return stream.Send(update(&workerv1.ControlUpdate{Seq: 1, Change: &workerv1.ControlUpdate_RenewedCertificate{
				RenewedCertificate: &workerv1.RenewedCertificate{Certificate: der}}}))
		})
	}
	// Thirty minutes from an hour ago: in the window at once.
	r := start(t, dir, nil)
	waitFor(t, "the second stream", func() bool { hellos, _, _ := script.snapshot(); return len(hellos) >= 2 })
	waitFor(t, "the replaced key to go", func() bool { return loadedState(t, dir).RetiredKeyID == "" })
	r.stop()

	hellos, certs, got := script.snapshot()
	der := *renewed.Load()
	if !hellos[0].GetResumeUpdates() || hellos[0].GetLastControlSeq() != 0 || hellos[1].GetLastControlSeq() != 1 {
		t.Fatalf("the Hellos: %v, %v", hellos[0], hellos[1])
	}
	if string(certs[0]) != string(oldCert.Raw) || string(certs[1]) != string(der) {
		t.Fatal("the second stream did not open with the renewed certificate")
	}
	var acked bool
	for _, m := range got {
		if m.GetAck().GetSeq() == 1 {
			acked = true
		}
	}
	if !acked {
		t.Fatal("the renewed certificate was not acknowledged")
	}
	st := loadedState(t, dir)
	sum := sha256.Sum256(der)
	if st.KeyID == old.KeyID || st.ControlSeq != 1 || st.PendingKeyID != "" || st.RetiredKeyID != "" {
		t.Fatalf("the state after the renewal: %+v", st)
	}
	if status, err := ReadStatus(dir); err != nil || status.CertFingerprint != hex.EncodeToString(sum[:]) {
		t.Fatalf("status after the renewal: %+v, %v", status, err)
	}
	for _, gone := range []string{old.KeyID + keyFileSuffix, old.KeyID + certFileSuffix} {
		if _, err := os.Stat(filepath.Join(dir, gone)); !os.IsNotExist(err) {
			t.Errorf("%s stays: %v", gone, err)
		}
	}
}

// A certificate that is not for the key made for it, or names another
// Worker, is acknowledged and not used: the Worker goes on with the one it
// has.
func TestRenewedCertificateThatDoesNotFitIsNotUsed(t *testing.T) {
	for name, bad := range map[string]func(t *testing.T, p *plane, csr string, in *x509.Certificate) []byte{
		"another key": func(t *testing.T, p *plane, _ string, in *x509.Certificate) []byte {
			other := newKey(t)
			der, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{}, other)
			if err != nil {
				t.Fatal(err)
			}
			return signFor(t, p, string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: der})), in, 2*time.Hour)
		},
		"another name": func(t *testing.T, p *plane, csr string, _ *x509.Certificate) []byte {
			return signFor(t, p, csr, &x509.Certificate{Subject: pkix.Name{CommonName: "someone else"}}, 2*time.Hour)
		},
		"shorter": func(t *testing.T, p *plane, csr string, in *x509.Certificate) []byte {
			return signFor(t, p, csr, in, 10*time.Minute)
		},
		"not a certificate": func(*testing.T, *plane, string, *x509.Certificate) []byte { return []byte{0x30, 0x00} },
	} {
		t.Run(name, func(t *testing.T) {
			var sent atomic.Bool
			p, script := startUpdateScript(t, nil)
			p.set(func(p *plane) { p.lifetime = 30 * time.Minute })
			dir := p.enroll()
			old := loadedState(t, dir)
			oldCert, err := loadCertificate(dir, old.KeyID)
			if err != nil {
				t.Fatal(err)
			}
			script.serve = func(_ int, stream serverStream, _ *workerv1.Hello) error {
				return script.answer(stream, func(msg *workerv1.WorkerEnvelope) error {
					csr := msg.GetHeartbeat().GetRenewalCsr()
					if csr == "" || sent.Swap(true) {
						return nil
					}
					return stream.Send(update(&workerv1.ControlUpdate{Seq: 1, Change: &workerv1.ControlUpdate_RenewedCertificate{
						RenewedCertificate: &workerv1.RenewedCertificate{Certificate: bad(t, p, csr, oldCert)}}}))
				})
			}
			r := start(t, dir, nil)
			waitFor(t, "the update kept", func() bool { return loadedState(t, dir).ControlSeq == 1 })
			waitFor(t, "a later heartbeat", func() bool {
				_, _, got := script.snapshot()
				return len(got) > 0 && got[len(got)-1].GetSeq() > 4
			})
			r.stillRunning()
			r.stop()
			hellos, _, _ := script.snapshot()
			st := loadedState(t, dir)
			if len(hellos) != 1 || st.KeyID != old.KeyID || st.PendingKeyID == "" {
				t.Fatalf("after a certificate that does not fit: %d streams, %+v", len(hellos), st)
			}
		})
	}
}

// Pins: a Worker that pins the gateway takes the next pin from a gateway
// that presents the pinned certificate on that very connection; it ignores
// pins said of a certificate it is not connected to, and a Worker that
// checks the gateway with the roots of its system ignores all of them.
func TestPins(t *testing.T) {
	a := "sha256:" + strings.Repeat("a", 64)
	b := "sha256:" + strings.Repeat("b", 64)
	c := "sha256:" + strings.Repeat("c", 64)
	s := &session{log: slog.New(slog.DiscardHandler)}
	s.sawPin(a)
	for _, tt := range []struct {
		name  string
		state State
		pins  *workerv1.GatewayPins
		want  string
	}{
		{"announced", State{ServerPin: a}, &workerv1.GatewayPins{Current: a, Next: b}, b},
		{"withdrawn", State{ServerPin: a, NextServerPin: b}, &workerv1.GatewayPins{Current: a}, ""},
		{"replaced", State{ServerPin: a, NextServerPin: b}, &workerv1.GatewayPins{Current: a, Next: c}, c},
		{"the pinned one", State{ServerPin: a}, &workerv1.GatewayPins{Current: a, Next: a}, ""},
		{"of another certificate", State{ServerPin: a, NextServerPin: b}, &workerv1.GatewayPins{Current: c, Next: c}, b},
		{"no current", State{ServerPin: a}, &workerv1.GatewayPins{Next: c}, ""},
		{"malformed", State{ServerPin: a}, &workerv1.GatewayPins{Current: a, Next: "sha256:XYZ"}, ""},
		{"system roots", State{}, &workerv1.GatewayPins{Current: a, Next: b}, ""},
	} {
		next := tt.state
		s.pins(&next, tt.pins)
		if next.NextServerPin != tt.want || next.ServerPin != tt.state.ServerPin {
			t.Errorf("%s: %q, %q; want next %q", tt.name, next.ServerPin, next.NextServerPin, tt.want)
		}
	}
}

// The Worker follows the gateway through a rotation it was told of: it
// connects to the certificate announced, and pins it from then on.
func TestWorkerFollowsAnAnnouncedRotation(t *testing.T) {
	p := startPlane(t)
	dir := p.enroll()
	next, err := gateway.PrepareIdentity(p.dir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	st := loadedState(t, dir)
	st.NextServerPin = next.Pin()
	if err := saveState(dir, st); err != nil {
		t.Fatal(err)
	}
	r := start(t, dir, nil)
	waitFor(t, "a heartbeat", func() bool { _, _, beats, _ := p.reg.counts(); return beats > 0 })
	// The gateway still presents the pinned one: nothing changes.
	if got := loadedState(t, dir); got.ServerPin != st.ServerPin || got.NextServerPin != next.Pin() {
		t.Fatalf("before the rotation: %+v", got)
	}
	p.stop()
	rotated, prepared, err := gateway.RotateIdentity(p.dir, time.Now())
	if err != nil || !prepared {
		t.Fatal(prepared, err)
	}
	p.serve(rotated)
	waitFor(t, "the rotated pin", func() bool {
		got := loadedState(t, dir)
		return got.ServerPin == next.Pin() && got.NextServerPin == ""
	})
	r.stillRunning()
	r.stop()
	// Told nothing, a Worker does not follow a rotation.
	other := p.enroll()
	p.stop()
	again, _, err := gateway.RotateIdentity(p.dir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	p.serve(again)
	r = start(t, other, nil)
	waitFor(t, "the refusal in the log", func() bool { return strings.Contains(r.logs.String(), "fingerprint mismatch") })
	r.stop()
	if got := loadedState(t, other); got.ServerPin == again.Pin() {
		t.Fatal("a Worker that was told nothing pins the new certificate")
	}
}

// A Worker the Control Plane does not know as far as it says starts again
// from zero.
func TestOutOfRangeStartsFromZero(t *testing.T) {
	p, script := startUpdateScript(t, nil)
	script.serve = func(attempt int, stream serverStream, _ *workerv1.Hello) error {
		if attempt == 1 {
			return status.Error(codes.OutOfRange, "the acknowledged update is unknown; start again from zero")
		}
		return script.answer(stream, nil)
	}
	dir := p.enroll()
	st := loadedState(t, dir)
	st.ControlSeq = 7
	if err := saveState(dir, st); err != nil {
		t.Fatal(err)
	}
	r := start(t, dir, nil)
	waitFor(t, "a second stream", func() bool { hellos, _, _ := script.snapshot(); return len(hellos) >= 2 })
	r.stop()
	hellos, _, _ := script.snapshot()
	if hellos[0].GetLastControlSeq() != 7 || hellos[1].GetLastControlSeq() != 0 {
		t.Fatalf("the Hellos say %d, then %d", hellos[0].GetLastControlSeq(), hellos[1].GetLastControlSeq())
	}
}

// An update kept already is not kept again; a change this build does not
// know is kept as seen.
func TestKeepIsOnce(t *testing.T) {
	p := startPlane(t)
	dir := p.enroll()
	st := loadedState(t, dir)
	st.ControlSeq = 3
	s := &session{log: slog.New(slog.DiscardHandler), stateDir: dir, state: st, now: time.Now}
	s.sawPin(st.ServerPin)
	if renewed, err := s.keep(&workerv1.ControlUpdate{Seq: 3, Change: &workerv1.ControlUpdate_GatewayPins{
		GatewayPins: &workerv1.GatewayPins{Current: st.ServerPin, Next: "sha256:" + strings.Repeat("d", 64)}}}); err != nil || renewed {
		t.Fatal(renewed, err)
	}
	if got := loadedState(t, dir); got.NextServerPin != "" {
		t.Fatalf("an update kept before was kept again: %+v", got)
	}
	if _, err := s.keep(&workerv1.ControlUpdate{Seq: 4}); err != nil {
		t.Fatal(err)
	}
	if got := loadedState(t, dir); got.ControlSeq != 4 {
		t.Fatalf("an unknown change: %+v", got)
	}
}

// worker.json holds what an update left only in the forms it can.
func TestStateOfUpdates(t *testing.T) {
	p := startPlane(t)
	dir := p.enroll()
	good := loadedState(t, dir)
	for name, change := range map[string]func(*State){
		"a next pin without a pin":  func(s *State) { s.ServerPin, s.NextServerPin = "", "sha256:"+strings.Repeat("b", 64) },
		"a malformed next pin":      func(s *State) { s.NextServerPin = "sha256:B" },
		"a malformed pending key":   func(s *State) { s.PendingKeyID = "../x" },
		"the key in use as pending": func(s *State) { s.PendingKeyID = s.KeyID },
		"a malformed retired key":   func(s *State) { s.RetiredKeyID = "x" },
		"the key in use as retired": func(s *State) { s.RetiredKeyID = s.KeyID },
	} {
		st := good
		change(&st)
		if err := st.validate(); err == nil {
			t.Errorf("%s was taken", name)
		}
	}
	// trust-server forgets an announced pin.
	good.NextServerPin = "sha256:" + strings.Repeat("b", 64)
	if err := saveState(dir, good); err != nil {
		t.Fatal(err)
	}
	if st, err := TrustServer(dir, "sha256:"+strings.Repeat("c", 64)); err != nil || st.NextServerPin != "" {
		t.Fatalf("trust-server: %+v, %v", st, err)
	}
}
