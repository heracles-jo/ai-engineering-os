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
// stream while it goes on sending acknowledgements. What the Worker sends
// fills the flow-control window of the stream, and the Worker's send
// blocks. Later streams are answered as usual.
type deafGateway struct {
	workerv1.UnimplementedWorkerGatewayServer
	streams atomic.Int32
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
	// Acknowledgements keep coming, well past the time the window fills,
	// and then stop: until then only a blocked send keeps them from the
	// Worker.
	tick := time.NewTicker(2 * time.Millisecond)
	defer tick.Stop()
	until := time.After(25 * time.Second)
	for seq := uint64(2); ; seq++ {
		select {
		case <-stream.Context().Done():
			return nil
		case <-until:
			<-stream.Context().Done()
			return nil
		case <-tick.C:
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
	g := &deafGateway{}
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

	// Heartbeats every 20ms, each with a renewal request, fill the window
	// in a few seconds.
	r := start(t, dir, func(o *RunOptions) { o.HeartbeatInterval = 20 * time.Millisecond })
	deadline := time.Now().Add(40 * time.Second)
	for g.streams.Load() < 2 {
		if time.Now().After(deadline) {
			t.Fatalf("the Worker stayed on the stream its gateway stopped reading; its log:\n%s", r.logs)
		}
		time.Sleep(10 * time.Millisecond)
	}
	r.stillRunning()
	r.stop()
	if !strings.Contains(r.logs.String(), "no answer to the last heartbeats") {
		t.Fatalf("the first stream did not end for silence; its log:\n%s", r.logs)
	}
}
