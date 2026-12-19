package controlplane

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthAndReadiness(t *testing.T) {
	fake := newFakeIdentity()
	router := NewRouter(Options{Identity: fake})
	tests := []struct {
		name       string
		method     string
		path       string
		readyErr   error
		wantCode   int
		wantStatus string
	}{
		{"health", http.MethodGet, "/healthz", nil, http.StatusOK, "ok"},
		{"health does not depend on the database", http.MethodGet, "/healthz", errors.New("down"), http.StatusOK, "ok"},
		{"ready", http.MethodGet, "/readyz", nil, http.StatusOK, "ready"},
		{"not ready when the database fails", http.MethodGet, "/readyz", errors.New("down"), http.StatusServiceUnavailable, "unavailable"},
		{"unknown path outside the API", http.MethodGet, "/api/v1/tasks", nil, http.StatusNotFound, ""},
		{"wrong method", http.MethodPost, "/healthz", nil, http.StatusMethodNotAllowed, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake.readyErr = tt.readyErr
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
			if rec.Code != tt.wantCode {
				t.Fatalf("status code = %d, want %d", rec.Code, tt.wantCode)
			}
			if tt.wantStatus == "" {
				return
			}
			var body statusResponse
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.Status != tt.wantStatus {
				t.Fatalf("status = %q, want %q", body.Status, tt.wantStatus)
			}
			if body.Version == "" {
				t.Fatal("version is empty")
			}
		})
	}
}

func TestCookiePolicy(t *testing.T) {
	tests := []struct {
		addr, origin string
		wantSecure   bool
		wantErr      bool
	}{
		{"127.0.0.1:8080", "", false, false},
		{"[::1]:8080", "", false, false},
		{"localhost:8080", "", false, false},
		{"0.0.0.0:8080", "", false, true},
		{":8080", "", false, true},
		{"192.168.1.10:8080", "", false, true},
		{"not an address", "", false, true},
		{"0.0.0.0:8080", "https://aeos.example", true, false},
		{"127.0.0.1:8080", "https://aeos.example:8443", true, false},
		{"0.0.0.0:8080", "http://127.0.0.1:8080", false, false},
		{"0.0.0.0:8080", "http://localhost:3000", false, false},
		{"0.0.0.0:8080", "http://aeos.example", false, true},
		{"0.0.0.0:8080", "http://192.168.1.10:8080", false, true},
		{"0.0.0.0:8080", "https://aeos.example/path", false, true},
		{"0.0.0.0:8080", "https://user@aeos.example", false, true},
		{"0.0.0.0:8080", "aeos.example", false, true},
		{"0.0.0.0:8080", "ftp://aeos.example", false, true},
	}
	for _, tt := range tests {
		secure, err := CookiePolicy(tt.addr, tt.origin)
		if secure != tt.wantSecure || (err != nil) != tt.wantErr {
			t.Errorf("CookiePolicy(%q, %q) = %v, %v; want secure=%v, error=%v",
				tt.addr, tt.origin, secure, err, tt.wantSecure, tt.wantErr)
		}
	}
}
