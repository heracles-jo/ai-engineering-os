package worker

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/url"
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
	errs    []error
	serve   func(attempt int, stream serverStream, hello *workerv1.Hello) error
}

// fail records what went wrong in a handler, which runs on a goroutine of
// the server where t.Fatal must not be called. The test fails at its end.
func (s *updateScript) fail(err error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.errs = append(s.errs, err)
	return err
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
	return startUpdateScriptAt(t, time.Now(), &updateScript{serve: serve})
}

func startUpdateScriptAt(t *testing.T, at time.Time, s *updateScript) (*plane, *updateScript) {
	t.Helper()
	t.Cleanup(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, err := range s.errs {
			t.Errorf("in the gateway: %v", err)
		}
	})
	p := &plane{t: t, ca: newTestCA(t), reg: &fakeRegistry{}, dir: filepath.Join(t.TempDir(), "ca"), script: s}
	if err := keyfile.MakeDir(p.dir); err != nil {
		t.Fatal(err)
	}
	id, err := gateway.InitIdentity(p.dir, at)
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
	return s.answerAfter(stream, nil, then)
}

// answerAfter is answer that sends first right after the answer to the
// Hello, as the gateway sends what was not acknowledged.
func (s *updateScript) answerAfter(stream serverStream, first []*workerv1.ControlEnvelope, then func(*workerv1.WorkerEnvelope) error) error {
	if err := stream.Send(ctlAck(1)); err != nil {
		return err
	}
	for _, env := range first {
		if err := stream.Send(env); err != nil {
			return err
		}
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
	key, err := parseCSR(text)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func parseCSR(text string) (*ecdsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(text))
	if block == nil {
		return nil, errors.New("no PEM signing request")
	}
	csr, err := x509.ParseCertificateRequest(block.Bytes)
	if err != nil {
		return nil, err
	}
	if err := csr.CheckSignature(); err != nil {
		return nil, err
	}
	key, ok := csr.PublicKey.(*ecdsa.PublicKey)
	if !ok {
		return nil, errors.New("not an ECDSA key")
	}
	return key, nil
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
func signFor(p *plane, csr string, in *x509.Certificate, lifetime time.Duration) ([]byte, error) {
	key, err := parseCSR(csr)
	if err != nil {
		return nil, err
	}
	certPEM, err := p.ca.sign(&x509.Certificate{
		Subject:     in.Subject,
		URIs:        in.URIs,
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}, key, lifetime)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(certPEM)
	return block.Bytes, nil
}

func renewal(seq uint64, der []byte) *workerv1.ControlEnvelope {
	return update(&workerv1.ControlUpdate{Seq: seq, Change: &workerv1.ControlUpdate_RenewedCertificate{
		RenewedCertificate: &workerv1.RenewedCertificate{Certificate: der}}})
}

// Log each attempt, including a discarded one or a Fatal in a wait.
// Keep CSR contents and certificate bytes out of the failure report.
func (s *updateScript) logExchange(t *testing.T, r *running) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var seqs, acks []uint64
	for _, hello := range s.hellos {
		seqs = append(seqs, hello.GetLastControlSeq())
	}
	for _, msg := range s.got {
		if a := msg.GetAck(); a != nil {
			acks = append(acks, a.GetSeq())
		}
	}
	t.Logf("streams=%d reconnect=%t Hellos=%v LastControlSeq=%v messages=%d ack seqs=%v script errors=%v; Worker log:\n%s",
		s.streams, s.streams > 1, s.hellos, seqs, len(s.got), acks, s.errs, r.logs)
}

// A retry gets its own script, enrollment and Worker. In particular a
// later Hello can never complete an exchange from an interrupted run.
func renewalScenario(t *testing.T, name string, exercise func(*testing.T, time.Duration) bool) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		withResponsiveStream(t, func(interval time.Duration) bool { return exercise(t, interval) })
	})
}

// A renewed certificate is kept before it is acknowledged, and the next
// stream opens with it at once, after the last update kept; the key and
// certificate it replaced are removed then.
//
// The gateway issues on the first request it gets, on whatever stream, and
// sends what was not acknowledged again on the next stream, as the
// registry does. The test waits for what the renewal does, not for a count
// of streams: a stream that ends before the request (the sixth review's
// B-M17: on a loaded host the 200 ms silence of the test interval ended the
// first stream before its request, and the test read a renewal never made)
// is one more stream. "cut before the request" makes that happen.
func TestRenewedCertificateIsTakenUp(t *testing.T) {
	for _, scenario := range []string{"issued on the first request", "cut before the request", "issued after replay check", "ack lost before recording"} {
		renewalScenario(t, scenario, func(t *testing.T, interval time.Duration) bool {
			cut := scenario == "cut before the request"
			late := scenario == "issued after replay check"
			lost := scenario == "ack lost before recording"
			var (
				issuance    sync.Mutex
				renewed     atomic.Pointer[[]byte]
				issuedOn    atomic.Int64
				deferredCSR = make(chan string, 1)
				cutOn       atomic.Int64
			)
			p, script := startUpdateScript(t, nil)
			p.set(func(p *plane) { p.lifetime = 30 * time.Minute })
			dir := p.enroll()
			old := loadedState(t, dir)
			oldCert, err := loadCertificate(dir, old.KeyID)
			if err != nil {
				t.Fatal(err)
			}
			// Overlapping handlers share one issuance. The old stream can
			// finish issuing after a new stream has already checked for replay.
			issue := func(attempt int, csr string) ([]byte, error) {
				issuance.Lock()
				defer issuance.Unlock()
				if der := renewed.Load(); der != nil {
					return *der, nil
				}
				der, err := signFor(p, csr, oldCert, 2*time.Hour)
				if err != nil {
					return nil, script.fail(err)
				}
				issuedOn.Store(int64(attempt))
				renewed.Store(&der)
				return der, nil
			}
			script.serve = func(attempt int, stream serverStream, hello *workerv1.Hello) error {
				if cut && attempt == 1 {
					// Answered, and ended before any heartbeat.
					if err := stream.Send(ctlAck(1)); err != nil {
						return err
					}
					return status.Error(codes.Unavailable, "cut")
				}
				var replay []*workerv1.ControlEnvelope
				if der := renewed.Load(); der != nil && hello.GetLastControlSeq() < 1 {
					replay = append(replay, renewal(1, *der))
				}
				if late && attempt > 1 {
					select {
					case csr := <-deferredCSR:
						if _, err := issue(1, csr); err != nil {
							return err
						}
					default:
					}
				}
				sent := len(replay) > 0 || hello.GetLastControlSeq() >= 1
				return script.answerAfter(stream, replay, func(msg *workerv1.WorkerEnvelope) error {
					csr := msg.GetHeartbeat().GetRenewalCsr()
					if csr == "" || sent {
						return nil
					}
					if late && attempt == 1 {
						deferredCSR <- csr
						return status.Error(codes.Unavailable, "cut with issuance in flight")
					}
					der, err := issue(attempt, csr)
					if err != nil {
						return err
					}
					sent = true
					if err := stream.Send(renewal(1, der)); err != nil {
						return err
					}
					if lost {
						// End before the next Recv. Only the next Hello can
						// tell this gateway that the update was kept.
						cutOn.Store(int64(attempt))
						return status.Error(codes.Unavailable, "cut before ack")
					}
					return nil
				})
			}
			r := start(t, dir, func(o *RunOptions) { o.HeartbeatInterval = interval })
			defer script.logExchange(t, r)
			wait := func(what string, ready func() bool) bool {
				waitForLogged(t, r, what, func() bool {
					// After issuance in the lost-ack case, let the Worker
					// reconnect and replay. Judge the cut by the next Hello
					// even if stateError or a stall was logged first.
					if lost && renewed.Load() != nil {
						return ready()
					}
					return ready() || streamInterrupted(r)
				})
				if !ready() {
					r.stop()
					return false
				}
				return true
			}
			// What the renewal does, each seen for itself: issued, kept
			// (another key, the seq), a stream opened with it, the
			// replaced key gone.
			if !wait("a renewal issued", func() bool { return renewed.Load() != nil }) {
				return false
			}
			der := *renewed.Load()
			if !wait("the renewal kept", func() bool {
				st := loadedState(t, dir)
				return st.KeyID != old.KeyID && st.ControlSeq == 1
			}) {
				return false
			}
			opened := func() int {
				_, certs, _ := script.snapshot()
				for i, c := range certs {
					if string(c) == string(der) {
						return i
					}
				}
				return -1
			}
			if !wait("a stream opened with the renewed certificate", func() bool { return opened() >= 0 }) {
				return false
			}
			if !wait("the replaced key to go", func() bool { return loadedState(t, dir).RetiredKeyID == "" }) {
				return false
			}
			r.stop()

			hellos, certs, got := script.snapshot()
			// A wrong ack is a failure even on an interrupted stream.
			var ackSeen bool
			for _, m := range got {
				if a := m.GetAck(); a != nil {
					if a.GetSeq() != 1 {
						t.Fatalf("ack seq %d, want 1", a.GetSeq())
					}
					ackSeen = true
				}
			}
			// first is zero-based, n is one-based. The Hello immediately
			// after issuance is hellos[n].
			first, n := opened(), int(issuedOn.Load())
			if late && n != 1 && streamInterrupted(r) {
				return false
			}
			if late && n != 1 {
				t.Fatalf("late issuance did not use the first stream: %d", n)
			}
			if cut && n < 2 {
				t.Fatalf("issued on stream %d after a stream cut before the request", n)
			}
			// Every stream before the first one with the renewed
			// certificate opened with the old one and had kept nothing;
			// that one opened after the update kept.
			for i := 0; i < first; i++ {
				if !hellos[i].GetResumeUpdates() || hellos[i].GetLastControlSeq() != 0 || string(certs[i]) != string(oldCert.Raw) {
					t.Fatalf("stream %d before the switch: %v", i+1, hellos[i])
				}
			}
			if first < n || hellos[first].GetLastControlSeq() != 1 {
				t.Fatalf("the stream with the renewed certificate is %d (issued on %d): %v", first+1, n, hellos[first])
			}
			// The first Hello with the new certificate must immediately
			// follow the cut. An old certificate and seq 0 instead mean
			// the update wasn't kept there. An ack of its replay proves
			// nothing about recovery from a lost ack.
			if lost && first > n {
				logs := r.logs.String()
				// A failed Send or the scripted Unavailable can also
				// beat delivery. Do not excuse an actual storage error.
				if streamInterrupted(r) || (strings.Contains(logs, `"error":"Unavailable"`) &&
					!strings.Contains(logs, `"msg":"could not keep an update"`)) {
					t.Log("cut before keep; next Hello still on old certificate at seq 0")
					return false
				}
				t.Fatalf("unexpected replay after stream %d, switched on %d", n, first+1)
			}
			if lost && cutOn.Load() != int64(n) {
				t.Fatalf("issued on %d, cut on %d", n, cutOn.Load())
			}
			if lost && ackSeen {
				t.Fatal("gateway read ack despite cut before Recv")
			}
			// ended waits just one interval after CloseSend. A new Hello
			// at seq 1 without a recorded ack ends this observation even
			// when the silence timer never fired. Require actual receipt
			// in a fresh run, or fail after the bounded attempts.
			if !lost && !ackSeen {
				t.Log("renewed Hello at seq 1 before gateway observed ack")
				return false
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
			return true
		})
	}
}

// waitForLogged is waitFor that shows the Worker's log when it times out.
func waitForLogged(t *testing.T, r *running, what string, ok func() bool) {
	t.Helper()
	waitLong(t, r, 10*time.Second, what, ok)
}

func waitLong(t *testing.T, r *running, long time.Duration, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(long)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s; the Worker's log:\n%s", what, r.logs)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// A certificate that is not for the key made for it, names another
// Worker, ends no later than the one in use, or comes for a key that is
// gone, is acknowledged and not used: the Worker goes on with the one it
// has, drops the key made for it and asks for the next with a new key (the
// registry gives a key one certificate, so asking again with the same key
// would never end).
func TestRenewedCertificateThatDoesNotFitIsNotUsed(t *testing.T) {
	for name, bad := range map[string]func(p *plane, dir, csr string, in *x509.Certificate) ([]byte, error){
		"another key": func(p *plane, _, _ string, in *x509.Certificate) ([]byte, error) {
			der, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{}, newKeyOrPanic())
			if err != nil {
				return nil, err
			}
			return signFor(p, string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: der})), in, 2*time.Hour)
		},
		"another name": func(p *plane, _, csr string, in *x509.Certificate) ([]byte, error) {
			return signFor(p, csr, &x509.Certificate{Subject: pkix.Name{CommonName: "someone else"}, URIs: in.URIs}, 2*time.Hour)
		},
		"a URI more": func(p *plane, _, csr string, in *x509.Certificate) ([]byte, error) {
			uris := append(append([]*url.URL(nil), in.URIs...), &url.URL{Scheme: "urn", Opaque: "aeos:worker:x:y"})
			return signFor(p, csr, &x509.Certificate{Subject: in.Subject, URIs: uris}, 2*time.Hour)
		},
		"shorter": func(p *plane, _, csr string, in *x509.Certificate) ([]byte, error) {
			return signFor(p, csr, in, 10*time.Minute)
		},
		"not a certificate": func(*plane, string, string, *x509.Certificate) ([]byte, error) { return []byte{0x30, 0x00}, nil },
		"its key gone": func(p *plane, dir, csr string, in *x509.Certificate) ([]byte, error) {
			key, err := parseCSR(csr)
			if err != nil {
				return nil, err
			}
			if err := os.Remove(filepath.Join(dir, keyIDOf(key)+keyFileSuffix)); err != nil {
				return nil, err
			}
			return signFor(p, csr, in, 2*time.Hour)
		},
	} {
		t.Run(name, func(t *testing.T) {
			var sent atomic.Pointer[[]byte]
			p, script := startUpdateScript(t, nil)
			p.set(func(p *plane) { p.lifetime = 30 * time.Minute })
			dir := p.enroll()
			old := loadedState(t, dir)
			oldCert, err := loadCertificate(dir, old.KeyID)
			if err != nil {
				t.Fatal(err)
			}
			// Made for the first request and sent again on a stream that
			// opens before it was acknowledged (a stream cut on a loaded
			// host: the sixth review's B-M17).
			var once sync.Mutex
			script.serve = func(_ int, stream serverStream, hello *workerv1.Hello) error {
				if der := sent.Load(); der != nil && hello.GetLastControlSeq() < 1 {
					return script.answerAfter(stream, []*workerv1.ControlEnvelope{renewal(1, *der)}, nil)
				}
				return script.answer(stream, func(msg *workerv1.WorkerEnvelope) error {
					csr := msg.GetHeartbeat().GetRenewalCsr()
					if csr == "" {
						return nil
					}
					once.Lock()
					defer once.Unlock()
					if sent.Load() != nil {
						return nil
					}
					der, err := bad(p, dir, csr, oldCert)
					if err != nil {
						return script.fail(err)
					}
					sent.Store(&der)
					return stream.Send(renewal(1, der))
				})
			}
			r := start(t, dir, nil)
			waitFor(t, "the update kept", func() bool { return loadedState(t, dir).ControlSeq == 1 })
			// A certificate that is not for the key the Worker waits for
			// answers an earlier request: the key stays, and is asked for
			// again. One for that key spends it, used or not.
			keeps := name == "another key" || name == "not a certificate"
			waitFor(t, "the next request", func() bool {
				_, _, got := script.snapshot()
				all := csrs(got)
				if len(all) < 2 {
					return false
				}
				return csrKey(t, all[0]).Equal(csrKey(t, all[len(all)-1])) == keeps
			})
			r.stillRunning()
			r.stop()
			_, certs, got := script.snapshot()
			st := loadedState(t, dir)
			first := keyIDOf(csrKey(t, csrs(got)[0]))
			// Not taken up: every stream opened with the old certificate,
			// and the Worker never said it connects with a renewed one. (A
			// count of one stream was the check before; a stream cut by
			// the silence on a loaded host is no sign of a take-up.)
			for i, c := range certs {
				if string(c) != string(oldCert.Raw) {
					t.Fatalf("stream %d opened with another certificate", i+1)
				}
			}
			if strings.Contains(r.logs.String(), "certificate renewed; connecting with it") {
				t.Fatalf("the Worker took the certificate up:\n%s", r.logs)
			}
			if st.KeyID != old.KeyID || (st.PendingKeyID == first) != keeps {
				t.Fatalf("after a certificate that does not fit: %d streams, %+v", len(certs), st)
			}
			if _, err := os.Stat(filepath.Join(dir, first+keyFileSuffix)); os.IsNotExist(err) == keeps {
				t.Errorf("the key the Worker waited for: kept %v, want %v (%v)", err == nil, keeps, err)
			}
		})
	}
}

func newKeyOrPanic() *ecdsa.PrivateKey {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic(err)
	}
	return key
}

// A Worker whose clock is behind the registry's takes the renewal the
// registry gives: whether it is valid yet is for the gateway to judge by
// its own clock when the next stream opens with it. (Before, the Worker
// refused it and asked again for the same key, which the registry answers
// once: it never renewed.)
func TestRenewalWithASkewedClock(t *testing.T) {
	var issued atomic.Int32
	var renewed atomic.Pointer[[]byte]
	var issuance sync.Mutex
	// The gateway's own certificate is valid by the Worker's clock too.
	p, script := startUpdateScriptAt(t, time.Now().Add(-time.Hour), &updateScript{})
	p.set(func(p *plane) { p.lifetime = 3 * time.Minute })
	dir := p.enroll()
	old := loadedState(t, dir)
	oldCert, err := loadCertificate(dir, old.KeyID)
	if err != nil {
		t.Fatal(err)
	}
	script.serve = func(_ int, stream serverStream, hello *workerv1.Hello) error {
		var replay []*workerv1.ControlEnvelope
		if der := renewed.Load(); der != nil && hello.GetLastControlSeq() == 0 {
			replay = append(replay, renewal(1, *der))
		}
		sent := len(replay) != 0 || hello.GetLastControlSeq() != 0
		return script.answerAfter(stream, replay, func(msg *workerv1.WorkerEnvelope) error {
			csr := msg.GetHeartbeat().GetRenewalCsr()
			if csr == "" || sent {
				return nil
			}
			sent = true
			issuance.Lock()
			defer issuance.Unlock()
			// Another stream may have issued after our replay check.
			if der := renewed.Load(); der != nil {
				return stream.Send(renewal(1, *der))
			}
			// Valid from five minutes ago by the gateway's clock, as the
			// registry signs: in the future by the Worker's.
			key, err := parseCSR(csr)
			if err != nil {
				return script.fail(err)
			}
			now := time.Now()
			der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{
				SerialNumber: big.NewInt(now.UnixNano()),
				Subject:      oldCert.Subject, URIs: oldCert.URIs,
				NotBefore: now.Add(-5 * time.Minute), NotAfter: now.Add(2 * time.Hour),
				KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			}, p.ca.cert, key, p.ca.key)
			if err != nil {
				return script.fail(err)
			}
			issued.Add(1)
			renewed.Store(&der)
			// Force the interruption that used to strand this renewal.
			return status.Error(codes.Unavailable, "cut after issuance")
		})
	}
	// Ten minutes behind; three-minute certificates are in their window
	// at once.
	r := start(t, dir, func(o *RunOptions) { o.Now = func() time.Time { return time.Now().Add(-10 * time.Minute) } })
	defer script.logExchange(t, r)
	waitForLogged(t, r, "the renewed certificate in use", func() bool {
		der := renewed.Load()
		if der == nil || loadedState(t, dir).KeyID == old.KeyID {
			return false
		}
		hellos, certs, _ := script.snapshot()
		for i, cert := range certs {
			if string(cert) == string(*der) && hellos[i].GetLastControlSeq() == 1 {
				return true
			}
		}
		return false
	})
	r.stop()
	if issued.Load() != 1 {
		t.Fatalf("%d certificates issued", issued.Load())
	}
}

// The key of the certificate a renewal replaced stays until a stream opened
// with the renewed certificate is answered: the gateway retires the old
// certificate before it answers, and a stream that fails before that
// leaves a Worker that may still need the old key.
func TestReplacedKeyGoesOnlyAfterTheAnswer(t *testing.T) {
	release := make(chan struct{})
	var renewedDER atomic.Pointer[[]byte]
	p, script := startUpdateScript(t, nil)
	p.set(func(p *plane) { p.lifetime = 30 * time.Minute })
	dir := p.enroll()
	old := loadedState(t, dir)
	oldCert, err := loadCertificate(dir, old.KeyID)
	if err != nil {
		t.Fatal(err)
	}
	// The phases follow the certificate a stream opens with, not the
	// count of streams (the sixth review's B-M17: a stream cut before the
	// request on a loaded host shifted the count). The renewal is issued on
	// the first request and sent again until it is acknowledged; the first
	// stream with it fails before the answer, the next ones wait for it.
	var withRenewed atomic.Int32
	script.serve = func(attempt int, stream serverStream, hello *workerv1.Hello) error {
		_, certs, _ := script.snapshot()
		der := renewedDER.Load()
		if der != nil && string(certs[attempt-1]) == string(*der) {
			switch withRenewed.Add(1) {
			case 1:
				// The activation failed: no answer.
				return status.Error(codes.Unavailable, "the gateway cannot open a session now")
			default:
				// The answer waits, on this stream and on any that
				// follows it while it waits (the Worker gives up on a
				// silent stream and opens another).
				<-release
			}
			return script.answer(stream, nil)
		}
		if der != nil && hello.GetLastControlSeq() < 1 {
			return script.answerAfter(stream, []*workerv1.ControlEnvelope{renewal(1, *der)}, nil)
		}
		return script.answer(stream, func(msg *workerv1.WorkerEnvelope) error {
			csr := msg.GetHeartbeat().GetRenewalCsr()
			if csr == "" || renewedDER.Load() != nil {
				return nil
			}
			der, err := signFor(p, csr, oldCert, 2*time.Hour)
			if err != nil {
				return script.fail(err)
			}
			renewedDER.Store(&der)
			return stream.Send(renewal(1, der))
		})
	}
	r := start(t, dir, nil)
	waitForLogged(t, r, "a second stream with the renewed certificate", func() bool { return withRenewed.Load() >= 2 })
	st := loadedState(t, dir)
	if st.KeyID == old.KeyID || st.RetiredKeyID != old.KeyID {
		t.Fatalf("before the answer: %+v", st)
	}
	if _, err := os.Stat(filepath.Join(dir, old.KeyID+keyFileSuffix)); err != nil {
		t.Fatalf("the replaced key went before the answer: %v", err)
	}
	close(release)
	waitFor(t, "the replaced key to go", func() bool { return loadedState(t, dir).RetiredKeyID == "" })
	r.stop()
	if _, err := os.Stat(filepath.Join(dir, old.KeyID+keyFileSuffix)); !os.IsNotExist(err) {
		t.Fatalf("the replaced key stays after the answer: %v", err)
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
	s := &session{log: slog.New(slog.DiscardHandler), peerPin: a}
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
	next, err := gateway.PrepareIdentity(p.dir, time.Now)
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
	rotated, prepared, err := gateway.RotateIdentity(p.dir, time.Now)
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
	again, _, err := gateway.RotateIdentity(p.dir, time.Now)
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

// An update kept already, or older than what was kept, is not kept again;
// a change this build does not know is kept as seen.
func TestKeepIsOnce(t *testing.T) {
	p := startPlane(t)
	dir := p.enroll()
	st := loadedState(t, dir)
	st.ControlSeq = 3
	if err := saveState(dir, st); err != nil {
		t.Fatal(err)
	}
	cert, err := loadCertificate(dir, st.KeyID)
	if err != nil {
		t.Fatal(err)
	}
	s := &session{log: slog.New(slog.DiscardHandler), stateDir: dir, state: st, cert: cert, now: time.Now}
	// What is sent again is a renewal this Worker would take up, had it
	// not kept it already (the fifth review's B-L16): an update kept
	// before, at a seq lower or the same, changes nothing.
	csr, pending, err := s.renewalRequest()
	if err != nil {
		t.Fatal(err)
	}
	der, err := signFor(p, string(csr), cert, time.Until(cert.NotAfter)+time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	before := loadedState(t, dir)
	for _, seq := range []uint64{2, 3} {
		u := &workerv1.ControlUpdate{Seq: seq, Change: &workerv1.ControlUpdate_RenewedCertificate{RenewedCertificate: &workerv1.RenewedCertificate{Certificate: der}}}
		if renewed, err := s.keep(u); err != nil || renewed {
			t.Fatal(renewed, err)
		}
		if got := loadedState(t, dir); !got.equal(before) || got.ControlSeq != 3 || got.KeyID != st.KeyID || got.PendingKeyID != pending {
			t.Fatalf("update %d, kept before, was kept again: %+v", seq, got)
		}
		if _, err := os.Stat(filepath.Join(dir, pending+certFileSuffix)); !os.IsNotExist(err) {
			t.Fatalf("update %d, kept before, wrote a certificate: %v", seq, err)
		}
	}
	u := &workerv1.ControlUpdate{Seq: 4, Change: &workerv1.ControlUpdate_RenewedCertificate{RenewedCertificate: &workerv1.RenewedCertificate{Certificate: der}}}
	if renewed, err := s.keep(u); err != nil || !renewed {
		t.Fatal(renewed, err)
	}
	if got := loadedState(t, dir); got.ControlSeq != 4 || got.KeyID != pending {
		t.Fatalf("a new update was not taken up: %+v", got)
	}
}

// A running Worker does not write over what trust-server or another
// enrollment wrote to worker.json while it was connected: what it would
// record is not recorded, and it reads worker.json again.
func TestRunningWorkerKeepsWhatAnotherCommandWrote(t *testing.T) {
	var push atomic.Bool
	p, script := startUpdateScript(t, nil)
	dir := p.enroll()
	script.serve = func(_ int, stream serverStream, _ *workerv1.Hello) error {
		return script.answer(stream, func(msg *workerv1.WorkerEnvelope) error {
			if msg.GetHeartbeat() == nil || !push.CompareAndSwap(true, false) {
				return nil
			}
			return stream.Send(update(&workerv1.ControlUpdate{Seq: 1}))
		})
	}
	r := start(t, dir, nil)
	waitFor(t, "a heartbeat", func() bool { _, _, got := script.snapshot(); return len(got) >= 1 })
	operator := "sha256:" + strings.Repeat("c", 64)
	if _, err := TrustServer(dir, operator); err != nil {
		t.Fatal(err)
	}
	push.Store(true)
	waitFor(t, "the Worker to read worker.json again", func() bool { return strings.Contains(r.logs.String(), "changed by another command") })
	r.stop()
	if got := loadedState(t, dir); got.ServerPin != operator || got.ControlSeq != 0 {
		t.Fatalf("worker.json after trust-server: %+v", got)
	}
}

// A stream that cannot record what the gateway's answer settles ends.
func TestSettleThatCannotBeRecordedEndsTheStream(t *testing.T) {
	p := startPlane(t)
	dir := p.enroll()
	st := loadedState(t, dir)
	next := "sha256:" + strings.Repeat("b", 64)
	st.NextServerPin = next
	if err := saveState(dir, st); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	s := &session{log: slog.New(slog.DiscardHandler), stateDir: dir, state: st, now: time.Now, peerPin: next}
	if err := s.settle(); status.Code(err) != codes.Unavailable {
		t.Fatalf("settle that cannot write: %v", err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	// Recorded, it changed what is trusted: the stream ends with its
	// channel.
	if err := s.settle(); !errors.Is(err, errTrustChanged) {
		t.Fatal(err)
	}
	if got := loadedState(t, dir); got.ServerPin != next || got.NextServerPin != "" {
		t.Fatalf("after settle: %+v", got)
	}
}

// A Worker takes pins only from the connection of the stream that carries
// them: a gateway that presents the pinned certificate may name the next,
// and one that names a certificate it does not present is ignored, though
// the Worker trusts that certificate too.
func TestPinsFollowTheConnectionOfTheStream(t *testing.T) {
	p, script := startUpdateScript(t, nil)
	dir := p.enroll()
	pinned := loadedState(t, dir).ServerPin
	prepared, err := gateway.PrepareIdentity(p.dir, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	other := "sha256:" + strings.Repeat("c", 64)
	var told atomic.Pointer[workerv1.GatewayPins]
	told.Store(&workerv1.GatewayPins{Current: pinned, Next: prepared.Pin()})
	script.serve = func(_ int, stream serverStream, _ *workerv1.Hello) error {
		if err := stream.Send(ctlAck(1)); err != nil {
			return err
		}
		if err := stream.Send(&workerv1.ControlEnvelope{Seq: 2, Payload: &workerv1.ControlEnvelope_GatewayPins{GatewayPins: told.Load()}}); err != nil {
			return err
		}
		return script.answer(stream, nil)
	}
	r := start(t, dir, nil)
	waitFor(t, "the next pin", func() bool { return loadedState(t, dir).NextServerPin == prepared.Pin() })
	r.stop()
	// Pins said of the prepared certificate, on a connection that presents
	// the pinned one, are not taken.
	told.Store(&workerv1.GatewayPins{Current: prepared.Pin(), Next: other})
	r = start(t, dir, nil)
	waitFor(t, "the warning", func() bool { return strings.Contains(r.logs.String(), "does not present") })
	r.stop()
	if got := loadedState(t, dir); got.ServerPin != pinned || got.NextServerPin != prepared.Pin() {
		t.Fatalf("after pins of another certificate: %+v", got)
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

// Two certificates name the same Worker when their subjects and URI names
// are the same, name for name.
func TestSameIdentity(t *testing.T) {
	worker := func(cn string, uris ...string) *x509.Certificate {
		c := &x509.Certificate{RawSubject: []byte(cn)}
		for _, u := range uris {
			parsed, err := url.Parse(u)
			if err != nil {
				t.Fatal(err)
			}
			c.URIs = append(c.URIs, parsed)
		}
		return c
	}
	a := worker("w", "urn:aeos:worker:t:1")
	for name, c := range map[string]struct {
		other *x509.Certificate
		same  bool
	}{
		"the same":        {worker("w", "urn:aeos:worker:t:1"), true},
		"another worker":  {worker("w", "urn:aeos:worker:t:2"), false},
		"another subject": {worker("v", "urn:aeos:worker:t:1"), false},
		"no URI":          {worker("w"), false},
		"a URI more":      {worker("w", "urn:aeos:worker:t:1", "urn:aeos:worker:t:2"), false},
	} {
		if got := sameIdentity(a, c.other); got != c.same {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// Enrolling again with --replace removes the key a renewal was waiting
// for and the key of a certificate a renewal replaced, as well as the key
// in use: none of them belongs to the new Worker.
func TestReplaceRemovesTheKeysOfARenewal(t *testing.T) {
	p := startPlane(t)
	dir := p.enroll()
	st := loadedState(t, dir)
	store, err := openKeyStore(st.KeyStorage, dir)
	if err != nil {
		t.Fatal(err)
	}
	var extra []string
	for range 2 {
		_, pkcs8, id, err := makeKey()
		if err != nil {
			t.Fatal(err)
		}
		if err := store.Put(id, pkcs8); err != nil {
			t.Fatal(err)
		}
		extra = append(extra, id)
	}
	st.PendingKeyID, st.RetiredKeyID = extra[0], extra[1]
	if err := os.WriteFile(filepath.Join(dir, extra[1]+certFileSuffix), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := saveState(dir, st); err != nil {
		t.Fatal(err)
	}
	replaced, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile, Replace: true})
	if err != nil {
		t.Fatal(err)
	}
	if replaced.PendingKeyID != "" || replaced.RetiredKeyID != "" {
		t.Fatalf("the new enrollment: %+v", replaced)
	}
	for _, id := range append(extra, st.KeyID) {
		for _, suffix := range []string{keyFileSuffix, certFileSuffix} {
			if _, err := os.Stat(filepath.Join(dir, id+suffix)); !os.IsNotExist(err) {
				t.Errorf("%s%s stays: %v", id, suffix, err)
			}
		}
	}
}

// The replay tests tolerate broken streams. On a healthy stream a
// second answer or a new Hello must not hide a missed first answer.
func TestRenewalContinuesOnTheSameStream(t *testing.T) {
	for _, spent := range []bool{true, false} {
		renewalScenario(t, map[bool]string{true: "spent", false: "rejected update"}[spent], func(t *testing.T, interval time.Duration) bool {
			p, script := startUpdateScript(t, nil)
			// The CA backdates by an hour. Start well inside the last
			// third, independent of rounding at the renewal boundary.
			p.set(func(p *plane) { p.lifetime = 20 * time.Minute })
			dir := p.enroll()
			type result struct {
				first, next string
				nextSeq     uint64
				ack         bool
			}
			continued := make(chan struct{})
			var exchange result
			script.serve = func(attempt int, stream serverStream, _ *workerv1.Hello) error {
				if attempt != 1 {
					return status.Error(codes.FailedPrecondition, "unexpected reconnect")
				}
				if err := stream.Send(ctlAck(helloSeq)); err != nil {
					return err
				}
				var got result
				for {
					msg, err := stream.Recv()
					if err != nil {
						return nil
					}
					script.record(msg)
					if msg.GetAck().GetSeq() == 1 {
						if got.first == "" {
							return script.fail(errors.New("update ack before first CSR"))
						}
						got.ack = true
						continue
					}
					csr := msg.GetHeartbeat().GetRenewalCsr()
					if got.first == "" && csr == "" {
						return script.fail(fmt.Errorf("no CSR on first heartbeat (seq %d)", msg.GetSeq()))
					}
					if got.first == "" {
						if msg.GetSeq() != 2 {
							return script.fail(fmt.Errorf("first CSR on seq %d, want 2", msg.GetSeq()))
						}
						got.first = csr
						if spent {
							if err := stream.Send(spentAck(2)); err != nil {
								return err
							}
							continue
						}
						// The update has no usable certificate. Its ack must precede
						// the next request, even though the Worker keeps its key.
						if err := stream.Send(renewal(1, []byte{0x30, 0x00})); err != nil {
							return err
						}
					} else if csr != "" && got.next == "" {
						got.next, got.nextSeq = csr, msg.GetSeq()
						exchange = got
						close(continued)
					}
					if err := stream.Send(ctlAck(msg.GetSeq())); err != nil {
						return err
					}
				}
			}
			r := start(t, dir, func(o *RunOptions) { o.HeartbeatInterval = interval })
			defer script.logExchange(t, r)
			var runErr error
			select {
			case <-continued:
				r.cancel()
				runErr = r.wait()
			case runErr = <-r.done:
			case <-time.After(10 * time.Second):
				t.Fatal("no next CSR on the same stream")
			}

			// Check any result even if Run ended concurrently. Never
			// retry a wrong key or a missing acknowledgement.
			select {
			case <-continued:
				same := csrKey(t, exchange.first).Equal(csrKey(t, exchange.next))
				if same == spent || (!spent && !exchange.ack) {
					t.Fatalf("same key=%t, update ack=%t, next CSR seq=%d", same, exchange.ack, exchange.nextSeq)
				}
			default:
				if !streamInterrupted(r) {
					t.Fatalf("stream ended before next CSR: %v", runErr)
				}
			}
			hellos, _, _ := script.snapshot()
			if len(hellos) != 1 || runErr != nil || streamInterrupted(r) {
				if streamInterrupted(r) && (runErr == nil || errors.Is(runErr, ErrIncompatible)) {
					t.Log("stream cancellation interrupted the exchange")
					return false
				}
				t.Fatalf("unexpected reconnect or Run error: %v", runErr)
			}
			// If another tick overtook the spent answer, seq had
			// already advanced when the Worker processed it. Require
			// a run that actually exercises the seq == 2 branch.
			if spent && exchange.nextSeq != 3 {
				t.Logf("intervening heartbeat before next CSR (seq %d)", exchange.nextSeq)
				return false
			}
			return true
		})
	}
}
