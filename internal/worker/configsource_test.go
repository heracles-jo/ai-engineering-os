package worker

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"errors"
	"io"
	"reflect"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/worker/configsync"
)

// fakeConfigClient answers as a gateway would, without one.
type fakeConfigClient struct {
	// hangs makes every call wait until its caller gives up.
	hangs   bool
	list    *workerv1.ListConfigResponse
	err     error
	pieces  [][]byte
	recvErr error
	fetched *workerv1.FetchConfigRequest
	listed  *workerv1.ListConfigRequest
	report  *workerv1.ReportConfigRequest
	// What a publication was sent as, and what it is answered with.
	sent      []*workerv1.PublishConfigRequest
	published *workerv1.PublishConfigResponse
	// sendErr ends the sending after that many messages, as a gateway
	// that answered early does.
	sendEnds int
}

func (f *fakeConfigClient) PublishConfig(ctx context.Context, _ ...grpc.CallOption) (grpc.ClientStreamingClient[workerv1.PublishConfigRequest, workerv1.PublishConfigResponse], error) {
	if f.err != nil {
		return nil, f.err
	}
	return &fakePublishStream{f: f, ctx: ctx}, nil
}

type fakePublishStream struct {
	grpc.ClientStream
	f   *fakeConfigClient
	ctx context.Context
}

func (s *fakePublishStream) Send(m *workerv1.PublishConfigRequest) error {
	if s.f.sendEnds > 0 && len(s.f.sent) >= s.f.sendEnds {
		return io.EOF
	}
	s.f.sent = append(s.f.sent, m)
	return nil
}

func (s *fakePublishStream) CloseAndRecv() (*workerv1.PublishConfigResponse, error) {
	if s.f.hangs {
		<-s.ctx.Done()
		return nil, status.FromContextError(s.ctx.Err()).Err()
	}
	if s.f.recvErr != nil {
		return nil, s.f.recvErr
	}
	return s.f.published, nil
}

func (f *fakeConfigClient) ListConfig(ctx context.Context, in *workerv1.ListConfigRequest, _ ...grpc.CallOption) (*workerv1.ListConfigResponse, error) {
	f.listed = in
	if f.hangs {
		<-ctx.Done()
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	return f.list, f.err
}

func (f *fakeConfigClient) ReportConfig(ctx context.Context, in *workerv1.ReportConfigRequest, _ ...grpc.CallOption) (*workerv1.ReportConfigResponse, error) {
	f.report = in
	if f.hangs {
		<-ctx.Done()
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	return &workerv1.ReportConfigResponse{}, f.err
}

func (f *fakeConfigClient) FetchConfig(ctx context.Context, in *workerv1.FetchConfigRequest, _ ...grpc.CallOption) (grpc.ServerStreamingClient[workerv1.FetchConfigResponse], error) {
	f.fetched = in
	if f.err != nil {
		return nil, f.err
	}
	stream := &fakePackStream{pieces: f.pieces, err: f.recvErr}
	if f.hangs {
		stream.ctx = ctx
	}
	return stream, nil
}

type fakePackStream struct {
	grpc.ClientStream
	pieces [][]byte
	err    error
	// ctx, when set, is what the stream waits on once its pieces are out.
	ctx context.Context
}

func (s *fakePackStream) Recv() (*workerv1.FetchConfigResponse, error) {
	if len(s.pieces) == 0 && s.ctx != nil {
		<-s.ctx.Done()
		return nil, status.FromContextError(s.ctx.Err()).Err()
	}
	if len(s.pieces) == 0 {
		if s.err != nil {
			return nil, s.err
		}
		return nil, io.EOF
	}
	piece := s.pieces[0]
	s.pieces = s.pieces[1:]
	return &workerv1.FetchConfigResponse{Pack: piece}, nil
}

var sourceScope = &workerv1.Scope{TenantId: "t", WorkerId: "w"}

func TestConfigSourceList(t *testing.T) {
	key := bytes.Repeat([]byte{7}, ed25519.PublicKeySize)
	client := &fakeConfigClient{list: &workerv1.ListConfigResponse{
		Scopes: []*workerv1.ConfigScope{
			{ScopeId: "s1", Kind: "user", Head: &workerv1.ConfigRevision{
				RevisionId: "r2", Seq: 2, ParentId: "r1", GitCommit: "c", ManifestHash: "m", PolicyVersion: "1", KeyId: "k", Signature: []byte("sig"),
			}},
			{ScopeId: "s2", Kind: "tenant"},
		},
		SigningKeys: []*workerv1.ConfigSigningKey{
			{KeyId: "k", PublicKey: key},
			{KeyId: "short", PublicKey: key[:31]}, // not a key: left out
			{KeyId: "none"},
		},
	}}
	got, err := configSource{client: client, scope: sourceScope}.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := configsync.Listing{
		Scopes: []configsync.Scope{
			{ID: "s1", Kind: "user", Head: &configsync.Revision{
				ID: "r2", Seq: 2, ParentID: "r1", GitCommit: "c", ManifestHash: "m", PolicyVersion: "1", KeyID: "k", Signature: []byte("sig"),
			}},
			{ID: "s2", Kind: "tenant"},
		},
		Keys: map[string]ed25519.PublicKey{"k": key},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("listing:\n got  %+v\n want %+v", got, want)
	}
	if client.listed.GetScope() != sourceScope {
		t.Fatal("the request does not carry the Worker's scope")
	}

	// A gateway that has no such service is one without a store; any
	// other failure is a failure.
	client.err = status.Error(codes.Unimplemented, "no store")
	if _, err := (configSource{client: client, scope: sourceScope}).List(ctx); !errors.Is(err, configsync.ErrUnavailable) {
		t.Fatalf("without a store: %v", err)
	}
	client.err = status.Error(codes.Unavailable, "later")
	if _, err := (configSource{client: client, scope: sourceScope}).List(ctx); err == nil || errors.Is(err, configsync.ErrUnavailable) {
		t.Fatalf("a gateway that cannot answer: %v", err)
	}
}

func TestConfigSourceFetch(t *testing.T) {
	client := &fakeConfigClient{pieces: [][]byte{[]byte("PACK"), []byte("more"), []byte("!")}}
	source := configSource{client: client, scope: sourceScope}
	got, err := source.Fetch(ctx, "s1", "commit", 9)
	if err != nil || string(got) != "PACKmore!" {
		t.Fatalf("fetched %q, %v", got, err)
	}
	if req := client.fetched; req.GetScope() != sourceScope || req.GetScopeId() != "s1" || req.GetGitCommit() != "commit" {
		t.Fatalf("the request: %v", req)
	}
	// One byte more than the caller takes: nothing is returned, however
	// the bytes are cut into pieces.
	for name, pieces := range map[string][][]byte{
		"in the last piece": {[]byte("PACK"), []byte("more"), []byte("!!")},
		"in one piece":      {[]byte("PACKmore!!")},
		"in many":           {[]byte("PACKm"), []byte("ore!"), []byte("!"), []byte("after")},
	} {
		client.pieces = pieces
		if got, err := source.Fetch(ctx, "s1", "commit", 9); err == nil || got != nil {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
	// A stream that breaks gives nothing, not what came before it broke.
	client.pieces, client.recvErr = [][]byte{[]byte("PACK")}, status.Error(codes.Unavailable, "gone")
	if got, err := source.Fetch(ctx, "s1", "commit", 9); err == nil || got != nil {
		t.Fatalf("a broken stream: %q, %v", got, err)
	}
	client.recvErr, client.err = nil, status.Error(codes.NotFound, "no such revision")
	if got, err := source.Fetch(ctx, "s1", "commit", 9); status.Code(err) != codes.NotFound || got != nil {
		t.Fatalf("a refusal: %q, %v", got, err)
	}
}

func TestConfigSourceReport(t *testing.T) {
	client := &fakeConfigClient{}
	source := configSource{client: client, scope: sourceScope}
	if err := source.Report(ctx, configsync.Report{ScopeID: "s1", AppliedRevisionID: "r1", Drift: 3}); err != nil {
		t.Fatal(err)
	}
	if r := client.report; r.GetScope() != sourceScope || r.GetScopeId() != "s1" || r.GetAppliedRevisionId() != "r1" || r.GetStatus() != "applied" ||
		r.GetFailedRevisionId() != "" || r.GetReasonCode() != "" || r.GetDriftCount() != 3 {
		t.Fatalf("an applied state: %v", r)
	}
	if err := source.Report(ctx, configsync.Report{ScopeID: "s1", AppliedRevisionID: "r1", Failed: true, FailedRevisionID: "r2", Reason: "signature.invalid"}); err != nil {
		t.Fatal(err)
	}
	if r := client.report; r.GetStatus() != "failed" || r.GetFailedRevisionId() != "r2" || r.GetReasonCode() != "signature.invalid" || r.GetAppliedRevisionId() != "r1" {
		t.Fatalf("a failed state: %v", r)
	}
	// A reason and a failed revision are sent only with a failure.
	if err := source.Report(ctx, configsync.Report{ScopeID: "s1", FailedRevisionID: "r2", Reason: "left over"}); err != nil {
		t.Fatal(err)
	}
	if r := client.report; r.GetStatus() != "applied" || r.GetFailedRevisionId() != "" || r.GetReasonCode() != "" {
		t.Fatalf("a state that is not a failure: %v", r)
	}
	// More files than the Control Plane counts are reported as its most.
	if err := source.Report(ctx, configsync.Report{ScopeID: "s1", Drift: 5_000_000}); err != nil || client.report.GetDriftCount() != 100000 {
		t.Fatalf("a large count: %v, %v", client.report, err)
	}
	client.err = status.Error(codes.Unavailable, "later")
	if err := source.Report(ctx, configsync.Report{ScopeID: "s1"}); err == nil {
		t.Fatal("a report that was not taken returned no error")
	}
}

// A gateway that takes a call and never answers is not waited for without
// end: the Worker goes on, and can stop.
func TestConfigSourceDoesNotWaitWithoutEnd(t *testing.T) {
	client := &fakeConfigClient{hangs: true, pieces: [][]byte{[]byte("PACK")}}
	source := configSource{client: client, scope: sourceScope, ask: 50 * time.Millisecond, fetch: 80 * time.Millisecond}
	for name, call := range map[string]func() error{
		"list":   func() error { _, err := source.List(ctx); return err },
		"report": func() error { return source.Report(ctx, configsync.Report{ScopeID: "s1"}) },
		"fetch": func() error {
			got, err := source.Fetch(ctx, "s1", "commit", 9)
			if got != nil {
				t.Errorf("a fetch that never ended returned %q", got)
			}
			return err
		},
	} {
		done := make(chan error, 1)
		go func() { done <- call() }()
		select {
		case err := <-done:
			if status.Code(err) != codes.DeadlineExceeded {
				t.Errorf("%s: %v", name, err)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%s still waits for a gateway that does not answer", name)
		}
	}
	// The waits themselves: longer for a pack than for an answer, and
	// longer than the gateway gives a call.
	if configAskTimeout <= 0 || configFetchTimeout <= 2*time.Minute {
		t.Fatalf("the waits are %s and %s", configAskTimeout, configFetchTimeout)
	}
}
