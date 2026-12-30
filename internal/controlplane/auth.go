package controlplane

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/events"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

const (
	maxBodyBytes = 64 << 10

	// The __Host- prefix makes browsers refuse the cookie unless it is
	// Secure, has Path=/ and no Domain. It cannot be used over plain HTTP.
	secureCookieName   = "__Host-aeos_session"
	loopbackCookieName = "aeos_session"
)

type handler struct {
	identity     IdentityService
	tenants      TenantService
	workers      WorkerService
	config       ConfigService
	events       EventService
	gatewayPin   string
	policy       authz.Policy
	log          *slog.Logger
	cookieSecure bool

	keepalive         time.Duration
	writeTimeout      time.Duration
	maxStreams        int
	maxStreamsPerUser int
	streams           streamCounter
}

type contextKey int

const (
	traceKey contextKey = iota
	principalKey
	// sessionLookKey: when the look at the session of a request for the
	// stream of events began (sessionLookTime).
	sessionLookKey
)

// errorBody is the Error schema of the API contract.
type errorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	TraceID   string `json:"traceId"`
	Retryable bool   `json:"retryable"`
	// Violations says which rules a refused configuration revision broke
	// and where. It never repeats the content.
	Violations []configrepo.Violation `json:"violations,omitempty"`
}

func writeError(w http.ResponseWriter, r *http.Request, status int, code, message string, retryable bool) {
	traceID, _ := r.Context().Value(traceKey).(string)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorBody{Code: code, Message: message, TraceID: traceID, Retryable: retryable})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// --- middleware --------------------------------------------------------------

// trace gives the request an id, returned as traceId in errors, and logs the
// outcome. It logs the route pattern, never the body, a cookie or a header.
func (h *handler) trace(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, finish := telemetry.Request(r.Context(), h.log)
		defer finish()
		traceID := telemetry.ID(ctx)
		// What this request changes says so in its events.
		r = r.WithContext(events.WithTraceID(context.WithValue(ctx, traceKey, traceID), traceID))
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		start := time.Now()
		next.ServeHTTP(ww, r)
		h.log.Info("request",
			"traceId", traceID,
			"method", telemetry.Method(r.Method),
			"route", chi.RouteContext(r.Context()).RoutePattern(),
			"status", ww.Status(),
			"durationMs", time.Since(start).Milliseconds())
	})
}

func (h *handler) recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				traceID, _ := r.Context().Value(traceKey).(string)
				h.log.Error("panic", "traceId", traceID)
				writeError(w, r, http.StatusInternalServerError, "internal", "Internal error.", false)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

// sameOrigin rejects state-changing requests that a browser sends from
// another origin (CSRF). No origin is trusted: the web UI reaches the API
// through the same origin. Requests from non-browser clients carry neither
// Sec-Fetch-Site nor Origin and pass; they still need a session.
func (h *handler) sameOrigin(next http.Handler) http.Handler {
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, r, http.StatusForbidden, "cross_origin_rejected", "Cross-origin requests are not accepted.", false)
	}))
	return protection.Handler(next)
}

// limitBody bounds what a request may send. A configuration bundle is the
// one large body; the store counts it against its own limit, which is
// lower than this one, so that the answer is the store's.
func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limit := int64(maxBodyBytes)
		if isBundleUpload(r) {
			limit = configrepo.MaxBundleBytes + maxBodyBytes
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		next.ServeHTTP(w, r)
	})
}

func (h *handler) requireSession(next http.Handler) http.Handler {
	return h.requireSessionBy(h.identity.Authenticate)(next)
}

// requireSessionBy requires a session that resolve accepts: Authenticate
// for a request a person made, Check for one that must not count as use.
func (h *handler) requireSessionBy(resolve func(context.Context, string) (identity.Principal, error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return h.sessionRequired(resolve, next)
	}
}

func (h *handler) sessionRequired(resolve func(context.Context, string) (identity.Principal, error), next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(h.cookieName())
		if err != nil {
			writeError(w, r, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.", false)
			return
		}
		principal, err := resolve(r.Context(), cookie.Value)
		if errors.Is(err, identity.ErrUnauthenticated) {
			// The cookie is not cleared here. A tenant switch replaces
			// the session, and a request that was still on its way with
			// the old cookie would otherwise delete the new one when its
			// 401 arrives after the switch. A dead cookie is harmless:
			// its token resolves to nothing.
			writeError(w, r, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.", false)
			return
		}
		if err != nil {
			h.fail(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), principalKey, principal)))
	})
}

// --- handlers ----------------------------------------------------------------

type setupRequest struct {
	Code        string `json:"code"`
	LoginName   string `json:"loginName"`
	DisplayName string `json:"displayName"`
	Passphrase  string `json:"passphrase"`
}

type loginRequest struct {
	LoginName  string `json:"loginName"`
	Passphrase string `json:"passphrase"`
}

type sessionResponse struct {
	User      sessionUser   `json:"user"`
	Tenant    sessionTenant `json:"tenant"`
	Role      string        `json:"role"`
	ExpiresAt time.Time     `json:"expiresAt"`
}

type sessionUser struct {
	ID          string `json:"id"`
	LoginName   string `json:"loginName,omitempty"`
	DisplayName string `json:"displayName"`
}

type sessionTenant struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

func newSessionResponse(p identity.Principal) sessionResponse {
	return sessionResponse{
		User:      sessionUser{ID: tenant.FormatID(p.UserID), LoginName: p.LoginName, DisplayName: p.DisplayName},
		Tenant:    sessionTenant{ID: tenant.FormatID(p.TenantID), Name: p.TenantName, Type: p.TenantType},
		Role:      p.Role,
		ExpiresAt: p.ExpiresAt.UTC(),
	}
}

func (h *handler) setup(w http.ResponseWriter, r *http.Request) {
	var req setupRequest
	if !decode(w, r, &req) {
		return
	}
	session, err := h.identity.RedeemSetupCode(r.Context(), identity.SetupInput{
		Code: req.Code, LoginName: req.LoginName, DisplayName: req.DisplayName, Passphrase: req.Passphrase,
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	h.setCookie(w, session)
	writeJSON(w, http.StatusOK, newSessionResponse(session.Principal))
}

func (h *handler) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !decode(w, r, &req) {
		return
	}
	session, err := h.identity.Login(r.Context(), req.LoginName, req.Passphrase)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	h.setCookie(w, session)
	writeJSON(w, http.StatusOK, newSessionResponse(session.Principal))
}

func (h *handler) logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(h.cookieName())
	if err == nil {
		if err := h.identity.Logout(r.Context(), cookie.Value); err != nil {
			h.fail(w, r, err)
			return
		}
	}
	h.clearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) session(w http.ResponseWriter, r *http.Request) {
	principal, _ := r.Context().Value(principalKey).(identity.Principal)
	writeJSON(w, http.StatusOK, newSessionResponse(principal))
}

// fail maps an identity error to the contract. Messages never repeat input.
func (h *handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	var input *identity.InputError
	var tenantInput *tenant.InputError
	var rejection *configrepo.RejectedError
	var bodyTooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &input):
		writeError(w, r, http.StatusBadRequest, "invalid_request", input.Field+" "+input.Reason+".", false)
	case errors.As(err, &tenantInput):
		writeError(w, r, http.StatusBadRequest, "invalid_request", tenantInput.Field+" "+tenantInput.Reason+".", false)
	case errors.Is(err, authz.ErrForbidden):
		writeError(w, r, http.StatusForbidden, "forbidden", "Your role in this tenant does not allow this.", false)
	case errors.Is(err, tenant.ErrNotFound), errors.Is(err, identity.ErrTenantNotFound):
		writeError(w, r, http.StatusNotFound, "not_found", "No such resource.", false)
	case errors.Is(err, tenant.ErrNameTaken):
		writeError(w, r, http.StatusConflict, "conflict", "The name is already in use.", false)
	case errors.Is(err, tenant.ErrKeyReused):
		writeError(w, r, http.StatusConflict, "idempotency_key_reused", "The Idempotency-Key was already used for a different request.", false)
	case errors.Is(err, enrollment.ErrInvalidCode):
		writeError(w, r, http.StatusUnauthorized, "invalid_enrollment_code", "The enrollment code is invalid, expired or already used.", false)
	case errors.Is(err, enrollment.ErrKeyReused):
		writeError(w, r, http.StatusConflict, "public_key_reused", "The key in the signing request already has a certificate. Make a new key.", false)
	case errors.Is(err, enrollment.ErrTooManyCodes):
		writeError(w, r, http.StatusTooManyRequests, "too_many_enrollment_codes", "Too many enrollment codes are waiting to be used. Use one or wait until they expire.", true)
	case errors.As(err, &rejection):
		traceID, _ := r.Context().Value(traceKey).(string)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = json.NewEncoder(w).Encode(errorBody{
			Code: "config_rejected", Message: "The revision breaks the rules for configuration. See violations.",
			TraceID: traceID, Violations: rejection.Violations,
		})
	case errors.Is(err, configrepo.ErrParentMismatch):
		writeError(w, r, http.StatusConflict, "parent_mismatch", "The revision is not built on the head of the scope. Read the head and build on it.", false)
	case errors.Is(err, configrepo.ErrUnknownCommit):
		writeError(w, r, http.StatusUnprocessableEntity, "unknown_commit", "No such commit is waiting to be published. Upload its bundle first.", false)
	case errors.Is(err, configrepo.ErrUnknownRevision):
		writeError(w, r, http.StatusUnprocessableEntity, "unknown_revision", "No such revision in the scope.", false)
	case errors.Is(err, configrepo.ErrNothingToRestore):
		writeError(w, r, http.StatusUnprocessableEntity, "nothing_to_restore", "The scope already holds what that revision holds.", false)
	case errors.Is(err, configrepo.ErrManifestMismatch):
		writeError(w, r, http.StatusUnprocessableEntity, "manifest_mismatch", "manifestHash is not the SHA-256 of the manifest in the commit.", false)
	case errors.Is(err, configrepo.ErrPolicyChanged):
		writeError(w, r, http.StatusUnprocessableEntity, "policy_changed", "The rules changed since the commit was checked. Upload its bundle again.", false)
	case errors.Is(err, configrepo.ErrTooLarge), errors.As(err, &bodyTooLarge):
		writeError(w, r, http.StatusRequestEntityTooLarge, "bundle_too_large", "The bundle is larger than the limit.", false)
	case errors.Is(err, configrepo.ErrBusy):
		writeError(w, r, http.StatusServiceUnavailable, "unavailable", "The server is busy. Try again.", true)
	case errors.Is(err, configrepo.ErrRevisionUnverified):
		// Not something another try puts right.
		traceID, _ := r.Context().Value(traceKey).(string)
		// Which check failed is in the text only, and the text is not
		// logged (ADR-024 decision 35): the config.unverified audit record
		// names the check.
		h.log.Error("request failed", "traceId", traceID, "errorClass", telemetry.Class(err), "code", "revision_unverified")
		writeError(w, r, http.StatusServiceUnavailable, "revision_unverified", "The server could not verify this revision and does not show it. Trying again will not help.", false)
	case errors.Is(err, configrepo.ErrIncomplete):
		writeError(w, r, http.StatusBadRequest, "invalid_request", "The bundle did not arrive whole. Send it again.", true)
	case errors.Is(err, identity.ErrInvalidSetupCode):
		writeError(w, r, http.StatusUnauthorized, "invalid_setup_code", "The setup code is invalid, expired or already used.", false)
	case errors.Is(err, identity.ErrInvalidCredentials):
		writeError(w, r, http.StatusUnauthorized, "invalid_credentials", "The login name or passphrase is wrong, or sign-in for this name is paused after repeated failures.", false)
	case errors.Is(err, identity.ErrBusy):
		writeError(w, r, http.StatusServiceUnavailable, "unavailable", "The server is busy. Try again.", true)
	case errors.Is(err, identity.ErrUnauthenticated):
		writeError(w, r, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.", false)
	default:
		traceID, _ := r.Context().Value(traceKey).(string)
		// A peer going away cancels the request. The server gives its
		// own shutdown cut a distinct cause and marks HTTP/2 write resets.
		class := telemetry.Class(err)
		level := slog.LevelError
		if class == "cancelled" && context.Cause(r.Context()) == context.Canceled && !writeLimitExpired(r.Context()) {
			level = slog.LevelInfo
		}
		attrs := []any{"traceId", traceID, "errorClass", class}
		attrs = append(attrs, configrepo.NotScanned(err)...)
		h.log.Log(r.Context(), level, "request failed", attrs...)
		writeError(w, r, http.StatusServiceUnavailable, "unavailable", "The request could not be completed. Try again.", true)
	}
}

// decode reads one JSON object with known fields only. On failure it writes
// the error response and returns false.
func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	_, ok := readJSON(w, r, dst)
	return ok
}

// --- cookie --------------------------------------------------------------------

func (h *handler) cookieName() string {
	if h.cookieSecure {
		return secureCookieName
	}
	return loopbackCookieName
}

func (h *handler) setCookie(w http.ResponseWriter, s identity.Session) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.cookieName(),
		Value:    s.Token,
		Path:     "/",
		MaxAge:   int(time.Until(s.ExpiresAt).Seconds()),
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *handler) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.cookieName(),
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}
