// Package enrollment registers Workers and issues their client certificates
// (ADR-011).
//
// A signed-in member issues a one-time code. The Worker makes its own key
// pair, sends the code with a certificate signing request, and gets back a
// short-lived client certificate. The private key never leaves the Worker.
// Every issued certificate is recorded, and the connection check
// (Service.VerifyPeer) accepts only a recorded certificate that has not been
// revoked.
package enrollment

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

const (
	// CertificateLifetime is how long a Worker certificate is valid. A
	// Worker renews it while connected (P1-001B); one that stays offline
	// longer enrolls again. Revocation does not wait for it: the registry
	// is checked on every connection.
	CertificateLifetime = 7 * 24 * time.Hour
	// A certificate is valid from a little before it was issued, so that a
	// Worker whose clock runs slightly behind can use it at once.
	clockSkew = 5 * time.Minute

	authorityLifetime = 10 * 365 * 24 * time.Hour

	// The CA directory holds authorityFile (the CA certificate and its
	// private key, readable by the owner only) and, in trustedDir, the
	// certificates of earlier CAs that are still trusted after a rotation.
	authorityFile = "ca.pem"
	trustedDir    = "trusted"

	maxCSRBytes = 8 << 10
)

// Identity is who a Worker certificate speaks for.
type Identity struct {
	TenantID tenant.ID
	WorkerID tenant.ID
}

const identityPrefix = "aeos:worker:"

// uri renders the identity as the certificate's URI name,
// urn:aeos:worker:<tenant>:<worker>.
func (id Identity) uri() *url.URL {
	return &url.URL{Scheme: "urn", Opaque: identityPrefix + tenant.FormatID(id.TenantID) + ":" + tenant.FormatID(id.WorkerID)}
}

// identityOf reads the identity from a certificate this package issued.
func identityOf(cert *x509.Certificate) (Identity, bool) {
	if len(cert.URIs) != 1 || cert.URIs[0].Scheme != "urn" {
		return Identity{}, false
	}
	rest, ok := strings.CutPrefix(cert.URIs[0].Opaque, identityPrefix)
	if !ok {
		return Identity{}, false
	}
	tenantPart, workerPart, ok := strings.Cut(rest, ":")
	if !ok {
		return Identity{}, false
	}
	var id Identity
	if id.TenantID, ok = parseID(tenantPart); !ok {
		return Identity{}, false
	}
	if id.WorkerID, ok = parseID(workerPart); !ok {
		return Identity{}, false
	}
	return id, true
}

func parseID(s string) (tenant.ID, bool) {
	var id tenant.ID
	if len(s) != 36 || s[8] != '-' || s[13] != '-' || s[18] != '-' || s[23] != '-' {
		return id, false
	}
	compact := s[0:8] + s[9:13] + s[14:18] + s[19:23] + s[24:36]
	if _, err := hex.Decode(id[:], []byte(compact)); err != nil || id == (tenant.ID{}) {
		return tenant.ID{}, false
	}
	return id, true
}

// Authority is the internal CA that signs Worker client certificates. Its
// private key lives in a file that only the owner can read (ADR-011) and is
// never written anywhere else: not to the database, a log or a response.
type Authority struct {
	cert        *x509.Certificate
	key         crypto.Signer
	fingerprint [sha256.Size]byte
	// trusted are the certificates a Worker certificate may chain to: the
	// current CA first, then earlier ones kept through a rotation.
	trusted []*x509.Certificate
	// lifetime, when set, replaces CertificateLifetime and clockSkew
	// (WithLifetime).
	lifetime time.Duration
}

// WithLifetime returns a copy of a that signs certificates valid for
// lifetime from the moment they are issued, with no allowance for clock
// skew. It is for tests that watch a certificate run its course and be
// renewed (ADR-031); lifetime must be shorter than CertificateLifetime.
// Nothing in the binaries calls it.
func (a *Authority) WithLifetime(lifetime time.Duration) (*Authority, error) {
	if lifetime < time.Second || lifetime >= CertificateLifetime {
		return nil, errors.New("enrollment: a test lifetime must be at least a second and shorter than CertificateLifetime")
	}
	short := *a
	short.lifetime = lifetime
	return &short, nil
}

// InitAuthority creates a new CA in dir, creating dir if needed. It refuses
// to touch a directory that already holds one.
func InitAuthority(dir string, now time.Time) (*Authority, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("enrollment: create CA directory: %w", err)
	}
	if err := checkDir(dir); err != nil {
		return nil, err
	}
	if _, err := os.Lstat(filepath.Join(dir, authorityFile)); err == nil {
		return nil, errAuthorityExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("enrollment: look for an existing CA: %w", err)
	}
	if err := writeNewAuthority(dir, now, false); err != nil {
		return nil, err
	}
	return LoadAuthority(dir, now)
}

// RotateAuthority replaces the CA in dir with a new one. The old
// certificate stays trusted (in trustedDir) so that Worker certificates it
// signed keep working until they expire; the old private key is gone. The
// operator removes the old certificate from trustedDir once
// CertificateLifetime has passed.
//
// A CA that has expired can be rotated too: rotating is the way out.
func RotateAuthority(dir string, now time.Time) (*Authority, error) {
	old, err := loadAuthority(dir, now, false)
	if err != nil {
		return nil, err
	}
	trusted := filepath.Join(dir, trustedDir)
	if err := os.MkdirAll(trusted, 0o700); err != nil {
		return nil, fmt.Errorf("enrollment: create %s: %w", trustedDir, err)
	}
	// The old certificate is kept first: if the next step fails, the CA
	// that is still in place is merely listed twice.
	keep := filepath.Join(trusted, hex.EncodeToString(old.fingerprint[:])+".crt")
	if err := os.WriteFile(keep, encodeCertificate(old.cert.Raw), 0o600); err != nil {
		return nil, fmt.Errorf("enrollment: keep the old CA certificate: %w", err)
	}
	if err := writeNewAuthority(dir, now, true); err != nil {
		return nil, err
	}
	return LoadAuthority(dir, now)
}

var errAuthorityExists = errors.New("enrollment: the directory already holds a CA; use rotate to replace it")

// writeNewAuthority makes a key and a self-signed CA certificate and puts
// them in place in one step, so the directory never holds a key without its
// certificate. With replace it takes the place of the CA that is there;
// without, it fails if there is one, also when two calls run at once.
func writeNewAuthority(dir string, now time.Time, replace bool) error {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return fmt.Errorf("enrollment: generate CA key: %w", err)
	}
	serial, err := newSerial()
	if err != nil {
		return err
	}
	label := make([]byte, 4)
	if _, err := rand.Read(label); err != nil {
		return fmt.Errorf("enrollment: random: %w", err)
	}
	template := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: "AEOS Worker CA " + hex.EncodeToString(label)},
		NotBefore:             now.Add(-clockSkew),
		NotAfter:              now.Add(authorityLifetime),
		IsCA:                  true,
		BasicConstraintsValid: true,
		MaxPathLenZero:        true,
		KeyUsage:              x509.KeyUsageCertSign,
		// The CA can vouch for client certificates only.
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return fmt.Errorf("enrollment: sign CA certificate: %w", err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return fmt.Errorf("enrollment: encode CA key: %w", err)
	}
	content := append(encodeCertificate(der), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8})...)

	tmp, err := os.CreateTemp(dir, authorityFile+".*")
	if err != nil {
		return fmt.Errorf("enrollment: write CA: %w", err)
	}
	defer os.Remove(tmp.Name()) // a no-op once it is renamed
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return fmt.Errorf("enrollment: write CA: %w", err)
	}
	if _, err := tmp.Write(content); err != nil {
		tmp.Close()
		return fmt.Errorf("enrollment: write CA: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("enrollment: write CA: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("enrollment: write CA: %w", err)
	}
	final := filepath.Join(dir, authorityFile)
	if replace {
		if err := os.Rename(tmp.Name(), final); err != nil {
			return fmt.Errorf("enrollment: write CA: %w", err)
		}
		return nil
	}
	// A link fails if the name exists, where a rename would replace it.
	if err := os.Link(tmp.Name(), final); errors.Is(err, os.ErrExist) {
		return errAuthorityExists
	} else if err != nil {
		return fmt.Errorf("enrollment: write CA: %w", err)
	}
	return nil
}

// LoadAuthority reads the CA from dir. It refuses a key file that anyone
// but the owner can read, like ssh does, and a directory others can write
// to: either would mean the key may have been copied or can be replaced.
func LoadAuthority(dir string, now time.Time) (*Authority, error) {
	return loadAuthority(dir, now, true)
}

// loadAuthority is LoadAuthority; without mustBeValid it also reads a CA
// outside its validity period, which only a rotation may do.
func loadAuthority(dir string, now time.Time, mustBeValid bool) (*Authority, error) {
	if err := checkDir(dir); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, authorityFile)
	info, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("enrollment: no CA in the directory; create one with `ca init`")
		}
		return nil, fmt.Errorf("enrollment: read CA: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("enrollment: the CA file must be a regular file")
	}
	if info.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("enrollment: the CA file is readable by others (mode %04o); it must be 0600", info.Mode().Perm())
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("enrollment: read CA: %w", err)
	}

	a := &Authority{}
	for {
		var block *pem.Block
		block, raw = pem.Decode(raw)
		if block == nil {
			break
		}
		switch block.Type {
		case "CERTIFICATE":
			if a.cert != nil {
				return nil, errors.New("enrollment: the CA file holds more than one certificate")
			}
			if a.cert, err = x509.ParseCertificate(block.Bytes); err != nil {
				return nil, errors.New("enrollment: the CA certificate cannot be parsed")
			}
		case "PRIVATE KEY":
			if a.key != nil {
				return nil, errors.New("enrollment: the CA file holds more than one key")
			}
			parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
			if err != nil {
				return nil, errors.New("enrollment: the CA key cannot be parsed")
			}
			signer, ok := parsed.(*ecdsa.PrivateKey)
			if !ok || signer.Curve != elliptic.P256() {
				return nil, errors.New("enrollment: the CA key must be an ECDSA P-256 key")
			}
			a.key = signer
		default:
			return nil, errors.New("enrollment: the CA file holds an unexpected block")
		}
	}
	if a.cert == nil || a.key == nil {
		return nil, errors.New("enrollment: the CA file must hold one certificate and its key")
	}
	public, ok := a.cert.PublicKey.(*ecdsa.PublicKey)
	if !ok || !public.Equal(a.key.Public()) {
		return nil, errors.New("enrollment: the CA key does not belong to the CA certificate")
	}
	if !a.cert.IsCA || a.cert.KeyUsage&x509.KeyUsageCertSign == 0 {
		return nil, errors.New("enrollment: the CA certificate may not sign certificates")
	}
	if mustBeValid && (now.Before(a.cert.NotBefore) || !now.Before(a.cert.NotAfter)) {
		return nil, errors.New("enrollment: the CA certificate is not valid now; rotate it")
	}
	a.fingerprint = sha256.Sum256(a.cert.Raw)
	a.trusted = []*x509.Certificate{a.cert}

	earlier, err := loadTrusted(filepath.Join(dir, trustedDir))
	if err != nil {
		return nil, err
	}
	for _, cert := range earlier {
		if !bytes.Equal(cert.Raw, a.cert.Raw) {
			a.trusted = append(a.trusted, cert)
		}
	}
	return a, nil
}

// loadTrusted reads the certificates of earlier CAs. They carry no key.
func loadTrusted(dir string) ([]*x509.Certificate, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("enrollment: read %s: %w", trustedDir, err)
	}
	if err := checkDir(dir); err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.HasSuffix(entry.Name(), ".crt") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	var certs []*x509.Certificate
	for _, name := range names {
		// Whoever can write the file can add a CA.
		if info, err := os.Lstat(filepath.Join(dir, name)); err != nil {
			return nil, fmt.Errorf("enrollment: read %s: %w", trustedDir, err)
		} else if info.Mode().Perm()&0o022 != 0 {
			return nil, fmt.Errorf("enrollment: %s/%s is writable by others (mode %04o)", trustedDir, name, info.Mode().Perm())
		}
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, fmt.Errorf("enrollment: read %s: %w", trustedDir, err)
		}
		block, rest := pem.Decode(raw)
		if block == nil || block.Type != "CERTIFICATE" || len(bytes.TrimSpace(rest)) != 0 {
			return nil, fmt.Errorf("enrollment: %s/%s is not one PEM certificate", trustedDir, name)
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil || !cert.IsCA {
			return nil, fmt.Errorf("enrollment: %s/%s is not a CA certificate", trustedDir, name)
		}
		certs = append(certs, cert)
	}
	return certs, nil
}

// checkDir refuses a directory that group or others can write to.
func checkDir(dir string) error {
	info, err := os.Stat(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return errors.New("enrollment: the CA directory does not exist")
		}
		return fmt.Errorf("enrollment: read CA directory: %w", err)
	}
	if !info.IsDir() {
		return errors.New("enrollment: the CA path is not a directory")
	}
	if info.Mode().Perm()&0o022 != 0 {
		return fmt.Errorf("enrollment: the CA directory is writable by others (mode %04o)", info.Mode().Perm())
	}
	return nil
}

// Fingerprint is the SHA-256 of the current CA certificate. It is public.
func (a *Authority) Fingerprint() [sha256.Size]byte { return a.fingerprint }

// NotAfter is when the current CA certificate expires.
func (a *Authority) NotAfter() time.Time { return a.cert.NotAfter }

// Pool returns the CA certificates a Worker certificate may chain to.
func (a *Authority) Pool() *x509.CertPool {
	pool := x509.NewCertPool()
	for _, cert := range a.trusted {
		pool.AddCert(cert)
	}
	return pool
}

// BundlePEM returns the trusted CA certificates, the current one first.
func (a *Authority) BundlePEM() []byte {
	var out []byte
	for _, cert := range a.trusted {
		out = append(out, encodeCertificate(cert.Raw)...)
	}
	return out
}

// Request is a certificate signing request that passed ParseRequest.
type Request struct {
	publicKey *ecdsa.PublicKey
	// KeyHash is the SHA-256 of the SubjectPublicKeyInfo.
	KeyHash [sha256.Size]byte
}

// ParseRequest reads a PEM certificate signing request. The request must be
// signed by its own key, which proves the sender holds the private key, and
// the key must be ECDSA P-256. Nothing else in the request is used: the
// names and extensions it asks for are ignored.
func ParseRequest(text string) (Request, error) {
	if len(text) > maxCSRBytes {
		return Request{}, invalid("csr", "is too long")
	}
	block, rest := pem.Decode([]byte(strings.TrimSpace(text)))
	if block == nil || block.Type != "CERTIFICATE REQUEST" || len(bytes.TrimSpace(rest)) != 0 {
		return Request{}, invalid("csr", "must be one PEM certificate signing request")
	}
	csr, err := x509.ParseCertificateRequest(block.Bytes)
	if err != nil {
		return Request{}, invalid("csr", "cannot be parsed")
	}
	if err := csr.CheckSignature(); err != nil {
		return Request{}, invalid("csr", "is not signed by its own key")
	}
	public, ok := csr.PublicKey.(*ecdsa.PublicKey)
	if !ok || public.Curve != elliptic.P256() {
		return Request{}, invalid("csr", "must use an ECDSA P-256 key")
	}
	// Hashed in the one encoding a key has, the one the certificate will
	// carry. The request's own bytes can spell the same key differently.
	spki, err := x509.MarshalPKIXPublicKey(public)
	if err != nil {
		return Request{}, invalid("csr", "cannot be parsed")
	}
	return Request{publicKey: public, KeyHash: sha256.Sum256(spki)}, nil
}

// Certificate is an issued Worker certificate.
type Certificate struct {
	DER         []byte
	Fingerprint [sha256.Size]byte
	Serial      []byte
	NotBefore   time.Time
	NotAfter    time.Time
}

// PEM encodes the certificate.
func (c Certificate) PEM() []byte { return encodeCertificate(c.DER) }

// issue signs a client certificate for id over the key of req, valid for
// CertificateLifetime from now, or until the CA expires if that is sooner. Subject, names and usages are set here and
// never taken from the request.
func (a *Authority) issue(req Request, id Identity, now time.Time) (Certificate, error) {
	if id.TenantID == (tenant.ID{}) || id.WorkerID == (tenant.ID{}) {
		return Certificate{}, errors.New("enrollment: a certificate needs a tenant and a worker")
	}
	serial, err := newSerial()
	if err != nil {
		return Certificate{}, err
	}
	now = now.UTC().Truncate(time.Second)
	lifetime, skew := CertificateLifetime, clockSkew
	if a.lifetime > 0 {
		lifetime, skew = a.lifetime, 0
	}
	// A certificate that outlived its CA would stop verifying before its
	// own end.
	notAfter := now.Add(lifetime)
	if notAfter.After(a.cert.NotAfter) {
		notAfter = a.cert.NotAfter
	}
	if !now.Before(notAfter) {
		return Certificate{}, errors.New("enrollment: the CA certificate has expired; rotate it")
	}
	template := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: "worker " + tenant.FormatID(id.WorkerID)},
		URIs:                  []*url.URL{id.uri()},
		NotBefore:             now.Add(-skew),
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, a.cert, req.publicKey, a.key)
	if err != nil {
		return Certificate{}, fmt.Errorf("enrollment: sign certificate: %w", err)
	}
	return Certificate{
		DER: der, Fingerprint: sha256.Sum256(der), Serial: serial.Bytes(),
		NotBefore: template.NotBefore, NotAfter: template.NotAfter,
	}, nil
}

// newSerial returns a random positive serial number of at most 16 bytes.
func newSerial() (*big.Int, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return nil, fmt.Errorf("enrollment: random: %w", err)
	}
	raw[0] &= 0x7f
	if raw[0] == 0 {
		raw[0] = 1
	}
	return new(big.Int).SetBytes(raw), nil
}

func encodeCertificate(der []byte) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}
