package worker

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"os"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/zalando/go-keyring"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
)

// RunOptions is what Run needs.
type RunOptions struct {
	StateDir string
	// Version is this build's version, reported to the Control Plane.
	Version string
	Logger  *slog.Logger
	// SyncDir is the directory the owner's configuration is applied to
	// (ADR-015). Empty means configuration is not followed.
	SyncDir string
	// SyncInterval is how often the Control Plane is asked for a newer
	// revision. Zero means configsync.DefaultInterval.
	SyncInterval time.Duration
	// The timing defaults to workerproto and to a backoff of one second to
	// one minute. Tests shorten it.
	HeartbeatInterval time.Duration
	MinBackoff        time.Duration
	MaxBackoff        time.Duration
	// Now is the clock. Nil means time.Now.
	Now func() time.Time
}

var (
	// ErrRefused means the Control Plane does not accept this Worker's
	// certificate. Trying again cannot help: the Worker must enroll again.
	ErrRefused = errors.New("worker: the Control Plane does not accept this Worker's certificate (revoked, expired, or its owner left the organization); enroll again")
	// ErrCertificateExpired means the certificate ran out while the Worker
	// was not connected.
	ErrCertificateExpired = errors.New("worker: this Worker's certificate has expired; enroll again")
	// ErrIncompatible means the Control Plane speaks no protocol version
	// this build does, or found a message of this build malformed.
	ErrIncompatible = errors.New("worker: this build cannot talk to the Control Plane")
)

// enrolled reads what enrolling left in stateDir: where the Control Plane
// is, the Worker's certificate, and the TLS configuration that presents the
// certificate and holds the server to what the Worker trusts.
func enrolled(stateDir string, now func() time.Time) (State, *x509.Certificate, *tls.Config, error) {
	state, err := LoadState(stateDir)
	if err != nil {
		return State{}, nil, nil, err
	}
	cert, err := loadCertificate(stateDir, state.KeyID)
	if err != nil {
		return State{}, nil, nil, err
	}
	key, err := loadKey(state.KeyStorage, stateDir, state.KeyID)
	if err != nil {
		return State{}, nil, nil, err
	}
	if public, isECDSA := cert.PublicKey.(*ecdsa.PublicKey); !isECDSA || !public.Equal(&key.PublicKey) {
		return State{}, nil, nil, errors.New("worker: the private key does not belong to the certificate")
	}
	tlsConfig := serverTLS(state.ServerPin, state.NextServerPin, now)
	tlsConfig.Certificates = []tls.Certificate{{Certificate: [][]byte{cert.Raw}, PrivateKey: key, Leaf: cert}}
	return state, cert, tlsConfig, nil
}

// errKeyMissing says a key store has no key with the id asked for, as
// opposed to a store that cannot answer now.
var errKeyMissing = errors.New("worker: the key is not in its store")

// loadKey reads the private key with id from the store storage names.
func loadKey(storage, stateDir, id string) (*ecdsa.PrivateKey, error) {
	store, err := openKeyStore(storage, stateDir)
	if err != nil {
		return nil, err
	}
	pkcs8, err := store.Get(id)
	if errors.Is(err, os.ErrNotExist) || errors.Is(err, keyring.ErrNotFound) {
		return nil, fmt.Errorf("%w: %w", errKeyMissing, err)
	}
	if err != nil {
		return nil, err
	}
	parsed, err := x509.ParsePKCS8PrivateKey(pkcs8)
	if err != nil {
		return nil, errors.New("worker: the private key cannot be parsed")
	}
	key, ok := parsed.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("worker: the private key is not an ECDSA key")
	}
	return key, nil
}

// Run holds a stream to the Control Plane until ctx ends, reconnecting when
// it breaks. It returns nil when ctx ends, and an error when connecting
// again cannot help: ErrRefused, ErrCertificateExpired or ErrIncompatible.
//
// While connected it keeps what the Control Plane sends (ADR-031): the
// gateway certificate to trust next, and the certificate it renews in the
// last third of the one in use, for a key made here. A renewed certificate
// is taken up at once: the stream ends and the next one opens with it.
func Run(ctx context.Context, o RunOptions) error {
	if o.Logger == nil {
		o.Logger = slog.New(slog.DiscardHandler)
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.HeartbeatInterval <= 0 {
		o.HeartbeatInterval = workerproto.HeartbeatInterval
	}
	if o.MinBackoff <= 0 {
		o.MinBackoff = time.Second
	}
	if o.MaxBackoff <= 0 {
		o.MaxBackoff = time.Minute
	}
	if o.Version == "" || !workerproto.ValidLabel(o.Version) {
		o.Version = "unknown"
	}
	// What enrolling left must be usable before anything else happens.
	if _, _, _, err := enrolled(o.StateDir, o.Now); err != nil {
		return err
	}
	backoff := o.MinBackoff
	for {
		// Read for every stream: a renewal, a pin, trust-server or another
		// enrollment changes it.
		state, cert, tlsConfig, err := enrolled(o.StateDir, o.Now)
		if err != nil {
			return err
		}
		log := o.Logger.With("workerId", state.WorkerID, "server", state.Server)
		w := &session{
			state: state, cert: cert, tls: tlsConfig, log: log,
			interval: o.HeartbeatInterval,
			now:      o.Now,
			stateDir: o.StateDir,
			syncDir:  o.SyncDir,
			syncWait: o.SyncInterval,
			version:  o.Version,
		}
		if !o.Now().Before(cert.NotAfter) {
			return ErrCertificateExpired
		}
		connected, err := w.run(ctx)
		if ctx.Err() != nil {
			return nil
		}
		switch {
		case errors.Is(err, errRenewed):
			// The next stream opens with the renewed certificate, now.
			log.Info("certificate renewed; connecting with it")
			backoff = o.MinBackoff
			continue
		case errors.Is(err, errStateChanged):
			// trust-server or another enrollment changed worker.json while
			// this stream was up. What it says now is what counts.
			log.Warn("worker.json was changed by another command; reading it again")
			backoff = o.MinBackoff
			continue
		}
		switch status.Code(err) {
		case codes.Unauthenticated, codes.PermissionDenied:
			log.Error("refused by the Control Plane", "code", status.Code(err).String())
			return ErrRefused
		case codes.FailedPrecondition, codes.InvalidArgument, codes.Unimplemented:
			log.Error("incompatible with the Control Plane", "code", status.Code(err).String())
			if match := protocolVersion.FindStringSubmatch(status.Convert(err).Message()); match != nil {
				return fmt.Errorf("%w: the gateway speaks %s", ErrIncompatible, match[1])
			}
			return ErrIncompatible
		case codes.OutOfRange:
			// This Worker remembers updates the Control Plane never made,
			// after a restore of its database for one. It starts again
			// from zero: an update is a state, kept twice it is kept once.
			log.Warn("the Control Plane does not know the last update this Worker kept; starting again from zero")
			if err := w.change(func(next *State) error { next.ControlSeq = 0; return nil }); err != nil && !errors.Is(err, errStateChanged) {
				return err
			}
		}
		if connected {
			backoff = o.MinBackoff
		}
		// A stream that was replaced means another process holds this
		// Worker's key. Say so; it is not a network fault.
		if status.Code(err) == codes.Aborted {
			log.Warn("another connection took this Worker's place; is a second copy running?")
		}
		wait := jitter(backoff)
		log.Warn("disconnected; connecting again", "in", wait.String(), "error", describe(err))
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(wait):
		}
		if backoff *= 2; backoff > o.MaxBackoff {
			backoff = o.MaxBackoff
		}
	}
}

// jitter spreads reconnections of many Workers: 80% to 120% of d.
func jitter(d time.Duration) time.Duration {
	return time.Duration(float64(d) * (0.8 + 0.4*rand.Float64()))
}

var protocolVersion = regexp.MustCompile(`(?:the|this) gateway speaks ([0-9]{1,5}(?:[.][0-9]{1,5}){0,2})$`)

func describe(err error) string {
	if err == nil {
		return "the server closed the stream"
	}
	if strings.Contains(err.Error(), "fingerprint mismatch") {
		return "fingerprint mismatch"
	}
	if s, ok := status.FromError(err); ok {
		if err == errStalled {
			return "no answer to the last heartbeats"
		}
		return s.Code().String()
	}
	return telemetry.Class(err)
}

var errStalled = status.Error(codes.Unavailable, "no answer to the last heartbeats")

// errRenewed ends a stream whose Worker kept a renewed certificate: the
// next stream opens with it.
var errRenewed = errors.New("worker: the certificate was renewed")

// errStateChanged ends a stream when worker.json is no longer what the
// stream was opened with: another command (trust-server, enroll --replace)
// wrote it. The stream does not write over that.
var errStateChanged = errors.New("worker: worker.json was changed by another command")

type session struct {
	state    State
	cert     *x509.Certificate
	tls      *tls.Config
	interval time.Duration
	now      func() time.Time
	log      *slog.Logger
	version  string
	// With syncDir set, the configuration is followed while the stream
	// is up.
	stateDir string
	syncDir  string
	syncWait time.Duration
	// peerPin is the pin of the certificate the gateway presented on the
	// connection that carries this stream, read from the stream itself
	// once the gateway answered Hello. It does not change while the stream
	// lasts.
	peerPin string
}

// change applies fn to worker.json and records the result in one rename.
// worker.json must still be what this stream read: when another command
// wrote it in the meantime, nothing is written and errStateChanged is
// returned.
func (s *session) change(fn func(next *State) error) error {
	now, err := LoadState(s.stateDir)
	if err != nil {
		return err
	}
	if now != s.state {
		return errStateChanged
	}
	next := s.state
	if err := fn(&next); err != nil {
		return err
	}
	if next == s.state {
		return nil
	}
	if err := saveState(s.stateDir, next); err != nil {
		return err
	}
	s.state = next
	return nil
}

func (s *session) scope() *workerv1.Scope {
	return &workerv1.Scope{TenantId: s.state.TenantID, WorkerId: s.state.WorkerID}
}

// streamPin is the pin of the certificate the server presented on the
// transport that carries stream, once the stream has a message back.
func streamPin(stream grpc.ClientStream) string {
	p, ok := peer.FromContext(stream.Context())
	if !ok {
		return ""
	}
	info, ok := p.AuthInfo.(credentials.TLSInfo)
	if !ok || len(info.State.PeerCertificates) == 0 {
		return ""
	}
	sum := sha256.Sum256(info.State.PeerCertificates[0].Raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// run holds one stream until it breaks. connected says whether the gateway
// accepted the stream at all.
func (s *session) run(ctx context.Context) (connected bool, err error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	// One connection per attempt, so that waiting between attempts is this
	// loop's business alone and not also the gRPC channel's.
	conn, err := grpc.NewClient(s.state.Server, grpc.WithTransportCredentials(credentials.NewTLS(s.tls.Clone())))
	if err != nil {
		return false, status.Error(codes.InvalidArgument, "the server address cannot be used")
	}
	defer conn.Close()
	// What follows the configuration ends before this returns, so that
	// the next stream's does not find it still at work in the directory.
	var following chan struct{}
	defer func() {
		cancel()
		if following != nil {
			<-following
		}
	}()
	stream, err := workerv1.NewWorkerGatewayClient(conn).Connect(ctx)
	if err != nil {
		return false, err
	}
	scope := s.scope()
	var seq uint64
	send := func(env *workerv1.WorkerEnvelope) error {
		seq++
		env.Scope, env.Seq = scope, seq
		return stream.Send(env)
	}
	hello := &workerv1.Hello{
		ProtocolVersion: workerproto.Version,
		WorkerVersion:   s.version,
		OsArch:          runtime.GOOS + "/" + runtime.GOARCH,
		CapabilityIds:   []string{Capability(s.state.KeyStorage)},
		LastControlSeq:  s.state.ControlSeq,
		ResumeUpdates:   true,
	}
	if err := send(&workerv1.WorkerEnvelope{Payload: &workerv1.WorkerEnvelope_Hello{Hello: hello}}); err != nil {
		return false, recvError(stream, err)
	}

	type received struct {
		msg *workerv1.ControlEnvelope
		err error
	}
	inbox := make(chan received)
	go func() {
		for {
			msg, err := stream.Recv()
			select {
			case inbox <- received{msg, err}:
			case <-ctx.Done():
				return
			}
			if err != nil {
				return
			}
		}
	}()

	// Send says only that the stream is over. Why comes from Recv, which
	// the goroutine above owns from here on.
	ended := func(sendErr error) error {
		wait := time.NewTimer(s.interval)
		defer wait.Stop()
		for {
			select {
			case r := <-inbox:
				if r.err != nil {
					return r.err
				}
			case <-wait.C:
				return sendErr
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}

	// The gateway answers every heartbeat. Two intervals without an answer
	// and the connection is taken for dead, though TCP may not know yet.
	beat := time.NewTicker(s.interval)
	defer beat.Stop()
	silence := time.NewTimer(2 * s.interval)
	defer silence.Stop()
	for {
		select {
		case <-ctx.Done():
			return connected, ctx.Err()
		case r := <-inbox:
			if r.err != nil {
				return connected, r.err
			}
			if r.msg.GetAck() != nil {
				if !connected {
					// The gateway answers Hello after it settled what a
					// renewed certificate retires (ADR-031).
					connected = true
					s.peerPin = streamPin(stream)
					s.log.Info("connected", "traceId", telemetry.CheckedID(r.msg.GetTraceId()))
					if err := s.settle(); err != nil {
						return connected, err
					}
					if s.syncDir != "" {
						following = make(chan struct{})
						go func() {
							defer close(following)
							followConfig(ctx, conn, scope, s.stateDir, s.syncDir, s.syncWait, s.log)
						}()
					}
				}
				silence.Reset(2 * s.interval)
			}
			if p := r.msg.GetGatewayPins(); p != nil && connected {
				if err := s.change(func(next *State) error { s.pins(next, p); return nil }); err != nil {
					s.log.Error("could not record the gateway's pins", "errorClass", telemetry.Class(err))
					return connected, stateError(err)
				}
			}
			if u := r.msg.GetUpdate(); u != nil && connected {
				renewed, err := s.keep(u)
				if err != nil {
					// Not acknowledged: it comes again on the next stream.
					s.log.Error("could not keep an update", "seq", u.GetSeq(), "errorClass", telemetry.Class(err))
					return connected, stateError(err)
				}
				if err := send(&workerv1.WorkerEnvelope{Payload: &workerv1.WorkerEnvelope_Ack{Ack: &workerv1.Ack{Seq: u.GetSeq()}}}); err != nil {
					return connected, ended(err)
				}
				if renewed {
					// The gateway reads the acknowledgement before the
					// end of what this Worker sends, and then ends the
					// stream. The next one opens with the new certificate.
					_ = stream.CloseSend()
					_ = ended(nil)
					return connected, errRenewed
				}
			}
			// An assignment or a cancel cannot arrive before P3.
		case <-beat.C:
			heartbeat := &workerv1.Heartbeat{}
			if workerproto.RenewalDue(s.cert.NotBefore, s.cert.NotAfter, s.now()) {
				csr, err := s.renewalRequest()
				if errors.Is(err, errStateChanged) {
					return connected, err
				}
				if err != nil {
					s.log.Error("could not make a renewal request", "errorClass", telemetry.Class(err))
				}
				heartbeat.RenewalCsr = string(csr)
			}
			if err := send(&workerv1.WorkerEnvelope{Payload: &workerv1.WorkerEnvelope_Heartbeat{Heartbeat: heartbeat}}); err != nil {
				return connected, ended(err)
			}
		case <-silence.C:
			return connected, errStalled
		}
	}
}

// stateError is how a stream ends when what it received could not be
// recorded: errStateChanged as it is (Run reads worker.json again), and
// anything else as a fault the next stream may not have.
func stateError(err error) error {
	if errors.Is(err, errStateChanged) {
		return err
	}
	return status.Error(codes.Unavailable, "what the gateway sent could not be recorded")
}

// settle is what a stream that the gateway accepted settles: a pin the
// gateway said it would present next becomes the one trusted once this
// stream's connection showed it, and the key of a certificate a renewal
// replaced goes, now that the gateway retired that certificate. A stream
// that cannot record this ends: going on with what worker.json does not
// say could leave a Worker trusting a certificate it will not trust after
// a restart.
func (s *session) settle() error {
	retired := s.state.RetiredKeyID
	if retired != "" {
		store, err := openKeyStore(s.state.KeyStorage, s.stateDir)
		if err == nil {
			err = store.Delete(retired)
		}
		if err != nil {
			// Its name stays, and the next stream tries again.
			s.log.Warn("could not remove the key of the replaced certificate", "errorClass", telemetry.Class(err))
			retired = ""
		} else if path, err := certPath(s.stateDir, retired); err == nil {
			_ = os.Remove(path)
		}
	}
	err := s.change(func(next *State) error {
		if next.NextServerPin != "" && s.peerPin == next.NextServerPin {
			next.ServerPin, next.NextServerPin = next.NextServerPin, ""
		}
		if retired != "" {
			next.RetiredKeyID = ""
		}
		return nil
	})
	if err != nil {
		s.log.Error("could not record the state", "errorClass", telemetry.Class(err))
		return stateError(err)
	}
	return nil
}

// keep applies an update and records it with its seq, in one rename of
// worker.json, before it is acknowledged. renewed says the update was a
// renewed certificate that this Worker now uses.
func (s *session) keep(u *workerv1.ControlUpdate) (renewed bool, err error) {
	if u.GetSeq() <= s.state.ControlSeq {
		// Kept already. The gateway sends what follows the last kept.
		return false, nil
	}
	err = s.change(func(next *State) error {
		next.ControlSeq = u.GetSeq()
		if c, ok := u.GetChange().(*workerv1.ControlUpdate_RenewedCertificate); ok {
			var err error
			renewed, err = s.renewed(next, c.RenewedCertificate.GetCertificate())
			return err
		}
		// A change this build does not know. Kept, and nothing done.
		return nil
	})
	return renewed, err
}

// pins takes what the gateway said about its certificates. Only a Worker
// that pins the gateway listens, and only to a gateway that presents the
// certificate it names as current on the connection of this stream: the
// connection is the authority for what is trusted next.
func (s *session) pins(next *State, p *workerv1.GatewayPins) {
	if next.ServerPin == "" {
		return
	}
	if p.GetCurrent() == "" || p.GetCurrent() != s.peerPin {
		s.log.Warn("the gateway announced pins for a certificate it does not present; ignored")
		return
	}
	announced := p.GetNext()
	if announced != "" && !pinPattern.MatchString(announced) {
		s.log.Warn("the gateway announced a malformed pin; ignored")
		return
	}
	if announced == next.ServerPin {
		announced = ""
	}
	if announced != next.NextServerPin {
		if announced == "" {
			s.log.Info("the gateway no longer announces a next certificate")
		} else {
			s.log.Info("the gateway announced the certificate it presents next; trusting it too", "nextServerPin", announced)
		}
	}
	next.NextServerPin = announced
}

// renewed takes a renewed certificate: it must be for the key this Worker
// made for it, name this Worker as the one in use does, and end later than
// the one in use. Whether it is valid now is the gateway's to judge, by its
// clock, when the next stream opens with it; this Worker's clock may be
// off. The certificate goes beside the one in use and worker.json switches
// to it with the seq.
//
// A certificate this Worker will not use is acknowledged, and the key made
// for it is dropped with it: the next request is for a new key, and the
// registry then replaces the renewal it gave (it does not give a key a
// second certificate). A key that the store cannot give now is a fault
// that may pass: the update is not acknowledged and comes again.
func (s *session) renewed(next *State, der []byte) (bool, error) {
	drop := func(why string) (bool, error) {
		s.log.Warn("the renewed certificate is not used; the next request is for a new key", "reason", why)
		if next.PendingKeyID != "" {
			if store, err := openKeyStore(next.KeyStorage, s.stateDir); err == nil {
				_ = store.Delete(next.PendingKeyID)
			}
			next.PendingKeyID = ""
		}
		return false, nil
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return drop("malformed")
	}
	if next.PendingKeyID == "" {
		return drop("no pending key")
	}
	key, err := loadKey(next.KeyStorage, s.stateDir, next.PendingKeyID)
	if errors.Is(err, errKeyMissing) {
		return drop("pending key gone")
	}
	if err != nil {
		return false, err
	}
	public, ok := cert.PublicKey.(*ecdsa.PublicKey)
	switch {
	case !ok || !public.Equal(&key.PublicKey) || keyIDOf(&key.PublicKey) != next.PendingKeyID:
		return drop("another key")
	case !sameIdentity(cert, s.cert):
		return drop("another worker")
	case !cert.NotAfter.After(s.cert.NotAfter):
		return drop("ends no later")
	}
	// A key a renewal replaced and that could not be removed yet goes
	// first: its name is about to be taken by the key in use now.
	if next.RetiredKeyID != "" {
		store, err := openKeyStore(next.KeyStorage, s.stateDir)
		if err == nil {
			err = store.Delete(next.RetiredKeyID)
		}
		if err != nil {
			return false, err
		}
		if path, err := certPath(s.stateDir, next.RetiredKeyID); err == nil {
			_ = os.Remove(path)
		}
	}
	path, err := certPath(s.stateDir, next.PendingKeyID)
	if err != nil {
		return false, err
	}
	if err := keyfile.Replace(path, encodeCertificatePEM(der)); err != nil {
		return false, err
	}
	next.RetiredKeyID, next.KeyID, next.PendingKeyID = next.KeyID, next.PendingKeyID, ""
	return true, nil
}

// sameIdentity reports whether two certificates name the same Worker: the
// same URI names, which say the tenant and the Worker (ADR-011), and the
// same subject.
func sameIdentity(a, b *x509.Certificate) bool {
	if len(a.URIs) != len(b.URIs) || !bytes.Equal(a.RawSubject, b.RawSubject) {
		return false
	}
	for i := range a.URIs {
		if a.URIs[i].String() != b.URIs[i].String() {
			return false
		}
	}
	return true
}

// renewalRequest is the signing request for the key of the next
// certificate. The key is made once, kept in the store the Worker's key is
// in, and named in worker.json before the request is first sent, so that a
// Worker that restarts asks for the same key, and the certificate that
// may already be on its way fits.
func (s *session) renewalRequest() ([]byte, error) {
	if id := s.state.PendingKeyID; id != "" {
		key, err := loadKey(s.state.KeyStorage, s.stateDir, id)
		if err == nil && keyIDOf(&key.PublicKey) == id {
			return signingRequest(key)
		}
		if err != nil && !errors.Is(err, errKeyMissing) {
			// The store cannot answer now; the next heartbeat asks again.
			return nil, err
		}
		s.log.Warn("the key made for the next certificate is gone; making another")
	}
	key, pkcs8, id, err := makeKey()
	if err != nil {
		return nil, err
	}
	store, err := openKeyStore(s.state.KeyStorage, s.stateDir)
	if err != nil {
		return nil, err
	}
	if err := store.Put(id, pkcs8); err != nil {
		return nil, err
	}
	old := s.state.PendingKeyID
	if err := s.change(func(next *State) error { next.PendingKeyID = id; return nil }); err != nil {
		_ = store.Delete(id)
		return nil, err
	}
	if old != "" {
		_ = store.Delete(old)
	}
	return signingRequest(key)
}

// recvError returns the status the server ended the stream with, for a
// stream nothing else reads from yet.
func recvError(stream grpc.BidiStreamingClient[workerv1.WorkerEnvelope, workerv1.ControlEnvelope], sendErr error) error {
	if _, err := stream.Recv(); err != nil {
		return err
	}
	return sendErr
}

func encodeCertificatePEM(der []byte) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}
