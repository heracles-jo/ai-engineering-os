package enrollment

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"errors"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

var (
	testNow = time.Date(2026, 12, 19, 9, 30, 15, 123456789, time.UTC)
	testID  = Identity{
		TenantID: tenant.ID{0x01, 0x90, 0xa1, 0xb2, 0, 0, 0x70, 0, 0x80, 0, 0, 0, 0, 0, 0, 0x0a},
		WorkerID: tenant.ID{0x01, 0x90, 0xa1, 0xb2, 0, 0, 0x70, 0, 0x80, 0, 0, 0, 0, 0, 0, 0x0b},
	}
)

func newKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// signingRequest returns a PEM signing request for key. A nil template asks
// for nothing.
func signingRequest(t *testing.T, key crypto.Signer, template *x509.CertificateRequest) string {
	t.Helper()
	if template == nil {
		template = &x509.CertificateRequest{}
	}
	der, err := x509.CreateCertificateRequest(rand.Reader, template, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: der}))
}

// respelledRequest returns a validly signed request for key whose public key
// info carries one extra element. Go's parser reads it as the same key.
func respelledRequest(t *testing.T, key *ecdsa.PrivateKey) string {
	t.Helper()
	must := func(der []byte, err error) []byte {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return der
	}
	var spki struct {
		Algorithm asn1.RawValue
		PublicKey asn1.BitString
	}
	if _, err := asn1.Unmarshal(must(x509.MarshalPKIXPublicKey(&key.PublicKey)), &spki); err != nil {
		t.Fatal(err)
	}
	respelled := must(asn1.Marshal(struct {
		Algorithm asn1.RawValue
		PublicKey asn1.BitString
		Extra     asn1.RawValue
	}{spki.Algorithm, spki.PublicKey, asn1.NullRawValue}))
	info := must(asn1.Marshal(struct {
		Version    int
		Subject    asn1.RawValue
		PublicKey  asn1.RawValue
		Attributes asn1.RawValue
	}{0, asn1.RawValue{FullBytes: []byte{0x30, 0x00}}, asn1.RawValue{FullBytes: respelled}, asn1.RawValue{FullBytes: []byte{0xa0, 0x00}}}))
	digest := sha256.Sum256(info)
	signature := must(ecdsa.SignASN1(rand.Reader, key, digest[:]))
	der := must(asn1.Marshal(struct {
		Info      asn1.RawValue
		Algorithm pkix.AlgorithmIdentifier
		Signature asn1.BitString
	}{
		asn1.RawValue{FullBytes: info},
		pkix.AlgorithmIdentifier{Algorithm: asn1.ObjectIdentifier{1, 2, 840, 10045, 4, 3, 2}}, // ecdsa-with-SHA256
		asn1.BitString{Bytes: signature, BitLength: len(signature) * 8},
	}))
	// The point of the fixture: these bytes are not the key's one encoding.
	if parsed, err := x509.ParseCertificateRequest(der); err == nil && bytes.Equal(parsed.RawSubjectPublicKeyInfo, must(x509.MarshalPKIXPublicKey(&key.PublicKey))) {
		t.Fatal("the fixture did not respell the key")
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: der}))
}

func mustRequest(t *testing.T, key crypto.Signer) Request {
	t.Helper()
	req, err := ParseRequest(signingRequest(t, key, nil))
	if err != nil {
		t.Fatal(err)
	}
	return req
}

func mustParse(t *testing.T, der []byte) *x509.Certificate {
	t.Helper()
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

// verifies reports whether cert is an acceptable client certificate under a.
func verifies(a *Authority, cert *x509.Certificate, at time.Time) bool {
	_, err := cert.Verify(x509.VerifyOptions{
		Roots: a.Pool(), CurrentTime: at, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	})
	return err == nil
}

func mode(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

func blocks(t *testing.T, path string) []string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for {
		var block *pem.Block
		if block, raw = pem.Decode(raw); block == nil {
			return kinds
		}
		kinds = append(kinds, block.Type)
	}
}

// ADR-011: the CA key is one file that only the owner can read.
func TestInitAuthorityWritesAnOwnerOnlyFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ca")
	ca, err := InitAuthority(dir, testNow)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, authorityFile)
	if got := mode(t, dir); got != 0o700 {
		t.Errorf("directory mode = %04o, want 0700", got)
	}
	if got := mode(t, file); got != 0o600 {
		t.Errorf("CA file mode = %04o, want 0600", got)
	}
	if got := strings.Join(blocks(t, file), ","); got != "CERTIFICATE,PRIVATE KEY" {
		t.Errorf("CA file holds %s, want one certificate and one key", got)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Errorf("the directory holds %d entries, want only the CA file (%v)", len(entries), err)
	}

	cert := ca.cert
	if !cert.IsCA || !cert.BasicConstraintsValid || !cert.MaxPathLenZero || cert.MaxPathLen != 0 {
		t.Errorf("CA constraints: isCA=%v pathLenZero=%v", cert.IsCA, cert.MaxPathLenZero)
	}
	if cert.KeyUsage != x509.KeyUsageCertSign {
		t.Errorf("CA key usage = %v, want certificate signing only", cert.KeyUsage)
	}
	if len(cert.ExtKeyUsage) != 1 || cert.ExtKeyUsage[0] != x509.ExtKeyUsageClientAuth {
		t.Errorf("CA extended key usage = %v, want client authentication only", cert.ExtKeyUsage)
	}
	if !cert.NotAfter.Equal(testNow.Add(authorityLifetime).Truncate(time.Second)) {
		t.Errorf("CA expires %s", cert.NotAfter)
	}
	if ca.Fingerprint() != sha256.Sum256(cert.Raw) || !ca.NotAfter().Equal(cert.NotAfter) {
		t.Error("Fingerprint or NotAfter does not describe the CA certificate")
	}

	// A second init leaves the first CA alone.
	before, _ := os.ReadFile(file)
	if _, err := InitAuthority(dir, testNow); err == nil {
		t.Fatal("init over an existing CA succeeded")
	}
	if after, _ := os.ReadFile(file); !bytes.Equal(before, after) {
		t.Fatal("a refused init changed the CA file")
	}
	again, err := LoadAuthority(dir, testNow)
	if err != nil || again.Fingerprint() != ca.Fingerprint() {
		t.Fatalf("reload: %v", err)
	}
}

// Two inits at once: one CA, and only one caller is told it made it.
func TestInitAuthorityIsExclusive(t *testing.T) {
	for round := 0; round < 20; round++ {
		dir := filepath.Join(t.TempDir(), "ca")
		const callers = 8
		made := make([]*Authority, callers)
		var wg sync.WaitGroup
		for i := 0; i < callers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				made[i], _ = InitAuthority(dir, testNow)
			}()
		}
		wg.Wait()
		onDisk, err := LoadAuthority(dir, testNow)
		if err != nil {
			t.Fatal(err)
		}
		winners := 0
		for _, ca := range made {
			if ca == nil {
				continue
			}
			winners++
			if ca.Fingerprint() != onDisk.Fingerprint() {
				t.Fatalf("round %d: a caller was given a CA that is not the one in the directory", round)
			}
		}
		if winners != 1 {
			t.Fatalf("round %d: %d of %d concurrent inits reported success", round, winners, callers)
		}
		if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
			t.Fatalf("round %d: the directory holds %d entries (%v), want only the CA file", round, len(entries), err)
		}
	}
}

func TestLoadAuthorityRefusesAnExposedOrBrokenCA(t *testing.T) {
	fresh := func(t *testing.T) (dir, file string) {
		dir = filepath.Join(t.TempDir(), "ca")
		if _, err := InitAuthority(dir, testNow); err != nil {
			t.Fatal(err)
		}
		return dir, filepath.Join(dir, authorityFile)
	}
	refused := func(t *testing.T, dir string, at time.Time) {
		t.Helper()
		ca, err := LoadAuthority(dir, at)
		if err == nil || ca != nil {
			t.Fatal("the CA was loaded")
		}
		if strings.Contains(err.Error(), "PRIVATE") || strings.Contains(err.Error(), "BEGIN") {
			t.Fatalf("the error repeats file content: %v", err)
		}
	}

	for _, perm := range []os.FileMode{0o640, 0o604, 0o644, 0o660, 0o666, 0o700 | 0o040} {
		t.Run("file mode "+perm.String(), func(t *testing.T) {
			dir, file := fresh(t)
			if err := os.Chmod(file, perm); err != nil {
				t.Fatal(err)
			}
			refused(t, dir, testNow)
		})
	}
	for _, perm := range []os.FileMode{0o720, 0o702, 0o777} {
		t.Run("directory mode "+perm.String(), func(t *testing.T) {
			dir, _ := fresh(t)
			if err := os.Chmod(dir, perm); err != nil {
				t.Fatal(err)
			}
			refused(t, dir, testNow)
		})
	}
	t.Run("owner-only modes are accepted", func(t *testing.T) {
		dir, file := fresh(t)
		for _, perm := range []os.FileMode{0o600, 0o400} {
			if err := os.Chmod(file, perm); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadAuthority(dir, testNow); err != nil {
				t.Errorf("mode %04o: %v", perm, err)
			}
		}
		if err := os.Chmod(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadAuthority(dir, testNow); err == nil {
			// Group may read the directory listing; it cannot read the file.
			return
		} else {
			t.Errorf("directory 0750: %v", err)
		}
	})
	t.Run("symlink", func(t *testing.T) {
		dir, file := fresh(t)
		elsewhere := filepath.Join(t.TempDir(), "elsewhere.pem")
		if err := os.Rename(file, elsewhere); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(elsewhere, file); err != nil {
			t.Fatal(err)
		}
		refused(t, dir, testNow)
	})
	t.Run("missing", func(t *testing.T) {
		refused(t, t.TempDir(), testNow)
		refused(t, filepath.Join(t.TempDir(), "absent"), testNow)
	})
	t.Run("the path is a file", func(t *testing.T) {
		_, file := fresh(t)
		refused(t, file, testNow)
	})

	rewrite := func(t *testing.T, file string, content []byte) {
		t.Helper()
		if err := os.WriteFile(file, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	split := func(t *testing.T, file string) (cert, key []byte) {
		t.Helper()
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		first, rest := pem.Decode(raw)
		second, _ := pem.Decode(rest)
		return pem.EncodeToMemory(first), pem.EncodeToMemory(second)
	}
	t.Run("key of another CA", func(t *testing.T) {
		dir, file := fresh(t)
		_, otherFile := fresh(t)
		cert, _ := split(t, file)
		_, otherKey := split(t, otherFile)
		rewrite(t, file, append(cert, otherKey...))
		refused(t, dir, testNow)
	})
	t.Run("certificate only", func(t *testing.T) {
		dir, file := fresh(t)
		cert, _ := split(t, file)
		rewrite(t, file, cert)
		refused(t, dir, testNow)
	})
	t.Run("key only", func(t *testing.T) {
		dir, file := fresh(t)
		_, key := split(t, file)
		rewrite(t, file, key)
		refused(t, dir, testNow)
	})
	t.Run("two certificates", func(t *testing.T) {
		dir, file := fresh(t)
		cert, key := split(t, file)
		rewrite(t, file, append(append(cert, cert...), key...))
		refused(t, dir, testNow)
	})
	t.Run("unexpected block", func(t *testing.T) {
		dir, file := fresh(t)
		cert, key := split(t, file)
		extra := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: []byte{1}})
		rewrite(t, file, append(append(cert, key...), extra...))
		refused(t, dir, testNow)
	})
	t.Run("not a CA certificate", func(t *testing.T) {
		dir, file := fresh(t)
		ca, err := LoadAuthority(dir, testNow)
		if err != nil {
			t.Fatal(err)
		}
		// A leaf signed for the CA's own key: the key matches, the
		// certificate may not sign.
		leaf, err := x509.CreateCertificate(rand.Reader,
			&x509.Certificate{SerialNumber: ca.cert.SerialNumber, NotBefore: testNow.Add(-time.Hour), NotAfter: testNow.Add(time.Hour)},
			ca.cert, ca.key.Public(), ca.key)
		if err != nil {
			t.Fatal(err)
		}
		_, key := split(t, file)
		rewrite(t, file, append(encodeCertificate(leaf), key...))
		refused(t, dir, testNow)
	})
	t.Run("outside its validity", func(t *testing.T) {
		dir, _ := fresh(t)
		refused(t, dir, testNow.Add(authorityLifetime))
		refused(t, dir, testNow.Add(-time.Hour))
		if _, err := LoadAuthority(dir, testNow.Add(authorityLifetime-time.Minute)); err != nil {
			t.Errorf("one minute before expiry: %v", err)
		}
	})
	t.Run("an earlier CA certificate others can write", func(t *testing.T) {
		dir, _ := fresh(t)
		if _, err := RotateAuthority(dir, testNow); err != nil {
			t.Fatal(err)
		}
		kept, err := filepath.Glob(filepath.Join(dir, trustedDir, "*.crt"))
		if err != nil || len(kept) != 1 {
			t.Fatalf("trusted holds %v (%v)", kept, err)
		}
		if got := mode(t, kept[0]); got != 0o600 {
			t.Errorf("the kept certificate has mode %04o, want 0600", got)
		}
		for _, perm := range []os.FileMode{0o620, 0o602, 0o666} {
			if err := os.Chmod(kept[0], perm); err != nil {
				t.Fatal(err)
			}
			refused(t, dir, testNow)
		}
		// Readable by others is fine: a certificate is public.
		if err := os.Chmod(kept[0], 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadAuthority(dir, testNow); err != nil {
			t.Errorf("a kept certificate with mode 0644: %v", err)
		}
		if err := os.Chmod(filepath.Join(dir, trustedDir), 0o770); err != nil {
			t.Fatal(err)
		}
		refused(t, dir, testNow)
	})
	t.Run("an earlier CA that is not a CA certificate", func(t *testing.T) {
		dir, _ := fresh(t)
		ca, err := LoadAuthority(dir, testNow)
		if err != nil {
			t.Fatal(err)
		}
		issued, err := ca.issue(mustRequest(t, newKey(t)), testID, testNow)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(filepath.Join(dir, trustedDir), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, trustedDir, "leaf.crt"), issued.PEM(), 0o600); err != nil {
			t.Fatal(err)
		}
		refused(t, dir, testNow)
	})
}

// The certificate says what the server decided. A signing request can ask
// for a subject, names and CA rights; none of it is granted.
func TestIssueSetsEveryFieldItself(t *testing.T) {
	ca, err := InitAuthority(filepath.Join(t.TempDir(), "ca"), testNow)
	if err != nil {
		t.Fatal(err)
	}
	key := newKey(t)
	other, _ := url.Parse("urn:aeos:worker:0190a1b2-0000-7000-8000-0000000000ff:0190a1b2-0000-7000-8000-0000000000fe")
	basicConstraints, err := asn1.Marshal(struct {
		IsCA bool `asn1:"optional"`
	}{IsCA: true})
	if err != nil {
		t.Fatal(err)
	}
	greedy := signingRequest(t, key, &x509.CertificateRequest{
		Subject:        pkix.Name{CommonName: "AEOS Worker CA", Organization: []string{"root"}},
		DNSNames:       []string{"controlplane.example"},
		EmailAddresses: []string{"root@example.com"},
		IPAddresses:    []net.IP{net.IPv4(127, 0, 0, 1)},
		URIs:           []*url.URL{other},
		ExtraExtensions: []pkix.Extension{
			{Id: asn1.ObjectIdentifier{2, 5, 29, 19}, Critical: true, Value: basicConstraints},
		},
	})
	req, err := ParseRequest(greedy)
	if err != nil {
		t.Fatal(err)
	}
	issued, err := ca.issue(req, testID, testNow)
	if err != nil {
		t.Fatal(err)
	}
	cert := mustParse(t, issued.DER)

	if cert.Subject.CommonName != "worker "+tenant.FormatID(testID.WorkerID) || len(cert.Subject.Organization) != 0 {
		t.Errorf("subject = %s", cert.Subject)
	}
	if len(cert.DNSNames)+len(cert.EmailAddresses)+len(cert.IPAddresses) != 0 {
		t.Errorf("names from the request were copied: %v %v %v", cert.DNSNames, cert.EmailAddresses, cert.IPAddresses)
	}
	if len(cert.URIs) != 1 || cert.URIs[0].String() != testID.uri().String() {
		t.Errorf("URIs = %v, want only %s", cert.URIs, testID.uri())
	}
	if got, ok := identityOf(cert); !ok || got != testID {
		t.Errorf("identity = %+v, %v", got, ok)
	}
	if cert.IsCA || !cert.BasicConstraintsValid {
		t.Errorf("isCA = %v, basic constraints valid = %v", cert.IsCA, cert.BasicConstraintsValid)
	}
	if cert.KeyUsage != x509.KeyUsageDigitalSignature {
		t.Errorf("key usage = %v", cert.KeyUsage)
	}
	if len(cert.ExtKeyUsage) != 1 || cert.ExtKeyUsage[0] != x509.ExtKeyUsageClientAuth {
		t.Errorf("extended key usage = %v", cert.ExtKeyUsage)
	}
	issuedAt := testNow.Truncate(time.Second)
	if !cert.NotBefore.Equal(issuedAt.Add(-clockSkew)) || !cert.NotAfter.Equal(issuedAt.Add(CertificateLifetime)) {
		t.Errorf("validity = %s .. %s", cert.NotBefore, cert.NotAfter)
	}
	if CertificateLifetime != 7*24*time.Hour {
		t.Errorf("CertificateLifetime = %s; the user chose 7 days (ADR-011)", CertificateLifetime)
	}
	if !issued.NotBefore.Equal(cert.NotBefore) || !issued.NotAfter.Equal(cert.NotAfter) || issued.NotAfter.After(testNow.Add(CertificateLifetime)) {
		t.Errorf("reported validity %s .. %s does not match the certificate", issued.NotBefore, issued.NotAfter)
	}
	if public, ok := cert.PublicKey.(*ecdsa.PublicKey); !ok || !public.Equal(&key.PublicKey) {
		t.Error("the certificate is not over the key of the request")
	}
	if issued.Fingerprint != sha256.Sum256(issued.DER) || !bytes.Equal(issued.Serial, cert.SerialNumber.Bytes()) {
		t.Error("fingerprint or serial does not describe the certificate")
	}
	if n := len(issued.Serial); n < 1 || n > 16 || cert.SerialNumber.Sign() <= 0 {
		t.Errorf("serial has %d bytes, sign %d", n, cert.SerialNumber.Sign())
	}
	if block, rest := pem.Decode(issued.PEM()); block == nil || block.Type != "CERTIFICATE" || len(rest) != 0 || !bytes.Equal(block.Bytes, issued.DER) {
		t.Error("PEM does not encode the certificate")
	}

	// It is a client certificate under this CA, within its period only.
	if !verifies(ca, cert, testNow) {
		t.Error("the certificate does not verify under its CA")
	}
	if verifies(ca, cert, testNow.Add(CertificateLifetime+time.Second)) || verifies(ca, cert, testNow.Add(-clockSkew-2*time.Second)) {
		t.Error("the certificate verifies outside its validity period")
	}
	if _, err := cert.Verify(x509.VerifyOptions{Roots: ca.Pool(), CurrentTime: testNow, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}); err == nil {
		t.Error("the certificate is accepted as a server certificate")
	}
	stranger, err := InitAuthority(filepath.Join(t.TempDir(), "ca"), testNow)
	if err != nil {
		t.Fatal(err)
	}
	if verifies(stranger, cert, testNow) {
		t.Error("the certificate verifies under another CA")
	}

	// The registry's key hash is the hash of the key as the certificate
	// carries it.
	if req.KeyHash != sha256.Sum256(cert.RawSubjectPublicKeyInfo) {
		t.Error("KeyHash is not the hash of the certificate's public key")
	}

	// A certificate never outlives its CA.
	nearEnd := ca.NotAfter().Add(-24 * time.Hour)
	short, err := ca.issue(mustRequest(t, newKey(t)), testID, nearEnd)
	if err != nil || !short.NotAfter.Equal(ca.NotAfter()) || !verifies(ca, mustParse(t, short.DER), nearEnd) {
		t.Errorf("a certificate issued a day before the CA expires ends %s, the CA %s (%v)", short.NotAfter, ca.NotAfter(), err)
	}
	if _, err := ca.issue(mustRequest(t, newKey(t)), testID, ca.NotAfter()); err == nil {
		t.Error("an expired CA issued a certificate")
	}

	again, err := ca.issue(mustRequest(t, newKey(t)), testID, testNow)
	if err != nil || bytes.Equal(again.Serial, issued.Serial) {
		t.Errorf("a second certificate has the same serial (%v)", err)
	}
	for _, id := range []Identity{{}, {TenantID: testID.TenantID}, {WorkerID: testID.WorkerID}} {
		if _, err := ca.issue(req, id, testNow); err == nil {
			t.Errorf("a certificate was issued for %+v", id)
		}
	}
}

func TestParseRequest(t *testing.T) {
	key := newKey(t)
	good := signingRequest(t, key, nil)
	req, err := ParseRequest("\n  " + good + "\n\n")
	if err != nil {
		t.Fatalf("a valid request: %v", err)
	}
	spki, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	if req.KeyHash != sha256.Sum256(spki) {
		t.Error("KeyHash is not the SHA-256 of the public key")
	}

	// The same key spelled in other bytes is the same key: it must not get
	// a second certificate by looking new.
	if respelled, err := ParseRequest(respelledRequest(t, key)); err == nil && respelled.KeyHash != req.KeyHash {
		t.Error("a request that spells the same key differently has another KeyHash")
	}

	block, _ := pem.Decode([]byte(good))
	tampered := bytes.Clone(block.Bytes)
	tampered[len(tampered)-1] ^= 0x01
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	p384, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	_, edKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ca, err := InitAuthority(filepath.Join(t.TempDir(), "ca"), testNow)
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"empty":               "",
		"not PEM":             "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8A",
		"a certificate":       string(ca.BundlePEM()),
		"wrong block type":    string(pem.EncodeToMemory(&pem.Block{Type: "NEW CERTIFICATE REQUEST", Bytes: block.Bytes})),
		"trailing text":       good + "extra",
		"two requests":        good + signingRequest(t, newKey(t), nil),
		"not DER":             string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: []byte("junk")})),
		"signature tampered":  string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: tampered})),
		"RSA key":             signingRequest(t, rsaKey, nil),
		"P-384 key":           signingRequest(t, p384, nil),
		"Ed25519 key":         signingRequest(t, edKey, nil),
		"too long":            good + strings.Repeat("\n", maxCSRBytes),
		"private key instead": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte{1, 2, 3}})),
	} {
		_, err := ParseRequest(text)
		var input *tenant.InputError
		if !errors.As(err, &input) || input.Field != "csr" {
			t.Errorf("%s: err = %v, want an input error on csr", name, err)
		}
	}
}

// ADR-011: after a rotation the old CA's certificates keep working until
// they expire, new ones come from the new CA, and the old key is gone.
func TestRotationKeepsOldCertificatesValid(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ca")
	first, err := InitAuthority(dir, testNow)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, authorityFile)
	oldFile, _ := os.ReadFile(file)
	_, oldKeyPEM := pem.Decode(oldFile)
	issue := func(ca *Authority, at time.Time) *x509.Certificate {
		t.Helper()
		issued, err := ca.issue(mustRequest(t, newKey(t)), testID, at)
		if err != nil {
			t.Fatal(err)
		}
		return mustParse(t, issued.DER)
	}
	before := issue(first, testNow)

	later := testNow.Add(time.Hour)
	second, err := RotateAuthority(dir, later)
	if err != nil {
		t.Fatal(err)
	}
	if second.Fingerprint() == first.Fingerprint() {
		t.Fatal("the rotation kept the CA")
	}
	if got := mode(t, file); got != 0o600 {
		t.Errorf("CA file mode after rotation = %04o", got)
	}
	newFile, _ := os.ReadFile(file)
	if bytes.Contains(newFile, bytes.TrimSpace(oldKeyPEM)) || strings.Join(blocks(t, file), ",") != "CERTIFICATE,PRIVATE KEY" {
		t.Error("the CA file still holds the old key, or more than one certificate and key")
	}
	if second.key.Public().(*ecdsa.PublicKey).Equal(first.key.Public()) {
		t.Error("the new CA uses the old key")
	}
	// Nothing in the directory holds a private key except the CA file.
	kept, err := filepath.Glob(filepath.Join(dir, trustedDir, "*"))
	if err != nil || len(kept) != 1 {
		t.Fatalf("trusted holds %v (%v), want one certificate", kept, err)
	}
	if got := strings.Join(blocks(t, kept[0]), ","); got != "CERTIFICATE" {
		t.Errorf("the kept file holds %s", got)
	}
	leftovers, _ := filepath.Glob(filepath.Join(dir, authorityFile+".*"))
	if len(leftovers) != 0 {
		t.Errorf("temporary files were left behind: %v", leftovers)
	}

	after := issue(second, later)
	if !verifies(second, before, later) || !verifies(second, after, later) {
		t.Error("after the rotation an old or a new certificate does not verify")
	}
	if verifies(first, after, later) {
		t.Error("a certificate of the new CA verifies under the old one alone")
	}
	bundle := second.BundlePEM()
	current, rest := pem.Decode(bundle)
	earlier, tail := pem.Decode(rest)
	if current == nil || earlier == nil || len(bytes.TrimSpace(tail)) != 0 ||
		sha256.Sum256(current.Bytes) != second.Fingerprint() || sha256.Sum256(earlier.Bytes) != first.Fingerprint() {
		t.Error("the bundle is not the current CA followed by the earlier one")
	}

	reloaded, err := LoadAuthority(dir, later)
	if err != nil || reloaded.Fingerprint() != second.Fingerprint() || !verifies(reloaded, before, later) {
		t.Fatalf("reload after rotation: %v", err)
	}
	third, err := RotateAuthority(dir, later.Add(time.Hour))
	if err != nil || len(third.trusted) != 3 {
		t.Fatalf("second rotation: %v, trusting %d certificates", err, len(third.trusted))
	}

	// The operator retires the first CA by removing its certificate.
	if err := os.Remove(kept[0]); err != nil {
		t.Fatal(err)
	}
	retired, err := LoadAuthority(dir, later.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if verifies(retired, before, later.Add(time.Hour)) {
		t.Error("a certificate of a retired CA still verifies")
	}
	if !verifies(retired, after, later.Add(time.Hour)) {
		t.Error("retiring the first CA broke the certificates of the second")
	}

	if _, err := RotateAuthority(filepath.Join(t.TempDir(), "none"), later); err == nil {
		t.Error("rotating a CA that does not exist succeeded")
	}

	// An expired CA cannot serve, and rotating is the way out.
	expired := later.Add(authorityLifetime + 24*time.Hour)
	if _, err := LoadAuthority(dir, expired); err == nil {
		t.Fatal("an expired CA was loaded")
	}
	fresh, err := RotateAuthority(dir, expired)
	if err != nil {
		t.Fatalf("rotating an expired CA: %v", err)
	}
	if fresh.Fingerprint() == third.Fingerprint() || !verifies(fresh, issue(fresh, expired), expired) {
		t.Error("the rotation of an expired CA did not give a working CA")
	}
	if verifies(fresh, after, expired) {
		t.Error("a certificate of an expired CA verifies")
	}
	// Rotation still refuses a CA file that is exposed.
	if err := os.Chmod(file, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := RotateAuthority(dir, expired); err == nil {
		t.Error("an exposed CA file was rotated")
	}
}

func TestIdentityOfRejectsOtherNames(t *testing.T) {
	uri := func(s string) *url.URL {
		u, err := url.Parse(s)
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	good := testID.uri().String()
	if got := good; got != "urn:aeos:worker:0190a1b2-0000-7000-8000-00000000000a:0190a1b2-0000-7000-8000-00000000000b" {
		t.Fatalf("identity URI = %s", got)
	}
	zero := "00000000-0000-0000-0000-000000000000"
	for name, uris := range map[string][]*url.URL{
		"none":           nil,
		"two":            {uri(good), uri(good)},
		"another scheme": {uri(strings.Replace(good, "urn:", "mailto:", 1))},
		"another prefix": {uri(strings.Replace(good, "aeos:worker:", "aeos:user:", 1))},
		"one id":         {uri("urn:aeos:worker:0190a1b2-0000-7000-8000-00000000000a")},
		"three ids":      {uri(good + ":0190a1b2-0000-7000-8000-00000000000c")},
		"upper case hex": {uri(strings.ToUpper(good))},
		"not a uuid":     {uri("urn:aeos:worker:tenant:worker")},
		"zero tenant":    {uri("urn:aeos:worker:" + zero + ":0190a1b2-0000-7000-8000-00000000000b")},
		"zero worker":    {uri("urn:aeos:worker:0190a1b2-0000-7000-8000-00000000000a:" + zero)},
	} {
		if id, ok := identityOf(&x509.Certificate{URIs: uris}); ok {
			t.Errorf("%s: identity %+v was read", name, id)
		}
	}
	if id, ok := identityOf(&x509.Certificate{URIs: []*url.URL{uri(good)}}); !ok || id != testID {
		t.Errorf("the identity does not round-trip: %+v, %v", id, ok)
	}
}

// WithLifetime only shortens, for tests that watch a certificate run out.
func TestWithLifetime(t *testing.T) {
	a, err := InitAuthority(filepath.Join(t.TempDir(), "ca"), testNow)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range []time.Duration{0, time.Millisecond, CertificateLifetime, CertificateLifetime + time.Hour} {
		if _, err := a.WithLifetime(d); err == nil {
			t.Errorf("WithLifetime(%s) was taken", d)
		}
	}
	short, err := a.WithLifetime(15 * time.Second)
	if err != nil {
		t.Fatal(err)
	}
	id := Identity{TenantID: tenant.ID{1}, WorkerID: tenant.ID{2}}
	req, err := ParseRequest(signingRequest(t, newKey(t), nil))
	if err != nil {
		t.Fatal(err)
	}
	cert, err := short.issue(req, id, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if got := cert.NotAfter.Sub(cert.NotBefore); got != 15*time.Second {
		t.Fatalf("a short certificate lasts %s", got)
	}
	// The authority it was copied from is untouched.
	if cert, err := a.issue(req, id, testNow); err != nil || cert.NotAfter.Sub(cert.NotBefore) != CertificateLifetime+clockSkew {
		t.Fatalf("the original authority: %v", err)
	}
}
