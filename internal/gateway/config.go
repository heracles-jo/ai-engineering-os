package gateway

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"errors"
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
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// Config is what the gateway needs from the configuration store.
// *configrepo.Service implements it.
type Config interface {
	WorkerScopes(ctx context.Context, p configrepo.WorkerPeer) ([]configrepo.Scope, error)
	SigningKeys() map[string]ed25519.PublicKey
	WorkerPack(ctx context.Context, p configrepo.WorkerPeer, scopeID tenant.ID, commit string) ([]byte, error)
	ReportWorker(ctx context.Context, p configrepo.WorkerPeer, st configrepo.WorkerState) error
}

const (
	// packChunkBytes is how much of a pack one message carries.
	packChunkBytes = 256 << 10
	// A Worker asks about its configuration every few seconds. One that
	// asks more often than configCalls times in configWindow is refused
	// before the registry is asked about it.
	configCalls  = 40
	configWindow = 10 * time.Second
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
	if len(c.calls) > 4096 {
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
func (c *configServer) fail(ctx context.Context, p configrepo.WorkerPeer, what string, err error) error {
	var input *tenant.InputError
	switch {
	case ctx.Err() != nil:
		return status.FromContextError(ctx.Err()).Err()
	case errors.Is(err, tenant.ErrNotFound), errors.Is(err, configrepo.ErrUnknownCommit), errors.Is(err, configrepo.ErrUnknownRevision):
		return status.Error(codes.NotFound, "no such scope or revision")
	case errors.Is(err, authz.ErrForbidden):
		return status.Error(codes.PermissionDenied, "the Worker's owner may not read the configuration")
	case errors.As(err, &input):
		return status.Errorf(codes.InvalidArgument, "%s %s", input.Field, input.Reason)
	}
	c.gateway.log.Error(what, "tenantId", tenant.FormatID(p.TenantID), "workerId", tenant.FormatID(p.WorkerID), "error", err.Error())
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

func (c *configServer) ListConfig(ctx context.Context, req *workerv1.ListConfigRequest) (*workerv1.ListConfigResponse, error) {
	p, err := c.peer(ctx, req.GetScope())
	if err != nil {
		return nil, err
	}
	scopes, err := c.config.WorkerScopes(ctx, p)
	if err != nil {
		return nil, c.fail(ctx, p, "list configuration", err)
	}
	out := &workerv1.ListConfigResponse{}
	for _, sc := range scopes {
		item := &workerv1.ConfigScope{ScopeId: tenant.FormatID(sc.ID), Kind: sc.Kind}
		if h := sc.Head; h != nil {
			item.Head = &workerv1.ConfigRevision{
				RevisionId: tenant.FormatID(h.ID), Seq: h.Seq, ParentId: tenant.FormatID(h.ParentID),
				GitCommit: h.GitCommit, ManifestHash: h.ManifestHash, PolicyVersion: h.PolicyVersion,
				KeyId: h.KeyID, Signature: h.Signature,
			}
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
	pack, err := c.config.WorkerPack(ctx, p, scopeID, req.GetGitCommit())
	if err != nil {
		return c.fail(ctx, p, "pack a revision", err)
	}
	for len(pack) > 0 {
		n := min(len(pack), packChunkBytes)
		if err := stream.Send(&workerv1.FetchConfigResponse{Pack: pack[:n]}); err != nil {
			return err
		}
		pack = pack[n:]
	}
	return nil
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
	if req.GetDriftCount() > configrepo.MaxDrift {
		return nil, status.Error(codes.InvalidArgument, "driftCount is out of range")
	}
	err = c.config.ReportWorker(ctx, p, configrepo.WorkerState{
		WorkerID: p.WorkerID, ScopeID: scopeID, AppliedRevisionID: applied, Status: req.GetStatus(),
		FailedRevisionID: failed, ReasonCode: req.GetReasonCode(), DriftCount: int(req.GetDriftCount()),
	})
	if err != nil {
		return nil, c.fail(ctx, p, "record a worker's configuration state", err)
	}
	return &workerv1.ReportConfigResponse{}, nil
}
