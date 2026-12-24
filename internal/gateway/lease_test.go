package gateway

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
)

// Keep real sockets outside the virtual clock. Connect owns the lease
// shared by both transports. A channel stands in for each direction.
type leaseStream struct {
	grpc.ServerStream
	ctx context.Context
	in  chan *workerv1.WorkerEnvelope
	out chan *workerv1.ControlEnvelope
}

func (s *leaseStream) Context() context.Context { return s.ctx }
func (s *leaseStream) Recv() (*workerv1.WorkerEnvelope, error) {
	select {
	case m := <-s.in:
		return m, nil
	case <-s.ctx.Done():
		return nil, s.ctx.Err()
	}
}
func (s *leaseStream) Send(m *workerv1.ControlEnvelope) error { s.out <- m; return nil }

func checkLeaseClock(t *testing.T) {
	t.Run("Hello alone", func(t *testing.T) { leaseBoundary(t, 1) })
	t.Run("heartbeats", func(t *testing.T) { leaseBoundary(t, 4) })
}

func leaseBoundary(t *testing.T, last uint64) {
	synctest.Test(t, func(t *testing.T) {
		gw, err := New(Options{Registry: &fakeRegistry{}})
		if err != nil {
			t.Fatal(err)
		}
		chain := []*x509.Certificate{{}}
		auth := credentials.TLSInfo{State: tls.ConnectionState{PeerCertificates: chain, VerifiedChains: [][]*x509.Certificate{chain}}}
		ctx, cancel := context.WithCancel(peer.NewContext(t.Context(), &peer.Peer{AuthInfo: auth}))
		defer cancel()
		// TestDeadlinesWhileTheHandlerRuns checks the handler wiring.
		// Here require Connect itself to refresh the live writer each time.
		writer := &deadlineWriter{ResponseRecorder: httptest.NewRecorder()}
		live := newLiveController(writer)
		defer live.end()
		ctx = context.WithValue(ctx, writeLimitKey{}, live)
		s := &leaseStream{ctx: ctx, in: make(chan *workerv1.WorkerEnvelope, 1), out: make(chan *workerv1.ControlEnvelope, 1)}
		ended := make(chan error, 1)
		go func() { ended <- gw.Connect(s) }()
		for seq := uint64(1); seq <= last; seq++ {
			msg := heartbeat(seq)
			if seq == 1 {
				msg = hello(workerproto.Version)
			}
			s.in <- msg
			synctest.Wait()
			select {
			case got := <-s.out:
				if got.GetAck().GetSeq() != seq {
					t.Fatalf("want ack %d, got %v", seq, got)
				}
			case err := <-ended:
				t.Fatalf("ended before ack %d: %v", seq, err)
			default:
				t.Fatalf("missing ack %d", seq)
			}
			if got := writer.writes.Load(); uint64(got) != seq {
				t.Fatalf("after ack %d: %d write deadlines, want one per message", seq, got)
			}
			time.Sleep(workerproto.Lease - time.Nanosecond)
			synctest.Wait()
			select {
			case err := <-ended:
				t.Fatalf("lease expired early after %d: %v", seq, err)
			default:
			}
		}
		time.Sleep(time.Nanosecond)
		synctest.Wait()
		select {
		case err := <-ended:
			if status.Code(err) != codes.DeadlineExceeded {
				t.Fatalf("expiry: %v", err)
			}
		default:
			t.Fatal("still open at lease expiry")
		}
	})
}
