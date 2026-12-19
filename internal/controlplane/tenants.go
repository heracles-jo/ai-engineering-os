package controlplane

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// TenantService is what the HTTP layer needs from tenant-scoped data.
// *tenant.Service implements it. Every Scope passed to it comes from the
// authenticated session, never from the request.
type TenantService interface {
	ListTenants(ctx context.Context, userID tenant.ID) ([]tenant.Membership, error)
	CreateOrganization(ctx context.Context, s tenant.Scope, m tenant.Mutation, name string) (tenant.Membership, bool, error)
	ListProjects(ctx context.Context, s tenant.Scope, after tenant.ID, limit int) ([]tenant.Project, tenant.ID, error)
	GetProject(ctx context.Context, s tenant.Scope, id tenant.ID) (tenant.Project, error)
	CreateProject(ctx context.Context, s tenant.Scope, m tenant.Mutation, name, classification string) (tenant.Project, bool, error)
}

const (
	defaultPageSize = 50
	// Set on a response that repeats the stored result of an earlier
	// request with the same Idempotency-Key.
	replayedHeader = "Idempotency-Replayed"
)

type tenantView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	Role string `json:"role"`
}

type tenantList struct {
	Items []tenantView `json:"items"`
}

type projectView struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Classification string    `json:"classification"`
	Version        int64     `json:"version"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type projectList struct {
	Items      []projectView `json:"items"`
	NextCursor string        `json:"nextCursor,omitempty"`
}

type tenantCreateRequest struct {
	Name string `json:"name"`
}

type projectCreateRequest struct {
	Name           string `json:"name"`
	Classification string `json:"classification"`
}

func newTenantView(m tenant.Membership) tenantView {
	return tenantView{ID: tenant.FormatID(m.TenantID), Name: m.Name, Type: m.Type, Role: m.Role}
}

func newProjectView(p tenant.Project) projectView {
	return projectView{
		ID: tenant.FormatID(p.ID), Name: p.Name, Classification: p.Classification, Version: p.Version,
		CreatedAt: p.CreatedAt.UTC(), UpdatedAt: p.UpdatedAt.UTC(),
	}
}

// principalOf returns the caller. It is only called behind requireSession.
func principalOf(r *http.Request) identity.Principal {
	p, _ := r.Context().Value(principalKey).(identity.Principal)
	return p
}

// allow checks the role policy and writes 403 when it refuses.
func (h *handler) allow(w http.ResponseWriter, r *http.Request, action authz.Action) bool {
	if err := authz.Check(h.policy, principalOf(r).Role, action); err != nil {
		h.fail(w, r, err)
		return false
	}
	return true
}

func (h *handler) listTenants(w http.ResponseWriter, r *http.Request) {
	memberships, err := h.tenants.ListTenants(r.Context(), principalOf(r).UserID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := tenantList{Items: make([]tenantView, 0, len(memberships))}
	for _, m := range memberships {
		out.Items = append(out.Items, newTenantView(m))
	}
	writeJSON(w, http.StatusOK, out)
}

// createTenant creates an organization. Any signed-in user may: the new
// tenant is their own, and nothing of the current tenant is touched.
func (h *handler) createTenant(w http.ResponseWriter, r *http.Request) {
	var req tenantCreateRequest
	mutation, ok := decodeMutation(w, r, &req)
	if !ok {
		return
	}
	created, replayed, err := h.tenants.CreateOrganization(r.Context(), principalOf(r).Scope(), mutation, req.Name)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeCreated(w, newTenantView(created), replayed)
}

// switchTenant moves the session to another tenant of the caller. The old
// session ends and the cookie is replaced. The tenant is named in the path,
// like any resource: naming it grants nothing, membership does.
func (h *handler) switchTenant(w http.ResponseWriter, r *http.Request) {
	target, ok := parseID(chi.URLParam(r, "id"))
	cookie, err := r.Cookie(h.cookieName())
	if !ok || err != nil {
		// An id that cannot exist is answered like one that does not.
		writeError(w, r, http.StatusNotFound, "not_found", "No such resource.", false)
		return
	}
	session, err := h.identity.SwitchTenant(r.Context(), cookie.Value, target)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	h.setCookie(w, session)
	writeJSON(w, http.StatusOK, newSessionResponse(session.Principal))
}

func (h *handler) listProjects(w http.ResponseWriter, r *http.Request) {
	if !h.allow(w, r, authz.ProjectRead) {
		return
	}
	after, limit, ok := parsePage(w, r)
	if !ok {
		return
	}
	projects, next, err := h.tenants.ListProjects(r.Context(), principalOf(r).Scope(), after, limit)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := projectList{Items: make([]projectView, 0, len(projects)), NextCursor: encodeCursor(next)}
	for _, p := range projects {
		out.Items = append(out.Items, newProjectView(p))
	}
	writeJSON(w, http.StatusOK, out)
}

// parsePage reads the limit and cursor of a list request. On failure it
// writes the error response and returns false. Every list has the same
// page size limit.
func parsePage(w http.ResponseWriter, r *http.Request) (after tenant.ID, limit int, ok bool) {
	limit = defaultPageSize
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > tenant.MaxPageSize {
			writeError(w, r, http.StatusBadRequest, "invalid_request", "limit must be 1 to "+strconv.Itoa(tenant.MaxPageSize)+".", false)
			return tenant.ID{}, 0, false
		}
		limit = n
	}
	if raw := r.URL.Query().Get("cursor"); raw != "" {
		decoded, err := base64.RawURLEncoding.DecodeString(raw)
		if err != nil || len(decoded) != len(after) {
			writeError(w, r, http.StatusBadRequest, "invalid_request", "cursor is not valid.", false)
			return tenant.ID{}, 0, false
		}
		copy(after[:], decoded)
	}
	return after, limit, true
}

// encodeCursor renders the id a list resumes after. Zero, the last page,
// is the empty string.
func encodeCursor(next tenant.ID) string {
	if next == (tenant.ID{}) {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(next[:])
}

func (h *handler) getProject(w http.ResponseWriter, r *http.Request) {
	if !h.allow(w, r, authz.ProjectRead) {
		return
	}
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		writeError(w, r, http.StatusNotFound, "not_found", "No such resource.", false)
		return
	}
	project, err := h.tenants.GetProject(r.Context(), principalOf(r).Scope(), id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newProjectView(project))
}

func (h *handler) createProject(w http.ResponseWriter, r *http.Request) {
	if !h.allow(w, r, authz.ProjectCreate) {
		return
	}
	var req projectCreateRequest
	mutation, ok := decodeMutation(w, r, &req)
	if !ok {
		return
	}
	created, replayed, err := h.tenants.CreateProject(r.Context(), principalOf(r).Scope(), mutation, req.Name, req.Classification)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeCreated(w, newProjectView(created), replayed)
}

func writeCreated(w http.ResponseWriter, body any, replayed bool) {
	if replayed {
		w.Header().Set(replayedHeader, "true")
	}
	writeJSON(w, http.StatusCreated, body)
}

// decodeMutation reads the body of a mutation and describes the request for
// idempotent replay. The key itself is validated by the service.
func decodeMutation(w http.ResponseWriter, r *http.Request, dst any) (tenant.Mutation, bool) {
	raw, ok := readJSON(w, r, dst)
	if !ok {
		return tenant.Mutation{}, false
	}
	return tenant.Mutation{
		Key:      r.Header.Get("Idempotency-Key"),
		Method:   r.Method,
		Path:     r.URL.Path,
		BodyHash: sha256.Sum256(raw),
	}, true
}

// readJSON reads one JSON object with known fields only into dst and returns
// the raw body. On failure it writes the error response and returns false.
func readJSON(w http.ResponseWriter, r *http.Request, dst any) ([]byte, bool) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "Content-Type must be application/json.", false)
		return nil, false
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "The body is not valid JSON for this operation.", false)
		return nil, false
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "The body is not valid JSON for this operation.", false)
		return nil, false
	}
	if _, err := dec.Token(); err != io.EOF {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "The body must be a single JSON object.", false)
		return nil, false
	}
	return raw, true
}

// parseID parses a UUID in canonical form.
func parseID(s string) (tenant.ID, bool) {
	var id tenant.ID
	if len(s) != 36 || s[8] != '-' || s[13] != '-' || s[18] != '-' || s[23] != '-' {
		return id, false
	}
	compact := s[0:8] + s[9:13] + s[14:18] + s[19:23] + s[24:36]
	if _, err := hex.Decode(id[:], []byte(compact)); err != nil || id == (tenant.ID{}) {
		return tenant.ID{}, false
	}
	return id, true
}
