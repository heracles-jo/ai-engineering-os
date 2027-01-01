package gateway

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/tls"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/testprogram"
)

var (
	testConfigScope = tenant.ID{0x01, 0x90, 0xa1, 0xb2, 0, 0, 0x70, 0, 0x80, 0, 0, 0, 0, 0, 0, 0x51}
	testRevision    = tenant.ID{0x01, 0x90, 0xa1, 0xb2, 0, 0, 0x70, 0, 0x80, 0, 0, 0, 0, 0, 0, 0x52}
	testParent      = tenant.ID{0x01, 0x90, 0xa1, 0xb2, 0, 0, 0x70, 0, 0x80, 0, 0, 0, 0, 0, 0, 0x53}
	testCommit      = strings.Repeat("ab", 20)
)

// fakeConfigStore stands in for the configuration store and records who
// the gateway said was asking.
type fakeConfigStore struct {
	mu      sync.Mutex
	failure error
	pack    []byte
	peers   []configrepo.WorkerPeer
	calls   []string
	scopeID tenant.ID
	commit  string
	state   configrepo.WorkerState
	await   func(context.Context, map[tenant.ID]tenant.ID) (bool, error)
	// publish answers a publication, when set.
	publish func(scopeID, parent tenant.ID, bundle io.Reader) (configrepo.Revision, error)
	// after and limit are what the history was last asked with, history
	// what it answers and next where it says the rest begins.
	after   tenant.ID
	limit   int
	history []configrepo.Revision
	next    tenant.ID
	// rollback answers a rollback, when set.
	rollback func(scopeID, parent tenant.ID, seq int64) (configrepo.Revision, error)
}

func (f *fakeConfigStore) note(call string, p configrepo.WorkerPeer) error {
	f.calls, f.peers = append(f.calls, call), append(f.peers, p)
	return f.failure
}

func (f *fakeConfigStore) set(fn func(*fakeConfigStore)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

func (f *fakeConfigStore) WorkerScopes(_ context.Context, p configrepo.WorkerPeer) ([]configrepo.Scope, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.note("WorkerScopes", p); err != nil {
		return nil, err
	}
	head := configrepo.Revision{
		ID: testRevision, TenantID: p.TenantID, ScopeID: testConfigScope, Seq: 2, ParentID: testParent, GitCommit: testCommit,
		ManifestHash: strings.Repeat("cd", 32), PolicyVersion: "1", KeyID: "sha256:" + strings.Repeat("ef", 32),
		Signature: bytes.Repeat([]byte{7}, 64),
	}
	first := head
	first.Seq, first.ParentID = 1, tenant.ID{}
	return []configrepo.Scope{
		{ID: testConfigScope, Kind: configrepo.KindUser, OwnerUserID: p.OwnerUserID, Head: &head},
		{ID: tenant.ID{0xc4}, Kind: configrepo.KindTenant, Head: &first},
		{ID: tenant.ID{0xc5}, Kind: configrepo.KindTenant},
	}, nil
}

func (f *fakeConfigStore) WorkerAwait(ctx context.Context, p configrepo.WorkerPeer, seen map[tenant.ID]tenant.ID) (bool, error) {
	f.mu.Lock()
	err, await := f.note("WorkerAwait", p), f.await
	f.mu.Unlock()
	if err != nil || await == nil {
		return false, err
	}
	return await(ctx, seen)
}

func (f *fakeConfigStore) SigningKeys() map[string]ed25519.PublicKey {
	return map[string]ed25519.PublicKey{
		"sha256:" + strings.Repeat("ef", 32): bytes.Repeat([]byte{1}, ed25519.PublicKeySize),
		"sha256:" + strings.Repeat("aa", 32): bytes.Repeat([]byte{2}, ed25519.PublicKeySize),
	}
}

func (f *fakeConfigStore) WorkerPack(_ context.Context, p configrepo.WorkerPeer, scopeID tenant.ID, commit string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.scopeID, f.commit = scopeID, commit
	if err := f.note("WorkerPack", p); err != nil {
		return nil, err
	}
	// A pack of its own for every call, as the store makes one.
	return append([]byte(nil), f.pack...), nil
}

func (f *fakeConfigStore) ReportWorker(_ context.Context, p configrepo.WorkerPeer, st configrepo.WorkerState) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.state = st
	return f.note("ReportWorker", p)
}

func (f *fakeConfigStore) WorkerPublish(_ context.Context, p configrepo.WorkerPeer, scopeID, parent tenant.ID, bundle io.Reader) (configrepo.Revision, error) {
	f.mu.Lock()
	err, publish := f.note("publish", p), f.publish
	f.mu.Unlock()
	if err != nil {
		return configrepo.Revision{}, err
	}
	if publish == nil {
		// Taken whole, and made a revision of nothing in particular.
		_, err := io.Copy(io.Discard, bundle)
		return configrepo.Revision{}, err
	}
	return publish(scopeID, parent, bundle)
}

func (f *fakeConfigStore) WorkerRevisions(_ context.Context, p configrepo.WorkerPeer, scopeID, after tenant.ID, limit int) ([]configrepo.Revision, tenant.ID, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.scopeID, f.after, f.limit = scopeID, after, limit
	if err := f.note("WorkerRevisions", p); err != nil {
		return nil, tenant.ID{}, err
	}
	return f.history, f.next, nil
}

func (f *fakeConfigStore) WorkerRollback(_ context.Context, p configrepo.WorkerPeer, scopeID, parent tenant.ID, seq int64) (configrepo.Revision, error) {
	f.mu.Lock()
	err, rollback := f.note("rollback", p), f.rollback
	f.mu.Unlock()
	if err != nil {
		return configrepo.Revision{}, err
	}
	if rollback == nil {
		return configrepo.Revision{}, nil
	}
	return rollback(scopeID, parent, seq)
}

func (f *fakeConfigStore) called() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

// configClient returns a client of the WorkerConfig service on a new
// connection with cert, or with no certificate.
func (h *harness) configClient(cert *tls.Certificate) (workerv1.WorkerConfigClient, context.Context) {
	h.t.Helper()
	conn, err := h.channel(cert)
	if err != nil {
		h.t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	h.t.Cleanup(func() { cancel(); _ = conn.Close() })
	return workerv1.NewWorkerConfigClient(conn), ctx
}

func fetch(ctx context.Context, c workerv1.WorkerConfigClient, req *workerv1.FetchConfigRequest) (pack []byte, pieces int, err error) {
	stream, err := c.FetchConfig(ctx, req)
	if err != nil {
		return nil, 0, err
	}
	for {
		piece, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return pack, pieces, nil
		}
		if err != nil {
			return nil, pieces, err
		}
		pieces++
		pack = append(pack, piece.GetPack()...)
	}
}

// publish sends a publication: start, then each piece, and returns the
// answer. A nil start sends none.
func publish(ctx context.Context, c workerv1.WorkerConfigClient, start *workerv1.PublishConfigStart, pieces ...[]byte) (*workerv1.PublishConfigResponse, error) {
	stream, err := c.PublishConfig(ctx)
	if err != nil {
		return nil, err
	}
	if start != nil {
		err = stream.Send(&workerv1.PublishConfigRequest{Start: start})
	}
	for _, piece := range pieces {
		if err != nil {
			break
		}
		err = stream.Send(&workerv1.PublishConfigRequest{Bundle: piece})
	}
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	return stream.CloseAndRecv()
}

func startOf(scope *workerv1.Scope) *workerv1.PublishConfigStart {
	return &workerv1.PublishConfigStart{Scope: scope, ScopeId: tenant.FormatID(testConfigScope), ExpectedParentId: tenant.FormatID(testParent)}
}

func rollbackOf(scope *workerv1.Scope) *workerv1.RollbackConfigRequest {
	return &workerv1.RollbackConfigRequest{Scope: scope, ScopeId: tenant.FormatID(testConfigScope), ExpectedParentId: tenant.FormatID(testParent), TargetSeq: 1}
}

// operations is how many operations the service has: what each calls.
const operations = 7

// each calls every operation and returns the status of each.
func each(ctx context.Context, c workerv1.WorkerConfigClient, scope *workerv1.Scope) map[string]codes.Code {
	_, list := c.ListConfig(ctx, &workerv1.ListConfigRequest{Scope: scope})
	_, _, fetched := fetch(ctx, c, &workerv1.FetchConfigRequest{Scope: scope, ScopeId: tenant.FormatID(testConfigScope), GitCommit: testCommit})
	_, report := c.ReportConfig(ctx, &workerv1.ReportConfigRequest{Scope: scope, ScopeId: tenant.FormatID(testConfigScope), Status: "applied"})
	_, published := publish(ctx, c, startOf(scope), []byte("BUNDLE"))
	_, history := c.ListConfigRevisions(ctx, &workerv1.ListConfigRevisionsRequest{Scope: scope, ScopeId: tenant.FormatID(testConfigScope)})
	_, rolledBack := c.RollbackConfig(ctx, rollbackOf(scope))
	_, awaited := c.AwaitConfig(ctx, &workerv1.AwaitConfigRequest{Scope: scope})
	return map[string]codes.Code{
		"ListConfig": status.Code(list), "FetchConfig": status.Code(fetched), "ReportConfig": status.Code(report),
		"PublishConfig": status.Code(published), "ListConfigRevisions": status.Code(history), "RollbackConfig": status.Code(rolledBack),
		"AwaitConfig": status.Code(awaited),
	}
}

func wantEach(t *testing.T, got map[string]codes.Code, want codes.Code) {
	t.Helper()
	for op, code := range got {
		if code != want {
			t.Errorf("%s: %v, want %v", op, code, want)
		}
	}
}

// Every call is authenticated like a stream, and the store is asked only
// as the Worker the registry named.
func TestConfigCallsAreAuthenticated(t *testing.T) {
	bothTransports(t, configAuthentication)
}

func configAuthentication(t *testing.T, wss bool) {
	store := &fakeConfigStore{pack: []byte("PACK")}
	h := startConfig(t, nil, time.Nanosecond, store)
	h.wss = wss
	cert := h.ca.client(t)

	t.Run("no certificate", func(t *testing.T) {
		c, ctx := h.configClient(nil)
		if wss {
			// The upgrade itself is denied before any RPC.
			wantEach(t, each(ctx, c, testScope), codes.Unavailable)
			return
		}
		wantEach(t, each(ctx, c, testScope), codes.Unauthenticated)
	})
	t.Run("a certificate the registry refuses", func(t *testing.T) {
		h.reg.set(func(f *fakeRegistry) { f.verifyErr = rejected("revoked") })
		defer h.reg.set(func(f *fakeRegistry) { f.verifyErr = nil })
		c, ctx := h.configClient(&cert)
		wantEach(t, each(ctx, c, testScope), codes.Unauthenticated)
	})
	t.Run("a registry that cannot answer", func(t *testing.T) {
		h.reg.set(func(f *fakeRegistry) { f.verifyErr = errors.New("database away") })
		defer h.reg.set(func(f *fakeRegistry) { f.verifyErr = nil })
		c, ctx := h.configClient(&cert)
		wantEach(t, each(ctx, c, testScope), codes.Unavailable)
	})
	t.Run("a scope that is not the certificate's", func(t *testing.T) {
		// These three rounds have a call window of their own.
		other := h.ca.client(t)
		c, ctx := h.configClient(&other)
		for name, scope := range map[string]*workerv1.Scope{
			"none":           nil,
			"another tenant": {TenantId: tenant.FormatID(testOwner), WorkerId: testScope.WorkerId},
			"another worker": {TenantId: testScope.TenantId, WorkerId: tenant.FormatID(testOwner)},
		} {
			for op, code := range each(ctx, c, scope) {
				if code != codes.PermissionDenied {
					t.Errorf("%s, %s: %v", name, op, code)
				}
			}
		}
	})
	if calls := store.called(); len(calls) != 0 {
		t.Fatalf("the store was asked for a caller that was refused: %v", calls)
	}

	c, ctx := h.configClient(&cert)
	before, _, _, _ := h.reg.snapshot()
	wantEach(t, each(ctx, c, testScope), codes.OK)
	if after, _, _, _ := h.reg.snapshot(); after != before+operations {
		t.Fatalf("the registry was asked %d times for %d calls", after-before, operations)
	}
	want := configrepo.WorkerPeer{TenantID: testTenant, WorkerID: testWorker, OwnerUserID: testOwner, Fingerprint: sha256.Sum256(cert.Leaf.Raw)}
	store.set(func(f *fakeConfigStore) {
		if len(f.peers) != operations {
			t.Fatalf("the store was asked %d times", len(f.peers))
		}
		for i, p := range f.peers {
			if p != want {
				t.Errorf("%s was asked as %+v", f.calls[i], p)
			}
		}
	})
}

func TestListConfig(t *testing.T) {
	bothTransports(t, listConfig)
}

func listConfig(t *testing.T, wss bool) {
	store := &fakeConfigStore{}
	h := startConfig(t, nil, time.Nanosecond, store)
	h.wss = wss
	cert := h.ca.client(t)
	c, ctx := h.configClient(&cert)
	res, err := c.ListConfig(ctx, &workerv1.ListConfigRequest{Scope: testScope})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.GetScopes()) != 3 || len(res.GetSigningKeys()) != 2 {
		t.Fatalf("answer = %v", res)
	}
	mine, ours, empty := res.GetScopes()[0], res.GetScopes()[1], res.GetScopes()[2]
	head := mine.GetHead()
	if mine.GetScopeId() != tenant.FormatID(testConfigScope) || mine.GetKind() != "user" ||
		head.GetRevisionId() != tenant.FormatID(testRevision) || head.GetSeq() != 2 || head.GetParentId() != tenant.FormatID(testParent) ||
		head.GetGitCommit() != testCommit || head.GetManifestHash() != strings.Repeat("cd", 32) || head.GetPolicyVersion() != "1" ||
		head.GetKeyId() != "sha256:"+strings.Repeat("ef", 32) || !bytes.Equal(head.GetSignature(), bytes.Repeat([]byte{7}, 64)) {
		t.Fatalf("the caller's scope = %v", mine)
	}
	// The first revision of a scope has no parent, and a scope with no
	// revision has no head.
	if ours.GetKind() != "tenant" || ours.GetHead().GetSeq() != 1 || ours.GetHead().GetParentId() != "" || empty.GetHead() != nil {
		t.Fatalf("the shared scopes = %v, %v", ours, empty)
	}
	// Keys come in a fixed order.
	if a, b := res.GetSigningKeys()[0], res.GetSigningKeys()[1]; a.GetKeyId() >= b.GetKeyId() || len(a.GetPublicKey()) != ed25519.PublicKeySize {
		t.Fatalf("keys = %v", res.GetSigningKeys())
	}
}

func TestFetchConfig(t *testing.T) {
	bothTransports(t, fetchConfig)
}

func fetchConfig(t *testing.T, wss bool) {
	pack := make([]byte, 2*packChunkBytes+17)
	for i := range pack {
		pack[i] = byte(i * 31)
	}
	store := &fakeConfigStore{pack: pack}
	h := startConfig(t, nil, time.Nanosecond, store)
	h.wss = wss
	cert := h.ca.client(t)
	c, ctx := h.configClient(&cert)
	req := &workerv1.FetchConfigRequest{Scope: testScope, ScopeId: tenant.FormatID(testConfigScope), GitCommit: testCommit}
	got, pieces, err := fetch(ctx, c, req)
	if err != nil || !bytes.Equal(got, pack) || pieces != 3 {
		t.Fatalf("fetched %d bytes in %d pieces: %v", len(got), pieces, err)
	}
	store.set(func(f *fakeConfigStore) {
		if f.scopeID != testConfigScope || f.commit != testCommit {
			t.Fatalf("the store was asked for %v %s", f.scopeID, f.commit)
		}
	})

	// What is no scope id or no commit id never reaches the store.
	before := len(store.called())
	for name, bad := range map[string]*workerv1.FetchConfigRequest{
		"no scope":              {Scope: testScope, GitCommit: testCommit},
		"a scope that is no id": {Scope: testScope, ScopeId: "../" + tenant.FormatID(testConfigScope)[3:], GitCommit: testCommit},
		"an id in capitals":     {Scope: testScope, ScopeId: strings.ToUpper(tenant.FormatID(testConfigScope)), GitCommit: testCommit},
		"a ref":                 {Scope: testScope, ScopeId: tenant.FormatID(testConfigScope), GitCommit: "refs/heads/main"},
		"an option":             {Scope: testScope, ScopeId: tenant.FormatID(testConfigScope), GitCommit: "--all" + strings.Repeat("a", 35)},
		"a short id":            {Scope: testScope, ScopeId: tenant.FormatID(testConfigScope), GitCommit: testCommit[:39]},
		"a commit in capitals":  {Scope: testScope, ScopeId: tenant.FormatID(testConfigScope), GitCommit: strings.ToUpper(testCommit)},
	} {
		if _, _, err := fetch(ctx, c, bad); status.Code(err) != codes.InvalidArgument {
			t.Errorf("%s: %v", name, err)
		}
	}
	if len(store.called()) != before {
		t.Fatal("the store was asked for a request that was malformed")
	}
}

func TestReportConfig(t *testing.T) {
	bothTransports(t, reportConfig)
}

func reportConfig(t *testing.T, wss bool) {
	store := &fakeConfigStore{}
	h := startConfig(t, nil, time.Nanosecond, store)
	h.wss = wss
	cert := h.ca.client(t)
	c, ctx := h.configClient(&cert)
	_, err := c.ReportConfig(ctx, &workerv1.ReportConfigRequest{
		Scope: testScope, ScopeId: tenant.FormatID(testConfigScope), AppliedRevisionId: tenant.FormatID(testParent),
		Status: "failed", FailedRevisionId: tenant.FormatID(testRevision), ReasonCode: "signature.invalid", DriftCount: 4,
		PendingCount: 3, ConflictCount: 2, UnsyncedCount: 1,
		Conflicts: []*workerv1.ConfigConflict{
			{Path: "a.md", BaseSha256: strings.Repeat("1", 64), MineSha256: strings.Repeat("2", 64), TheirsSha256: strings.Repeat("3", 64)},
			{Path: "b.md", MineSha256: strings.Repeat("2", 64)},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	// The Worker the state is of is the certificate's: the request has no
	// field to name another.
	want := configrepo.WorkerState{
		WorkerID: testWorker, ScopeID: testConfigScope, AppliedRevisionID: testParent, Status: "failed",
		FailedRevisionID: testRevision, ReasonCode: "signature.invalid", DriftCount: 4,
		PendingCount: 3, ConflictCount: 2, UnsyncedCount: 1,
		Conflicts: []configrepo.Conflict{
			{Path: "a.md", Base: strings.Repeat("1", 64), Mine: strings.Repeat("2", 64), Theirs: strings.Repeat("3", 64)},
			{Path: "b.md", Mine: strings.Repeat("2", 64)},
		},
	}
	store.set(func(f *fakeConfigStore) {
		if !reflect.DeepEqual(f.state, want) {
			t.Fatalf("recorded %+v", f.state)
		}
	})
	before := len(store.called())
	for name, bad := range map[string]*workerv1.ReportConfigRequest{
		"no scope":                    {Scope: testScope, Status: "applied"},
		"a revision that is no id":    {Scope: testScope, ScopeId: tenant.FormatID(testConfigScope), Status: "applied", AppliedRevisionId: "head"},
		"a failed one that is no id":  {Scope: testScope, ScopeId: tenant.FormatID(testConfigScope), Status: "failed", FailedRevisionId: "x", ReasonCode: "a.b"},
		"more files than a scope has": {Scope: testScope, ScopeId: tenant.FormatID(testConfigScope), Status: "applied", DriftCount: configrepo.MaxDrift + 1},
		"more waiting than that":      {Scope: testScope, ScopeId: tenant.FormatID(testConfigScope), Status: "applied", PendingCount: configrepo.MaxDrift + 1},
		"more in conflict than that":  {Scope: testScope, ScopeId: tenant.FormatID(testConfigScope), Status: "applied", ConflictCount: configrepo.MaxDrift + 1},
		"more not sent than that":     {Scope: testScope, ScopeId: tenant.FormatID(testConfigScope), Status: "applied", UnsyncedCount: configrepo.MaxDrift + 1},
		"more conflicts than are listed": {Scope: testScope, ScopeId: tenant.FormatID(testConfigScope), Status: "applied", ConflictCount: configrepo.MaxConflicts + 1,
			Conflicts: make([]*workerv1.ConfigConflict, configrepo.MaxConflicts+1)},
	} {
		if _, err := c.ReportConfig(ctx, bad); status.Code(err) != codes.InvalidArgument {
			t.Errorf("%s: %v", name, err)
		}
	}
	if len(store.called()) != before {
		t.Fatal("the store was asked for a report that was malformed")
	}
}

// A publication is a start and then the bundle, in pieces; the store gets
// the bundle whole, for the scope and on the revision the start named,
// as the Worker of the certificate.
func TestPublishConfig(t *testing.T) {
	bothTransports(t, publishConfig)
}

func publishConfig(t *testing.T, wss bool) {
	store := &fakeConfigStore{}
	h := startConfig(t, nil, time.Nanosecond, store)
	h.wss = wss
	cert := h.ca.client(t)
	c, ctx := h.configClient(&cert)
	rev := configrepo.Revision{
		ID: testRevision, Seq: 7, ParentID: testParent, GitCommit: testCommit, ManifestHash: strings.Repeat("cd", 32),
		PolicyVersion: "1", KeyID: "k1", Signature: []byte("signature"),
	}
	var got []byte
	var scopeID, parent tenant.ID
	answer := func(err error) {
		store.set(func(f *fakeConfigStore) {
			f.publish = func(s, p tenant.ID, bundle io.Reader) (configrepo.Revision, error) {
				scopeID, parent = s, p
				var readErr error
				if got, readErr = io.ReadAll(bundle); readErr != nil {
					return configrepo.Revision{}, readErr
				}
				return rev, err
			}
		})
	}

	answer(nil)
	large := bytes.Repeat([]byte{7}, 48<<10)
	res, err := publish(ctx, c, startOf(testScope), []byte("BUN"), nil, []byte("DLE"), large, large)
	if err != nil {
		t.Fatal(err)
	}
	if want := append(append([]byte("BUNDLE"), large...), large...); !bytes.Equal(got, want) || scopeID != testConfigScope || parent != testParent {
		t.Fatalf("the store got %d bytes for %s on %s", len(got), tenant.FormatID(scopeID), tenant.FormatID(parent))
	}
	if r := res.GetRevision(); r.GetRevisionId() != tenant.FormatID(testRevision) || r.GetSeq() != 7 || r.GetParentId() != tenant.FormatID(testParent) ||
		r.GetGitCommit() != testCommit || r.GetManifestHash() != rev.ManifestHash || r.GetPolicyVersion() != "1" || r.GetKeyId() != "k1" ||
		string(r.GetSignature()) != "signature" {
		t.Fatalf("the answer: %+v", res)
	}
	// A scope without a revision: no parent is named, and none is shown.
	first := startOf(testScope)
	first.ExpectedParentId = ""
	rev.ParentID = tenant.ID{}
	if res, err := publish(ctx, c, first, []byte("B")); err != nil || parent != (tenant.ID{}) || res.GetRevision().GetParentId() != "" {
		t.Fatalf("on no revision: %+v, %v", res, err)
	}

	answer(configrepo.ErrParentMismatch)
	if res, err := publish(ctx, c, startOf(testScope), []byte("B")); err != nil || res.GetParentMismatch() == nil {
		t.Fatalf("on another head: %+v, %v", res, err)
	}
	answer(&configrepo.RejectedError{Violations: []configrepo.Violation{
		{Rule: "secret.generic", Path: "leak.md", Line: 3}, {Rule: "tree.too_many_files"},
	}})
	res, err = publish(ctx, c, startOf(testScope), []byte("B"))
	if v := res.GetRejected().GetViolations(); err != nil || len(v) != 2 || v[0].GetRule() != "secret.generic" || v[0].GetPath() != "leak.md" ||
		v[0].GetLine() != 3 || v[1].GetRule() != "tree.too_many_files" || v[1].GetPath() != "" {
		t.Fatalf("refused: %+v, %v", res, err)
	}

	// Of a scan that did not come to the end of every file the log has the
	// numbers; the Worker is told what it is told of any failure.
	for _, tt := range []struct {
		err  error
		line string
	}{
		{&configrepo.NotScannedError{Missed: 2, Files: 9, First: 4}, `"errorClass":"scan.failed","notScanned":2,"files":9,"firstNotScanned":4}`},
		{&configrepo.NotScannedError{Files: 9, Commit: true}, `"errorClass":"scan.failed","commitNotScanned":true}`},
		{telemetry.WithCode(configrepo.ErrScanner, telemetry.CodeScanTimeout), `"errorClass":"scan.timeout"}`},
	} {
		answer(tt.err)
		if _, err := publish(ctx, c, startOf(testScope)); status.Code(err) != codes.Unavailable {
			t.Errorf("%v: %v", tt.err, err)
		}
		if !strings.Contains(h.logs.String(), tt.line) {
			t.Errorf("the log lacks %s:\n%s", tt.line, h.logs.String())
		}
	}

	// A piece is a message of a Worker, and no larger than any other.
	if _, err := publish(ctx, c, startOf(testScope), bytes.Repeat([]byte{7}, maxMessageBytes)); status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("a piece larger than a message may be: %v", err)
	}

	// What is no publication does not reach the store.
	before := len(store.called())
	bad := func(name string, want codes.Code, start *workerv1.PublishConfigStart, pieces ...[]byte) {
		t.Helper()
		if _, err := publish(ctx, c, start, pieces...); status.Code(err) != want {
			t.Errorf("%s: %v, want %v", name, err, want)
		}
	}
	bad("no start", codes.InvalidArgument, nil, []byte("B"))
	bad("nothing at all", codes.InvalidArgument, nil)
	noScope, noParent := startOf(testScope), startOf(testScope)
	noScope.ScopeId, noParent.ExpectedParentId = "", "head"
	bad("no scope id", codes.InvalidArgument, noScope, []byte("B"))
	bad("a parent that is no id", codes.InvalidArgument, noParent, []byte("B"))
	stream, err := c.PublishConfig(ctx)
	if err != nil {
		t.Fatal(err)
	}
	both := &workerv1.PublishConfigRequest{Start: startOf(testScope), Bundle: []byte("B")}
	if err := stream.Send(both); err != nil {
		t.Fatal(err)
	}
	if _, err := stream.CloseAndRecv(); status.Code(err) != codes.InvalidArgument {
		t.Errorf("a start that carries a piece: %v", err)
	}
	if len(store.called()) != before {
		t.Fatal("the store was asked for a publication that was malformed")
	}
	// A second start in the middle ends it: the store is told the bundle
	// did not arrive, and makes nothing of it.
	answer(nil)
	stream, err = c.PublishConfig(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []*workerv1.PublishConfigRequest{{Start: startOf(testScope)}, {Bundle: []byte("B")}, {Start: startOf(testScope)}} {
		_ = stream.Send(m)
	}
	if _, err := stream.CloseAndRecv(); err == nil {
		t.Error("a publication with two starts was answered")
	}
}

// One publication at a time for a certificate: a bundle is kept on disk
// while it is received and checked.
func TestOnePublicationAtATime(t *testing.T) {
	store := &fakeConfigStore{}
	h := startConfig(t, nil, time.Nanosecond, store)
	cert, other := h.ca.client(t), h.ca.client(t)
	entered, release := make(chan struct{}, 2), make(chan struct{})
	store.set(func(f *fakeConfigStore) {
		f.publish = func(_, _ tenant.ID, bundle io.Reader) (configrepo.Revision, error) {
			entered <- struct{}{}
			<-release
			_, err := io.Copy(io.Discard, bundle)
			return configrepo.Revision{ID: testRevision, Seq: 1, GitCommit: testCommit}, err
		}
	})
	c, ctx := h.configClient(&cert)
	done := make(chan error, 2)
	go func() {
		_, err := publish(ctx, c, startOf(testScope), []byte("B"))
		done <- err
	}()
	<-entered
	again, ctx2 := h.configClient(&cert)
	if _, err := publish(ctx2, again, startOf(testScope), []byte("B")); status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("a second publication of the same certificate: %v", err)
	}
	// Another Worker is not held back by it.
	oc, octx := h.configClient(&other)
	go func() {
		_, err := publish(octx, oc, startOf(testScope), []byte("B"))
		done <- err
	}()
	<-entered
	close(release)
	for range 2 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	// And the first one's turn is given back.
	if _, err := publish(ctx, c, startOf(testScope), []byte("B")); err != nil {
		t.Fatalf("after the first ended: %v", err)
	}
}

// The history of a scope, as the store lists it for the Worker's owner: a
// page of the newest, what each restores, and where the rest begins.
func TestListConfigRevisions(t *testing.T) {
	bothTransports(t, listConfigRevisions)
}

func listConfigRevisions(t *testing.T, wss bool) {
	store := &fakeConfigStore{}
	h := startConfig(t, nil, time.Nanosecond, store)
	h.wss = wss
	cert := h.ca.client(t)
	c, ctx := h.configClient(&cert)
	at := time.Date(2026, 12, 20, 9, 0, 0, 123e6, time.FixedZone("KST", 9*3600))
	store.set(func(f *fakeConfigStore) {
		f.history = []configrepo.Revision{
			{ID: testRevision, Seq: 3, ParentID: testParent, GitCommit: testCommit, ManifestHash: strings.Repeat("cd", 32), PolicyVersion: "1",
				KeyID: "k1", Signature: []byte("signature"), CreatedAt: at, RestoresSeq: 1},
			{ID: testParent, Seq: 2, GitCommit: strings.Repeat("ef", 20), CreatedAt: at.Add(-time.Hour)},
		}
		f.next = tenant.ID{0x77}
	})
	req := &workerv1.ListConfigRevisionsRequest{Scope: testScope, ScopeId: tenant.FormatID(testConfigScope)}
	res, err := c.ListConfigRevisions(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.GetEntries()) != 2 || res.GetNextAfterId() != tenant.FormatID(tenant.ID{0x77}) {
		t.Fatalf("answer = %v", res)
	}
	newest, older := res.GetEntries()[0], res.GetEntries()[1]
	if r := newest.GetRevision(); r.GetRevisionId() != tenant.FormatID(testRevision) || r.GetSeq() != 3 || r.GetParentId() != tenant.FormatID(testParent) ||
		r.GetGitCommit() != testCommit || r.GetManifestHash() != strings.Repeat("cd", 32) || r.GetKeyId() != "k1" || string(r.GetSignature()) != "signature" ||
		newest.GetRestoresSeq() != 1 || newest.GetCreatedAtUnixMs() != at.UnixMilli() {
		t.Fatalf("the newest = %v", newest)
	}
	if older.GetRevision().GetSeq() != 2 || older.GetRestoresSeq() != 0 || older.GetRevision().GetParentId() != "" ||
		older.GetCreatedAtUnixMs() != at.Add(-time.Hour).UnixMilli() {
		t.Fatalf("the older = %v", older)
	}
	// Asked of the store for the scope named, from the start, a page of the usual size.
	store.set(func(f *fakeConfigStore) {
		if f.scopeID != testConfigScope || f.after != (tenant.ID{}) || f.limit != historyPage {
			t.Fatalf("the store was asked for %s after %s, %d", tenant.FormatID(f.scopeID), tenant.FormatID(f.after), f.limit)
		}
		f.next = tenant.ID{}
	})
	// The rest: after what the answer named, as many as asked.
	req.AfterId, req.Limit = res.GetNextAfterId(), historyPageMost
	res, err = c.ListConfigRevisions(ctx, req)
	if err != nil || res.GetNextAfterId() != "" {
		t.Fatalf("the last page: %v, %v", res, err)
	}
	store.set(func(f *fakeConfigStore) {
		if f.after != (tenant.ID{0x77}) || f.limit != historyPageMost {
			t.Fatalf("the store was asked after %s, %d", tenant.FormatID(f.after), f.limit)
		}
	})

	before := len(store.called())
	for name, change := range map[string]func(*workerv1.ListConfigRevisionsRequest){
		"no scope id":            func(r *workerv1.ListConfigRevisionsRequest) { r.ScopeId = "" },
		"a scope id that is not": func(r *workerv1.ListConfigRevisionsRequest) { r.ScopeId = "personal" },
		"a cursor that is not":   func(r *workerv1.ListConfigRevisionsRequest) { r.AfterId = "2" },
		"more than a page":       func(r *workerv1.ListConfigRevisionsRequest) { r.Limit = historyPageMost + 1 },
		"far more than a page":   func(r *workerv1.ListConfigRevisionsRequest) { r.Limit = 1 << 31 },
	} {
		bad := &workerv1.ListConfigRevisionsRequest{Scope: testScope, ScopeId: tenant.FormatID(testConfigScope)}
		change(bad)
		if _, err := c.ListConfigRevisions(ctx, bad); status.Code(err) != codes.InvalidArgument {
			t.Errorf("%s: %v", name, err)
		}
	}
	if len(store.called()) != before {
		t.Fatal("the store was asked for a history that was asked for wrongly")
	}
}

// A rollback is a number: the store is asked, as the Worker of the
// certificate, for the scope and on the revision the request named.
func TestRollbackConfig(t *testing.T) {
	bothTransports(t, rollbackConfig)
}

func rollbackConfig(t *testing.T, wss bool) {
	store := &fakeConfigStore{}
	h := startConfig(t, nil, time.Nanosecond, store)
	h.wss = wss
	cert := h.ca.client(t)
	c, ctx := h.configClient(&cert)
	rev := configrepo.Revision{
		ID: testRevision, Seq: 7, ParentID: testParent, GitCommit: testCommit, ManifestHash: strings.Repeat("cd", 32),
		PolicyVersion: "1", KeyID: "k1", Signature: []byte("signature"), RestoresSeq: 4,
	}
	var scopeID, parent tenant.ID
	var seq int64
	answer := func(err error) {
		store.set(func(f *fakeConfigStore) {
			f.rollback = func(s, p tenant.ID, n int64) (configrepo.Revision, error) {
				scopeID, parent, seq = s, p, n
				if err != nil {
					return configrepo.Revision{}, err
				}
				return rev, nil
			}
		})
	}

	answer(nil)
	req := rollbackOf(testScope)
	req.TargetSeq = 4
	res, err := c.RollbackConfig(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if scopeID != testConfigScope || parent != testParent || seq != 4 {
		t.Fatalf("the store was asked for %s on %s, revision %d", tenant.FormatID(scopeID), tenant.FormatID(parent), seq)
	}
	if r := res.GetRevision(); r.GetRevisionId() != tenant.FormatID(testRevision) || r.GetSeq() != 7 || r.GetParentId() != tenant.FormatID(testParent) ||
		r.GetGitCommit() != testCommit || r.GetManifestHash() != rev.ManifestHash || r.GetPolicyVersion() != "1" || r.GetKeyId() != "k1" ||
		string(r.GetSignature()) != "signature" {
		t.Fatalf("the answer: %+v", res)
	}
	want := configrepo.WorkerPeer{TenantID: testTenant, WorkerID: testWorker, OwnerUserID: testOwner, Fingerprint: sha256.Sum256(cert.Leaf.Raw)}
	store.set(func(f *fakeConfigStore) {
		if len(f.peers) != 1 || f.peers[0] != want {
			t.Fatalf("the store was asked as %+v", f.peers)
		}
	})

	// What the store says of a rollback that makes nothing is an answer,
	// each its own.
	answer(configrepo.ErrParentMismatch)
	if res, err := c.RollbackConfig(ctx, rollbackOf(testScope)); err != nil || res.GetParentMismatch() == nil || res.GetRevision() != nil {
		t.Fatalf("on another head: %+v, %v", res, err)
	}
	answer(configrepo.ErrNothingToRestore)
	if res, err := c.RollbackConfig(ctx, rollbackOf(testScope)); err != nil || res.GetNothingToRestore() == nil || res.GetRevision() != nil {
		t.Fatalf("to what the head holds: %+v, %v", res, err)
	}
	answer(&configrepo.RejectedError{Violations: []configrepo.Violation{
		{Rule: "secret.generic", Path: "leak.md", Line: 3}, {Rule: "tree.too_many_files"},
	}})
	res, err = c.RollbackConfig(ctx, rollbackOf(testScope))
	if v := res.GetRejected().GetViolations(); err != nil || len(v) != 2 || v[0].GetRule() != "secret.generic" || v[0].GetPath() != "leak.md" ||
		v[0].GetLine() != 3 || v[1].GetRule() != "tree.too_many_files" || v[1].GetPath() != "" {
		t.Fatalf("refused: %+v, %v", res, err)
	}
	// A revision the scope does not have, and a scope that is not the owner's own.
	answer(configrepo.ErrUnknownRevision)
	if _, err := c.RollbackConfig(ctx, rollbackOf(testScope)); status.Code(err) != codes.NotFound {
		t.Fatalf("a revision nobody has: %v", err)
	}
	answer(authz.ErrForbidden)
	if _, err := c.RollbackConfig(ctx, rollbackOf(testScope)); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("the shared scope: %v", err)
	}

	// What is no rollback does not reach the store.
	before := len(store.called())
	for name, change := range map[string]func(*workerv1.RollbackConfigRequest){
		"no scope id":              func(r *workerv1.RollbackConfigRequest) { r.ScopeId = "" },
		"a scope id that is not":   func(r *workerv1.RollbackConfigRequest) { r.ScopeId = "personal" },
		"no head":                  func(r *workerv1.RollbackConfigRequest) { r.ExpectedParentId = "" },
		"a head that is no id":     func(r *workerv1.RollbackConfigRequest) { r.ExpectedParentId = "head" },
		"no revision":              func(r *workerv1.RollbackConfigRequest) { r.TargetSeq = 0 },
		"a revision below the one": func(r *workerv1.RollbackConfigRequest) { r.TargetSeq = -1 },
	} {
		bad := rollbackOf(testScope)
		change(bad)
		if _, err := c.RollbackConfig(ctx, bad); status.Code(err) != codes.InvalidArgument {
			t.Errorf("%s: %v", name, err)
		}
	}
	if len(store.called()) != before {
		t.Fatal("the store was asked for a rollback that was malformed")
	}
}

// One publication or rollback at a time for a certificate: each has the
// Control Plane check a commit.
func TestOneRollbackAtATime(t *testing.T) {
	store := &fakeConfigStore{}
	h := startConfig(t, nil, time.Nanosecond, store)
	cert, other := h.ca.client(t), h.ca.client(t)
	entered, release := make(chan struct{}, 2), make(chan struct{})
	store.set(func(f *fakeConfigStore) {
		f.rollback = func(_, _ tenant.ID, _ int64) (configrepo.Revision, error) {
			entered <- struct{}{}
			<-release
			return configrepo.Revision{ID: testRevision, Seq: 3, GitCommit: testCommit}, nil
		}
	})
	c, ctx := h.configClient(&cert)
	done := make(chan error, 2)
	go func() {
		_, err := c.RollbackConfig(ctx, rollbackOf(testScope))
		done <- err
	}()
	<-entered
	again, ctx2 := h.configClient(&cert)
	if _, err := again.RollbackConfig(ctx2, rollbackOf(testScope)); status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("a second rollback of the same certificate: %v", err)
	}
	// A publication of the same certificate waits for it too.
	if _, err := publish(ctx2, again, startOf(testScope), []byte("B")); status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("a publication while a rollback is made: %v", err)
	}
	// Reading is not held back, nor is another Worker.
	if _, err := again.ListConfigRevisions(ctx2, &workerv1.ListConfigRevisionsRequest{Scope: testScope, ScopeId: tenant.FormatID(testConfigScope)}); err != nil {
		t.Fatalf("the history while a rollback is made: %v", err)
	}
	oc, octx := h.configClient(&other)
	go func() {
		_, err := oc.RollbackConfig(octx, rollbackOf(testScope))
		done <- err
	}()
	<-entered
	close(release)
	for range 2 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	// And the turn is given back: to a rollback, and to a publication.
	if _, err := c.RollbackConfig(ctx, rollbackOf(testScope)); err != nil {
		t.Fatalf("after the first ended: %v", err)
	}
	if _, err := publish(ctx, c, startOf(testScope), []byte("B")); err != nil {
		t.Fatalf("a publication after the rollback ended: %v", err)
	}
}

// What the store refuses is told to the Worker as a status and nothing
// more: no path, no SQL, no text of the error.
func TestConfigErrors(t *testing.T) {
	store := &fakeConfigStore{pack: []byte("PACK")}
	h := startConfig(t, nil, time.Nanosecond, store)
	const inside = "pq: relation config_revisions at /srv/aeos/config"
	for name, tt := range map[string]struct {
		failure error
		want    codes.Code
	}{
		"no such scope":    {tenant.ErrNotFound, codes.NotFound},
		"no such commit":   {configrepo.ErrUnknownCommit, codes.NotFound},
		"no such revision": {configrepo.ErrUnknownRevision, codes.NotFound},
		"not allowed":      {authz.ErrForbidden, codes.PermissionDenied},
		"bad input":        {&tenant.InputError{Field: "reasonCode", Reason: "is not a code"}, codes.InvalidArgument},
		"too large":        {configrepo.ErrTooLarge, codes.InvalidArgument},
		"cut short":        {configrepo.ErrIncomplete, codes.Aborted},
		"too many at once": {configrepo.ErrBusy, codes.ResourceExhausted},
		"anything else":    {errors.New(inside), codes.Unavailable},
	} {
		t.Run(name, func(t *testing.T) {
			store.set(func(f *fakeConfigStore) { f.failure = tt.failure })
			// A certificate for each: one may ask only so often.
			cert := h.ca.client(t)
			c, ctx := h.configClient(&cert)
			_, list := c.ListConfig(ctx, &workerv1.ListConfigRequest{Scope: testScope})
			_, _, fetched := fetch(ctx, c, &workerv1.FetchConfigRequest{Scope: testScope, ScopeId: tenant.FormatID(testConfigScope), GitCommit: testCommit})
			_, report := c.ReportConfig(ctx, &workerv1.ReportConfigRequest{Scope: testScope, ScopeId: tenant.FormatID(testConfigScope), Status: "applied"})
			_, published := publish(ctx, c, startOf(testScope), []byte("BUNDLE"))
			_, history := c.ListConfigRevisions(ctx, &workerv1.ListConfigRevisionsRequest{Scope: testScope, ScopeId: tenant.FormatID(testConfigScope)})
			_, rolledBack := c.RollbackConfig(ctx, rollbackOf(testScope))
			for op, err := range map[string]error{
				"ListConfig": list, "FetchConfig": fetched, "ReportConfig": report, "PublishConfig": published,
				"ListConfigRevisions": history, "RollbackConfig": rolledBack,
			} {
				if status.Code(err) != tt.want {
					t.Errorf("%s: %v, want %v", op, err, tt.want)
				}
				if strings.Contains(err.Error(), "pq:") || strings.Contains(err.Error(), "/srv/") {
					t.Errorf("%s: the status carries the error of the store: %v", op, err)
				}
			}
		})
	}
	if strings.Contains(h.logs.String(), inside) || !strings.Contains(h.logs.String(), `"errorClass":"internal"`) {
		t.Fatal("expected only the class of the store error")
	}

	// A cause the store names reaches the gateway's log as its code, with
	// who asked, so that the operator can tell it from any other 503
	// (docs/runbooks/RECOVERY.md).
	store.set(func(f *fakeConfigStore) {
		f.failure = telemetry.WithCode(errors.New("configrepo: the head "+inside+" is not in the repository"), telemetry.CodeHeadMissing)
	})
	cert := h.ca.client(t)
	c, ctx := h.configClient(&cert)
	if _, err := publish(ctx, c, startOf(testScope), []byte("BUNDLE")); status.Code(err) != codes.Unavailable || strings.Contains(err.Error(), "repository") {
		t.Fatalf("an upload on a head that is missing: %v", err)
	}
	// The scope too: the next step is in that scope's repository.
	logs := h.logs.String()
	line := `"msg":"publish a worker's configuration","tenantId":"` + tenant.FormatID(testTenant) + `","workerId":"` + tenant.FormatID(testWorker) +
		`","scopeId":"` + tenant.FormatID(testConfigScope) + `","errorClass":"store.head_missing"`
	if !strings.Contains(logs, line) || strings.Contains(logs, inside) || strings.Contains(logs, "is not in the repository") {
		t.Fatalf("the log of a missing head lacks %s:\n%s", line, logs)
	}

	// "Busy" is told to the Worker and is not a failure of the server: it
	// leaves no such line (docs/runbooks/RECOVERY.md, "올리기가 503이다").
	store.set(func(f *fakeConfigStore) { f.failure = configrepo.ErrBusy })
	cert = h.ca.client(t)
	c, ctx = h.configClient(&cert)
	if _, err := publish(ctx, c, startOf(testScope), []byte("BUNDLE")); status.Code(err) != codes.ResourceExhausted || h.logs.String() != logs {
		t.Fatalf("an upload that was told to wait: %v\n%s", err, strings.TrimPrefix(h.logs.String(), logs))
	}
}

// git index-pack says something nobody here knows. The Worker is told what it
// is told of any fault, and tries again; the log names the cause by its class,
// and nothing of what git said.
func TestAnUnknownSentenceOfGitIsLoggedByItsClass(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	const said = "fatal: a sentence of another git about /srv/aeos/notes.md"
	dir, repo := t.TempDir(), t.TempDir()
	for _, args := range [][]string{
		{"init", "--quiet", "-b", "main"},
		{"-c", "user.name=a", "-c", "user.email=a@example.invalid", "commit", "--quiet", "--allow-empty", "-m", "settings"},
		{"bundle", "create", "--quiet", "b.bundle", "main"},
	} {
		cmd := exec.Command(git, args...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v %s", args[0], err, out)
		}
	}
	bundle, err := os.ReadFile(filepath.Join(repo, "b.bundle"))
	if err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\nfor a in \"$@\"; do [ \"$a\" = index-pack ] && { cat >/dev/null; echo '" + said + "' >&2; exit 128; }; done\nexec '" + git + "' \"$@\"\n"
	testprogram.Write(t, filepath.Join(dir, "git"), script)
	if err := exec.Command(filepath.Join(dir, "git"), "version").Run(); err != nil {
		t.Skip("this system runs no script")
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	real, err := configrepo.Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store := &fakeConfigStore{publish: func(scopeID, _ tenant.ID, bundle io.Reader) (configrepo.Revision, error) {
		_, err := real.Receive(context.Background(), configrepo.RepoKey{TenantID: testTenant, ScopeID: scopeID}, "", bundle)
		return configrepo.Revision{}, err
	}}
	h := startConfig(t, nil, time.Nanosecond, store)
	cert := h.ca.client(t)
	c, ctx := h.configClient(&cert)
	if res, err := publish(ctx, c, startOf(testScope), bundle); status.Code(err) != codes.Unavailable || strings.Contains(err.Error(), "sentence") {
		t.Errorf("the Worker is told %v, %v", res, err)
	}
	if logs := h.logs.String(); !strings.Contains(logs, `"scopeId":"`+tenant.FormatID(testConfigScope)+`","errorClass":"git.failed"`) ||
		strings.Contains(logs, "sentence") || strings.Contains(logs, "/srv/") || strings.Contains(logs, "index-pack") {
		t.Errorf("the log:\n%s", logs)
	}
}

// One certificate may ask only so often; another is not held back by it.
func TestConfigCallsAreLimited(t *testing.T) {
	store := &fakeConfigStore{}
	h := startConfig(t, nil, time.Nanosecond, store)
	cert, other := h.ca.client(t), h.ca.client(t)
	c, ctx := h.configClient(&cert)
	for i := 0; i < configCalls; i++ {
		if _, err := c.ListConfig(ctx, &workerv1.ListConfigRequest{Scope: testScope}); err != nil {
			t.Fatalf("call %d: %v", i+1, err)
		}
	}
	verified, _, _, _ := h.reg.snapshot()
	asked := len(store.called())
	wantEach(t, each(ctx, c, testScope), codes.ResourceExhausted)
	// A new connection with the same certificate is the same caller.
	h.wss = true
	again, ctx2 := h.configClient(&cert)
	wantEach(t, each(ctx2, again, testScope), codes.ResourceExhausted)
	if after, _, _, _ := h.reg.snapshot(); after != verified || len(store.called()) != asked {
		t.Fatal("a call over the limit reached the registry or the store")
	}
	c2, ctx3 := h.configClient(&other)
	if _, err := c2.ListConfig(ctx3, &workerv1.ListConfigRequest{Scope: testScope}); err != nil {
		t.Fatalf("another certificate: %v", err)
	}
}

func TestConfigWindowPasses(t *testing.T) {
	c := &configServer{}
	now := time.Now()
	for i := 0; i < configCalls; i++ {
		if !c.allow("a", now) {
			t.Fatalf("call %d refused", i+1)
		}
	}
	if c.allow("a", now.Add(configWindow-time.Millisecond)) {
		t.Fatal("a call over the limit was let through inside the window")
	}
	if !c.allow("b", now) {
		t.Fatal("another certificate was refused")
	}
	if !c.allow("a", now.Add(configWindow)) {
		t.Fatal("a call was refused after the window passed")
	}
	// Callers whose window passed are forgotten once there are many. The
	// table is as large as the callers of one window are: certificates
	// the CA issued, since a call is counted only for one of those.
	for i := 0; i < 5000; i++ {
		c.allow(strings.Repeat("x", 3)+string(rune('a'+i%26))+string(rune('0'+i/26%10))+string(rune('A'+i/260)), now)
	}
	c.allow("late", now.Add(2*configWindow))
	if len(c.calls) != 1 {
		t.Fatalf("%d callers are remembered after their windows passed", len(c.calls))
	}
}

// A pack is held from when it is made until the Worker took it. A Worker
// that asks and does not read holds one pack, for a limited time; however
// many ask, only a few packs are held at once.
func TestFetchConfigHoldsFewPacksAndNotForLong(t *testing.T) {
	store := &fakeConfigStore{pack: bytes.Repeat([]byte{5}, 4<<20)}
	h := startConfig(t, nil, time.Nanosecond, store)
	h.gw.configTimeout.Store(int64(1500 * time.Millisecond))
	req := &workerv1.FetchConfigRequest{Scope: testScope, ScopeId: tenant.FormatID(testConfigScope), GitCommit: testCommit}
	packsMade := func() (n int) {
		for _, call := range store.called() {
			if call == "WorkerPack" {
				n++
			}
		}
		return n
	}

	// As many Workers as packs may be held ask, and read nothing.
	var idle []grpc.ServerStreamingClient[workerv1.FetchConfigResponse]
	var first workerv1.WorkerConfigClient
	var firstCtx context.Context
	for i := 0; i < packsInFlight; i++ {
		cert := h.ca.client(t)
		c, ctx := h.configClient(&cert)
		stream, err := c.FetchConfig(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		idle = append(idle, stream)
		if i == 0 {
			first, firstCtx = c, ctx
		}
	}
	deadline := time.Now().Add(5 * time.Second)
	for packsMade() < packsInFlight && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := packsMade(); got != packsInFlight {
		t.Fatalf("%d packs were made for %d Workers", got, packsInFlight)
	}
	started := time.Now()

	// The same Worker again: refused, and no pack is made for it.
	if _, _, err := fetch(firstCtx, first, req); status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("a second pack for one certificate: %v", err)
	}
	// One Worker more waits; no pack is made for it while it does.
	late := h.ca.client(t)
	lateClient, lateCtx := h.configClient(&late)
	type result struct {
		pack []byte
		err  error
	}
	done := make(chan result, 1)
	go func() {
		// It takes its pack slowly: the time it has for that is counted
		// from when it had room, not from when it asked.
		stream, err := lateClient.FetchConfig(lateCtx, req)
		if err != nil {
			done <- result{nil, err}
			return
		}
		var pack []byte
		for {
			piece, err := stream.Recv()
			if errors.Is(err, io.EOF) {
				done <- result{pack, nil}
				return
			}
			if err != nil {
				done <- result{nil, err}
				return
			}
			if len(pack) == 0 {
				time.Sleep(700 * time.Millisecond)
			}
			pack = append(pack, piece.GetPack()...)
		}
	}()
	time.Sleep(300 * time.Millisecond)
	if got := packsMade(); got != packsInFlight {
		t.Fatalf("%d packs are held, more than %d", got, packsInFlight)
	}
	// It is served when the time of the idle ones is up.
	select {
	case r := <-done:
		if r.err != nil || !bytes.Equal(r.pack, store.pack) {
			t.Fatalf("the Worker that waited: %d bytes, %v", len(r.pack), r.err)
		}
		if waited := time.Since(started); waited < time.Second {
			t.Fatalf("it was served after %v, while the others still held their packs", waited)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("the Worker that waited was never served")
	}
	// The idle ones were ended, each short of its pack.
	for i, stream := range idle {
		var got int
		var err error
		for err == nil {
			var piece *workerv1.FetchConfigResponse
			if piece, err = stream.Recv(); err == nil {
				got += len(piece.GetPack())
			}
		}
		if errors.Is(err, io.EOF) || got >= len(store.pack) {
			t.Errorf("idle Worker %d: %d bytes, %v", i, got, err)
		}
	}
	// And a Worker that was ended may ask again.
	if pack, _, err := fetch(firstCtx, first, req); err != nil || !bytes.Equal(pack, store.pack) {
		t.Fatalf("after its stream was ended: %d bytes, %v", len(pack), err)
	}
}

// A Control Plane without a configuration store has the service, and
// says of every call that it does nothing.
func TestConfigWithoutAStore(t *testing.T) {
	h := start(t, nil)
	cert := h.ca.client(t)
	c, ctx := h.configClient(&cert)
	wantEach(t, each(ctx, c, testScope), codes.Unimplemented)
	// Without a certificate too: what is not there is not there for anyone.
	anon, ctx2 := h.configClient(nil)
	wantEach(t, each(ctx2, anon, testScope), codes.Unimplemented)
}
