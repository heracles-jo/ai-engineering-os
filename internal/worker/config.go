package worker

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"slices"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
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
	// A wait for a new revision is held by the gateway for its own time
	// (about 20 seconds, ADR-034) and ends long before the two minutes it
	// gives a call. Neither transport cuts a call that is waited on: the
	// connection carries the stream's heartbeats meanwhile.
	configAwaitTimeout = time.Minute
	// publishChunkBytes is how much of a bundle one message carries. The
	// gateway takes no message of a Worker larger than 64 KiB.
	publishChunkBytes = 32 << 10
)

// configSource is the gateway's WorkerConfig service as configsync needs
// it, on the connection the stream is on.
type configSource struct {
	client workerv1.WorkerConfigClient
	scope  *workerv1.Scope
	// ask, fetch, publish and await replace the timeouts above. Tests set
	// them.
	ask, fetch, publish, await time.Duration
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

// Await waits for a head of the scopes the Worker follows to be another
// than the one in seen (configsync.Awaiter). A gateway that does not know
// the call is an older one: the Worker asks at its interval.
func (c configSource) Await(ctx context.Context, seen map[string]string) (bool, error) {
	ctx, cancel := c.within(ctx, c.await, configAwaitTimeout)
	defer cancel()
	req := &workerv1.AwaitConfigRequest{Scope: c.scope}
	for _, id := range slices.Sorted(maps.Keys(seen)) {
		req.Seen = append(req.Seen, &workerv1.ConfigSeenHead{ScopeId: id, RevisionId: seen[id]})
	}
	res, err := c.client.AwaitConfig(ctx, req)
	switch status.Code(err) {
	case codes.Unimplemented:
		return false, configsync.ErrNoAwait
	case codes.ResourceExhausted:
		// One wait of this certificate is still held (the one this
		// replaces may not have ended at the gateway yet), or the Worker
		// asks too often.
		return false, fmt.Errorf("%w: %w", configsync.ErrAwaitRefused, err)
	}
	if err != nil {
		return false, err
	}
	return res.GetChanged(), nil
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
	res, err := c.send(ctx, scopeID, expectedParentID, bundle)
	if status.Code(err) == codes.NotFound {
		// The scope is gone, or the Control Plane forgot the commit
		// within this call: a commit sent before waits there an hour from
		// its first sending (configrepo.StagingTTL), and that hour can end
		// after the commit was taken for the one that waits and before it
		// was published. Sent once more, it waits anew.
		res, err = c.send(ctx, scopeID, expectedParentID, bundle)
	}
	switch status.Code(err) {
	case codes.PermissionDenied, codes.NotFound:
		// The owner may not publish to this scope, or it is gone. That
		// is an answer about these changes, not a call that failed:
		// they are not built and sent again at every look. NotFound may
		// also mean that the commit does not wait there any more.
		return configsync.Published{
			NotFound:   status.Code(err) == codes.NotFound,
			Violations: []configsync.Violation{{Rule: "publish.forbidden"}},
		}, nil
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

// send is one publication of bundle, and what the gateway answered.
func (c configSource) send(ctx context.Context, scopeID, expectedParentID string, bundle []byte) (*workerv1.PublishConfigResponse, error) {
	stream, err := c.client.PublishConfig(ctx)
	if err != nil {
		return nil, err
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
		return nil, err
	}
	return stream.CloseAndRecv()
}

// followConfig applies the owner's configuration to syncDir for as long as
// ctx lasts, which is as long as the stream does: a Worker whose stream
// the Control Plane ended follows nothing. The next stream gets unpublished too.
func followConfig(ctx context.Context, conn grpc.ClientConnInterface, scope *workerv1.Scope, stateDir, syncDir string, interval time.Duration, memory *configsync.Memory, unpublished configsync.Unpublished, log *slog.Logger) {
	syncer, err := configsync.New(configsync.Options{
		StateDir: stateDir, SyncDir: syncDir, TenantID: scope.GetTenantId(),
		Source: configSource{client: workerv1.NewWorkerConfigClient(conn), scope: scope},
		Logger: log, Interval: interval, Memory: memory, Unpublished: unpublished,
	})
	if errors.Is(err, gitexec.ErrNotInstalled) {
		log.Error("configuration is not followed: git is not installed or not in PATH")
		return
	}
	if err != nil {
		log.Error("configuration is not followed", "errorClass", telemetry.Class(err))
		return
	}
	syncer.Run(ctx)
}

// What a person asks of the Control Plane about the configuration, from the
// command line (ADR-017). Unlike the commands that read what the Worker
// recorded, these open a connection of their own to the gateway, with the
// Worker's certificate, and need no Worker running.

var (
	// ErrNoConfiguration means the Control Plane keeps no configuration,
	// or is a build that does not know what was asked.
	ErrNoConfiguration = errors.New("worker: the Control Plane has no configuration store, or does not know this request")
	// ErrNoSuchRevision means the scope has no revision with that number.
	ErrNoSuchRevision = errors.New("worker: the configuration has no revision with that number")
	// ErrNoRevisions means the scope has no revision yet.
	ErrNoRevisions = errors.New("worker: the configuration has no revision yet")
)

// ConfigRevisionInfo is a revision of a scope as the Control Plane lists
// it.
type ConfigRevisionInfo struct {
	ID        string
	Seq       int64
	CreatedAt time.Time
	// RestoresSeq is the number of the revision whose content this one
	// restores, when it was made by a rollback. Zero otherwise.
	RestoresSeq int64
}

// ConfigHistory is the newest revisions of a scope.
type ConfigHistory struct {
	// Kind is "user" for the owner's own scope and "tenant" for the
	// shared one.
	Kind      string
	Revisions []ConfigRevisionInfo
	// More says there are older revisions that were not asked for.
	More bool
}

// ConfigRollbackResult says what became of a rollback. Exactly one of the
// four is set.
type ConfigRollbackResult struct {
	// Revision is the revision the rollback made. It is the head now.
	Revision *ConfigRevisionInfo
	// HeadMoved means the scope got a new revision between the question
	// for its head and the rollback. Nothing was changed.
	HeadMoved bool
	// NothingToRestore means the revision holds what the head holds.
	NothingToRestore bool
	// Violations are the rules what the revision holds breaks today. It
	// cannot be restored.
	Violations []configsync.Violation
}

// askConfig runs fn with the gateway's configuration service, on a
// connection that presents the certificate of the Worker enrolled in
// stateDir.
func (t Transport) askConfig(ctx context.Context, stateDir, kind string, fn func(context.Context, workerv1.WorkerConfigClient, *workerv1.Scope, *workerv1.ConfigScope) error) error {
	attempt, err := t.first()
	if err != nil {
		return err
	}
	// A command waits for the state directory as long as any does.
	lockCtx, cancel := context.WithTimeout(ctx, commandLockWait)
	state, cert, tlsConfig, err := enrolled(lockCtx, stateDir, time.Now)
	cancel()
	if err != nil {
		return err
	}
	if !time.Now().Before(cert.NotAfter) {
		return ErrCertificateExpired
	}
	scope := &workerv1.Scope{TenantId: state.TenantID, WorkerId: state.WorkerID}
	for {
		conn, dialErr := attempt.client(state.Server, tlsConfig)
		if dialErr != nil {
			return errors.New("worker: the server address cannot be used")
		}
		client := workerv1.NewWorkerConfigClient(conn)
		var sc *workerv1.ConfigScope
		sc, err = scopeOf(ctx, client, scope, kind)
		if err == nil {
			defer conn.Close()
			err = fn(ctx, client, scope, sc)
			break
		}
		_ = conn.Close()
		if ctx.Err() != nil || !t.fallback(attempt, err) {
			break
		}
		attempt = WSS
	}
	switch status.Code(err) {
	case codes.OK:
		return err
	case codes.Unimplemented:
		return ErrNoConfiguration
	case codes.Unauthenticated:
		return ErrRefused
	}
	if s, ok := status.FromError(err); ok {
		return errors.New("worker: the Control Plane did not answer the request: " + s.Code().String() + ": " + s.Message())
	}
	return err
}

// scopeOf returns the scope of the kind asked for among those the Worker
// follows.
func scopeOf(ctx context.Context, c workerv1.WorkerConfigClient, scope *workerv1.Scope, kind string) (*workerv1.ConfigScope, error) {
	ctx, cancel := context.WithTimeout(ctx, configAskTimeout)
	defer cancel()
	res, err := c.ListConfig(ctx, &workerv1.ListConfigRequest{Scope: scope})
	if err != nil {
		return nil, err
	}
	for _, sc := range res.GetScopes() {
		if sc.GetKind() == kind {
			return sc, nil
		}
	}
	return nil, ErrNoRevisions
}

// ReadConfigHistory asks the Control Plane for the newest revisions of the
// owner's own scope, or of the shared one: at most limit of them (1 to
// 100), newest first.
func ReadConfigHistory(ctx context.Context, stateDir string, shared bool, limit int) (ConfigHistory, error) {
	return Auto.ReadConfigHistory(ctx, stateDir, shared, limit)
}

// ReadConfigHistory uses t for both the scope lookup and history.
func (t Transport) ReadConfigHistory(ctx context.Context, stateDir string, shared bool, limit int) (ConfigHistory, error) {
	if limit < 1 || limit > 100 {
		return ConfigHistory{}, errors.New("worker: between 1 and 100 revisions can be listed")
	}
	out := ConfigHistory{Kind: "user"}
	if shared {
		out.Kind = "tenant"
	}
	err := t.askConfig(ctx, stateDir, out.Kind, func(ctx context.Context, c workerv1.WorkerConfigClient, scope *workerv1.Scope, sc *workerv1.ConfigScope) error {
		ctx, cancel := context.WithTimeout(ctx, configAskTimeout)
		defer cancel()
		res, err := c.ListConfigRevisions(ctx, &workerv1.ListConfigRevisionsRequest{Scope: scope, ScopeId: sc.GetScopeId(), Limit: uint32(limit)})
		if err != nil {
			return err
		}
		for _, e := range res.GetEntries() {
			r := e.GetRevision()
			out.Revisions = append(out.Revisions, ConfigRevisionInfo{
				ID: r.GetRevisionId(), Seq: r.GetSeq(), CreatedAt: time.UnixMilli(e.GetCreatedAtUnixMs()).UTC(), RestoresSeq: e.GetRestoresSeq(),
			})
		}
		out.More = res.GetNextAfterId() != ""
		return nil
	})
	if errors.Is(err, ErrNoRevisions) {
		return out, nil
	}
	return out, err
}

// RollbackConfig asks the Control Plane to make what the revision numbered
// targetSeq of the owner's own scope holds the next revision of that scope
// (ADR-017). It changes nothing on this PC: a running Worker receives the
// new revision at its next look, as every other PC of the owner does.
func RollbackConfig(ctx context.Context, stateDir string, targetSeq int64) (ConfigRollbackResult, error) {
	return Auto.RollbackConfig(ctx, stateDir, targetSeq)
}

// RollbackConfig uses t for the lookup. The rollback is attempted once.
func (t Transport) RollbackConfig(ctx context.Context, stateDir string, targetSeq int64) (ConfigRollbackResult, error) {
	if targetSeq < 1 {
		return ConfigRollbackResult{}, ErrNoSuchRevision
	}
	var out ConfigRollbackResult
	err := t.askConfig(ctx, stateDir, "user", func(ctx context.Context, c workerv1.WorkerConfigClient, scope *workerv1.Scope, sc *workerv1.ConfigScope) error {
		head := sc.GetHead()
		switch {
		case head == nil:
			return ErrNoRevisions
		case targetSeq > head.GetSeq():
			return ErrNoSuchRevision
		case targetSeq == head.GetSeq():
			out.NothingToRestore = true
			return nil
		}
		// The gateway ends a call of its own after two minutes. The
		// checks of the commit take seconds; a call that waited longer
		// than that for its turn is cut off, and may have been done:
		// asked again, the command says so ("Nothing to do").
		ctx, cancel := context.WithTimeout(ctx, configFetchTimeout)
		defer cancel()
		res, err := c.RollbackConfig(ctx, &workerv1.RollbackConfigRequest{
			Scope: scope, ScopeId: sc.GetScopeId(), ExpectedParentId: head.GetRevisionId(), TargetSeq: targetSeq,
		})
		if status.Code(err) == codes.NotFound {
			return ErrNoSuchRevision
		}
		if err != nil {
			return err
		}
		switch {
		case res.GetRevision() != nil:
			r := res.GetRevision()
			out.Revision = &ConfigRevisionInfo{ID: r.GetRevisionId(), Seq: r.GetSeq(), RestoresSeq: targetSeq}
		case res.GetParentMismatch() != nil:
			out.HeadMoved = true
		case res.GetNothingToRestore() != nil:
			out.NothingToRestore = true
		case res.GetRejected() != nil:
			for _, v := range res.GetRejected().GetViolations() {
				out.Violations = append(out.Violations, configsync.Violation{Rule: v.GetRule(), Path: v.GetPath()})
			}
			if len(out.Violations) == 0 {
				out.Violations = []configsync.Violation{{Rule: "rejected"}}
			}
		default:
			return errors.New("worker: the gateway answered a rollback with nothing")
		}
		return nil
	})
	return out, err
}
