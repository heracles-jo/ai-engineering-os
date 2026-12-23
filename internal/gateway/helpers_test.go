package gateway

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

var testNow = time.Now()

// at is a clock that stands at t.
func at(t time.Time) func() time.Time { return func() time.Time { return t } }

// testCA is a certificate authority for tests: it stands in for the Worker
// CA, and for a public authority that signs an operator's certificate.
type testCA struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
}

func newKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func newTestCA(t *testing.T) *testCA {
	t.Helper()
	key := newKey(t)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test CA"},
		NotBefore: testNow.Add(-time.Hour), NotAfter: testNow.Add(24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return &testCA{cert: cert, key: key}
}

func (ca *testCA) pool() *x509.CertPool {
	pool := x509.NewCertPool()
	pool.AddCert(ca.cert)
	return pool
}

// issue signs a certificate after template for a new key.
func (ca *testCA) issue(t *testing.T, template *x509.Certificate) (tls.Certificate, []byte, []byte) {
	t.Helper()
	key := newKey(t)
	serial, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		t.Fatal(err)
	}
	template.SerialNumber = serial
	if template.NotBefore.IsZero() {
		template.NotBefore, template.NotAfter = testNow.Add(-time.Hour), testNow.Add(time.Hour)
	}
	der, err := x509.CreateCertificate(rand.Reader, template, ca.cert, &key.PublicKey, ca.key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf},
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8})
}

// client returns a client certificate.
func (ca *testCA) client(t *testing.T) tls.Certificate {
	t.Helper()
	cert, _, _ := ca.issue(t, &x509.Certificate{
		Subject:     pkix.Name{CommonName: "worker"},
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	})
	return cert
}

// server returns the PEM of a server certificate for 127.0.0.1 and
// "gateway.test", and of its key.
func (ca *testCA) server(t *testing.T) (certPEM, keyPEM []byte) {
	t.Helper()
	_, certPEM, keyPEM = ca.issue(t, &x509.Certificate{
		Subject:     pkix.Name{CommonName: "gateway.test"},
		DNSNames:    []string{"gateway.test"},
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	})
	return certPEM, keyPEM
}

var (
	testTenant = tenant.ID{0x01, 0x90, 0xa1, 0xb2, 0, 0, 0x70, 0, 0x80, 0, 0, 0, 0, 0, 0, 0x0a}
	testWorker = tenant.ID{0x01, 0x90, 0xa1, 0xb2, 0, 0, 0x70, 0, 0x80, 0, 0, 0, 0, 0, 0, 0x0b}
	testOwner  = tenant.ID{0x01, 0x90, 0xa1, 0xb2, 0, 0, 0x70, 0, 0x80, 0, 0, 0, 0, 0, 0, 0x0c}
)

// fakeRegistry stands in for the Worker registry. It accepts every
// certificate as the test Worker until told otherwise.
type fakeRegistry struct {
	mu           sync.Mutex
	verifyErr    error
	openErr      error
	heartbeatErr error
	verified     int
	opened       []enrollment.Hello
	heartbeats   int
	closed       []int64
	epoch        int64
}

func (f *fakeRegistry) set(fn func(*fakeRegistry)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

func (f *fakeRegistry) snapshot() (verified, heartbeats int, opened []enrollment.Hello, closed []int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.verified, f.heartbeats, append([]enrollment.Hello(nil), f.opened...), append([]int64(nil), f.closed...)
}

func (f *fakeRegistry) VerifyPeer(_ context.Context, cert *x509.Certificate) (enrollment.Peer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.verified++
	if f.verifyErr != nil {
		return enrollment.Peer{}, f.verifyErr
	}
	return enrollment.Peer{
		Identity: enrollment.Identity{TenantID: testTenant, WorkerID: testWorker}, OwnerUserID: testOwner,
		Fingerprint: sha256.Sum256(cert.Raw), NotAfter: cert.NotAfter,
	}, nil
}

func (f *fakeRegistry) OpenSession(_ context.Context, _ enrollment.Peer, h enrollment.Hello) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.openErr != nil {
		return 0, f.openErr
	}
	f.opened = append(f.opened, h)
	f.epoch++
	return f.epoch, nil
}

func (f *fakeRegistry) Heartbeat(context.Context, enrollment.Peer, int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.heartbeatErr != nil {
		return f.heartbeatErr
	}
	f.heartbeats++
	return nil
}

func (f *fakeRegistry) CloseSession(_ context.Context, _ enrollment.Peer, epoch int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = append(f.closed, epoch)
	return nil
}
