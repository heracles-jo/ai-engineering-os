package worker

import (
	"crypto/tls"
	"crypto/x509"
	"net"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/gateway"
	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

// twoCertGateway presents, on each connection, the certificate first says
// for that connection (counted from 1), and keeps which certificate every
// call came over. It ages connections out quickly (GOAWAY) and gives them
// long to finish: a stream lasts, and a new call of the same channel opens
// a new connection, with a new handshake.
type twoCertGateway struct {
	workerv1.UnimplementedWorkerGatewayServer
	t      *testing.T
	ids    map[string]*gateway.Identity
	choose func(conn int) string
	// After the answer to the Hello, on a stream over the named
	// certificate: these pins.
	pinsOver string
	pins     *workerv1.GatewayPins

	mu    sync.Mutex
	conns int
	over  map[string]string // remote address: the certificate presented
	calls []string          // the certificate each call came over
}

func (g *twoCertGateway) which(ctxPeer *peer.Peer) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.over[ctxPeer.Addr.String()]
}

func (g *twoCertGateway) call(p *peer.Peer) string {
	name := g.which(p)
	g.mu.Lock()
	g.calls = append(g.calls, name)
	g.mu.Unlock()
	return name
}

func (g *twoCertGateway) seen() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]string(nil), g.calls...)
}

func (g *twoCertGateway) Connect(stream serverStream) error {
	p, _ := peer.FromContext(stream.Context())
	over := g.call(p)
	if _, err := stream.Recv(); err != nil {
		return err
	}
	if err := stream.Send(ctlAck(helloSeq)); err != nil {
		return err
	}
	if g.pins != nil && over == g.pinsOver {
		if err := stream.Send(&workerv1.ControlEnvelope{Seq: 2, Payload: &workerv1.ControlEnvelope_GatewayPins{GatewayPins: g.pins}}); err != nil {
			return err
		}
	}
	for {
		msg, err := stream.Recv()
		if err != nil {
			return nil
		}
		if msg.GetHeartbeat() != nil {
			if err := stream.Send(ctlAck(msg.GetSeq())); err != nil {
				return err
			}
		}
	}
}

const connectionAge = 300 * time.Millisecond

// start serves on a new listener and returns its address.
func (g *twoCertGateway) start(clientCAs *x509.CertPool) string {
	g.t.Helper()
	g.over = map[string]string{}
	creds := credentials.NewTLS(&tls.Config{
		MinVersion: tls.VersionTLS13,
		GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
			g.mu.Lock()
			g.conns++
			name := g.choose(g.conns)
			g.over[hello.Conn.RemoteAddr().String()] = name
			g.mu.Unlock()
			return g.ids[name].TLSConfig(clientCAs), nil
		},
	})
	srv := grpc.NewServer(grpc.Creds(creds),
		grpc.KeepaliveParams(keepalive.ServerParameters{MaxConnectionAge: connectionAge, MaxConnectionAgeGrace: time.Minute}),
		// Every configuration call: kept, and refused as a fault that
		// passes, so that the Worker asks again at its interval.
		grpc.UnknownServiceHandler(func(_ any, stream grpc.ServerStream) error {
			p, _ := peer.FromContext(stream.Context())
			g.call(p)
			return status.Error(codes.Unavailable, "not now")
		}))
	workerv1.RegisterWorkerGatewayServer(srv, g)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		g.t.Fatal(err)
	}
	go func() { _ = srv.Serve(ln) }()
	g.t.Cleanup(srv.Stop)
	return ln.Addr().String()
}

// B-H3 of the second review, and ADR-031: once a Worker changed what it
// trusts — it took up the certificate the gateway announced, or the gateway
// withdrew one it had announced — no connection of the channel it had is
// used again. The next connection, with a new handshake, is checked with
// what is trusted now: the certificate trusted no more is refused there,
// for the stream and for configuration alike.
func TestTrustChangeEndsTheChannel(t *testing.T) {
	for name, tt := range map[string]struct {
		// The certificate the first connection presents, and every
		// later one.
		first, later string
		withdraw     bool
		// What worker.json trusts at the end.
		pin, next string
	}{
		"the announced certificate taken up":  {first: "next", later: "current", pin: "next"},
		"the announced certificate withdrawn": {first: "current", later: "next", withdraw: true, pin: "current"},
	} {
		t.Run(name, func(t *testing.T) {
			p := startPlane(t)
			dir := p.enroll()
			gwDir := filepath.Join(t.TempDir(), "gateway")
			if err := keyfile.MakeDir(gwDir); err != nil {
				t.Fatal(err)
			}
			current, err := gateway.InitIdentity(gwDir, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			next, err := gateway.PrepareIdentity(gwDir, time.Now)
			if err != nil {
				t.Fatal(err)
			}
			ids := map[string]*gateway.Identity{"current": current, "next": next}
			// Once healed, every later connection presents the certificate
			// trusted at the end.
			var healed atomic.Bool
			g := &twoCertGateway{t: t, ids: ids, choose: func(conn int) string {
				switch {
				case conn == 1:
					return tt.first
				case healed.Load():
					return tt.pin
				}
				return tt.later
			}}
			if tt.withdraw {
				g.pinsOver, g.pins = "current", &workerv1.GatewayPins{Current: current.Pin()}
			}
			addr := g.start(p.ca.pool())
			st := loadedState(t, dir)
			st.Server, st.ServerPin, st.NextServerPin = addr, current.Pin(), next.Pin()
			if err := saveState(dir, st); err != nil {
				t.Fatal(err)
			}

			syncDir := filepath.Join(t.TempDir(), "sync")
			r := start(t, dir, func(o *RunOptions) {
				beforeHeartbeats(o)
				o.SyncDir, o.SyncInterval = syncDir, 20*time.Millisecond
			})
			waitFor(t, "the trust to change", func() bool {
				got := loadedState(t, dir)
				return got.ServerPin == ids[tt.pin].Pin() && got.NextServerPin == ""
			})
			// Observe two completed rejections after the change. Counting
			// ClientHellos alone would include handshakes still in flight.
			waitFor(t, "two refusals of the formerly trusted certificate", func() bool {
				return strings.Count(r.logs.String(), "fingerprint mismatch") >= 2
			})
			// Give even a surviving first connection time to age out
			// (gRPC jitters MaxConnectionAge). Require another completed
			// refusal after that point before restoring trust.
			<-time.After(2 * connectionAge)
			refusals := strings.Count(r.logs.String(), "fingerprint mismatch")
			waitForLogged(t, r, "a refusal past the first connection age", func() bool {
				return strings.Count(r.logs.String(), "fingerprint mismatch") > refusals
			})
			r.stillRunning()
			calls := g.seen()
			for i, over := range calls {
				if over == tt.later {
					t.Fatalf("call %d of %d came over the certificate trusted no more (%s): %v\n%s", i+1, len(calls), tt.later, calls, r.logs)
				}
			}
			if len(calls) == 0 {
				t.Fatal("no call at all")
			}
			// The later connections were tried, with a handshake each, and
			// refused there (the third review's L8): not merely not tried.
			g.mu.Lock()
			conns := g.conns
			g.mu.Unlock()
			if conns < 3 {
				t.Fatalf("%d connections: the later ones were not tried", conns)
			}
			if !strings.Contains(r.logs.String(), "fingerprint mismatch") {
				t.Fatalf("no connection was refused for its certificate:\n%s", r.logs)
			}
			// And once the gateway presents what is trusted, the Worker is
			// back on it.
			healed.Store(true)
			waitFor(t, "a call over the certificate trusted now", func() bool {
				got := g.seen()
				return len(got) > len(calls) && slices.Contains(got[len(calls):], tt.pin)
			})
			r.stillRunning()
			r.stop()
			if calls := g.seen(); slices.Contains(calls, tt.later) {
				t.Fatalf("call over withdrawn trust during recovery: %v", calls)
			}
		})
	}
}
