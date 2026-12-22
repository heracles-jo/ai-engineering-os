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

// deafGateway answers the Hello, then reads nothing more from a deaf
// stream. It answers, in order, every message the Worker's send of that
// stream returned from (the test learns them from sending): it is never
// silent for what was sent, and only a send that does not return leaves
// the Worker without answers. What the Worker sends fills the
// flow-control window of the stream, and a send blocks. Streams are deaf
// until one ended with a send that blocked (on a loaded host the answers
// may come too late and the silence end a stream before its window is
// full: the sixth review's Claude L4); later streams are read and answered
// as usual.
type deafGateway struct {
	workerv1.UnimplementedWorkerGatewayServer
	// heard counts the streams read as usual, deafStreams the deaf ones.
	heard, deafStreams atomic.Int32
	// blocked says a deaf stream ended with a send that blocked.
	blocked atomic.Bool
	// sent are the numbers of the deaf stream's messages whose send
	// returned without an error; a new channel for each stream.
	sent atomic.Pointer[chan uint64]
}

func (g *deafGateway) Connect(stream serverStream) error {
	if _, err := stream.Recv(); err != nil {
		return err
	}
	if err := stream.Send(ctlAck(helloSeq)); err != nil {
		return err
	}
	if g.blocked.Load() {
		g.heard.Add(1)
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
	g.deafStreams.Add(1)
	sent := *g.sent.Load()
	for {
		select {
		case <-stream.Context().Done():
			return nil
		case seq := <-sent:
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
	// Heartbeats every 50ms, each with a renewal request (each answered,
	// so the next one asks again), fill the window in a few seconds.
	const interval = 50 * time.Millisecond
	g := &deafGateway{}
	// What each deaf stream's sends did: the longest one that returned
	// an error, cut with its stream. A Hello starts the next stream, and
	// says whether the one before ended with a send that blocked. Seen,
	// not inferred (the fourth review's B-L9): a send that does not block
	// returns at once; one that blocked was held from its heartbeat until
	// the silence, two intervals after the last answer, cut the stream:
	// about an interval. Half an interval is far from both.
	var longest atomic.Int64
	var cuts []time.Duration
	sending = func(seq uint64) func(error) {
		if g.blocked.Load() {
			return func(error) {}
		}
		if seq == helloSeq {
			if g.deafStreams.Load() > 0 {
				took := time.Duration(longest.Swap(0))
				cuts = append(cuts, took)
				if took >= interval/2 {
					g.blocked.Store(true)
					return func(error) {}
				}
			}
			ch := make(chan uint64, 1<<16)
			g.sent.Store(&ch)
			return func(error) {}
		}
		sent := *g.sent.Load()
		began := time.Now()
		return func(err error) {
			if took := time.Since(began); err != nil && int64(took) > longest.Load() {
				longest.Store(int64(took))
			}
			if err == nil {
				select {
				case sent <- seq:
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

	r := start(t, dir, func(o *RunOptions) { o.HeartbeatInterval = interval })
	deadline := time.Now().Add(90 * time.Second)
	for g.heard.Load() < 1 {
		if time.Now().After(deadline) || g.deafStreams.Load() > 5 {
			// The sends of the streams cut, each the longest of its
			// stream, are written only by the Worker's goroutine; read
			// here after it stopped.
			r.stop()
			t.Fatalf("no deaf stream ended with a send that blocked (%d deaf streams, the longest cut sends %v); its log:\n%s", g.deafStreams.Load(), cuts, r.logs)
		}
		time.Sleep(10 * time.Millisecond)
	}
	r.stillRunning()
	r.stop()
	if !strings.Contains(r.logs.String(), "no answer to the last heartbeats") {
		t.Fatalf("the first stream did not end for silence; its log:\n%s", r.logs)
	}
}
