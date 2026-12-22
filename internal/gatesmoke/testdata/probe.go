// Shared by the fast launcher and the smoke test's cmd/worker overlay.
// Observe the public gRPC messages in memory. Never persist binary logs,
// headers, bundles, or raw messages. The filter selects one RPC per process.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"google.golang.org/grpc/binarylog"
	pb "google.golang.org/grpc/binarylog/grpc_binarylog_v1"
	"google.golang.org/protobuf/proto"

	v1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
)

func init() {
	binarylog.SetSink(&gateSink{})
}

type gateSink struct {
	mu        sync.Mutex
	call, seq uint64
	sent      time.Time
	base      string
	stale     bool
}

func (*gateSink) Close() error { return nil }

func (s *gateSink) Write(e *pb.GrpcLogEntry) error {
	if e.Logger != pb.GrpcLogEntry_LOGGER_CLIENT {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if h := e.GetClientHeader(); h != nil {
		s.call = e.CallId
		s.sent = time.Time{}
		s.stale = false
		switch h.MethodName {
		case v1.WorkerGateway_Connect_FullMethodName:
			fmt.Println("stream")
		case v1.WorkerConfig_PublishConfig_FullMethodName:
			if s.base != "" {
				return nil // only pause the first proposal
			}
			// B has prepared its proposal. NewStream has not returned
			// to the caller yet. Let A advance the head before Send.
			s.base = waitForParent()
		}
		return nil
	}
	if e.CallId != s.call || e.GetMessage() == nil {
		return nil
	}
	data := e.GetMessage().Data
	if s.base != "" {
		switch e.Type {
		case pb.GrpcLogEntry_EVENT_TYPE_CLIENT_MESSAGE:
			var request v1.PublishConfigRequest
			if proto.Unmarshal(data, &request) == nil && request.Start != nil {
				s.stale = request.Start.ExpectedParentId == s.base
			}
		case pb.GrpcLogEntry_EVENT_TYPE_SERVER_MESSAGE:
			var response v1.PublishConfigResponse
			if s.stale && proto.Unmarshal(data, &response) == nil && response.GetParentMismatch() != nil {
				fmt.Println("parent_mismatch")
			}
		}
		return nil
	}
	switch e.Type {
	case pb.GrpcLogEntry_EVENT_TYPE_CLIENT_MESSAGE:
		var msg v1.WorkerEnvelope
		if proto.Unmarshal(data, &msg) == nil && msg.GetHeartbeat() != nil {
			s.seq, s.sent = msg.Seq, e.Timestamp.AsTime()
			fmt.Println("heartbeat", s.sent.UnixNano())
		}
	case pb.GrpcLogEntry_EVENT_TYPE_SERVER_MESSAGE:
		var msg v1.ControlEnvelope
		if !s.sent.IsZero() && proto.Unmarshal(data, &msg) == nil && msg.GetAck().GetSeq() == s.seq {
			fmt.Println("rtt", e.Timestamp.AsTime().Sub(s.sent).Nanoseconds())
			s.sent = time.Time{}
		}
	}
	return nil
}

// The worker waits for config sync on shutdown. Interrupt the test binary
// even when the terminal is still waiting for a line, without sending.
func waitForParent() string {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	parent := make(chan string, 1)
	fmt.Println("prepared")
	go func() {
		var id string
		if _, err := fmt.Fscanln(os.Stdin, &id); err != nil {
			id = ""
		}
		parent <- id
	}()
	select {
	case id := <-parent:
		if id != "" && ctx.Err() == nil {
			return id
		}
	case <-ctx.Done():
	case <-time.After(2 * time.Minute):
	}
	os.Exit(2)
	return ""
}
