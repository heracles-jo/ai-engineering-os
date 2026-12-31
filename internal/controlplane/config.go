package controlplane

import (
	"context"
	"encoding/base64"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// ConfigService is what the HTTP layer needs from the configuration store.
// *configrepo.Service implements it. Which scopes the caller may read and
// publish to is decided there, from the Scope of the session.
type ConfigService interface {
	RevisionFiles(ctx context.Context, s tenant.Scope, scopeID, id tenant.ID) ([]configrepo.ManifestEntry, error)
	ListScopes(ctx context.Context, s tenant.Scope) ([]configrepo.Scope, error)
	Upload(ctx context.Context, s tenant.Scope, scopeID tenant.ID, bundle io.Reader) (configrepo.Staged, error)
	Publish(ctx context.Context, s tenant.Scope, m tenant.Mutation, in configrepo.PublishInput) (configrepo.Revision, bool, error)
	Rollback(ctx context.Context, s tenant.Scope, m tenant.Mutation, in configrepo.RollbackInput) (configrepo.Revision, bool, error)
	ListRevisions(ctx context.Context, s tenant.Scope, scopeID, after tenant.ID, limit int) ([]configrepo.Revision, tenant.ID, error)
	WorkerStates(ctx context.Context, s tenant.Scope, workers []tenant.ID) (map[tenant.ID][]configrepo.WorkerState, error)
}

// An upload may take this long to arrive, and its answer may take as long
// again as the checks are given, with room for the wait before them. The
// server's own timeouts are for small JSON requests.
const (
	bundleTimeout = 3 * time.Minute
	answerTimeout = bundleTimeout + 2*configrepo.CheckTimeout
)

type configRevisionView struct {
	ID            string    `json:"id"`
	TenantID      string    `json:"tenantId"`
	ScopeID       string    `json:"scopeId"`
	Seq           int64     `json:"seq"`
	Parent        string    `json:"parent,omitempty"`
	GitCommit     string    `json:"gitCommit"`
	ManifestHash  string    `json:"manifestHash"`
	PolicyVersion string    `json:"policyVersion"`
	KeyID         string    `json:"keyId"`
	Signature     string    `json:"signature"`
	CreatedBy     string    `json:"createdBy"`
	CreatedAt     time.Time `json:"createdAt"`
	// RestoresSeq is set on a revision a rollback made: the number of the
	// revision whose content it restores.
	RestoresSeq int64 `json:"restoresSeq,omitempty"`
}

type configRevisionList struct {
	Items      []configRevisionView `json:"items"`
	NextCursor string               `json:"nextCursor,omitempty"`
}

type configScopeView struct {
	ID         string              `json:"id"`
	Kind       string              `json:"kind"`
	CanPublish bool                `json:"canPublish"`
	Head       *configRevisionView `json:"head,omitempty"`
}

type configScopeList struct {
	TenantID string            `json:"tenantId"`
	UserID   string            `json:"userId"`
	Items    []configScopeView `json:"items"`
}

type configUploadView struct {
	GitCommit     string    `json:"gitCommit"`
	ManifestHash  string    `json:"manifestHash"`
	PolicyVersion string    `json:"policyVersion"`
	Files         int       `json:"files"`
	ExpiresAt     time.Time `json:"expiresAt"`
}

// configPublishView is the draft contract's acknowledgement of a command
// (id, status, traceId) with the revision the command made.
type configPublishView struct {
	ID       string             `json:"id"`
	Status   string             `json:"status"`
	TraceID  string             `json:"traceId,omitempty"`
	Revision configRevisionView `json:"revision"`
}

// Every field is required by the contract. Pointers tell a field that was
// left out, or sent as null, from an empty one: an empty expectedParent
// means "the scope has no revision yet", and that must be said, not implied.
type configPublishRequest struct {
	ScopeID        *string `json:"scopeId"`
	ExpectedParent *string `json:"expectedParent"`
	ManifestHash   *string `json:"manifestHash"`
	GitCommit      *string `json:"gitCommit"`
}

// Both fields are required. expectedParent is the head the caller saw: a
// scope with a revision to restore has one.
type configRollbackRequest struct {
	ExpectedParent   *string `json:"expectedParent"`
	TargetRevisionID *string `json:"targetRevisionId"`
}

func newConfigRevisionView(r configrepo.Revision) configRevisionView {
	view := configRevisionView{
		ID: tenant.FormatID(r.ID), TenantID: tenant.FormatID(r.TenantID), ScopeID: tenant.FormatID(r.ScopeID),
		Seq: r.Seq, GitCommit: r.GitCommit, ManifestHash: r.ManifestHash,
		PolicyVersion: r.PolicyVersion, KeyID: r.KeyID, Signature: base64.StdEncoding.EncodeToString(r.Signature),
		CreatedBy: tenant.FormatID(r.CreatedBy), CreatedAt: r.CreatedAt.UTC(), RestoresSeq: r.RestoresSeq,
	}
	// The first revision has no parent, and says so by saying nothing.
	if r.ParentID != (tenant.ID{}) {
		view.Parent = tenant.FormatID(r.ParentID)
	}
	return view
}

// isBundleUpload reports whether r is an upload of a configuration bundle,
// the one request with a large body.
func isBundleUpload(r *http.Request) bool {
	return r.Method == http.MethodPost &&
		strings.HasPrefix(r.URL.Path, "/v1/config/scopes/") && strings.HasSuffix(r.URL.Path, "/bundles")
}

func (h *handler) listConfigScopes(w http.ResponseWriter, r *http.Request) {
	scopes, err := h.config.ListScopes(r.Context(), principalOf(r).Scope())
	if err != nil {
		h.fail(w, r, err)
		return
	}
	p := principalOf(r)
	out := configScopeList{TenantID: tenant.FormatID(p.TenantID), UserID: tenant.FormatID(p.UserID), Items: make([]configScopeView, 0, len(scopes))}
	for _, sc := range scopes {
		view := configScopeView{ID: tenant.FormatID(sc.ID), Kind: sc.Kind, CanPublish: sc.CanPublish}
		if sc.Head != nil {
			head := newConfigRevisionView(*sc.Head)
			view.Head = &head
		}
		out.Items = append(out.Items, view)
	}
	writeJSON(w, http.StatusOK, out)
}

// uploadConfigBundle receives a Git bundle with one commit. The commit is
// checked and, if it passes, waits to be published.
func (h *handler) uploadConfigBundle(w http.ResponseWriter, r *http.Request) {
	scopeID, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		writeError(w, r, http.StatusNotFound, "not_found", "No such resource.", false)
		return
	}
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/octet-stream" {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "Content-Type must be application/octet-stream.", false)
		return
	}
	// A recorder in a test has no deadlines to move; a server does.
	control := http.NewResponseController(w)
	_ = control.SetReadDeadline(time.Now().Add(bundleTimeout))
	_ = control.SetWriteDeadline(time.Now().Add(answerTimeout))

	staged, err := h.config.Upload(r.Context(), principalOf(r).Scope(), scopeID, r.Body)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, configUploadView{
		GitCommit: staged.Commit, ManifestHash: staged.ManifestHash, PolicyVersion: staged.PolicyVersion,
		Files: staged.Files, ExpiresAt: staged.ExpiresAt().UTC(),
	})
}

// publishConfig makes an uploaded commit the next revision of its scope,
// by compare-and-swap on the scope's head.
func (h *handler) publishConfig(w http.ResponseWriter, r *http.Request) {
	var req configPublishRequest
	mutation, ok := decodeMutation(w, r, &req)
	if !ok {
		return
	}
	if req.ScopeID == nil || req.ExpectedParent == nil || req.ManifestHash == nil || req.GitCommit == nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "scopeId, expectedParent, manifestHash and gitCommit are required.", false)
		return
	}
	scopeID, ok := parseID(*req.ScopeID)
	if !ok {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "scopeId must be an id.", false)
		return
	}
	in := configrepo.PublishInput{ScopeID: scopeID, ManifestHash: *req.ManifestHash, GitCommit: *req.GitCommit}
	if *req.ExpectedParent != "" {
		if in.ExpectedParent, ok = parseID(*req.ExpectedParent); !ok {
			writeError(w, r, http.StatusBadRequest, "invalid_request", "expectedParent must be a revision id, or empty for the first revision.", false)
			return
		}
	}
	// The answer may wait for the checks, as that to an upload does.
	control := http.NewResponseController(w)
	_ = control.SetWriteDeadline(time.Now().Add(answerTimeout))

	revision, replayed, err := h.config.Publish(r.Context(), principalOf(r).Scope(), mutation, in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if replayed {
		w.Header().Set(replayedHeader, "true")
	}
	traceID, _ := r.Context().Value(traceKey).(string)
	// 202 is the draft contract's answer to a command. Nothing is left to
	// wait for: the revision is published when this is sent.
	writeJSON(w, http.StatusAccepted, configPublishView{
		ID: tenant.FormatID(revision.ID), Status: "published", TraceID: traceID, Revision: newConfigRevisionView(revision),
	})
}

// rollbackConfig makes what an earlier revision of a scope holds its next
// revision, by compare-and-swap on the scope's head (ADR-017). The server
// makes the commit and checks it as it checks an uploaded one.
func (h *handler) rollbackConfig(w http.ResponseWriter, r *http.Request) {
	scopeID, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		writeError(w, r, http.StatusNotFound, "not_found", "No such resource.", false)
		return
	}
	// A confirmation in another tab may predate a change of the shared cookie.
	// This precondition can only reject. Identity always comes from the session.
	if ids := r.Header.Values("X-Expected-User-Id"); len(ids) > 0 && (len(ids) != 1 || ids[0] != tenant.FormatID(principalOf(r).UserID)) {
		writeError(w, r, http.StatusConflict, "session_moved", "The session has changed.", false)
		return
	}
	var req configRollbackRequest
	mutation, ok := decodeMutation(w, r, &req)
	if !ok {
		return
	}
	if req.ExpectedParent == nil || req.TargetRevisionID == nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "expectedParent and targetRevisionId are required.", false)
		return
	}
	in := configrepo.RollbackInput{ScopeID: scopeID}
	if in.ExpectedParent, ok = parseID(*req.ExpectedParent); !ok {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "expectedParent must be a revision id.", false)
		return
	}
	if in.TargetID, ok = parseID(*req.TargetRevisionID); !ok {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "targetRevisionId must be a revision id.", false)
		return
	}
	// The answer waits for the checks, as that to an upload does.
	control := http.NewResponseController(w)
	_ = control.SetWriteDeadline(time.Now().Add(answerTimeout))

	revision, replayed, err := h.config.Rollback(r.Context(), principalOf(r).Scope(), mutation, in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if replayed {
		w.Header().Set(replayedHeader, "true")
	}
	traceID, _ := r.Context().Value(traceKey).(string)
	writeJSON(w, http.StatusAccepted, configPublishView{
		ID: tenant.FormatID(revision.ID), Status: "published", TraceID: traceID, Revision: newConfigRevisionView(revision),
	})
}

func (h *handler) listRevisions(w http.ResponseWriter, r *http.Request) {
	// Without a scope the caller's own is listed.
	var scopeID tenant.ID
	if raw := r.URL.Query().Get("scopeId"); raw != "" {
		var ok bool
		if scopeID, ok = parseID(raw); !ok {
			writeError(w, r, http.StatusBadRequest, "invalid_request", "scopeId must be an id.", false)
			return
		}
	}
	after, limit, ok := parsePage(w, r)
	if !ok {
		return
	}
	revisions, next, err := h.config.ListRevisions(r.Context(), principalOf(r).Scope(), scopeID, after, limit)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := configRevisionList{Items: make([]configRevisionView, 0, len(revisions)), NextCursor: encodeCursor(next)}
	for _, revision := range revisions {
		out.Items = append(out.Items, newConfigRevisionView(revision))
	}
	writeJSON(w, http.StatusOK, out)
}

type configFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

func (h *handler) revisionFiles(w http.ResponseWriter, r *http.Request) {
	id, valid := parseID(chi.URLParam(r, "id"))
	scopeID, ok := parseID(r.URL.Query().Get("scopeId"))
	if !valid || !ok {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "A revision id and scopeId are required.", false)
		return
	}
	entries, err := h.config.RevisionFiles(r.Context(), principalOf(r).Scope(), scopeID, id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	files := make([]configFile, 0, len(entries))
	for _, e := range entries {
		files = append(files, configFile{Path: e.Path, SHA256: e.SHA256})
	}
	writeJSON(w, http.StatusOK, struct {
		Items []configFile `json:"items"`
	}{files})
}
