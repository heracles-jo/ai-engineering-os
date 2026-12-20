package controlplane

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// WorkerService is what the HTTP layer needs from Worker enrollment.
// *enrollment.Service implements it. Every Scope passed to it comes from
// the authenticated session; Enroll takes none, because a Worker has no
// session and its one-time code is the authority.
type WorkerService interface {
	IssueCode(ctx context.Context, s tenant.Scope, name string) (enrollment.Code, error)
	Enroll(ctx context.Context, code, csr string) (enrollment.Enrollment, error)
	List(ctx context.Context, s tenant.Scope, after tenant.ID, limit int) ([]enrollment.Worker, tenant.ID, error)
	Revoke(ctx context.Context, s tenant.Scope, m tenant.Mutation, id tenant.ID) (enrollment.Worker, bool, error)
}

type workerView struct {
	ID          string `json:"id"`
	TenantID    string `json:"tenantId"`
	Name        string `json:"name"`
	Status      string `json:"status"`
	OwnerUserID string `json:"ownerUserId"`
	// Connected says whether the Worker holds a stream to the gateway now.
	Connected       bool       `json:"connected"`
	CreatedAt       time.Time  `json:"createdAt"`
	RevokedAt       *time.Time `json:"revokedAt,omitempty"`
	LastSeenAt      *time.Time `json:"lastSeenAt,omitempty"`
	CertFingerprint string     `json:"certFingerprint,omitempty"`
	CertExpiresAt   *time.Time `json:"certExpiresAt,omitempty"`
	// What the Worker said about itself when it last connected.
	ProtocolVersion string   `json:"protocolVersion,omitempty"`
	WorkerVersion   string   `json:"workerVersion,omitempty"`
	OSArch          string   `json:"osArch,omitempty"`
	CapabilityIDs   []string `json:"capabilityIds,omitempty"`
	// Where the Worker says it stands on each configuration scope the
	// caller reaches (ADR-015).
	Config []workerConfigView `json:"config,omitempty"`
}

// workerConfigView is what a Worker reported of one scope. A claim of the
// Worker: nothing here was checked against its directory.
type workerConfigView struct {
	ScopeID           string `json:"scopeId"`
	Kind              string `json:"kind"`
	Status            string `json:"status"`
	AppliedRevisionID string `json:"appliedRevisionId,omitempty"`
	AppliedSeq        int64  `json:"appliedSeq,omitempty"`
	FailedRevisionID  string `json:"failedRevisionId,omitempty"`
	ReasonCode        string `json:"reasonCode,omitempty"`
	DriftCount        int    `json:"driftCount"`
	// What of the directory is not in the scope yet (ADR-016).
	PendingCount  int                  `json:"pendingCount"`
	ConflictCount int                  `json:"conflictCount"`
	UnsyncedCount int                  `json:"unsyncedCount"`
	Conflicts     []workerConflictView `json:"conflicts,omitempty"`
	ReportedAt    time.Time            `json:"reportedAt"`
}

// workerConflictView is one file that conflicts: its path and three
// hashes, never content.
type workerConflictView struct {
	Path   string `json:"path"`
	Base   string `json:"baseSha256"`
	Mine   string `json:"mineSha256"`
	Theirs string `json:"theirsSha256"`
}

func newWorkerConfigViews(states []configrepo.WorkerState) []workerConfigView {
	out := make([]workerConfigView, 0, len(states))
	for _, st := range states {
		view := workerConfigView{
			ScopeID: tenant.FormatID(st.ScopeID), Kind: st.Kind, Status: st.Status,
			AppliedRevisionID: tenant.FormatID(st.AppliedRevisionID), AppliedSeq: st.AppliedSeq,
			FailedRevisionID: tenant.FormatID(st.FailedRevisionID), ReasonCode: st.ReasonCode,
			DriftCount: st.DriftCount, ReportedAt: st.ReportedAt.UTC(),
			PendingCount: st.PendingCount, ConflictCount: st.ConflictCount, UnsyncedCount: st.UnsyncedCount,
		}
		for _, c := range st.Conflicts {
			view.Conflicts = append(view.Conflicts, workerConflictView{Path: c.Path, Base: c.Base, Mine: c.Mine, Theirs: c.Theirs})
		}
		out = append(out, view)
	}
	return out
}

type workerList struct {
	Items      []workerView `json:"items"`
	NextCursor string       `json:"nextCursor,omitempty"`
}

type enrollmentCodeRequest struct {
	Name string `json:"name"`
}

type enrollmentCodeView struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expiresAt"`
	// Public: the fingerprint the Worker checks the gateway against.
	ServerFingerprint string `json:"serverFingerprint,omitempty"`
}

type enrollRequest struct {
	Code string `json:"code"`
	CSR  string `json:"csr"`
}

type enrollView struct {
	Worker         workerView `json:"worker"`
	Certificate    string     `json:"certificate"`
	CACertificates string     `json:"caCertificates"`
	ExpiresAt      time.Time  `json:"expiresAt"`
}

func newWorkerView(w enrollment.Worker) workerView {
	view := workerView{
		ID: tenant.FormatID(w.ID), TenantID: tenant.FormatID(w.TenantID), Name: w.Name, Status: w.Status,
		OwnerUserID: tenant.FormatID(w.OwnerUserID), CreatedAt: w.CreatedAt.UTC(), CertFingerprint: w.CertFingerprint,
		Connected: w.Connected, ProtocolVersion: w.ProtocolVersion, WorkerVersion: w.WorkerVersion, OSArch: w.OSArch,
		CapabilityIDs: w.CapabilityIDs,
	}
	if w.LastSeenAt != nil {
		at := w.LastSeenAt.UTC()
		view.LastSeenAt = &at
	}
	if w.RevokedAt != nil {
		at := w.RevokedAt.UTC()
		view.RevokedAt = &at
	}
	if w.CertNotAfter != nil {
		at := w.CertNotAfter.UTC()
		view.CertExpiresAt = &at
	}
	return view
}

// createEnrollmentCode issues the one-time code that enrolls one Worker of
// the caller. The code is in this response and nowhere else, which is why
// the operation takes no Idempotency-Key: a stored response would keep the
// code. Asking twice gives two codes; each expires on its own.
func (h *handler) createEnrollmentCode(w http.ResponseWriter, r *http.Request) {
	if !h.allow(w, r, authz.WorkerEnroll) {
		return
	}
	var req enrollmentCodeRequest
	if !decode(w, r, &req) {
		return
	}
	code, err := h.workers.IssueCode(r.Context(), principalOf(r).Scope(), req.Name)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, enrollmentCodeView{Code: code.Code, ExpiresAt: code.ExpiresAt.UTC(), ServerFingerprint: h.gatewayPin})
}

// enrollWorker is called by a Worker, without a session. The tenant and the
// owner come from the code, never from the request.
func (h *handler) enrollWorker(w http.ResponseWriter, r *http.Request) {
	var req enrollRequest
	if !decode(w, r, &req) {
		return
	}
	enrolled, err := h.workers.Enroll(r.Context(), req.Code, req.CSR)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, enrollView{
		Worker:         newWorkerView(enrolled.Worker),
		Certificate:    string(enrolled.Certificate.PEM()),
		CACertificates: string(enrolled.CABundlePEM),
		ExpiresAt:      enrolled.Certificate.NotAfter.UTC(),
	})
}

func (h *handler) listWorkers(w http.ResponseWriter, r *http.Request) {
	if !h.allow(w, r, authz.WorkerEnroll) {
		return
	}
	after, limit, ok := parsePage(w, r)
	if !ok {
		return
	}
	workers, next, err := h.workers.List(r.Context(), principalOf(r).Scope(), after, limit)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	// What each Worker says of the configuration, where there is a
	// configuration store and the caller may read it.
	var states map[tenant.ID][]configrepo.WorkerState
	if h.config != nil && len(workers) > 0 {
		ids := make([]tenant.ID, len(workers))
		for i, worker := range workers {
			ids[i] = worker.ID
		}
		states, err = h.config.WorkerStates(r.Context(), principalOf(r).Scope(), ids)
		if err != nil && !errors.Is(err, authz.ErrForbidden) {
			h.fail(w, r, err)
			return
		}
	}
	out := workerList{Items: make([]workerView, 0, len(workers)), NextCursor: encodeCursor(next)}
	for _, worker := range workers {
		view := newWorkerView(worker)
		if reported := states[worker.ID]; len(reported) > 0 {
			view.Config = newWorkerConfigViews(reported)
		}
		out.Items = append(out.Items, view)
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *handler) revokeWorker(w http.ResponseWriter, r *http.Request) {
	if !h.allow(w, r, authz.WorkerEnroll) {
		return
	}
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		writeError(w, r, http.StatusNotFound, "not_found", "No such resource.", false)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil || len(body) != 0 {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "This operation takes no body.", false)
		return
	}
	mutation := tenant.Mutation{
		Key:      r.Header.Get("Idempotency-Key"),
		Method:   r.Method,
		Path:     r.URL.Path,
		BodyHash: sha256.Sum256(nil),
	}
	worker, replayed, err := h.workers.Revoke(r.Context(), principalOf(r).Scope(), mutation, id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if replayed {
		w.Header().Set(replayedHeader, "true")
	}
	writeJSON(w, http.StatusOK, newWorkerView(worker))
}
