package gateway

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"io"
	"sort"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// Config is what the gateway needs from the configuration store.
// *configrepo.Service implements it.
type Config interface {
	WorkerScopes(ctx context.Context, p configrepo.WorkerPeer) ([]configrepo.Scope, error)
	WorkerAwait(ctx context.Context, p configrepo.WorkerPeer, seen map[tenant.ID]tenant.ID) (bool, error)
	SigningKeys() map[string]ed25519.PublicKey
	WorkerPack(ctx context.Context, p configrepo.WorkerPeer, scopeID tenant.ID, commit string) ([]byte, error)
	ReportWorker(ctx context.Context, p configrepo.WorkerPeer, st configrepo.WorkerState) error
	WorkerPublish(ctx context.Context, p configrepo.WorkerPeer, scopeID, expectedParent tenant.ID, bundle io.Reader) (configrepo.Revision, error)
	WorkerRevisions(ctx context.Context, p configrepo.WorkerPeer, scopeID, after tenant.ID, limit int) ([]configrepo.Revision, tenant.ID, error)
	WorkerRollback(ctx context.Context, p configrepo.WorkerPeer, scopeID, expectedParent tenant.ID, targetSeq int64) (configrepo.Revision, error)
}

const (
	// packChunkBytes is how much of a pack one message carries.
	packChunkBytes = 256 << 10
	// A Worker asks about its configuration every few seconds. One that
	// asks more often than configCalls times in configWindow is refused
	// before the registry is asked about it. Count even immediate
	// AwaitConfig answers. Five changes in ten seconds still fit with
	// a wait, list, two fetches and two reports each.
	configCalls  = 40
	configWindow = 10 * time.Second
	// A pack is held in memory from the moment it is made until the
	// Worker has taken the last of it. No more than packsInFlight are
	// held at once, one for a certificate, and none for longer than a
	// call may last: a Worker that asks and does not read costs the
	// gateway one pack for that long, and no more.
	packsInFlight = 4
	// configCallTimeout is how long one call of WorkerConfig may last;
	// a call for a pack, that long waiting for room and that long again
	// once it has it. The listener ends the call's stream when the time
	// is over (see Handler).
	configCallTimeout = 2 * time.Minute
	// historyPage is how many revisions a Worker is listed when it does
	// not say how many, and historyPageMost the most it may ask for.
	historyPage     = 20
	historyPageMost = 100
)

// configServer implements WorkerConfig (ADR-015). Every call is
// authenticated like a stream: the certificate of the connection, checked
// against the registry now. A Worker reads as its owner.
type configServer struct {
	workerv1.UnimplementedWorkerConfigServer
	gateway *Server
	config  Config

	mu    sync.Mutex
	calls map[string]*callWindow
	swept time.Time
	// fetching holds the certificates a pack is being served to, and
	// publishing those a bundle is being received from or a rollback is
	// being made for.
	fetching   map[string]bool
	publishing map[string]bool
	awaiting   map[string]bool
	// packs is the room for packs in flight; made at the first use.
	packs chan struct{}
}

type callWindow struct {
	start time.Time
	count int
}

// allow counts a call of the certificate named pin and reports whether it
// is within the limit.
func (c *configServer) allow(pin string, now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.calls == nil {
		c.calls = map[string]*callWindow{}
	}
	// Windows that passed are dropped, once in a window at most: when
	// every one is live there is nothing to drop and no use in looking.
	if len(c.calls) > 4096 && now.Sub(c.swept) >= configWindow {
		c.swept = now
		for k, w := range c.calls {
			if now.Sub(w.start) >= configWindow {
				delete(c.calls, k)
			}
		}
	}
	w := c.calls[pin]
	if w == nil || now.Sub(w.start) >= configWindow {
		c.calls[pin] = &callWindow{start: now, count: 1}
		return true
	}
	w.count++
	return w.count <= configCalls
}

// peer returns the Worker a call comes from, or the status to refuse it
// with.
func (c *configServer) peer(ctx context.Context, scope *workerv1.Scope) (configrepo.WorkerPeer, error) {
	if c.config == nil {
		return configrepo.WorkerPeer{}, status.Error(codes.Unimplemented, "this Control Plane has no configuration store")
	}
	cert := peerCertificate(ctx)
	if cert == nil {
		return configrepo.WorkerPeer{}, status.Error(codes.Unauthenticated, "a client certificate is required")
	}
	if !c.allow(Pin(cert), time.Now()) {
		return configrepo.WorkerPeer{}, status.Error(codes.ResourceExhausted, "configuration is asked for too often")
	}
	worker, err := c.gateway.verify(ctx, cert)
	if err != nil {
		return configrepo.WorkerPeer{}, err
	}
	if !scopeMatches(scope, worker) {
		return configrepo.WorkerPeer{}, status.Error(codes.PermissionDenied, "the scope does not match the certificate")
	}
	return workerPeer(worker), nil
}

func workerPeer(w enrollment.Peer) configrepo.WorkerPeer {
	return configrepo.WorkerPeer{TenantID: w.TenantID, WorkerID: w.WorkerID, OwnerUserID: w.OwnerUserID, Fingerprint: w.Fingerprint}
}

// fail turns an error of the configuration store into the status a Worker
// is told. What went wrong inside goes to the log only.
//
// The line of the log names the scope the call was about (none for the
// list): the class says what is wrong and the runbook's next step is in
// that scope's repository. The id is the one the call was checked with,
// written out again from its bytes, not the text the Worker sent.
func (c *configServer) fail(ctx context.Context, p configrepo.WorkerPeer, scopeID tenant.ID, what string, err error) error {
	var input *tenant.InputError
	switch {
	case ctx.Err() != nil:
		return status.FromContextError(ctx.Err()).Err()
	case errors.Is(err, tenant.ErrNotFound), errors.Is(err, configrepo.ErrUnknownCommit), errors.Is(err, configrepo.ErrUnknownRevision):
		return status.Error(codes.NotFound, "no such scope or revision")
	case errors.Is(err, authz.ErrForbidden):
		return status.Error(codes.PermissionDenied, "the Worker's owner may not do this with the configuration")
	case errors.Is(err, configrepo.ErrTooLarge):
		return status.Error(codes.InvalidArgument, "the bundle is larger than the limit")
	case errors.Is(err, configrepo.ErrIncomplete):
		return status.Error(codes.Aborted, "the bundle did not arrive whole")
	case errors.Is(err, configrepo.ErrBusy):
		return status.Error(codes.ResourceExhausted, "too many uploads are being checked; try again")
	case errors.As(err, &input):
		return status.Errorf(codes.InvalidArgument, "%s %s", input.Field, input.Reason)
	}
	attrs := []any{"tenantId", tenant.FormatID(p.TenantID), "workerId", tenant.FormatID(p.WorkerID)}
	if scopeID != (tenant.ID{}) {
		attrs = append(attrs, "scopeId", tenant.FormatID(scopeID))
	}
	attrs = append(attrs, "errorClass", telemetry.Class(err))
	attrs = append(attrs, configrepo.NotScanned(err)...)
	c.gateway.log.Error(what, attrs...)
	return status.Error(codes.Unavailable, "the gateway cannot serve the configuration now")
}

// parseID reads a UUID in the form the API prints. "" is the zero id only
// where optional says so.
func parseID(s string, optional bool) (tenant.ID, bool) {
	if s == "" {
		return tenant.ID{}, optional
	}
	var id tenant.ID
	if len(s) != 36 || s[8] != '-' || s[13] != '-' || s[18] != '-' || s[23] != '-' {
		return tenant.ID{}, false
	}
	compact := s[0:8] + s[9:13] + s[14:18] + s[19:23] + s[24:36]
	if _, err := hex.Decode(id[:], []byte(compact)); err != nil || tenant.FormatID(id) != s {
		return tenant.ID{}, false
	}
	return id, true
}

// revisionMessage is a revision as a Worker is told it: what the Control
// Plane signed, and the signature.
func revisionMessage(r configrepo.Revision) *workerv1.ConfigRevision {
	return &workerv1.ConfigRevision{
		RevisionId: tenant.FormatID(r.ID), Seq: r.Seq, ParentId: tenant.FormatID(r.ParentID),
		GitCommit: r.GitCommit, ManifestHash: r.ManifestHash, PolicyVersion: r.PolicyVersion,
		KeyId: r.KeyID, Signature: r.Signature,
	}
}

func (c *configServer) ListConfig(ctx context.Context, req *workerv1.ListConfigRequest) (*workerv1.ListConfigResponse, error) {
	p, err := c.peer(ctx, req.GetScope())
	if err != nil {
		return nil, err
	}
	scopes, err := c.config.WorkerScopes(ctx, p)
	if err != nil {
		return nil, c.fail(ctx, p, tenant.ID{}, "list configuration", err)
	}
	out := &workerv1.ListConfigResponse{}
	for _, sc := range scopes {
		item := &workerv1.ConfigScope{ScopeId: tenant.FormatID(sc.ID), Kind: sc.Kind}
		if h := sc.Head; h != nil {
			item.Head = revisionMessage(*h)
		}
		out.Scopes = append(out.Scopes, item)
	}
	keys := c.config.SigningKeys()
	ids := make([]string, 0, len(keys))
	for id := range keys {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		out.SigningKeys = append(out.SigningKeys, &workerv1.ConfigSigningKey{KeyId: id, PublicKey: keys[id]})
	}
	return out, nil
}

// AwaitConfig holds one call per certificate across both transports. A
// second call cannot displace a Worker already waiting for a change.
func (c *configServer) AwaitConfig(ctx context.Context, req *workerv1.AwaitConfigRequest) (*workerv1.AwaitConfigResponse, error) {
	p, err := c.peer(ctx, req.GetScope())
	if err != nil {
		return nil, err
	}
	pin := Pin(peerCertificate(ctx))
	c.mu.Lock()
	if c.awaiting[pin] {
		c.mu.Unlock()
		return nil, status.Error(codes.ResourceExhausted, "this Worker is already waiting for configuration")
	}
	if c.awaiting == nil {
		c.awaiting = make(map[string]bool)
	}
	c.awaiting[pin] = true
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.awaiting, pin)
		c.mu.Unlock()
	}()

	seen := make(map[tenant.ID]tenant.ID)
	for _, h := range req.GetSeen() {
		scope, okScope := parseID(h.GetScopeId(), false)
		head, okHead := parseID(h.GetRevisionId(), true)
		if !okScope || !okHead {
			return nil, status.Error(codes.InvalidArgument, "scope_id and revision_id are UUIDs")
		}
		if _, duplicate := seen[scope]; duplicate {
			return nil, status.Error(codes.InvalidArgument, "seen repeats a scope")
		}
		seen[scope] = head
	}
	changed, err := c.config.WorkerAwait(ctx, p, seen)
	if err != nil {
		return nil, c.fail(ctx, p, tenant.ID{}, "await configuration", err)
	}
	return &workerv1.AwaitConfigResponse{Changed: changed}, nil
}

func (c *configServer) FetchConfig(req *workerv1.FetchConfigRequest, stream grpc.ServerStreamingServer[workerv1.FetchConfigResponse]) error {
	ctx := stream.Context()
	p, err := c.peer(ctx, req.GetScope())
	if err != nil {
		return err
	}
	scopeID, ok := parseID(req.GetScopeId(), false)
	if !ok || !gitexec.IsObjectID(req.GetGitCommit()) {
		return status.Error(codes.InvalidArgument, "scope_id is a UUID and git_commit a commit id")
	}
	release, err := c.packRoom(ctx, Pin(peerCertificate(ctx)))
	if err != nil {
		return err
	}
	defer release()
	// The time of the call starts again here: it is the time a pack is
	// held for, and a call that waited for room has it in full.
	restartCallLimit(ctx)
	pack, err := c.config.WorkerPack(ctx, p, scopeID, req.GetGitCommit())
	if err != nil {
		return c.fail(ctx, p, scopeID, "pack a revision", err)
	}
	// Send waits for as long as the Worker does not read. It does not
	// wait for ever: the listener ends the stream when the time of the
	// call is over, and Send fails then.
	for len(pack) > 0 {
		n := min(len(pack), packChunkBytes)
		if err := stream.Send(&workerv1.FetchConfigResponse{Pack: pack[:n]}); err != nil {
			return err
		}
		pack = pack[n:]
	}
	return nil
}

// packRoom waits for room to hold one pack for the certificate named pin
// and returns what gives the room back. A certificate that is being served
// a pack is refused a second one.
func (c *configServer) packRoom(ctx context.Context, pin string) (release func(), err error) {
	c.mu.Lock()
	if c.packs == nil {
		c.packs = make(chan struct{}, packsInFlight)
		c.fetching = map[string]bool{}
	}
	busy := c.fetching[pin]
	if !busy {
		c.fetching[pin] = true
	}
	c.mu.Unlock()
	if busy {
		return nil, status.Error(codes.ResourceExhausted, "a pack is already being served to this Worker")
	}
	free := func() {
		c.mu.Lock()
		delete(c.fetching, pin)
		c.mu.Unlock()
	}
	select {
	case c.packs <- struct{}{}:
		return func() { <-c.packs; free() }, nil
	case <-ctx.Done():
		free()
		return nil, status.FromContextError(ctx.Err()).Err()
	}
}

func (c *configServer) ReportConfig(ctx context.Context, req *workerv1.ReportConfigRequest) (*workerv1.ReportConfigResponse, error) {
	p, err := c.peer(ctx, req.GetScope())
	if err != nil {
		return nil, err
	}
	scopeID, okScope := parseID(req.GetScopeId(), false)
	applied, okApplied := parseID(req.GetAppliedRevisionId(), true)
	failed, okFailed := parseID(req.GetFailedRevisionId(), true)
	if !okScope || !okApplied || !okFailed {
		return nil, status.Error(codes.InvalidArgument, "scope_id and the revision ids are UUIDs")
	}
	for _, n := range []uint32{req.GetDriftCount(), req.GetPendingCount(), req.GetConflictCount(), req.GetUnsyncedCount()} {
		if n > configrepo.MaxDrift {
			return nil, status.Error(codes.InvalidArgument, "a count is out of range")
		}
	}
	if len(req.GetConflicts()) > configrepo.MaxConflicts {
		return nil, status.Error(codes.InvalidArgument, "conflicts lists more than a state holds")
	}
	var conflicts []configrepo.Conflict
	for _, cf := range req.GetConflicts() {
		conflicts = append(conflicts, configrepo.Conflict{
			Path: cf.GetPath(), Base: cf.GetBaseSha256(), Mine: cf.GetMineSha256(), Theirs: cf.GetTheirsSha256(),
		})
	}
	err = c.config.ReportWorker(ctx, p, configrepo.WorkerState{
		WorkerID: p.WorkerID, ScopeID: scopeID, AppliedRevisionID: applied, Status: req.GetStatus(),
		FailedRevisionID: failed, ReasonCode: req.GetReasonCode(), DriftCount: int(req.GetDriftCount()),
		PendingCount: int(req.GetPendingCount()), ConflictCount: int(req.GetConflictCount()),
		UnsyncedCount: int(req.GetUnsyncedCount()), Conflicts: conflicts,
	})
	if err != nil {
		return nil, c.fail(ctx, p, scopeID, "record a worker's configuration state", err)
	}
	return &workerv1.ReportConfigResponse{}, nil
}

// bundleReader reads the bundle of a PublishConfig call, piece by piece.
// A message that carries anything but a piece ends it with an error.
type bundleReader struct {
	stream grpc.ClientStreamingServer[workerv1.PublishConfigRequest, workerv1.PublishConfigResponse]
	rest   []byte
	err    error
}

func (b *bundleReader) Read(p []byte) (int, error) {
	for len(b.rest) == 0 {
		if b.err != nil {
			return 0, b.err
		}
		msg, err := b.stream.Recv()
		switch {
		case err == io.EOF:
			// The Worker has sent all of it. The time of the call starts
			// again: what is left is the check, which is the server's.
			restartCallLimit(b.stream.Context())
			b.err = io.EOF
		case err != nil:
			b.err = err
		case msg.GetStart() != nil:
			b.err = errors.New("gateway: a second start in a publication")
		default:
			b.rest = msg.GetBundle()
		}
	}
	n := copy(p, b.rest)
	b.rest = b.rest[n:]
	return n, nil
}

// publishRoom lets one publication or rollback of the certificate named
// pin through at a time, and returns what lets the next one through. Each
// has the Control Plane check a commit, and a bundle is kept on disk while
// it is received.
func (c *configServer) publishRoom(pin string) (release func(), err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.publishing == nil {
		c.publishing = map[string]bool{}
	}
	if c.publishing[pin] {
		return nil, status.Error(codes.ResourceExhausted, "a publication of this Worker is already being received")
	}
	c.publishing[pin] = true
	return func() {
		c.mu.Lock()
		delete(c.publishing, pin)
		c.mu.Unlock()
	}, nil
}

// PublishConfig receives a commit a Worker built on the head of its
// owner's own scope and publishes it (ADR-016). One publication at a time
// for a certificate: a bundle is kept on disk while it is received and
// checked.
func (c *configServer) PublishConfig(stream grpc.ClientStreamingServer[workerv1.PublishConfigRequest, workerv1.PublishConfigResponse]) error {
	ctx := stream.Context()
	first, err := stream.Recv()
	if err != nil {
		return status.Error(codes.InvalidArgument, "a publication begins with start")
	}
	start := first.GetStart()
	if start == nil || len(first.GetBundle()) > 0 {
		return status.Error(codes.InvalidArgument, "a publication begins with start and nothing else")
	}
	p, err := c.peer(ctx, start.GetScope())
	if err != nil {
		return err
	}
	scopeID, okScope := parseID(start.GetScopeId(), false)
	parent, okParent := parseID(start.GetExpectedParentId(), true)
	if !okScope || !okParent {
		return status.Error(codes.InvalidArgument, "scope_id and expected_parent_id are UUIDs")
	}
	release, err := c.publishRoom(Pin(peerCertificate(ctx)))
	if err != nil {
		return err
	}
	defer release()
	rev, err := c.config.WorkerPublish(ctx, p, scopeID, parent, &bundleReader{stream: stream})
	var rejection *configrepo.RejectedError
	switch {
	case err == nil:
		return stream.SendAndClose(&workerv1.PublishConfigResponse{Outcome: &workerv1.PublishConfigResponse_Revision{
			Revision: revisionMessage(rev),
		}})
	case errors.Is(err, configrepo.ErrParentMismatch):
		return stream.SendAndClose(&workerv1.PublishConfigResponse{Outcome: &workerv1.PublishConfigResponse_ParentMismatch{
			ParentMismatch: &workerv1.ConfigParentMismatch{},
		}})
	case errors.As(err, &rejection):
		out := &workerv1.ConfigRejection{}
		for _, v := range rejection.Violations {
			out.Violations = append(out.Violations, &workerv1.ConfigViolation{Rule: v.Rule, Path: v.Path, Line: uint32(max(v.Line, 0))})
		}
		return stream.SendAndClose(&workerv1.PublishConfigResponse{Outcome: &workerv1.PublishConfigResponse_Rejected{Rejected: out}})
	}
	return c.fail(ctx, p, scopeID, "publish a worker's configuration", err)
}

// ListConfigRevisions lists the history of a scope the Worker's owner
// reaches, newest first (ADR-017).
func (c *configServer) ListConfigRevisions(ctx context.Context, req *workerv1.ListConfigRevisionsRequest) (*workerv1.ListConfigRevisionsResponse, error) {
	p, err := c.peer(ctx, req.GetScope())
	if err != nil {
		return nil, err
	}
	scopeID, okScope := parseID(req.GetScopeId(), false)
	after, okAfter := parseID(req.GetAfterId(), true)
	if !okScope || !okAfter {
		return nil, status.Error(codes.InvalidArgument, "scope_id and after_id are UUIDs")
	}
	limit := int(req.GetLimit())
	switch {
	case req.GetLimit() == 0:
		limit = historyPage
	case req.GetLimit() > historyPageMost:
		return nil, status.Error(codes.InvalidArgument, "limit is 1 to 100")
	}
	revisions, next, err := c.config.WorkerRevisions(ctx, p, scopeID, after, limit)
	if err != nil {
		return nil, c.fail(ctx, p, scopeID, "list a scope's revisions", err)
	}
	out := &workerv1.ListConfigRevisionsResponse{}
	for _, r := range revisions {
		out.Entries = append(out.Entries, &workerv1.ConfigHistoryEntry{
			Revision: revisionMessage(r), CreatedAtUnixMs: r.CreatedAt.UnixMilli(), RestoresSeq: r.RestoresSeq,
		})
	}
	if next != (tenant.ID{}) {
		out.NextAfterId = tenant.FormatID(next)
	}
	return out, nil
}

// RollbackConfig makes what an earlier revision of the owner's own scope
// holds the next revision of that scope (ADR-017). The Worker sends a
// number and no content: the Control Plane makes the commit and checks it.
// One at a time for a certificate, publications included.
func (c *configServer) RollbackConfig(ctx context.Context, req *workerv1.RollbackConfigRequest) (*workerv1.RollbackConfigResponse, error) {
	p, err := c.peer(ctx, req.GetScope())
	if err != nil {
		return nil, err
	}
	scopeID, okScope := parseID(req.GetScopeId(), false)
	parent, okParent := parseID(req.GetExpectedParentId(), false)
	if !okScope || !okParent || req.GetTargetSeq() < 1 {
		return nil, status.Error(codes.InvalidArgument, "scope_id and expected_parent_id are UUIDs and target_seq the number of a revision")
	}
	release, err := c.publishRoom(Pin(peerCertificate(ctx)))
	if err != nil {
		return nil, err
	}
	defer release()
	rev, err := c.config.WorkerRollback(ctx, p, scopeID, parent, req.GetTargetSeq())
	var rejection *configrepo.RejectedError
	switch {
	case err == nil:
		return &workerv1.RollbackConfigResponse{Outcome: &workerv1.RollbackConfigResponse_Revision{Revision: revisionMessage(rev)}}, nil
	case errors.Is(err, configrepo.ErrParentMismatch):
		return &workerv1.RollbackConfigResponse{Outcome: &workerv1.RollbackConfigResponse_ParentMismatch{
			ParentMismatch: &workerv1.ConfigParentMismatch{},
		}}, nil
	case errors.Is(err, configrepo.ErrNothingToRestore):
		return &workerv1.RollbackConfigResponse{Outcome: &workerv1.RollbackConfigResponse_NothingToRestore{
			NothingToRestore: &workerv1.ConfigNothingToRestore{},
		}}, nil
	case errors.As(err, &rejection):
		out := &workerv1.ConfigRejection{}
		for _, v := range rejection.Violations {
			out.Violations = append(out.Violations, &workerv1.ConfigViolation{Rule: v.Rule, Path: v.Path, Line: uint32(max(v.Line, 0))})
		}
		return &workerv1.RollbackConfigResponse{Outcome: &workerv1.RollbackConfigResponse_Rejected{Rejected: out}}, nil
	}
	return nil, c.fail(ctx, p, scopeID, "roll a worker's configuration back", err)
}
