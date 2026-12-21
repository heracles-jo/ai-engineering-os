package worker

import (
	"context"
	"crypto/ecdsa"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"regexp"
	"runtime"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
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
//
// It reads them holding the lock of the state directory, shared: an enroll
// or a trust-server does not change worker.json, or remove what it names,
// while they are read.
func enrolled(ctx context.Context, stateDir string, now func() time.Time) (state State, cert *x509.Certificate, tlsConfig *tls.Config, err error) {
	err = withStateLock(ctx, stateDir, false, func() error {
		var err error
		state, cert, tlsConfig, err = readEnrollment(stateDir, now)
		return err
	})
	if err != nil {
		return State{}, nil, nil, err
	}
	return state, cert, tlsConfig, nil
}

func readEnrollment(stateDir string, now func() time.Time) (State, *x509.Certificate, *tls.Config, error) {
	state, err := LoadState(stateDir)
	if err != nil {
		return State{}, nil, nil, err
	}
	cert, err := loadCertificate(stateDir, state.KeyID)
	if err != nil {
		return State{}, nil, nil, err
	}
	store, err := openKeyStore(state.KeyStorage, stateDir)
	if err != nil {
		return State{}, nil, nil, err
	}
	pkcs8, err := store.Get(state.KeyID)
	if err != nil {
		return State{}, nil, nil, err
	}
	parsed, err := x509.ParsePKCS8PrivateKey(pkcs8)
	if err != nil {
		return State{}, nil, nil, errors.New("worker: the private key cannot be parsed")
	}
	key, ok := parsed.(*ecdsa.PrivateKey)
	if public, isECDSA := cert.PublicKey.(*ecdsa.PublicKey); !ok || !isECDSA || !public.Equal(&key.PublicKey) {
		return State{}, nil, nil, errors.New("worker: the private key does not belong to the certificate")
	}
	tlsConfig := serverTLS(state.ServerPin, now)
	tlsConfig.Certificates = []tls.Certificate{{Certificate: [][]byte{cert.Raw}, PrivateKey: key, Leaf: cert}}
	return state, cert, tlsConfig, nil
}

// Run holds a stream to the Control Plane until ctx ends, reconnecting when
// it breaks. It returns nil when ctx ends, and an error when connecting
// again cannot help: ErrRefused, ErrCertificateExpired or ErrIncompatible.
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
	state, cert, tlsConfig, err := enrolled(ctx, o.StateDir, o.Now)
	if err != nil {
		return err
	}
	log := o.Logger.With("workerId", state.WorkerID, "server", state.Server)
	w := &session{
		server: state.Server,
		tls:    tlsConfig,
		scope:  &workerv1.Scope{TenantId: state.TenantID, WorkerId: state.WorkerID},
		hello: &workerv1.Hello{
			ProtocolVersion: workerproto.Version,
			WorkerVersion:   o.Version,
			OsArch:          runtime.GOOS + "/" + runtime.GOARCH,
			CapabilityIds:   []string{Capability(state.KeyStorage)},
		},
		interval: o.HeartbeatInterval,
		log:      log,
		stateDir: o.StateDir,
		syncDir:  o.SyncDir,
		syncWait: o.SyncInterval,
	}
	backoff := o.MinBackoff
	for {
		if !o.Now().Before(cert.NotAfter) {
			return ErrCertificateExpired
		}
		connected, err := w.run(ctx)
		if ctx.Err() != nil {
			return nil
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

type session struct {
	server   string
	tls      *tls.Config
	scope    *workerv1.Scope
	hello    *workerv1.Hello
	interval time.Duration
	log      *slog.Logger
	// With syncDir set, the configuration is followed while the stream
	// is up.
	stateDir string
	syncDir  string
	syncWait time.Duration
}

// run holds one stream until it breaks. connected says whether the gateway
// accepted the stream at all.
func (s *session) run(ctx context.Context) (connected bool, err error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	// One connection per attempt, so that waiting between attempts is this
	// loop's business alone and not also the gRPC channel's.
	conn, err := grpc.NewClient(s.server, grpc.WithTransportCredentials(credentials.NewTLS(s.tls.Clone())))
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
	var seq uint64
	send := func(env *workerv1.WorkerEnvelope) error {
		seq++
		env.Scope, env.Seq = s.scope, seq
		return stream.Send(env)
	}
	if err := send(&workerv1.WorkerEnvelope{Payload: &workerv1.WorkerEnvelope_Hello{Hello: s.hello}}); err != nil {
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
					connected = true
					s.log.Info("connected", "traceId", telemetry.CheckedID(r.msg.GetTraceId()))
					if s.syncDir != "" {
						following = make(chan struct{})
						go func() {
							defer close(following)
							followConfig(ctx, conn, s.scope, s.stateDir, s.syncDir, s.syncWait, s.log)
						}()
					}
				}
				silence.Reset(2 * s.interval)
			}
			// An assignment or a cancel cannot arrive before P3.
		case <-beat.C:
			if err := send(&workerv1.WorkerEnvelope{Payload: &workerv1.WorkerEnvelope_Heartbeat{Heartbeat: &workerv1.Heartbeat{}}}); err != nil {
				return connected, ended(err)
			}
		case <-silence.C:
			return connected, errStalled
		}
	}
}

// recvError returns the status the server ended the stream with, for a
// stream nothing else reads from yet.
func recvError(stream grpc.BidiStreamingClient[workerv1.WorkerEnvelope, workerv1.ControlEnvelope], sendErr error) error {
	if _, err := stream.Recv(); err != nil {
		return err
	}
	return sendErr
}
