package controlplane

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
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
	for _, check := range []string{"signature", "manifest_hash", "private-fixture"} {
		logs.Reset()
		config.failWith = fmt.Errorf("%w: %s", configrepo.ErrRevisionUnverified, check)
		rec := do(router, request{method: http.MethodGet, path: "/v1/config/revisions/" + testRevisionID + "/files?scopeId=" + testScopeID, cookie: cookie})
		body := wantError(t, rec, http.StatusServiceUnavailable, "revision_unverified")
		want := `"msg":"request failed","traceId":"` + body.TraceID + `","errorClass":"internal","code":"revision_unverified"`
		out := logs.String()
		if !strings.Contains(out, want) {
			t.Errorf("%s: the log lacks %s:\n%s", check, want, out)
		}
		if strings.Contains(out, check) || strings.Contains(out, "does not verify") {
			t.Errorf("%s: the log repeats the error:\n%s", check, out)
		}
	}
}
