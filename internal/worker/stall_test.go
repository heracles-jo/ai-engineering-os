package worker

import (
	"net"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/gateway"
	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

// deafGateway answers the Hello, then reads nothing more from its first
// stream. It answers, in order, every message the Worker's send of that
// stream returned from (the test learns them from sending): it is never
// silent for what was sent, and only a send that does not return leaves
// the Worker without answers. What the Worker sends fills the
// flow-control window of the stream, and a send blocks. Later streams are
// read and answered as usual.
type deafGateway struct {
	workerv1.UnimplementedWorkerGatewayServer
	streams atomic.Int32
	// sent are the numbers of the first stream's messages whose send
	// returned without an error.
	sent chan uint64
}

func (g *deafGateway) Connect(stream serverStream) error {
	if _, err := stream.Recv(); err != nil {
		return err
	}
	if err := stream.Send(ctlAck(helloSeq)); err != nil {
		return err
	}
	if g.streams.Add(1) > 1 {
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
	for {
		select {
		case <-stream.Context().Done():
			return nil
		case seq := <-g.sent:
			if seq <= helloSeq {
				continue
			}
			if err := stream.Send(ctlAck(seq)); err != nil {
				return nil
			}
		}
	}
}

// B-M7 and A-N6 of the second review: a send that blocks, because the peer
// takes nothing, does not keep the Worker on a dead stream. The silence of
// two intervals ends the stream by itself, the blocked send with it, and
// the Worker connects again.
func TestABlockedSendEndsTheStream(t *testing.T) {
	p := startPlane(t)
	p.set(func(p *plane) { p.lifetime = 30 * time.Minute })
	dir := p.enroll()
	gwDir := filepath.Join(t.TempDir(), "gateway")
	if err := keyfile.MakeDir(gwDir); err != nil {
		t.Fatal(err)
	}
	id, err := gateway.InitIdentity(gwDir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	g := &deafGateway{sent: make(chan uint64, 1<<16)}
	// What the first stream's sends did: the longest one that returned
	// an error, cut with its stream.
	var first atomic.Bool
	first.Store(true)
	var longest atomic.Int64
	sending = func(seq uint64) func(error) {
		if !first.Load() {
			return func(error) {}
		}
		if seq == helloSeq && g.streams.Load() > 0 {
			// The Hello of a later stream.
			first.Store(false)
			return func(error) {}
		}
		began := time.Now()
		return func(err error) {
			if took := time.Since(began); err != nil && int64(took) > longest.Load() {
				longest.Store(int64(took))
			}
			if err == nil {
				select {
				case g.sent <- seq:
				default:
				}
			}
		}
	}
	t.Cleanup(func() { sending = func(uint64) func(error) { return func(error) {} } })
	// The smallest windows gRPC has, so that a little fills them.
	srv := grpc.NewServer(grpc.Creds(credentials.NewTLS(id.TLSConfig(p.ca.pool()))),
		grpc.InitialWindowSize(64<<10), grpc.InitialConnWindowSize(64<<10))
	workerv1.RegisterWorkerGatewayServer(srv, g)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(srv.Stop)
	st := loadedState(t, dir)
	st.Server, st.ServerPin = ln.Addr().String(), id.Pin()
	if err := saveState(dir, st); err != nil {
		t.Fatal(err)
	}

	// Heartbeats every 50ms, each with a renewal request (each answered,
	// so the next one asks again), fill the window in a few seconds.
	const interval = 50 * time.Millisecond
	r := start(t, dir, func(o *RunOptions) { o.HeartbeatInterval = interval })
	deadline := time.Now().Add(90 * time.Second)
	for g.streams.Load() < 2 {
		if time.Now().After(deadline) {
			t.Fatalf("the Worker stayed on the stream its gateway stopped reading; its log:\n%s", r.logs)
		}
		time.Sleep(10 * time.Millisecond)
	}
	r.stillRunning()
	r.stop()
	// Seen, not inferred (the fourth review's B-L9): on the first stream,
	// where every send that returned was answered at once, a send was
	// held — from its heartbeat until the silence, two intervals after
	// the last answer, cut the stream: about an interval — and returned
	// only then, with the stream's end. A send that does not block
	// returns at once; half an interval is far from both.
	if took := time.Duration(longest.Load()); took < interval/2 {
		t.Fatalf("no send of the first stream blocked until it was cut: the longest cut send took %v; its log:\n%s", took, r.logs)
	}
	if !strings.Contains(r.logs.String(), "no answer to the last heartbeats") {
		t.Fatalf("the first stream did not end for silence; its log:\n%s", r.logs)
	}
}
