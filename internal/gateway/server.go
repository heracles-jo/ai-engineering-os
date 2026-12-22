package gateway

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
)

// Registry is what the gateway needs from the Worker registry.
// *enrollment.Service implements it.
type Registry interface {
	VerifyPeer(ctx context.Context, cert *x509.Certificate) (enrollment.Peer, error)
	OpenSession(ctx context.Context, peer enrollment.Peer, h enrollment.Hello) (int64, error)
	Heartbeat(ctx context.Context, peer enrollment.Peer, epoch int64) error
	CloseSession(ctx context.Context, peer enrollment.Peer, epoch int64) error
}

// Updater is what the gateway needs from the registry to renew
// certificates and deliver durable control updates (ADR-031).
// *enrollment.Service implements it. A registry that does not leaves
// Workers without either: the gateway then answers as before P1-001D.
type Updater interface {
	// Activate settles the opening of a stream: a certificate issued by
	// renewal retires the one it renews. It is called for every stream,
	// before Hello is acknowledged.
	Activate(ctx context.Context, peer enrollment.Peer, epoch int64) (retired bool, err error)
	Exchange(ctx context.Context, peer enrollment.Peer, epoch int64, x enrollment.Exchange) (enrollment.ExchangeResult, error)
}

// Options configures a Server.
type Options struct {
	Registry Registry
	// EnableWSS accepts authenticated HTTP/1.1 upgrades on the TLS listener.
	EnableWSS bool
	// Config is the configuration store Workers follow (ADR-015). Nil
	// when the Control Plane has none: the configuration calls then
	// answer Unimplemented.
	Config Config
	Logger *slog.Logger
	// GatewayPin and NextGatewayPin are the pins of the certificate the
	// gateway presents and of the one prepared to replace it (ADR-031),
	// told to every Worker that resumes updates on every stream. They come
	// from the certificates the gateway loaded, never from the database.
	// Both are empty for a certificate the operator supplied: Workers
	// verify that one with their system roots.
	GatewayPin, NextGatewayPin string
	// The timing defaults to the values of workerproto. Tests shorten it.
	Lease                time.Duration
	HelloTimeout         time.Duration
	MinHeartbeatInterval time.Duration
}

// Server implements WorkerGateway.
type Server struct {
	workerv1.UnimplementedWorkerGatewayServer
	wss          context.Context
	closeWSS     context.CancelFunc
	registry     Registry
	config       Config
	log          *slog.Logger
	lease        time.Duration
	helloTimeout time.Duration
	minBeat      time.Duration
	pin, nextPin string
	// streams counts the streams being served, for Drain.
	streams atomic.Int64
	// configTimeout, in nanoseconds, replaces configCallTimeout. Zero
	// means the default. Tests set it.
	configTimeout atomic.Int64
	// wssIdle and wssWriteByte, in nanoseconds, replace the idle time and
	// the write-progress time of an upgraded (WSS) connection's HTTP/2.
	// Zero means the default. Tests set them.
	wssIdle, wssWriteByte atomic.Int64
}

// maxMessageBytes bounds one message of a Worker. Envelopes carry ids and
// references, never logs or artifacts.
const maxMessageBytes = 64 << 10

// closeTimeout bounds recording the end of a stream, which happens after
// the stream's own context is gone.
const closeTimeout = 5 * time.Second

// New returns a Server.
func New(o Options) (*Server, error) {
	if o.Registry == nil {
		return nil, errors.New("gateway: a registry is required")
	}
	if o.Logger == nil {
		o.Logger = slog.New(slog.DiscardHandler)
	}
	if o.Lease <= 0 {
		o.Lease = workerproto.Lease
	}
	if o.HelloTimeout <= 0 {
		o.HelloTimeout = workerproto.HelloTimeout
	}
	if o.MinHeartbeatInterval <= 0 {
		o.MinHeartbeatInterval = workerproto.MinHeartbeatInterval
	}
	if o.GatewayPin == "" && o.NextGatewayPin != "" {
		return nil, errors.New("gateway: a next pin needs a pin")
	}
	s := &Server{registry: o.Registry, config: o.Config, log: o.Logger, lease: o.Lease, helloTimeout: o.HelloTimeout,
		minBeat: o.MinHeartbeatInterval, pin: o.GatewayPin, nextPin: o.NextGatewayPin}
	if o.EnableWSS {
		s.wss, s.closeWSS = context.WithCancel(context.Background())
	}
	return s, nil
}

// GRPCServer returns a gRPC server that serves s.
func (s *Server) GRPCServer() *grpc.Server {
	server := grpc.NewServer(grpc.MaxRecvMsgSize(maxMessageBytes))
	workerv1.RegisterWorkerGatewayServer(server, s)
	workerv1.RegisterWorkerConfigServer(server, &configServer{gateway: s, config: s.config})
	return server
}

// EnrollPath is the one REST operation the gateway listener serves: a
// Worker that enrolls reaches the Control Plane through the listener whose
// certificate it can check.
const EnrollPath = "/v1/workers/enroll"

// enrollTimeout bounds reading and answering one enrollment request. The
// listener itself has no such deadline, because streams stay open.
const enrollTimeout = 30 * time.Second

// Handler serves the gateway listener: gRPC for the Worker stream, and
// enrollment through api (the Control Plane's router). Nothing else of the
// REST API is reachable here: it is for browsers with a session.
//
// A Worker's stream stays open, so it has no deadline here. A call about
// configuration is short, and has one: gRPC is served through this HTTP
// server, where a write that the client does not take waits until the
// stream ends, and nothing but a deadline of the stream ends it.
func Handler(grpcServer *grpc.Server, api http.Handler) http.Handler {
	return handler(grpcServer, api, func() time.Duration { return configCallTimeout })
}

// callLimit is the deadline of one call about configuration.
type callLimit struct {
	rc      *liveController
	timeout time.Duration
}

type callLimitKey struct{}

// restart gives the call its whole time from now.
func (l *callLimit) restart() {
	deadline := time.Now().Add(l.timeout)
	l.rc.setDeadlines(deadline, deadline)
}

// liveController is the ResponseController of a gRPC request, for the
// method that serves it. grpc's ServeHTTP returns when the request ends
// (the client reset the stream), while the method's own goroutine goes on
// until it sees that; once the HTTP handler has returned, its
// ResponseWriter must not be used: net/http then reads freed state, and
// panics (found by the race detector in the seventh round's checks: a
// nil dereference in SetWriteDeadline that would stop the whole server).
// Every use takes the lock and does nothing once the handler is done.
type liveController struct {
	mu   sync.Mutex
	rc   *http.ResponseController
	done bool
}

func newLiveController(w http.ResponseWriter) *liveController {
	return &liveController{rc: http.NewResponseController(w)}
}

// setDeadlines sets the deadlines that are not zero, while the handler
// runs.
func (l *liveController) setDeadlines(read, write time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.done {
		return
	}
	if !read.IsZero() {
		_ = l.rc.SetReadDeadline(read)
	}
	if !write.IsZero() {
		_ = l.rc.SetWriteDeadline(write)
	}
}

// end says the handler is returning: the ResponseWriter is not used again.
func (l *liveController) end() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.done = true
}

// restartCallLimit gives the call of ctx its whole time from now: a call
// that waited its turn is not short of time for what it waited for.
func restartCallLimit(ctx context.Context) {
	if l, ok := ctx.Value(callLimitKey{}).(*callLimit); ok {
		l.restart()
	}
}

// configMethods is the path every method of WorkerConfig starts with.
var configMethods = "/" + workerv1.WorkerConfig_ServiceDesc.ServiceName + "/"

// connectMethod is the path of the Worker stream.
var connectMethod = workerv1.WorkerGateway_Connect_FullMethodName

type writeLimitKey struct{}

// holdWrites gives what the stream of ctx writes until d from now. A
// Worker that stops taking what it is sent holds the write; past d the
// HTTP/2 stream is reset and the handler's write fails. A stream served without this listener (a test's gRPC server) has
// no such limit.
func holdWrites(ctx context.Context, d time.Duration) {
	if rc, ok := ctx.Value(writeLimitKey{}).(*liveController); ok {
		rc.setDeadlines(time.Time{}, time.Now().Add(d))
	}
}

func handler(grpcServer *grpc.Server, api http.Handler, configTimeout func() time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.ProtoMajor == 2 && strings.HasPrefix(r.Header.Get("Content-Type"), "application/grpc"):
			live := newLiveController(w)
			defer live.end()
			if strings.HasPrefix(r.URL.Path, configMethods) {
				limit := &callLimit{rc: live, timeout: configTimeout()}
				limit.restart()
				r = r.WithContext(context.WithValue(r.Context(), callLimitKey{}, limit))
			} else if r.URL.Path == connectMethod {
				r = r.WithContext(context.WithValue(r.Context(), writeLimitKey{}, live))
			}
			grpcServer.ServeHTTP(w, r)
		case r.Method == http.MethodPost && r.URL.Path == EnrollPath && api != nil:
			deadline := time.Now().Add(enrollTimeout)
			rc := http.NewResponseController(w)
			_ = rc.SetReadDeadline(deadline)
			_ = rc.SetWriteDeadline(deadline)
			api.ServeHTTP(w, r)
		default:
			http.Error(w, "not found", http.StatusNotFound)
		}
	})
}

// HTTPServer returns the server of the gateway listener at addr. Start it
// with ListenAndServeTLS("", ""): the certificate is in its configuration.
// It has no read or write deadline of its own, because a Worker's stream
// stays open; a stream ends when its lease does.
func (s *Server) HTTPServer(addr string, id *Identity, clientCAs *x509.CertPool, api http.Handler) *http.Server {
	rpc := s.GRPCServer()
	timeout := func() time.Duration {
		if d := time.Duration(s.configTimeout.Load()); d > 0 {
			return d
		}
		return configCallTimeout
	}
	h := handler(rpc, api, timeout)
	if s.wss != nil {
		// Share the very same configServer, including its per-certificate
		// call and publication limits. Enrollment is never tunneled.
		h = s.withWSS(h, handler(rpc, nil, timeout))
	}
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		TLSConfig:         id.TLSConfig(clientCAs),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          log.New(errorLog{s.log}, "", 0),
	}
}

// errorLog is where the HTTP server of the listener writes. A handshake or
// HTTP/2 framing error is the client's doing and may quote what it sent:
// those go to the debug level. Anything else, a panic in a handler above
// all, is this server's fault and is logged as an error.
type errorLog struct{ log *slog.Logger }

func (e errorLog) Write(p []byte) (int, error) {
	line := strings.TrimSpace(string(p))
	if strings.HasPrefix(line, "http: TLS handshake error") || strings.HasPrefix(line, "http2: ") {
		if strings.HasPrefix(line, "http: TLS handshake error") && strings.Contains(line, "unknown authority") {
			e.log.Debug("TLS handshake error", "reason", "unknown authority")
		} else {
			e.log.Debug("gateway connection")
		}
	} else {
		if strings.HasPrefix(line, "http: panic serving") {
			e.log.Error("gateway listener: panic serving")
		} else {
			e.log.Error("gateway listener")
		}
	}
	return len(p), nil
}

// Drain waits until no stream is being served, or until ctx ends. A server
// that stops calls it after closing the listener's connections and before
// closing the database: each stream that ends records that its Worker is no
// longer connected, and without that record the Worker would be shown as
// connected until its lease ran out.
func (s *Server) Drain(ctx context.Context) error {
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for s.streams.Load() > 0 {
		select {
		case <-ctx.Done():
			return fmt.Errorf("gateway: %d streams were still open: %w", s.streams.Load(), ctx.Err())
		case <-tick.C:
		}
	}
	return nil
}

type received struct {
	msg *workerv1.WorkerEnvelope
	err error
}

// Connect serves one Worker stream.
//
// The Worker is who its certificate says, checked against the registry
// when the stream opens and again at every heartbeat, so a revoked Worker
// loses its stream within one heartbeat interval. The scope a Worker sends
// is compared with the certificate and never used in its place.
//
// What the Worker is told when it is refused is a status code and a fixed
// sentence. The reason a certificate was refused goes to the log only.
func (s *Server) Connect(stream grpc.BidiStreamingServer[workerv1.WorkerEnvelope, workerv1.ControlEnvelope]) error {
	s.streams.Add(1)
	defer s.streams.Add(-1)
	ctx := stream.Context()
	cert := peerCertificate(ctx)
	if cert == nil {
		return status.Error(codes.Unauthenticated, "a client certificate is required")
	}
	worker, err := s.verify(ctx, cert)
	if err != nil {
		return err
	}
	ctx, finish := telemetry.Stream(ctx, s.log, worker.EnrollmentTrace)
	defer finish()
	log := s.log.With("traceId", telemetry.ID(ctx), "tenantId", tenant.FormatID(worker.TenantID), "workerId", tenant.FormatID(worker.WorkerID))

	// Recv blocks, so it runs on its own. It ends when the handler does:
	// the stream's context is cancelled then and Recv returns.
	done := make(chan struct{})
	defer close(done)
	inbox := make(chan received)
	go func() {
		for {
			msg, err := stream.Recv()
			select {
			case inbox <- received{msg, err}:
			case <-done:
				return
			}
			if err != nil {
				return
			}
		}
	}()

	timer := time.NewTimer(s.helloTimeout)
	defer timer.Stop()
	first, err := next(ctx, inbox, timer, "no Hello arrived in time")
	if errors.Is(err, io.EOF) {
		return status.Error(codes.InvalidArgument, "the stream ended before Hello")
	}
	if err != nil {
		return err
	}
	hello := first.GetHello()
	switch {
	case hello == nil:
		return status.Error(codes.InvalidArgument, "the first message must be Hello")
	case !scopeMatches(first.GetScope(), worker):
		return status.Error(codes.PermissionDenied, "the scope does not match the certificate")
	case first.GetSeq() == 0:
		return status.Error(codes.InvalidArgument, "seq starts at 1")
	case !workerproto.Supported(hello.GetProtocolVersion()):
		return status.Errorf(codes.FailedPrecondition, "the protocol version is not supported; this gateway speaks %s", workerproto.Version)
	}
	epoch, err := s.registry.OpenSession(ctx, worker, enrollment.Hello{
		ProtocolVersion: hello.GetProtocolVersion(),
		WorkerVersion:   hello.GetWorkerVersion(),
		OSArch:          hello.GetOsArch(),
		CapabilityIDs:   hello.GetCapabilityIds(),
	})
	var input *tenant.InputError
	if errors.As(err, &input) {
		return status.Errorf(codes.InvalidArgument, "Hello: %s %s", input.Field, input.Reason)
	}
	if errors.Is(err, enrollment.ErrCertificateRejected) {
		// Revoked between the check of the certificate and here.
		log.Info("certificate refused", "reason", certificateReason(err))
		return status.Error(codes.Unauthenticated, "the certificate is not accepted")
	}
	if err != nil {
		log.Error("open session", "errorClass", telemetry.Class(err))
		return status.Error(codes.Unavailable, "the gateway cannot open a session now")
	}
	defer func() {
		// The stream's context is cancelled by now.
		closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), closeTimeout)
		defer cancel()
		if err := s.registry.CloseSession(closeCtx, worker, epoch); err != nil {
			log.Warn("close session", "epoch", epoch, "errorClass", telemetry.Class(err))
		}
	}()
	// What a renewed certificate retires is settled before the Worker is
	// told the stream is open, whatever it negotiates (ADR-031): the
	// Worker removes the key of the certificate it replaced only after
	// that answer.
	updater, updates := s.registry.(Updater)
	if updates {
		retired, err := updater.Activate(ctx, worker, epoch)
		if err != nil {
			return s.exchangeError(log, epoch, err)
		}
		if retired {
			log.Info("renewed certificate in use; the one it renews is revoked", "epoch", epoch)
		}
	}
	log.Info("worker connected", "epoch", epoch)

	lastSeq, controlSeq := first.GetSeq(), uint64(0)
	// A Worker that takes nothing it is sent loses its stream as one that
	// sends nothing does. The lease ends a stream that waits for the
	// Worker, with its status; a write the Worker does not take blocks
	// where the lease cannot end it, so writes have a lease more, and are
	// then cut.
	holdWrites(ctx, 2*s.lease)
	send := func(env *workerv1.ControlEnvelope) error {
		controlSeq++
		env.Seq, env.TraceId = controlSeq, telemetry.ID(ctx)
		return stream.Send(env)
	}
	ack := func(seq uint64, spent bool) error {
		return send(&workerv1.ControlEnvelope{Payload: &workerv1.ControlEnvelope_Ack{Ack: &workerv1.Ack{Seq: seq, RenewalKeySpent: spent}}})
	}
	if err := ack(lastSeq, false); err != nil {
		return err
	}
	end := func(reason string, err error) error {
		log.Info("worker disconnected", "epoch", epoch, "reason", reason)
		return err
	}

	// Durable updates (ADR-031), for a Worker that keeps them. acked is
	// the last update it kept; outstanding are those this stream sent and
	// the Worker has not acknowledged, in seq order. Seqs may skip (a
	// renewal replaces one not taken up), so only a seq this stream sent
	// may be acknowledged.
	resume := updates && hello.GetResumeUpdates()
	acked := hello.GetLastControlSeq()
	var outstanding []uint64
	sentUpTo := acked
	exchange := func(x enrollment.Exchange) (enrollment.Renewal, error) {
		x.Acked = acked
		result, err := updater.Exchange(ctx, worker, epoch, x)
		if err != nil {
			return "", s.exchangeError(log, epoch, err)
		}
		switch result.Renewal {
		case enrollment.RenewalNone:
		case enrollment.RenewalIssued:
			log.Info("certificate renewed", "epoch", epoch)
		default:
			log.Debug("certificate not renewed", "epoch", epoch, "reason", string(result.Renewal))
		}
		for _, u := range result.Updates {
			if u.Seq <= sentUpTo {
				continue
			}
			if err := send(&workerv1.ControlEnvelope{Payload: &workerv1.ControlEnvelope_Update{Update: controlUpdate(u)}}); err != nil {
				return "", err
			}
			outstanding = append(outstanding, u.Seq)
			sentUpTo = u.Seq
		}
		return result.Renewal, nil
	}
	if resume {
		// The pins of the certificates this gateway loaded, and nothing
		// else: what a Worker trusts next is never read from the database.
		if s.pin != "" {
			if err := send(&workerv1.ControlEnvelope{Payload: &workerv1.ControlEnvelope_GatewayPins{
				GatewayPins: &workerv1.GatewayPins{Current: s.pin, Next: s.nextPin}}}); err != nil {
				return end("send", err)
			}
		}
		if _, err := exchange(enrollment.Exchange{}); err != nil {
			return end("update", err)
		}
	}

	timer.Reset(s.lease)
	lastBeat := time.Now()
	for {
		msg, err := next(ctx, inbox, timer, "no heartbeat arrived within the lease")
		if errors.Is(err, io.EOF) {
			return end("closed by the worker", nil)
		}
		if err != nil {
			return end(status.Code(err).String(), err)
		}
		switch {
		case !scopeMatches(msg.GetScope(), worker):
			return end("scope", status.Error(codes.PermissionDenied, "the scope does not match the certificate"))
		case msg.GetSeq() <= lastSeq:
			return end("sequence", status.Error(codes.InvalidArgument, "seq must increase"))
		}
		lastSeq = msg.GetSeq()
		switch msg.GetPayload().(type) {
		case *workerv1.WorkerEnvelope_Heartbeat:
			// Each heartbeat costs a look at the registry. A Worker on
			// time sends one per interval; one that floods is cut off
			// before it costs anything.
			now := time.Now()
			if now.Sub(lastBeat) < s.minBeat {
				return end("flood", status.Error(codes.ResourceExhausted, "heartbeats arrive too often"))
			}
			lastBeat = now
			// The certificate is judged again: it may have been revoked,
			// or its owner may have left the tenant, since the last time.
			if _, err := s.verify(ctx, cert); err != nil {
				return end("certificate no longer accepted", err)
			}
			err := s.registry.Heartbeat(ctx, worker, epoch)
			if errors.Is(err, enrollment.ErrSessionReplaced) {
				return end("replaced", status.Error(codes.Aborted, "the stream was replaced by a newer one of this Worker"))
			}
			if err != nil {
				log.Error("heartbeat", "epoch", epoch, "errorClass", telemetry.Class(err))
				return end("registry", status.Error(codes.Unavailable, "the gateway cannot record the heartbeat now"))
			}
			timer.Reset(s.lease)
			holdWrites(ctx, 2*s.lease)
			// A renewal request rides on a heartbeat, so it comes no more
			// often than they do. It is answered before the heartbeat is:
			// the answer to the heartbeat says whether its key is spent.
			spent := false
			if csr := msg.GetHeartbeat().GetRenewalCsr(); resume && csr != "" {
				renewal, err := exchange(enrollment.Exchange{CSR: csr})
				if err != nil {
					return end("renewal", err)
				}
				spent = renewal == enrollment.RenewalSpent
			}
			if err := ack(lastSeq, spent); err != nil {
				return end("send", err)
			}
		case *workerv1.WorkerEnvelope_Ack:
			if !resume {
				// A Worker that keeps no updates has nothing to acknowledge.
				continue
			}
			// Each ack costs a look at the registry, so only an update
			// this stream sent and the Worker had not acknowledged may be
			// acknowledged: at most one look per update sent.
			seq := msg.GetAck().GetSeq()
			i := slices.Index(outstanding, seq)
			if i < 0 {
				return end("protocol", status.Error(codes.InvalidArgument, "the ack names no update sent on this stream"))
			}
			acked, outstanding = seq, outstanding[i+1:]
			if _, err := exchange(enrollment.Exchange{}); err != nil {
				return end("update", err)
			}
		case *workerv1.WorkerEnvelope_Hello:
			return end("protocol", status.Error(codes.InvalidArgument, "Hello is sent once"))
		case *workerv1.WorkerEnvelope_Result:
			return end("protocol", status.Error(codes.InvalidArgument, "no attempt is assigned to this Worker"))
		default:
			return end("protocol", status.Error(codes.InvalidArgument, "the message carries no payload this gateway knows"))
		}
	}
}

// exchangeError is the status a stream ends with when the registry could
// not take what the Worker acknowledged or asked for.
func (s *Server) exchangeError(log *slog.Logger, epoch int64, err error) error {
	var input *tenant.InputError
	switch {
	case errors.Is(err, enrollment.ErrCursor):
		// The Worker's record is ahead of the registry's. It starts again
		// from zero; an update is a state, kept twice it is kept once.
		log.Warn("worker acknowledges updates that were never made", "epoch", epoch)
		return status.Error(codes.OutOfRange, "the acknowledged update is unknown; start again from zero")
	case errors.Is(err, enrollment.ErrSessionReplaced):
		return status.Error(codes.Aborted, "the stream was replaced by a newer one of this Worker")
	case errors.Is(err, enrollment.ErrCertificateRejected):
		log.Info("certificate refused", "reason", certificateReason(err))
		return status.Error(codes.Unauthenticated, "the certificate is not accepted")
	case errors.As(err, &input):
		return status.Errorf(codes.InvalidArgument, "renewal: %s %s", input.Field, input.Reason)
	}
	log.Error("exchange updates", "epoch", epoch, "errorClass", telemetry.Class(err))
	return status.Error(codes.Unavailable, "the gateway cannot deliver updates now")
}

// controlUpdate is the message of an update.
func controlUpdate(u enrollment.Update) *workerv1.ControlUpdate {
	return &workerv1.ControlUpdate{Seq: u.Seq, Change: &workerv1.ControlUpdate_RenewedCertificate{
		RenewedCertificate: &workerv1.RenewedCertificate{Certificate: u.Certificate}}}
}

// next returns the Worker's next message, or the status to end the stream
// with: the Worker's own error, the context's, or DeadlineExceeded with
// late when the timer fires first.
func next(ctx context.Context, inbox <-chan received, timer *time.Timer, late string) (*workerv1.WorkerEnvelope, error) {
	select {
	case r := <-inbox:
		return r.msg, r.err
	case <-timer.C:
		return nil, status.Error(codes.DeadlineExceeded, late)
	case <-ctx.Done():
		return nil, status.FromContextError(ctx.Err()).Err()
	}
}

// verify asks the registry whether cert may hold a stream now.
func (s *Server) verify(ctx context.Context, cert *x509.Certificate) (enrollment.Peer, error) {
	worker, err := s.registry.VerifyPeer(ctx, cert)
	if errors.Is(err, enrollment.ErrCertificateRejected) {
		// Before the registry names a Worker, the pin of the certificate
		// (a hash of what the peer presented, made here) is the one thing
		// that says which certificate this was.
		s.log.Info("certificate refused", "reason", certificateReason(err), "fingerprint", Pin(cert))
		return enrollment.Peer{}, status.Error(codes.Unauthenticated, "the certificate is not accepted")
	}
	if err != nil {
		s.log.Error("verify certificate", "errorClass", telemetry.Class(err))
		return enrollment.Peer{}, status.Error(codes.Unavailable, "the gateway cannot check the certificate now")
	}
	return worker, nil
}

// peerCertificate returns the client certificate of the connection, if the
// client presented one and the TLS layer verified its chain.
func peerCertificate(ctx context.Context) *x509.Certificate {
	p, ok := peer.FromContext(ctx)
	if !ok {
		return nil
	}
	info, ok := p.AuthInfo.(credentials.TLSInfo)
	if !ok || len(info.State.VerifiedChains) == 0 || len(info.State.PeerCertificates) == 0 {
		return nil
	}
	return info.State.PeerCertificates[0]
}

// scopeMatches reports whether the scope a Worker claims is the identity
// of its certificate. Every message must carry it.
func scopeMatches(scope *workerv1.Scope, worker enrollment.Peer) bool {
	return scope != nil &&
		scope.GetTenantId() == tenant.FormatID(worker.TenantID) &&
		scope.GetWorkerId() == tenant.FormatID(worker.WorkerID)
}

// certificateReason is what the log says of a refusal: a sentence the
// registry wrote itself, never the text of an error.
func certificateReason(err error) string {
	if reason := enrollment.RejectionReason(err); reason != "" {
		return reason
	}
	return "rejected"
}
