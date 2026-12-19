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
	ListScopes(ctx context.Context, s tenant.Scope) ([]configrepo.Scope, error)
	Upload(ctx context.Context, s tenant.Scope, scopeID tenant.ID, bundle io.Reader) (configrepo.Staged, error)
	Publish(ctx context.Context, s tenant.Scope, m tenant.Mutation, in configrepo.PublishInput) (configrepo.Revision, bool, error)
	ListRevisions(ctx context.Context, s tenant.Scope, scopeID, after tenant.ID, limit int) ([]configrepo.Revision, tenant.ID, error)
}

// An upload may take this long to arrive and to be checked. The server's
// own timeouts are for small JSON requests.
const bundleTimeout = 3 * time.Minute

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
	Items []configScopeView `json:"items"`
}

type configUploadView struct {
	GitCommit     string    `json:"gitCommit"`
	ManifestHash  string    `json:"manifestHash"`
	PolicyVersion string    `json:"policyVersion"`
	Files         int       `json:"files"`
	ExpiresAt     time.Time `json:"expiresAt"`
}

type configPublishRequest struct {
	ScopeID        string `json:"scopeId"`
	ExpectedParent string `json:"expectedParent"`
	ManifestHash   string `json:"manifestHash"`
	GitCommit      string `json:"gitCommit"`
}

func newConfigRevisionView(r configrepo.Revision) configRevisionView {
	return configRevisionView{
		ID: tenant.FormatID(r.ID), TenantID: tenant.FormatID(r.TenantID), ScopeID: tenant.FormatID(r.ScopeID),
		Seq: r.Seq, Parent: tenant.FormatID(r.ParentID), GitCommit: r.GitCommit, ManifestHash: r.ManifestHash,
		PolicyVersion: r.PolicyVersion, KeyID: r.KeyID, Signature: base64.StdEncoding.EncodeToString(r.Signature),
		CreatedBy: tenant.FormatID(r.CreatedBy), CreatedAt: r.CreatedAt.UTC(),
	}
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
	out := configScopeList{Items: make([]configScopeView, 0, len(scopes))}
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
	scopeID, ok := parseID(chi.URLParam(r, "scopeId"))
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
	_ = control.SetWriteDeadline(time.Now().Add(bundleTimeout))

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
	scopeID, ok := parseID(req.ScopeID)
	if !ok {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "scopeId must be an id.", false)
		return
	}
	in := configrepo.PublishInput{ScopeID: scopeID, ManifestHash: req.ManifestHash, GitCommit: req.GitCommit}
	if req.ExpectedParent != "" {
		if in.ExpectedParent, ok = parseID(req.ExpectedParent); !ok {
			writeError(w, r, http.StatusBadRequest, "invalid_request", "expectedParent must be a revision id, or empty for the first revision.", false)
			return
		}
	}
	control := http.NewResponseController(w)
	_ = control.SetWriteDeadline(time.Now().Add(bundleTimeout))

	revision, replayed, err := h.config.Publish(r.Context(), principalOf(r).Scope(), mutation, in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeCreated(w, newConfigRevisionView(revision), replayed)
}

func (h *handler) listRevisions(w http.ResponseWriter, r *http.Request) {
	scopeID, ok := parseID(r.URL.Query().Get("scopeId"))
	if !ok {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "scopeId must be an id.", false)
		return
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
