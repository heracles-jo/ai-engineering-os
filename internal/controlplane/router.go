// Package controlplane holds the HTTP surface of the control plane.
// P0 exposes liveness and readiness only; every other capability is absent
// until its phase gate is passed.
package controlplane

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/version"
)

type statusResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
	Commit  string `json:"commit"`
}

// NewRouter returns the control plane HTTP handler.
func NewRouter() http.Handler {
	r := chi.NewRouter()
	r.Get("/healthz", status("ok"))
	// No external dependency exists in P0. Database readiness is added with
	// the tenant schema (P0-003).
	r.Get("/readyz", status("ready"))
	return r
}

func status(state string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(statusResponse{
			Status:  state,
			Version: version.Version,
			Commit:  version.Commit,
		})
	}
}
