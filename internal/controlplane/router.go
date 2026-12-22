// Package controlplane holds the HTTP surface of the control plane.
//
// It serves liveness, readiness, local sign-in and the session resource
// (P1-005A), tenants and projects (P1-005B), Worker enrollment (P1-001A)
// versioned configuration (P1-002) and the stream of events (P1-004A). The Worker stream is not here: it is gRPC on its own listener
// (internal/gateway, P1-001B). Every other /v1 path
// answers 401 without a session and 404 with one: an operation that is not
// implemented is absent, not half present. Paths outside /v1 and the probes
// are the console's (internal/webui, P1-004D), when the router is given one.
package controlplane

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/version"
)

// IdentityService is what the HTTP layer needs from sign-in and sessions.
// *identity.Service implements it.
type IdentityService interface {
	Ready(ctx context.Context) error
	RedeemSetupCode(ctx context.Context, in identity.SetupInput) (identity.Session, error)
	Login(ctx context.Context, loginName, passphrase string) (identity.Session, error)
	Authenticate(ctx context.Context, token string) (identity.Principal, error)
	// Check is Authenticate that does not count as use of the session.
	Check(ctx context.Context, token string) (identity.Principal, error)
	Logout(ctx context.Context, token string) error
	SwitchTenant(ctx context.Context, token string, tenantID tenant.ID) (identity.Session, error)
}

// Options configures the router.
type Options struct {
	Identity IdentityService
	// Tenants serves tenants and projects. Without it those paths are absent.
	Tenants TenantService
	// Workers serves Worker enrollment. Without it those paths are absent.
	Workers WorkerService
	// Config serves versioned configuration. Without it those paths are
	// absent.
	Config ConfigService
	// Events serves the stream of events. Without it that path is absent.
	Events EventService
	// EventKeepalive is how often an idle event stream speaks and looks at
	// its session again. Zero means 15 seconds. Tests shorten it.
	EventKeepalive time.Duration
	// EventWriteTimeout is how long one write to the reader of an event
	// stream may take. Zero means 10 seconds. Tests shorten it.
	EventWriteTimeout time.Duration
	// MaxEventStreams and MaxEventStreamsPerUser bound the event streams
	// open at once. Zero means 256 and 8.
	MaxEventStreams        int
	MaxEventStreamsPerUser int
	// GatewayPin is the fingerprint of the certificate the Worker gateway
	// made for itself ("sha256:<hex>"), shown with every enrollment code so
	// that the member can give it to the Worker. Empty when there is no
	// gateway or its certificate comes from an authority Workers trust.
	GatewayPin string
	// Policy decides what a role may do. Without it every role-checked
	// operation is refused.
	Policy authz.Policy
	Logger *slog.Logger
	// CookieSecure marks the session cookie Secure. See CookiePolicy.
	CookieSecure bool
	// UI serves the console (internal/webui): every path that is not the
	// API's or a probe's. Without it those paths are absent.
	UI http.Handler
}

type statusResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
	Commit  string `json:"commit"`
}

const readyTimeout = 2 * time.Second

// NewRouter returns the control plane HTTP handler.
func NewRouter(o Options) http.Handler {
	if o.Logger == nil {
		o.Logger = slog.New(slog.DiscardHandler)
	}
	h := &handler{identity: o.Identity, tenants: o.Tenants, workers: o.Workers, config: o.Config, gatewayPin: o.GatewayPin, policy: o.Policy, log: o.Logger, cookieSecure: o.CookieSecure,
		events: o.Events, keepalive: o.EventKeepalive, writeTimeout: o.EventWriteTimeout, maxStreams: o.MaxEventStreams, maxStreamsPerUser: o.MaxEventStreamsPerUser}
	if h.keepalive <= 0 {
		h.keepalive = defaultEventKeepalive
	}
	if h.writeTimeout <= 0 {
		h.writeTimeout = defaultEventWriteTimeout
	}
	if h.maxStreams <= 0 {
		h.maxStreams = defaultMaxEventStreams
	}
	if h.maxStreamsPerUser <= 0 {
		h.maxStreamsPerUser = defaultMaxEventStreamsPerUser
	}

	r := chi.NewRouter()
	if o.UI != nil {
		// What no route below takes is the console's: its pages and files.
		// /v1 answers every path under it itself. A path that only reads
		// as one of the API's once it is decoded (/v1%2Fsession,
		// /%76%31/session) matches no route: it is not the console's
		// either.
		notFound := h.trace(noStore(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writeError(w, r, http.StatusNotFound, "not_found", "No such resource.", false)
		})))
		r.NotFound(func(w http.ResponseWriter, r *http.Request) {
			if p := r.URL.Path; p == "/v1" || strings.HasPrefix(p, "/v1/") || p == "/healthz" || p == "/readyz" {
				notFound.ServeHTTP(w, r)
				return
			}
			o.UI.ServeHTTP(w, r)
		})
	}
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { writeStatus(w, http.StatusOK, "ok") })
	r.Get("/readyz", h.ready)
	r.Route("/v1", func(r chi.Router) {
		r.Use(h.trace, h.recover, noStore, h.sameOrigin, limitBody)
		r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
			writeError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "The method is not allowed for this path.", false)
		})
		// The operations without a session: the two ways to get one, and
		// below a Worker redeeming its enrollment code.
		r.Post("/auth/setup", h.setup)
		r.Post("/auth/login", h.login)
		if h.workers != nil {
			// A Worker has no session. Its one-time code is the authority.
			r.Post("/workers/enroll", h.enrollWorker)
		}
		if h.events != nil {
			// The stream needs a session and does not keep it alive.
			r.With(sessionLookTime, h.requireSessionBy(h.identity.Check)).Get("/events", h.streamEvents)
		}
		r.Group(func(r chi.Router) {
			r.Use(h.requireSession)
			r.Post("/auth/logout", h.logout)
			r.Get("/session", h.session)
			if h.tenants != nil {
				r.Put("/session/tenant/{id}", h.switchTenant)
				r.Get("/tenants", h.listTenants)
				r.Post("/tenants", h.createTenant)
				r.Get("/projects", h.listProjects)
				r.Post("/projects", h.createProject)
				r.Get("/projects/{id}", h.getProject)
			}
			if h.workers != nil {
				r.Post("/workers/enrollment-codes", h.createEnrollmentCode)
				r.Get("/workers", h.listWorkers)
				r.Post("/workers/{id}/revoke", h.revokeWorker)
			}
			if h.config != nil {
				r.Get("/config/scopes", h.listConfigScopes)
				r.Post("/config/scopes/{id}/bundles", h.uploadConfigBundle)
				r.Post("/config/scopes/{id}/rollback", h.rollbackConfig)
				r.Post("/config/revisions", h.publishConfig)
				r.Get("/config/revisions", h.listRevisions)
				r.Get("/config/revisions/{id}/files", h.revisionFiles)
			}
			r.Handle("/*", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				writeError(w, r, http.StatusNotFound, "not_found", "No such resource.", false)
			}))
		})
	})
	return r
}

func (h *handler) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), readyTimeout)
	defer cancel()
	if err := h.identity.Ready(ctx); err != nil {
		h.log.Warn("not ready", "errorClass", telemetry.Class(err))
		writeStatus(w, http.StatusServiceUnavailable, "unavailable")
		return
	}
	writeStatus(w, http.StatusOK, "ready")
}

func writeStatus(w http.ResponseWriter, code int, state string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(statusResponse{Status: state, Version: version.Version, Commit: version.Commit})
}

// CookiePolicy reports whether the session cookie must carry the Secure
// attribute, given the listen address and the origin browsers use to reach
// the server (empty when they reach the listen address directly). Sessions
// over plain HTTP are accepted on a loopback host only; anything else is an
// error, so a misconfigured server does not start.
func CookiePolicy(listenAddr, publicOrigin string) (secure bool, err error) {
	if publicOrigin == "" {
		host, _, err := net.SplitHostPort(listenAddr)
		if err != nil {
			return false, fmt.Errorf("listen address: %w", err)
		}
		if !isLoopback(host) {
			return false, errors.New("listening on a non-loopback address requires --public-origin with an https origin")
		}
		return false, nil
	}
	u, err := url.Parse(publicOrigin)
	if err != nil || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return false, errors.New("public origin must be scheme://host[:port] with nothing else")
	}
	switch {
	case u.Scheme == "https":
		return true, nil
	case u.Scheme == "http" && isLoopback(u.Hostname()):
		return false, nil
	default:
		return false, errors.New("public origin must be https unless its host is loopback")
	}
}

func isLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
