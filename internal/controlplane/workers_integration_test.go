//go:build integration

package controlplane_test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/controlplane"
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/testdb"
)

// syncBuffer is a log sink the server's goroutines and the test share.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// workerKey is the key pair a Worker makes for itself, with the signing
// request it sends. The private key never appears in a request.
func workerKey(t *testing.T) (*ecdsa.PrivateKey, string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{}, key)
	if err != nil {
		t.Fatal(err)
	}
	return key, string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: der}))
}

func enrollBody(t *testing.T, code, csr string) string {
	t.Helper()
	raw, err := json.Marshal(map[string]string{"code": code, "csr": csr})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func (c *client) workers() []any {
	c.t.Helper()
	return c.want(http.MethodGet, "/v1/workers", "", http.StatusOK, "")["items"].([]any)
}

func (c *client) enrollmentCode(name string) string {
	c.t.Helper()
	issued := c.want(http.MethodPost, "/v1/workers/enrollment-codes", `{"name":"`+name+`"}`, http.StatusCreated, "")
	code, _ := issued["code"].(string)
	expires, err := time.Parse(time.RFC3339Nano, issued["expiresAt"].(string))
	if code == "" || err != nil || time.Until(expires) > enrollment.CodeTTL || time.Until(expires) < enrollment.CodeTTL-time.Minute {
		c.t.Fatalf("issued code: %v (%v)", issued, err)
	}
	return code
}

// The acceptance criteria of P1-001A over HTTP against a real database: a
// one-time code is refused when reused, a signing request gets a short-lived
// certificate, and a revoked certificate is refused.
func TestWorkerEnrollmentOverHTTP(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	ids, err := identity.NewService(db.App, fastParams)
	if err != nil {
		t.Fatal(err)
	}
	ca, err := enrollment.InitAuthority(filepath.Join(t.TempDir(), "ca"), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	workers, err := enrollment.NewService(db.App, ca, authz.RolePolicy{})
	if err != nil {
		t.Fatal(err)
	}
	var logs syncBuffer
	server := httptest.NewServer(controlplane.NewRouter(controlplane.Options{
		Identity: ids, Tenants: tenant.NewService(db.App, authz.RolePolicy{}), Workers: workers, Policy: authz.RolePolicy{},
		Logger: slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})),
	}))
	defer server.Close()

	anonymous := newClient(t, server.URL)
	for _, req := range [][2]string{
		{http.MethodGet, "/v1/workers"}, {http.MethodPost, "/v1/workers/enrollment-codes"},
		{http.MethodPost, "/v1/workers/0190a1b2-0000-7000-8000-000000000001/revoke"}, {http.MethodGet, "/v1/workers/enroll"},
	} {
		anonymous.want(req[0], req[1], "", http.StatusUnauthorized, "unauthenticated")
	}

	code, _, err := identity.IssueSetupCode(ctx, db.Owner, "")
	if err != nil {
		t.Fatal(err)
	}
	alice := newClient(t, server.URL)
	setup := alice.want(http.MethodPost, "/v1/auth/setup",
		`{"code":"`+code+`","loginName":"alice","displayName":"Alice Kim","passphrase":"`+passphrase+`"}`, http.StatusOK, "")
	personalID := setup["tenant"].(map[string]any)["id"].(string)
	aliceID := setup["user"].(map[string]any)["id"].(string)
	aliceUser, _ := parseUUID(aliceID)
	if list := alice.workers(); len(list) != 0 {
		t.Fatalf("a new tenant has workers: %v", list)
	}

	// --- one code, one Worker ------------------------------------------------
	enrollCode := alice.enrollmentCode("laptop")
	key, csr := workerKey(t)
	// The Worker has no cookie.
	machine := newClient(t, server.URL)
	enrolled := machine.want(http.MethodPost, "/v1/workers/enroll", enrollBody(t, enrollCode, csr), http.StatusCreated, "")
	worker := enrolled["worker"].(map[string]any)
	workerID := worker["id"].(string)
	if worker["name"] != "laptop" || worker["tenantId"] != personalID || worker["ownerUserId"] != aliceID ||
		worker["status"] != "active" || worker["connected"] != false {
		t.Fatalf("worker = %v", worker)
	}
	raw, _ := json.Marshal(enrolled)
	if strings.Contains(string(raw), "PRIVATE KEY") || strings.Contains(string(raw), enrollCode) {
		t.Fatalf("the response holds a key or the code: %s", raw)
	}

	// What came back is a 7-day client certificate over the Worker's own key,
	// chained to the CA in the bundle, naming this tenant and this Worker.
	block, rest := pem.Decode([]byte(enrolled["certificate"].(string)))
	if block == nil || block.Type != "CERTIFICATE" || len(strings.TrimSpace(string(rest))) != 0 {
		t.Fatalf("certificate = %v", enrolled["certificate"])
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM([]byte(enrolled["caCertificates"].(string))) {
		t.Fatal("the CA bundle holds no certificate")
	}
	if _, err := cert.Verify(x509.VerifyOptions{Roots: roots, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}); err != nil {
		t.Fatalf("the certificate does not chain to the bundle: %v", err)
	}
	if public, ok := cert.PublicKey.(*ecdsa.PublicKey); !ok || !public.Equal(&key.PublicKey) {
		t.Fatal("the certificate is over another key than the Worker's")
	}
	if len(cert.URIs) != 1 || cert.URIs[0].String() != "urn:aeos:worker:"+personalID+":"+workerID || cert.IsCA {
		t.Fatalf("the certificate names %v (CA %v)", cert.URIs, cert.IsCA)
	}
	lifetime := time.Until(cert.NotAfter)
	if lifetime > enrollment.CertificateLifetime || lifetime < enrollment.CertificateLifetime-time.Minute {
		t.Fatalf("the certificate is valid for %s, want 7 days", lifetime)
	}
	expires, err := time.Parse(time.RFC3339Nano, enrolled["expiresAt"].(string))
	if err != nil || !expires.Equal(cert.NotAfter) {
		t.Fatalf("expiresAt = %v, the certificate says %s", enrolled["expiresAt"], cert.NotAfter)
	}
	fingerprint := sha256.Sum256(cert.Raw)
	if worker["certFingerprint"] != hex.EncodeToString(fingerprint[:]) {
		t.Fatalf("certFingerprint = %v", worker["certFingerprint"])
	}
	if _, err := workers.VerifyPeer(ctx, cert); err != nil {
		t.Fatalf("the enrolled Worker would be refused: %v", err)
	}

	// Reused: refused, with a new key or the same one, and by its issuer too.
	_, csr2 := workerKey(t)
	machine.refused(http.MethodPost, "/v1/workers/enroll", "", enrollBody(t, enrollCode, csr2), http.StatusUnauthorized, "invalid_enrollment_code")
	machine.refused(http.MethodPost, "/v1/workers/enroll", "", enrollBody(t, enrollCode, csr), http.StatusUnauthorized, "invalid_enrollment_code")
	alice.refused(http.MethodPost, "/v1/workers/enroll", "", enrollBody(t, enrollCode, csr2), http.StatusUnauthorized, "invalid_enrollment_code")
	// Never issued.
	machine.refused(http.MethodPost, "/v1/workers/enroll", "", enrollBody(t, "aaaa-bbbb-cccc-dddd-eeee-ffff-gggg-hhhh", csr2), http.StatusUnauthorized, "invalid_enrollment_code")
	// A bad request leaves the code usable; a key that has a certificate is refused.
	second := alice.enrollmentCode("desktop")
	machine.refused(http.MethodPost, "/v1/workers/enroll", "", enrollBody(t, second, "not a request"), http.StatusBadRequest, "invalid_request")
	machine.refused(http.MethodPost, "/v1/workers/enroll", "", enrollBody(t, second, csr), http.StatusConflict, "public_key_reused")
	machine.refused(http.MethodPost, "/v1/workers/enroll", "",
		`{"code":"`+second+`","csr":"x","tenantId":"`+personalID+`"}`, http.StatusBadRequest, "invalid_request")
	desktop := machine.want(http.MethodPost, "/v1/workers/enroll", enrollBody(t, second, csr2), http.StatusCreated, "")
	desktopID := desktop["worker"].(map[string]any)["id"].(string)
	if list := alice.workers(); len(list) != 2 {
		t.Fatalf("alice's workers: %v", list)
	}
	if list := alice.want(http.MethodGet, "/v1/workers?limit=1", "", http.StatusOK, ""); len(list["items"].([]any)) != 1 || list["nextCursor"] == nil {
		t.Fatalf("a page of one: %v", list)
	}

	// --- another tenant sees and revokes nothing -------------------------------
	bobScope := testdb.AddLocalUser(t, db, "bob", "Bob Lee", aliceUser)
	bob := newClient(t, server.URL)
	bob.want(http.MethodPost, "/v1/auth/login", `{"loginName":"bob","passphrase":"`+passphrase+`"}`, http.StatusOK, "")
	if list := bob.workers(); len(list) != 0 {
		t.Fatalf("bob sees workers: %v", list)
	}
	bob.refused(http.MethodPost, "/v1/workers/"+workerID+"/revoke", "key-bob-revoke-0001", "", http.StatusNotFound, "not_found")
	if _, err := workers.VerifyPeer(ctx, cert); err != nil {
		t.Fatalf("after another tenant's revoke request: %v", err)
	}

	// --- revocation --------------------------------------------------------------
	revokePath := "/v1/workers/" + workerID + "/revoke"
	alice.refused(http.MethodPost, revokePath, "", "", http.StatusBadRequest, "invalid_request")
	alice.refused(http.MethodPost, revokePath, "key-revoke-00000001", `{}`, http.StatusBadRequest, "invalid_request")
	status, revoked, header := alice.send(http.MethodPost, revokePath, "key-revoke-00000001", "")
	if status != http.StatusOK || revoked["status"] != "revoked" || revoked["revokedAt"] == nil || header.Get("Idempotency-Replayed") != "" {
		t.Fatalf("revoke = %d %v", status, revoked)
	}
	status, again, header := alice.send(http.MethodPost, revokePath, "key-revoke-00000001", "")
	if status != http.StatusOK || header.Get("Idempotency-Replayed") != "true" || again["revokedAt"] != revoked["revokedAt"] {
		t.Fatalf("the same request again = %d %v (replayed %q)", status, again, header.Get("Idempotency-Replayed"))
	}
	// A new request for a revoked Worker changes nothing.
	status, later, header := alice.send(http.MethodPost, revokePath, "key-revoke-00000002", "")
	if status != http.StatusOK || header.Get("Idempotency-Replayed") != "" || later["revokedAt"] != revoked["revokedAt"] {
		t.Fatalf("revoking a revoked Worker = %d %v", status, later)
	}

	if _, err := workers.VerifyPeer(ctx, cert); !errors.Is(err, enrollment.ErrCertificateRejected) {
		t.Fatalf("the revoked Worker's certificate: %v, want a rejection", err)
	}
	desktopBlock, _ := pem.Decode([]byte(desktop["certificate"].(string)))
	desktopCert, err := x509.ParseCertificate(desktopBlock.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := workers.VerifyPeer(ctx, desktopCert); err != nil {
		t.Fatalf("the other Worker is refused: %v", err)
	}
	states := map[string]string{}
	for _, item := range alice.workers() {
		w := item.(map[string]any)
		states[w["id"].(string)] = w["status"].(string)
	}
	if len(states) != 2 || states[workerID] != "revoked" || states[desktopID] != "active" {
		t.Fatalf("workers after the revocation: %v", states)
	}
	// A revoked Worker's machine enrolls again as a new Worker, with a new key.
	third := alice.enrollmentCode("laptop")
	machine.refused(http.MethodPost, "/v1/workers/enroll", "", enrollBody(t, third, csr), http.StatusConflict, "public_key_reused")
	_, csr3 := workerKey(t)
	renewed := machine.want(http.MethodPost, "/v1/workers/enroll", enrollBody(t, third, csr3), http.StatusCreated, "")
	if id := renewed["worker"].(map[string]any)["id"]; id == workerID || id == desktopID {
		t.Fatalf("enrolling again gave the old Worker %v", id)
	}

	// --- inside one organization: a member reaches their own, the owner all ---
	org, _ := alice.create("/v1/tenants", "key-org-0000000001", `{"name":"Acme"}`)
	orgID := org["id"].(string)
	orgTenant, _ := parseUUID(orgID)
	alice.want(http.MethodPut, "/v1/session/tenant/"+orgID, "", http.StatusOK, "")
	if err := tenant.AddMember(ctx, db.App, tenant.Scope{TenantID: orgTenant, UserID: aliceUser}, bobScope.UserID, authz.Member); err != nil {
		t.Fatal(err)
	}
	bob.want(http.MethodPut, "/v1/session/tenant/"+orgID, "", http.StatusOK, "")
	enrollAs := func(c *client, name string) string {
		t.Helper()
		_, csr := workerKey(t)
		got := machine.want(http.MethodPost, "/v1/workers/enroll", enrollBody(t, c.enrollmentCode(name), csr), http.StatusCreated, "")
		w := got["worker"].(map[string]any)
		if w["tenantId"] != orgID {
			t.Fatalf("the worker was enrolled in tenant %v, want the organization", w["tenantId"])
		}
		return w["id"].(string)
	}
	ids2 := func(c *client) map[string]string {
		t.Helper()
		out := map[string]string{}
		for _, item := range c.workers() {
			w := item.(map[string]any)
			out[w["id"].(string)] = w["status"].(string)
		}
		return out
	}
	alices, bobs := enrollAs(alice, "alice-org"), enrollAs(bob, "bob-org")
	if got := ids2(bob); len(got) != 1 || got[bobs] != "active" {
		t.Fatalf("a member sees %v, want only their own worker", got)
	}
	if got := ids2(alice); len(got) != 2 || got[alices] != "active" || got[bobs] != "active" {
		t.Fatalf("the owner sees %v, want both workers of the organization", got)
	}
	// A member cannot revoke the owner's Worker, or learn that it exists.
	bob.refused(http.MethodPost, "/v1/workers/"+alices+"/revoke", "key-bob-revoke-0002", "", http.StatusNotFound, "not_found")
	if got := ids2(alice); got[alices] != "active" {
		t.Fatalf("after a member's revoke request the owner's worker is %s", got[alices])
	}
	// Their own they may; the owner may revoke anyone's.
	bobs2 := enrollAs(bob, "bob-org-2")
	if status, w, _ := bob.send(http.MethodPost, "/v1/workers/"+bobs2+"/revoke", "key-bob-revoke-0003", ""); status != http.StatusOK || w["status"] != "revoked" {
		t.Fatalf("a member revoking their own worker = %d %v", status, w)
	}
	if status, w, _ := alice.send(http.MethodPost, "/v1/workers/"+bobs+"/revoke", "key-revoke-00000003", ""); status != http.StatusOK || w["status"] != "revoked" {
		t.Fatalf("the owner revoking a member's worker = %d %v", status, w)
	}
	if got := ids2(bob); len(got) != 2 || got[bobs] != "revoked" || got[bobs2] != "revoked" {
		t.Fatalf("the member's workers after the revocations: %v", got)
	}

	// The database holds hashes and public material only. Row security is
	// lifted for the look, in a transaction that is rolled back.
	tx, err := db.Owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, table := range []string{"worker_enrollment_codes", "workers", "worker_certificates", "audit_log", "idempotency_keys"} {
		if _, err := tx.Exec(ctx, "ALTER TABLE "+table+" NO FORCE ROW LEVEL SECURITY"); err != nil {
			t.Fatal(err)
		}
	}
	var rows, leaks int
	if err := tx.QueryRow(ctx,
		`SELECT count(*), count(*) FILTER (WHERE row ILIKE '%PRIVATE KEY%' OR row ILIKE '%' || $1 || '%' OR row ILIKE '%' || $2 || '%' OR row ILIKE '%' || $3 || '%')
		 FROM (
		   SELECT c::text AS row FROM worker_enrollment_codes c
		   UNION ALL SELECT w::text FROM workers w
		   UNION ALL SELECT k::text FROM worker_certificates k
		   UNION ALL SELECT a::text FROM audit_log a
		   UNION ALL SELECT i::text FROM idempotency_keys i
		 ) AS stored`,
		enrollCode, second, third).Scan(&rows, &leaks); err != nil {
		t.Fatal(err)
	}
	// 3 workers, 3 certificates, 1 stored revocation, and their audit records.
	if rows < 12 {
		t.Fatalf("the look saw %d rows; row security hid what it was meant to inspect", rows)
	}
	if leaks != 0 {
		t.Fatalf("%d of %d rows hold a code or a private key", leaks, rows)
	}
	_ = tx.Rollback(ctx)

	// Nothing was logged as an error so far. Then the database goes away and
	// a real failure passes through the error log: it carries no code and no
	// signing request either.
	if strings.Contains(logs.String(), `"level":"ERROR"`) {
		t.Fatalf("an error was logged:\n%s", logs.String())
	}
	last := alice.enrollmentCode("never enrolled")
	_, lastCSR := workerKey(t)
	db.App.Close()
	machine.refused(http.MethodPost, "/v1/workers/enroll", "", enrollBody(t, last, lastCSR), http.StatusServiceUnavailable, "unavailable")
	out := logs.String()
	if !strings.Contains(out, `"level":"ERROR"`) || !strings.Contains(out, `"route":"/v1/workers/enroll"`) || !strings.Contains(out, `"status":503`) {
		t.Fatalf("the failure was not logged:\n%s", out)
	}
	csrLine := strings.Split(strings.TrimSpace(lastCSR), "\n")[1]
	for name, secret := range map[string]string{
		"a code": enrollCode, "the second code": second, "the third code": third, "the last code": last,
		"a signing request": csrLine, "PEM": "-----BEGIN", "a private key": "PRIVATE KEY",
	} {
		if strings.Contains(out, secret) {
			t.Fatalf("the log contains %s:\n%s", name, out)
		}
	}
}
