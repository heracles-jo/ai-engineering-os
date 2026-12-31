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
	// The operations a Worker that follows does not call (the history
	// and a rollback, which the commands ask for) are not answered.
	workerv1.WorkerConfigClient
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
	// once is what the first of the next answers is, when it is an error.
	once error
	// until is when the time of each publication ends.
	until []time.Time
	// What a wait was asked with, and its answer.
	awaited *workerv1.AwaitConfigRequest
	changed bool
}

func (f *fakeConfigClient) AwaitConfig(ctx context.Context, in *workerv1.AwaitConfigRequest, _ ...grpc.CallOption) (*workerv1.AwaitConfigResponse, error) {
	f.awaited = in
	if f.hangs {
		<-ctx.Done()
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	if f.err != nil {
		return nil, f.err
	}
	return &workerv1.AwaitConfigResponse{Changed: f.changed}, nil
}

func (f *fakeConfigClient) PublishConfig(ctx context.Context, _ ...grpc.CallOption) (grpc.ClientStreamingClient[workerv1.PublishConfigRequest, workerv1.PublishConfigResponse], error) {
	if f.err != nil {
		return nil, f.err
	}
	end, _ := ctx.Deadline()
	f.until = append(f.until, end)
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
	if err := s.f.once; err != nil {
		s.f.once = nil
		return nil, err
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
func TestConfigSourceReportsChanges(t *testing.T) {
	client := &fakeConfigClient{}
	source := configSource{client: client, scope: sourceScope}
	conflicts := make([]configsync.Conflict, 60)
	for i := range conflicts {
		conflicts[i] = configsync.Conflict{Path: "f" + string(rune('a'+i%26)) + ".md", Base: "b", Mine: "m", Theirs: "t"}
	}
	if err := source.Report(ctx, configsync.Report{ScopeID: "s1", Pending: 4, Unsynced: 5_000_000, Conflicts: conflicts}); err != nil {
		t.Fatal(err)
	}
	// All of them are counted; the first fifty are listed.
	r := client.report
	if r.GetPendingCount() != 4 || r.GetUnsyncedCount() != 100000 || r.GetConflictCount() != 60 || len(r.GetConflicts()) != 50 {
		t.Fatalf("reported %d waiting, %d not sent, %d in conflict, %d listed", r.GetPendingCount(), r.GetUnsyncedCount(), r.GetConflictCount(), len(r.GetConflicts()))
	}
	if c := r.GetConflicts()[0]; c.GetPath() != "fa.md" || c.GetBaseSha256() != "b" || c.GetMineSha256() != "m" || c.GetTheirsSha256() != "t" {
		t.Fatalf("a conflict: %v", c)
	}
}

func TestConfigSourcePublish(t *testing.T) {
	bundle := bytes.Repeat([]byte("0123456789abcdef"), 5000) // 80 000 bytes
	client := &fakeConfigClient{published: &workerv1.PublishConfigResponse{Outcome: &workerv1.PublishConfigResponse_Revision{
		Revision: &workerv1.ConfigRevision{RevisionId: "r3", Seq: 3, ParentId: "r2", GitCommit: "c", ManifestHash: "m", PolicyVersion: "1", KeyId: "k", Signature: []byte("sig")},
	}}}
	source := configSource{client: client, scope: sourceScope}
	got, err := source.Publish(ctx, "s1", "r2", bundle)
	want := &configsync.Revision{ID: "r3", Seq: 3, ParentID: "r2", GitCommit: "c", ManifestHash: "m", PolicyVersion: "1", KeyID: "k", Signature: []byte("sig")}
	if err != nil || !reflect.DeepEqual(got.Revision, want) || got.ParentMismatch || got.Violations != nil {
		t.Fatalf("published: %+v, %v", got, err)
	}
	// The start first and by itself, then the bundle in pieces the
	// gateway takes: it takes no message of a Worker over 64 KiB.
	start := client.sent[0].GetStart()
	if start.GetScope() != sourceScope || start.GetScopeId() != "s1" || start.GetExpectedParentId() != "r2" || len(client.sent[0].GetBundle()) != 0 {
		t.Fatalf("the first message: %v", client.sent[0])
	}
	var sent []byte
	for _, m := range client.sent[1:] {
		if m.GetStart() != nil || len(m.GetBundle()) == 0 || len(m.GetBundle()) > 48<<10 {
			t.Fatalf("a piece of %d bytes, start %v", len(m.GetBundle()), m.GetStart())
		}
		sent = append(sent, m.GetBundle()...)
	}
	if !bytes.Equal(sent, bundle) || len(client.sent) < 3 {
		t.Fatalf("sent %d bytes in %d messages", len(sent), len(client.sent))
	}

	// The other answers.
	client.published = &workerv1.PublishConfigResponse{Outcome: &workerv1.PublishConfigResponse_ParentMismatch{ParentMismatch: &workerv1.ConfigParentMismatch{}}}
	if got, err := source.Publish(ctx, "s1", "r2", bundle); err != nil || !got.ParentMismatch || got.Revision != nil {
		t.Fatalf("on another head: %+v, %v", got, err)
	}
	client.published = &workerv1.PublishConfigResponse{Outcome: &workerv1.PublishConfigResponse_Rejected{Rejected: &workerv1.ConfigRejection{
		Violations: []*workerv1.ConfigViolation{{Rule: "secret.generic", Path: "leak.md", Line: 2}, {Rule: "tree.too_large"}},
	}}}
	got, err = source.Publish(ctx, "s1", "r2", bundle)
	if err != nil || !reflect.DeepEqual(got.Violations, []configsync.Violation{{Rule: "secret.generic", Path: "leak.md"}, {Rule: "tree.too_large"}}) {
		t.Fatalf("refused: %+v, %v", got, err)
	}
	// A gateway that answers before it has all of it ends the sending:
	// its answer is the answer.
	client.sent, client.sendEnds = nil, 2
	if got, err := source.Publish(ctx, "s1", "r2", bundle); err != nil || len(got.Violations) != 2 || len(client.sent) != 2 {
		t.Fatalf("answered early: %+v, %v after %d messages", got, err, len(client.sent))
	}
	client.sendEnds = 0
	// An answer that says nothing is no answer.
	client.published = &workerv1.PublishConfigResponse{}
	if _, err := source.Publish(ctx, "s1", "r2", bundle); err == nil {
		t.Fatal("an empty answer was taken")
	}
	// "Not yours" and "no such scope" are answers about the changes: the
	// Worker does not build and send them again at every look. The second may
	// also be about the commit, and is told apart.
	for _, code := range []codes.Code{codes.PermissionDenied, codes.NotFound} {
		client.recvErr = status.Error(code, "not yours")
		got, err := source.Publish(ctx, "s1", "r2", bundle)
		if err != nil || !reflect.DeepEqual(got, configsync.Published{NotFound: code == codes.NotFound, Violations: []configsync.Violation{{Rule: "publish.forbidden"}}}) {
			t.Fatalf("%s: %+v, %v", code, got, err)
		}
	}
	// Anything else is a call that failed, and is tried again.
	for _, code := range []codes.Code{codes.ResourceExhausted, codes.Unauthenticated, codes.DeadlineExceeded, codes.Internal} {
		client.recvErr = status.Error(code, "later")
		if got, err := source.Publish(ctx, "s1", "r2", bundle); status.Code(err) != code || len(got.Violations) != 0 {
			t.Fatalf("%s: %+v, %v", code, got, err)
		}
	}
	client.recvErr, client.err = nil, status.Error(codes.Unavailable, "later")
	if _, err := source.Publish(ctx, "s1", "r2", bundle); status.Code(err) != codes.Unavailable {
		t.Fatalf("a call that could not start: %v", err)
	}
}

// The Control Plane keeps a commit that was sent waiting for an hour. When
// that hour ends within a call that sends the commit again, the answer is that
// there is no such commit: the changes are not held back for it, but sent once
// more. A scope that is gone answers so twice, and "not yours" is asked once.
func TestConfigSourcePublishWhenTheCommitWasForgottenMeanwhile(t *testing.T) {
	bundle := bytes.Repeat([]byte("0123456789abcdef"), 5000)
	revision := &workerv1.PublishConfigResponse{Outcome: &workerv1.PublishConfigResponse_Revision{Revision: &workerv1.ConfigRevision{RevisionId: "r3", GitCommit: "c"}}}
	forbidden := configsync.Published{Violations: []configsync.Violation{{Rule: "publish.forbidden"}}}
	published := configsync.Published{Revision: &configsync.Revision{ID: "r3", GitCommit: "c"}}
	for _, c := range []struct {
		name       string
		once, then codes.Code
		want       configsync.Published
		sent       int
	}{
		{"forgotten within the call", codes.NotFound, codes.OK, published, 2},
		{"the scope is gone", codes.NotFound, codes.NotFound, forbidden, 2},
		{"forgotten, and then the owner may not", codes.NotFound, codes.PermissionDenied, forbidden, 2},
		{"the owner may not", codes.PermissionDenied, codes.OK, forbidden, 1},
	} {
		client := &fakeConfigClient{published: revision, once: status.Error(c.once, "no"), recvErr: status.Error(c.then, "no")}
		got, err := configSource{client: client, scope: sourceScope}.Publish(ctx, "s1", "r2", bundle)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, %v", c.name, got, err)
		}
		var sent [][]byte
		for _, m := range client.sent {
			if m.GetStart() != nil {
				sent = append(sent, nil)
			} else {
				sent[len(sent)-1] = append(sent[len(sent)-1], m.GetBundle()...)
			}
		}
		if len(sent) != c.sent || !bytes.Equal(sent[len(sent)-1], bundle) {
			t.Errorf("%s: sent %d times, and not %d, or not whole", c.name, len(sent), c.sent)
		}
		// The second has what is left of the call's time, and no time of its own.
		for _, end := range client.until {
			if end.IsZero() || !end.Equal(client.until[0]) {
				t.Errorf("%s: the sendings end at %v", c.name, client.until)
			}
		}
	}
	// A call that failed the second time is a call that failed.
	client := &fakeConfigClient{published: revision, once: status.Error(codes.NotFound, "no"), recvErr: status.Error(codes.Unavailable, "later")}
	if got, err := (configSource{client: client, scope: sourceScope}).Publish(ctx, "s1", "r2", bundle); status.Code(err) != codes.Unavailable || len(got.Violations) != 0 {
		t.Errorf("%+v, %v", got, err)
	}
}

func TestConfigSourceAwait(t *testing.T) {
	client := &fakeConfigClient{changed: true}
	source := configSource{client: client, scope: sourceScope}
	var _ configsync.Awaiter = source
	changed, err := source.Await(ctx, map[string]string{"s2": "", "s1": "r1"})
	if err != nil || !changed {
		t.Fatalf("changed %v, %v", changed, err)
	}
	// Every head the Worker has seen, in one order, with its scope.
	req := client.awaited
	if req.GetScope() != sourceScope || len(req.GetSeen()) != 2 ||
		req.GetSeen()[0].GetScopeId() != "s1" || req.GetSeen()[0].GetRevisionId() != "r1" ||
		req.GetSeen()[1].GetScopeId() != "s2" || req.GetSeen()[1].GetRevisionId() != "" {
		t.Fatalf("the request: %v", req)
	}
	client.changed = false
	if changed, err := source.Await(ctx, map[string]string{"s1": "r1"}); err != nil || changed {
		t.Fatalf("the wait ended: changed %v, %v", changed, err)
	}
	// An older gateway does not know the call; any other failure is a
	// failure.
	client.err = status.Error(codes.Unimplemented, "unknown method")
	if _, err := source.Await(ctx, nil); !errors.Is(err, configsync.ErrNoAwait) {
		t.Fatalf("an older gateway: %v", err)
	}
	// One wait of the certificate is still held, or it asks too often:
	// asked again soon.
	client.err = status.Error(codes.ResourceExhausted, "a wait of this Worker is already held")
	if _, err := source.Await(ctx, nil); !errors.Is(err, configsync.ErrAwaitRefused) {
		t.Fatalf("a wait refused for now: %v", err)
	}
	client.err = status.Error(codes.Unavailable, "later")
	if _, err := source.Await(ctx, nil); status.Code(err) != codes.Unavailable {
		t.Fatalf("a gateway that cannot answer: %v", err)
	}
	// The wait is longer than the gateway holds one (about 20 seconds)
	// and shorter than it gives any call.
	if configAwaitTimeout <= 20*time.Second || configAwaitTimeout >= 2*time.Minute {
		t.Fatalf("a wait is given %s", configAwaitTimeout)
	}
}

func TestConfigSourceDoesNotWaitWithoutEnd(t *testing.T) {
	client := &fakeConfigClient{hangs: true, pieces: [][]byte{[]byte("PACK")}}
	source := configSource{client: client, scope: sourceScope, ask: 50 * time.Millisecond, fetch: 80 * time.Millisecond, publish: 60 * time.Millisecond, await: 70 * time.Millisecond}
	for name, call := range map[string]func() error{
		"await":   func() error { _, err := source.Await(ctx, nil); return err },
		"list":    func() error { _, err := source.List(ctx); return err },
		"publish": func() error { _, err := source.Publish(ctx, "s1", "", []byte("BUNDLE")); return err },
		"report":  func() error { return source.Report(ctx, configsync.Report{ScopeID: "s1"}) },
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
	if configAskTimeout <= 0 || configFetchTimeout <= 2*time.Minute || configPublishTimeout <= 2*2*time.Minute {
		t.Fatalf("the waits are %s, %s and %s", configAskTimeout, configFetchTimeout, configPublishTimeout)
	}
}
