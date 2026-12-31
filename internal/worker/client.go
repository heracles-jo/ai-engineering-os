package worker

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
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
	"github.com/heracles-jo/ai-engineering-os/internal/worker/configsync"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
	"github.com/heracles-jo/ai-engineering-os/internal/workertransport"
)

// Transport selects the gateway transport. The zero value is auto.
type Transport string

const (
	Auto Transport = "auto"
	GRPC Transport = "grpc"
	WSS  Transport = "wss"
)

func (t Transport) first() (Transport, error) {
	switch t {
	case "", Auto, GRPC:
		return GRPC, nil
	case WSS:
		return WSS, nil
	default:
		return "", errors.New("worker: --transport must be auto, grpc or wss")
	}
}

// fallback is considered only before Hello was acknowledged or the
// read-only ListConfig answered. Never resubmit a mutation.
func (t Transport) fallback(attempt Transport, err error) bool {
	return (t == "" || t == Auto) && attempt == GRPC &&
		(status.Code(err) == codes.Unavailable || status.Code(err) == codes.DeadlineExceeded)
}

func (t Transport) client(addr string, config *tls.Config) (*grpc.ClientConn, error) {
	return grpc.NewClient(addr, grpc.WithTransportCredentials(workertransport.Credentials(config, t == WSS)))
}

// RunOptions is what Run needs.
type RunOptions struct {
	StateDir  string
	Transport Transport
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

// enrolled reads what enrolling left in the state directory stateDir:
// where the Control Plane is, the Worker's certificate, and the TLS
// configuration that presents the certificate and holds the server to
// what the Worker trusts. It reads them under the lock of the directory,
// so that they are one enrollment: an enroll --replace that runs meanwhile
// waits, and is read whole by the next reading (the third review's
// B-M10). Waiting for the lock ends with ctx.
func enrolled(ctx context.Context, stateDir string, now func() time.Time) (State, *x509.Certificate, *tls.Config, error) {
	unlock, err := lockState(ctx, stateDir)
	if err != nil {
		return State{}, nil, nil, err
	}
	defer unlock()
	state, err := loadState(stateDir)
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
	if encodingBroken(err) {
		return nil, fmt.Errorf("%w: its store cannot decode what it holds", errKeyDamaged)
	}
	if err != nil {
		return nil, err
	}
	parsed, err := x509.ParsePKCS8PrivateKey(pkcs8)
	if err != nil {
		return nil, fmt.Errorf("%w: it cannot be parsed", errKeyDamaged)
	}
	key, ok := parsed.(*ecdsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("%w: it is not an ECDSA key", errKeyDamaged)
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
	first, err := o.Transport.first()
	if err != nil {
		return err
	}
	attempt := first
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
	// The directory as the command gave it (dirlock.Dir): the lock and
	// every file are named from it.
	dir := o.StateDir
	// What enrolling left must be usable before anything else happens.
	if _, _, _, err := enrolled(ctx, dir, o.Now); err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return err
	}
	backoff := o.MinBackoff
	// quick counts the streams in a row that ended to be opened again at
	// once (a trust change, worker.json changed) before the gateway
	// answered a heartbeat or sent an update. Past maxQuick they wait as
	// any other: a gateway that announces one thing and then another
	// does not make this Worker connect without end (the third review's
	// B-M12).
	quick := 0
	// What the looks found of the owner's directory, and since when,
	// outlives a stream: a Worker that connects again does not begin the
	// quiet time of every change again (N4).
	memory := configsync.NewMemory()
	var unpublished configsync.Unpublished
	var of [3]string // whose it is
	for {
		// Read for every stream: a renewal, a pin, trust-server or another
		// enrollment changes it.
		state, cert, tlsConfig, err := enrolled(ctx, dir, o.Now)
		if ctx.Err() != nil {
			return nil
		}
		if err != nil {
			return err
		}
		if now := [...]string{state.Server, state.TenantID, state.WorkerID}; now != of {
			// Another Control Plane, or another Worker of it, was sent nothing yet.
			of, unpublished = now, configsync.Unpublished{}
		}
		log := o.Logger.With("workerId", state.WorkerID, "server", state.Server, "transport", string(attempt))
		w := &session{
			transport: attempt,
			state:     state, cert: cert, tls: tlsConfig, log: log,
			interval: o.HeartbeatInterval,
			now:      o.Now,
			stateDir: dir,
			ctx:      ctx,
			syncDir:  o.SyncDir,
			syncWait: o.SyncInterval,
			memory:   memory, unpublished: unpublished,
			version: o.Version,
		}
		if !o.Now().Before(cert.NotAfter) {
			return ErrCertificateExpired
		}
		connected, err := w.run(ctx)
		if ctx.Err() != nil {
			return nil
		}
		attempt = first
		if !connected && o.Transport.fallback(w.transport, err) {
			attempt = WSS
			log.Info("gateway unavailable before Hello acknowledgement; next attempt uses WSS")
		}
		if w.progressed {
			quick = 0
		}
		again := false
		switch {
		case errors.Is(err, errRenewed):
			// The next stream opens with the renewed certificate, now.
			log.Info("certificate renewed; connecting with it")
			again = true
		case errors.Is(err, errTrustChanged):
			// The stream's channel checked the gateway with what was
			// trusted before; the next one checks it with what is now.
			log.Info("trusted gateway certificates changed; connecting with them")
			again = true
		case errors.Is(err, errStateChanged):
			// trust-server or another enrollment changed worker.json while
			// this stream was up. What it says now is what counts.
			log.Warn("worker.json was changed by another command; reading it again")
			again = true
		}
		if again {
			if !w.progressed {
				quick++
			}
			if quick <= maxQuick {
				backoff = o.MinBackoff
				continue
			}
			log.Warn("what this Worker trusts or reads keeps changing before the gateway answers a heartbeat; waiting before connecting again")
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
				if ctx.Err() != nil {
					// Stopped while it waited for the state directory.
					return nil
				}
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

// errTrustChanged ends a stream after this Worker changed which gateway
// certificates it trusts. The connection of the stream, and every other
// connection of its channel, was checked with what was trusted before: the
// next stream opens a new channel with what is trusted now (ADR-031).
var errTrustChanged = errors.New("worker: the trusted gateway certificates changed")

// helloSeq is the seq of the Hello, the first message of every stream.
const helloSeq = 1

// maxQuick is how many streams in a row may end, without a heartbeat
// answered or an update sent, to be opened again at once. A rotation
// takes two (the announcement, then the promotion).
const maxQuick = 3

type session struct {
	transport Transport
	// ctx is what waiting for the lock of the state directory ends with:
	// the stream's while it runs, Run's otherwise.
	ctx      context.Context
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
	// memory is what the configuration's looks found, kept across streams.
	memory *configsync.Memory
	// unpublished outlives the stream: one at a time uses it.
	unpublished configsync.Unpublished
	// peerPin is the pin of the certificate the gateway presented on the
	// connection that carries this stream, read from the stream itself
	// once the gateway answered Hello. It does not change while the stream
	// lasts.
	peerPin string
	// progressed says the gateway answered a heartbeat of this stream or
	// sent it an update.
	progressed bool
}

// lockCtx is the context waiting for the lock ends with.
func (s *session) lockCtx() context.Context {
	if s.ctx == nil {
		return context.Background()
	}
	return s.ctx
}

// change applies fn to worker.json and records the result in one rename,
// holding the lock of the state directory from the reading to the rename,
// as every writer of worker.json does (ADR-031). fn may change the key
// store: no other writer runs meanwhile. worker.json must still be what
// this stream read: when another command wrote it in the meantime, fn
// does not run, nothing is written and errStateChanged is returned.
func (s *session) change(fn func(next *State) error) error {
	unlock, err := lockState(s.lockCtx(), s.stateDir)
	if err != nil {
		return err
	}
	defer unlock()
	now, err := loadState(s.stateDir)
	if err != nil {
		return err
	}
	if !now.equal(s.state) {
		return errStateChanged
	}
	next := s.state
	next.StaleKeyIDs = slices.Clone(s.state.StaleKeyIDs)
	if err := fn(&next); err != nil {
		return err
	}
	if next.equal(s.state) {
		return nil
	}
	if err := saveState(s.stateDir, next); err != nil {
		return err
	}
	s.state = next
	return nil
}

// changedOutside reports whether worker.json no longer says what this
// stream read: another command wrote it, or it cannot be read.
func (s *session) changedOutside() bool {
	now, err := loadState(s.stateDir)
	return err != nil || !now.equal(s.state)
}

// discard removes a key this enrollment no longer uses, with its
// certificate. A key that cannot be removed now is named in next, and
// removed when a stream opens.
func (s *session) discard(next *State, id string) {
	if err := removeKey(next.KeyStorage, s.stateDir, id); err != nil {
		s.log.Warn("could not remove a key that is no longer used; trying again later", "errorClass", telemetry.Class(err))
		if !slices.Contains(next.StaleKeyIDs, id) {
			next.StaleKeyIDs = append(next.StaleKeyIDs, id)
		}
	}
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
	// Waiting for the lock of the state directory ends with the stream.
	parent := s.ctx
	s.ctx = ctx
	defer func() { s.ctx = parent }()
	// The gateway answers every heartbeat. Two intervals without an answer
	// and the connection is taken for dead, though TCP may not know yet.
	// The timer ends the stream by itself, so that a send that blocks
	// (a peer that takes nothing) is cut as well.
	var stalled atomic.Bool
	silence := time.AfterFunc(2*s.interval, func() {
		stalled.Store(true)
		cancel()
	})
	defer silence.Stop()
	// Why the stream ended: when the silence cut it, that, whatever the
	// cut send or receive said.
	why := func(err error) error {
		if stalled.Load() {
			return errStalled
		}
		return err
	}
	// One channel per stream, so that waiting between attempts is this
	// loop's business alone and not also the gRPC channel's, and so that
	// every connection of the channel is checked with what worker.json
	// said when the stream began: a stream that changes what is trusted
	// ends with its channel (errTrustChanged).
	conn, err := s.transport.client(s.state.Server, s.tls.Clone())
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
		return false, why(err)
	}
	scope := s.scope()
	var seq uint64
	send := func(env *workerv1.WorkerEnvelope) error {
		seq++
		env.Scope, env.Seq = scope, seq
		sent := sending(seq)
		err := stream.Send(env)
		sent(err)
		return err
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
		return false, why(recvError(stream, err))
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
					return why(r.err)
				}
			case <-wait.C:
				return why(sendErr)
			case <-ctx.Done():
				return why(ctx.Err())
			}
		}
	}

	// The heartbeat that carries the renewal request the gateway has not
	// answered yet, and the key it is for: its answer may say the key is
	// spent. One request at a time is out: the next is sent once this one
	// was answered, and an answer is taken once (the third review's B-M3,
	// A-N3). A request still out when the stream ends goes with it.
	var csrSeq uint64
	var csrKey string
	// acked is the last of this Worker's messages the gateway answered.
	// Only an answer to a message sent and not answered yet is a sign of
	// life and of progress: an answer again, or to nothing sent, is not
	// (the fourth review's B-L10). The gateway answers the Hello and
	// heartbeats; ownAcks are the seqs of this Worker's acknowledgements
	// of updates, which it does not answer, and an answer to one is none
	// (the fifth review's B-L10).
	var acked uint64
	ownAcks := map[uint64]bool{}
	beat := time.NewTicker(s.interval)
	defer beat.Stop()
	for {
		select {
		case <-ctx.Done():
			return connected, why(ctx.Err())
		case r := <-inbox:
			if r.err != nil {
				return connected, why(r.err)
			}
			if a := r.msg.GetAck(); a != nil {
				if !connected && a.GetSeq() != helloSeq {
					// Only the answer to the Hello opens the stream.
					s.log.Warn("the gateway answered something before the Hello; ignored")
					continue
				}
				if a.GetSeq() <= acked || a.GetSeq() > seq || ownAcks[a.GetSeq()] {
					s.log.Warn("the gateway answered something answered already or not sent; ignored")
					continue
				}
				acked = a.GetSeq()
				for n := range ownAcks {
					if n < acked {
						delete(ownAcks, n)
					}
				}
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
							followConfig(ctx, conn, scope, s.stateDir, s.syncDir, s.syncWait, s.memory, s.unpublished, s.log)
						}()
					}
				}
				if a.GetSeq() > helloSeq {
					s.progressed = true
				}
				// The gateway answers heartbeats in order: an answer to a
				// later one means the request's answer is past too.
				if csrSeq != 0 && a.GetSeq() >= csrSeq {
					spent := a.GetSeq() == csrSeq && a.GetRenewalKeySpent()
					key := csrKey
					csrSeq, csrKey = 0, ""
					if spent {
						if err := s.spent(key); err != nil {
							s.log.Error("could not drop a spent key", "errorClass", telemetry.Class(err))
							return connected, stateError(err)
						}
					}
				}
				silence.Reset(2 * s.interval)
			}
			if p := r.msg.GetGatewayPins(); p != nil && connected {
				trusted := s.state.NextServerPin
				if err := s.change(func(next *State) error { s.pins(next, p); return nil }); err != nil {
					s.log.Error("could not record the gateway's pins", "errorClass", telemetry.Class(err))
					return connected, stateError(err)
				}
				if s.state.NextServerPin != trusted {
					return connected, errTrustChanged
				}
			}
			if u := r.msg.GetUpdate(); u != nil && connected {
				// An update kept already is no progress (B-L10).
				if u.GetSeq() > s.state.ControlSeq {
					s.progressed = true
				}
				renewed, err := s.keep(u)
				if err != nil {
					// Not acknowledged: it comes again on the next stream.
					s.log.Error("could not keep an update", "seq", u.GetSeq(), "errorClass", telemetry.Class(err))
					return connected, stateError(err)
				}
				if err := send(&workerv1.WorkerEnvelope{Payload: &workerv1.WorkerEnvelope_Ack{Ack: &workerv1.Ack{Seq: u.GetSeq()}}}); err != nil {
					return connected, ended(err)
				}
				ownAcks[seq] = true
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
			// trust-server or another enrollment may have written
			// worker.json while this stream was quiet. What it says now
			// is what counts, within an interval.
			if s.changedOutside() {
				return connected, errStateChanged
			}
			heartbeat := &workerv1.Heartbeat{}
			var asked string
			if csrSeq == 0 && workerproto.RenewalDue(s.cert.NotBefore, s.cert.NotAfter, s.now()) {
				csr, id, err := s.renewalRequest()
				if errors.Is(err, errStateChanged) {
					return connected, err
				}
				if err != nil {
					s.log.Error("could not make a renewal request", "errorClass", telemetry.Class(err))
				}
				heartbeat.RenewalCsr, asked = string(csr), id
			}
			if err := send(&workerv1.WorkerEnvelope{Payload: &workerv1.WorkerEnvelope_Heartbeat{Heartbeat: heartbeat}}); err != nil {
				return connected, ended(err)
			}
			if asked != "" {
				csrSeq, csrKey = seq, asked
			}
		}
	}
}

// sending runs before a stream sends its message number seq, and what it
// returns runs once the send returned, with what it returned. Tests put
// their own here, to see a send that blocks; nothing else writes it.
var sending = func(seq uint64) func(error) { return func(error) {} }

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
// replaced goes, now that the gateway retired that certificate, with the
// keys that could not be removed before. A stream that cannot record this
// ends: going on with what worker.json does not say could leave a Worker
// trusting a certificate it will not trust after a restart. A stream that
// changed what is trusted ends too (errTrustChanged).
func (s *session) settle() error {
	promoted := false
	err := s.change(func(next *State) error {
		if next.NextServerPin != "" && s.peerPin == next.NextServerPin {
			next.ServerPin, next.NextServerPin = next.NextServerPin, ""
			promoted = true
		}
		stale := next.StaleKeyIDs
		next.StaleKeyIDs = nil
		if id := next.RetiredKeyID; id != "" {
			next.RetiredKeyID = ""
			s.discard(next, id)
		}
		for _, id := range stale {
			s.discard(next, id)
		}
		return nil
	})
	if err != nil {
		s.log.Error("could not record the state", "errorClass", telemetry.Class(err))
		return stateError(err)
	}
	if promoted {
		s.log.Info("the gateway presents the certificate it announced; trusting it alone")
		return errTrustChanged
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

// encodingBroken says a key store failed to decode what it holds for a
// key: the macOS keychain library keeps a key in base64 or hex of its own
// and decodes it before the Worker sees it (the third review's B-M8).
// What it holds stays as it is; asking again cannot help. A store that is
// locked, denies access or cannot be reached fails otherwise.
func encodingBroken(err error) bool {
	var corrupt base64.CorruptInputError
	var invalid hex.InvalidByteError
	return errors.As(err, &corrupt) || errors.As(err, &invalid) || errors.Is(err, hex.ErrLength)
}

// errKeyDamaged says a key store gave something for a key id that is not
// the key: not PKCS#8, not ECDSA, or another key. Asking again cannot help.
var errKeyDamaged = errors.New("worker: the key in its store is damaged")

// lostKey says a key is gone for good: missing or damaged. Any other error
// of a key store (locked, no permission, not reachable) may pass.
func lostKey(err error) bool {
	return errors.Is(err, errKeyMissing) || errors.Is(err, errKeyDamaged)
}

// renewed takes a renewed certificate. It is an answer to a request for
// one key: a certificate for another key answers an earlier request, made
// for a key this Worker no longer waits for, and changes nothing. A
// certificate for the key this Worker waits for spends that key whether
// it is used or not (the registry certifies a key once). It is used when
// it names this Worker as the one in use does and ends later; whether it
// is valid now is the gateway's to judge, by its clock, when the next
// stream opens with it, since this Worker's clock may be off. It goes
// beside the one in use, and worker.json switches to it with the seq.
//
// A pending key that is gone or damaged is dropped; the next request is
// for a new key. A key the store cannot give now is a fault that may pass:
// the update is not acknowledged and comes again.
func (s *session) renewed(next *State, der []byte) (bool, error) {
	ignore := func(why string) (bool, error) {
		s.log.Warn("a renewed certificate is not for the key this Worker waits for; ignored", "reason", why)
		return false, nil
	}
	drop := func(why string) (bool, error) {
		s.log.Warn("the renewed certificate is not used; the next request is for a new key", "reason", why)
		id := next.PendingKeyID
		next.PendingKeyID = ""
		s.discard(next, id)
		return false, nil
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return ignore("malformed")
	}
	if next.PendingKeyID == "" {
		return ignore("no pending key")
	}
	key, err := loadKey(next.KeyStorage, s.stateDir, next.PendingKeyID)
	switch {
	case lostKey(err):
		return drop("pending key lost")
	case err != nil:
		return false, err
	}
	public, ok := cert.PublicKey.(*ecdsa.PublicKey)
	switch {
	case !ok || !public.Equal(&key.PublicKey):
		return ignore("an earlier request")
	case !sameIdentity(cert, s.cert):
		return drop("another worker")
	case !cert.NotAfter.After(s.cert.NotAfter):
		return drop("ends no later")
	}
	path, err := certPath(s.stateDir, next.PendingKeyID)
	if err != nil {
		return false, err
	}
	if err := keyfile.Replace(path, encodeCertificatePEM(der)); err != nil {
		return false, err
	}
	// A key a renewal replaced and that could not be removed yet stays
	// named: its name is about to be taken by the key in use now.
	if id := next.RetiredKeyID; id != "" {
		next.RetiredKeyID = ""
		s.discard(next, id)
	}
	next.RetiredKeyID, next.KeyID, next.PendingKeyID = next.KeyID, next.PendingKeyID, ""
	return true, nil
}

// spent drops the key made for the next certificate after the gateway
// said it has a certificate that no update carries any more: it cannot be
// certified again. Only the key the request was for goes.
func (s *session) spent(id string) error {
	return s.change(func(next *State) error {
		if next.PendingKeyID != id {
			return nil
		}
		s.log.Warn("the gateway will not certify the key made for the next certificate again; the next request is for a new key")
		next.PendingKeyID = ""
		s.discard(next, id)
		return nil
	})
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
// certificate, and that key's id. The key is made once, kept in the store
// the Worker's key is in, and named in worker.json before the request is
// first sent, so that a Worker that restarts asks for the same key, and
// the certificate that may already be on its way fits. A key that is gone
// or damaged is replaced; one the store cannot give now is asked for again
// on the next heartbeat.
func (s *session) renewalRequest() (csr []byte, id string, err error) {
	var made string
	var store KeyStore
	err = s.change(func(next *State) error {
		if old := next.PendingKeyID; old != "" {
			key, err := loadKey(next.KeyStorage, s.stateDir, old)
			if err == nil && keyIDOf(&key.PublicKey) != old {
				err = errKeyDamaged
			}
			switch {
			case err == nil:
				csr, err = signingRequest(key)
				id = old
				return err
			case !lostKey(err):
				return err
			}
			s.log.Warn("the key made for the next certificate is lost; making another")
			next.PendingKeyID = ""
			s.discard(next, old)
		}
		key, pkcs8, newID, err := makeKey()
		if err != nil {
			return err
		}
		if store, err = openKeyStore(next.KeyStorage, s.stateDir); err != nil {
			return err
		}
		if err := store.Put(newID, pkcs8); err != nil {
			return err
		}
		made = newID
		next.PendingKeyID = newID
		csr, err = signingRequest(key)
		id = newID
		return err
	})
	if err != nil {
		if made != "" {
			// Not recorded: nothing names it.
			_ = store.Delete(made)
		}
		return nil, "", err
	}
	return csr, id, nil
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
