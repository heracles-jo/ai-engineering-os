package worker

import (
	"context"
	"crypto/ed25519"
	"errors"
	"io"
	"log/slog"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
	"github.com/heracles-jo/ai-engineering-os/internal/worker/configsync"
)

// How long the Worker waits for the gateway to answer. A gateway that
// takes a call and never answers must not stop the Worker from following,
// nor from ending. The gateway ends a call of its own after two minutes.
const (
	configAskTimeout   = 30 * time.Second
	configFetchTimeout = 3 * time.Minute
	// A publication is sent, checked and recorded by the gateway before
	// it answers: the time of a fetch and that of a check.
	configPublishTimeout = 5 * time.Minute
	// publishChunkBytes is how much of a bundle one message carries. The
	// gateway takes no message of a Worker larger than 64 KiB.
	publishChunkBytes = 32 << 10
)

// configSource is the gateway's WorkerConfig service as configsync needs
// it, on the connection the stream is on.
type configSource struct {
	client workerv1.WorkerConfigClient
	scope  *workerv1.Scope
	// ask, fetch and publish replace the timeouts above. Tests set them.
	ask, fetch, publish time.Duration
}

func (c configSource) within(ctx context.Context, set, usual time.Duration) (context.Context, context.CancelFunc) {
	if set <= 0 {
		set = usual
	}
	return context.WithTimeout(ctx, set)
}

func (c configSource) List(ctx context.Context) (configsync.Listing, error) {
	ctx, cancel := c.within(ctx, c.ask, configAskTimeout)
	defer cancel()
	res, err := c.client.ListConfig(ctx, &workerv1.ListConfigRequest{Scope: c.scope})
	if status.Code(err) == codes.Unimplemented {
		return configsync.Listing{}, configsync.ErrUnavailable
	}
	if err != nil {
		return configsync.Listing{}, err
	}
	out := configsync.Listing{Keys: map[string]ed25519.PublicKey{}}
	for _, k := range res.GetSigningKeys() {
		if len(k.GetPublicKey()) == ed25519.PublicKeySize {
			out.Keys[k.GetKeyId()] = ed25519.PublicKey(k.GetPublicKey())
		}
	}
	for _, sc := range res.GetScopes() {
		item := configsync.Scope{ID: sc.GetScopeId(), Kind: sc.GetKind()}
		if h := sc.GetHead(); h != nil {
			item.Head = &configsync.Revision{
				ID: h.GetRevisionId(), Seq: h.GetSeq(), ParentID: h.GetParentId(), GitCommit: h.GetGitCommit(),
				ManifestHash: h.GetManifestHash(), PolicyVersion: h.GetPolicyVersion(),
				KeyID: h.GetKeyId(), Signature: h.GetSignature(),
			}
		}
		out.Scopes = append(out.Scopes, item)
	}
	return out, nil
}

func (c configSource) Fetch(ctx context.Context, scopeID, commit string, limit int) ([]byte, error) {
	ctx, cancel := c.within(ctx, c.fetch, configFetchTimeout)
	defer cancel()
	stream, err := c.client.FetchConfig(ctx, &workerv1.FetchConfigRequest{Scope: c.scope, ScopeId: scopeID, GitCommit: commit})
	if err != nil {
		return nil, err
	}
	var pack []byte
	for {
		piece, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return pack, nil
		}
		if err != nil {
			return nil, err
		}
		if len(pack)+len(piece.GetPack()) > limit {
			return nil, errors.New("worker: the pack is larger than a revision can be")
		}
		pack = append(pack, piece.GetPack()...)
	}
}

func (c configSource) Report(ctx context.Context, r configsync.Report) error {
	// What is counted is bounded by what the gateway takes; the list of
	// conflicts is its first fifty, the count says how many there are.
	const most, listed = 100000, 50
	req := &workerv1.ReportConfigRequest{
		Scope: c.scope, ScopeId: r.ScopeID, AppliedRevisionId: r.AppliedRevisionID,
		Status: "applied", DriftCount: uint32(min(r.Drift, most)),
		PendingCount: uint32(min(r.Pending, most)), UnsyncedCount: uint32(min(r.Unsynced, most)),
		ConflictCount: uint32(min(len(r.Conflicts), most)),
	}
	for _, k := range r.Conflicts[:min(len(r.Conflicts), listed)] {
		req.Conflicts = append(req.Conflicts, &workerv1.ConfigConflict{
			Path: k.Path, BaseSha256: k.Base, MineSha256: k.Mine, TheirsSha256: k.Theirs,
		})
	}
	if r.Failed {
		req.Status, req.FailedRevisionId, req.ReasonCode = "failed", r.FailedRevisionID, r.Reason
	}
	ctx, cancel := c.within(ctx, c.ask, configAskTimeout)
	defer cancel()
	_, err := c.client.ReportConfig(ctx, req)
	return err
}

func (c configSource) Publish(ctx context.Context, scopeID, expectedParentID string, bundle []byte) (configsync.Published, error) {
	ctx, cancel := c.within(ctx, c.publish, configPublishTimeout)
	defer cancel()
	stream, err := c.client.PublishConfig(ctx)
	if err != nil {
		return configsync.Published{}, err
	}
	err = stream.Send(&workerv1.PublishConfigRequest{Start: &workerv1.PublishConfigStart{
		Scope: c.scope, ScopeId: scopeID, ExpectedParentId: expectedParentID,
	}})
	for len(bundle) > 0 && err == nil {
		n := min(len(bundle), publishChunkBytes)
		err = stream.Send(&workerv1.PublishConfigRequest{Bundle: bundle[:n]})
		bundle = bundle[n:]
	}
	// A gateway that answered before it had all of it ended the sending:
	// the answer, or why there is none, is what closing returns.
	if err != nil && !errors.Is(err, io.EOF) {
		return configsync.Published{}, err
	}
	res, err := stream.CloseAndRecv()
	switch status.Code(err) {
	case codes.PermissionDenied, codes.NotFound:
		// The owner may not publish to this scope, or it is gone. That
		// is an answer about these changes, not a call that failed:
		// they are not built and sent again at every look.
		return configsync.Published{Violations: []configsync.Violation{{Rule: "publish.forbidden"}}}, nil
	}
	if err != nil {
		return configsync.Published{}, err
	}
	switch {
	case res.GetRevision() != nil:
		h := res.GetRevision()
		return configsync.Published{Revision: &configsync.Revision{
			ID: h.GetRevisionId(), Seq: h.GetSeq(), ParentID: h.GetParentId(), GitCommit: h.GetGitCommit(),
			ManifestHash: h.GetManifestHash(), PolicyVersion: h.GetPolicyVersion(),
			KeyID: h.GetKeyId(), Signature: h.GetSignature(),
		}}, nil
	case res.GetParentMismatch() != nil:
		return configsync.Published{ParentMismatch: true}, nil
	case res.GetRejected() != nil:
		out := configsync.Published{}
		for _, v := range res.GetRejected().GetViolations() {
			out.Violations = append(out.Violations, configsync.Violation{Rule: v.GetRule(), Path: v.GetPath()})
		}
		return out, nil
	}
	return configsync.Published{}, errors.New("worker: the gateway answered a publication with nothing")
}

// followConfig applies the owner's configuration to syncDir for as long as
// ctx lasts, which is as long as the stream does: a Worker whose stream
// the Control Plane ended follows nothing.
func followConfig(ctx context.Context, conn grpc.ClientConnInterface, scope *workerv1.Scope, stateDir, syncDir string, interval time.Duration, log *slog.Logger) {
	syncer, err := configsync.New(configsync.Options{
		StateDir: stateDir, SyncDir: syncDir, TenantID: scope.GetTenantId(),
		Source: configSource{client: workerv1.NewWorkerConfigClient(conn), scope: scope},
		Logger: log, Interval: interval,
	})
	if errors.Is(err, gitexec.ErrNotInstalled) {
		log.Error("configuration is not followed: git is not installed or not in PATH")
		return
	}
	if err != nil {
		log.Error("configuration is not followed", "error", err.Error())
		return
	}
	syncer.Run(ctx)
}
