package controlplane

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
)

// ADR-024 decision 35: the line a revision that does not verify leaves
// (ADR-023 decision 6) says its trace, its class and the answer's code, and
// not the error's text: not which check failed (the config.unverified audit
// record says that), nor anything else the error held.
func TestARevisionThatDoesNotVerifyIsLoggedWithoutItsText(t *testing.T) {
	var logs bytes.Buffer
	fake, config := newFakeIdentity(), &fakeConfig{}
	fake.sessions[testToken] = fake.principal()
	router := NewRouter(Options{Identity: fake, Tenants: newFakeTenants(), Config: config, Policy: authz.RolePolicy{},
		Logger: slog.New(slog.NewJSONHandler(&logs, nil))})
	cookie := &http.Cookie{Name: loopbackCookieName, Value: testToken}
	for _, check := range []string{"signature", "manifest_hash", "manifest_format", "private-fixture"} {
		logs.Reset()
		config.failWith = fmt.Errorf("%w: %s", configrepo.ErrRevisionUnverified, check)
		rec := do(router, request{method: http.MethodGet, path: "/v1/config/revisions/" + testRevisionID + "/files?scopeId=" + testScopeID, cookie: cookie})
		body := wantError(t, rec, http.StatusServiceUnavailable, "revision_unverified")
		out := logs.String()
		checkFailureLine(t, out, "ERROR", body.TraceID, "internal", `,"code":"revision_unverified"`)
		if strings.Contains(out, check) || strings.Contains(out, "does not verify") {
			t.Errorf("%s: the log repeats the error:\n%s", check, out)
		}
	}
}

// Only cancellation of the request by its peer is routine. An operation
// can be cancelled while the request itself is still live.
func TestRequestFailureLevel(t *testing.T) {
	for _, tt := range []struct {
		name           string
		cause, failure error
		level, class   string
	}{
		{"client", context.Canceled, fmt.Errorf("check: %w", context.Canceled), "INFO", "cancelled"},
		{"shutdown", http.ErrServerClosed, context.Canceled, "ERROR", "cancelled"},
		{"deadline", context.DeadlineExceeded, context.DeadlineExceeded, "ERROR", "timeout"},
		{"operation", nil, context.Canceled, "ERROR", "cancelled"},
		{"timeout during disconnect", context.Canceled, context.DeadlineExceeded, "ERROR", "timeout"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			fake := newFakeIdentity()
			fake.authErr = tt.failure
			router := NewRouter(Options{Identity: fake, Events: newFakeEvents(fake.principal().TenantID), Logger: slog.New(slog.NewJSONHandler(&logs, nil))})
			ctx, cancel := context.WithCancelCause(context.Background())
			defer cancel(nil)
			if tt.cause != nil {
				cancel(tt.cause)
			}
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/v1/events", nil)
			req.AddCookie(&http.Cookie{Name: loopbackCookieName, Value: testToken})
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			body := wantError(t, rec, http.StatusServiceUnavailable, "unavailable")
			checkFailureLine(t, logs.String(), tt.level, body.TraceID, tt.class, "")
		})
	}
}

// Compare the original line so even a repeated field is visible.
func checkFailureLine(t *testing.T, logs, level, traceID, class, extra string) {
	t.Helper()
	want := fmt.Sprintf(`"level":"%s","msg":"request failed","traceId":"%s","errorClass":"%s"%s}`, level, traceID, class, extra)
	count := 0
	for line := range strings.Lines(logs) {
		if strings.Contains(line, `"msg":"request failed"`) {
			count++
			_, fields, _ := strings.Cut(strings.TrimSpace(line), ",")
			if fields != want {
				t.Errorf("failure fields %s, want %s", fields, want)
			}
		}
	}
	if count != 1 {
		t.Errorf("got %d failure records, want one", count)
	}
}
