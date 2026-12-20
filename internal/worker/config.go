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
)

// configSource is the gateway's WorkerConfig service as configsync needs
// it, on the connection the stream is on.
type configSource struct {
	client workerv1.WorkerConfigClient
	scope  *workerv1.Scope
	// ask and fetch replace the two timeouts above. Tests set them.
	ask, fetch time.Duration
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
	req := &workerv1.ReportConfigRequest{
		Scope: c.scope, ScopeId: r.ScopeID, AppliedRevisionId: r.AppliedRevisionID,
		Status: "applied", DriftCount: uint32(min(r.Drift, 100000)),
	}
	if r.Failed {
		req.Status, req.FailedRevisionId, req.ReasonCode = "failed", r.FailedRevisionID, r.Reason
	}
	ctx, cancel := c.within(ctx, c.ask, configAskTimeout)
	defer cancel()
	_, err := c.client.ReportConfig(ctx, req)
	return err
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
