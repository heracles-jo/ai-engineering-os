// Package gateway is the Control Plane end of the Worker stream (ADR-013):
// the TLS listener Workers dial, the certificate it presents, and the
// handler of WorkerGateway.Connect.
package gateway

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

const (
	// IdentityFile holds the certificate the gateway made for itself and
	// its private key, in the CA directory.
	IdentityFile = "gateway.pem"

	identityLifetime = 10 * 365 * 24 * time.Hour
	clockSkew        = 5 * time.Minute
	pinPrefix        = "sha256:"
)

// Identity is the certificate the gateway presents and how a Worker comes
// to trust it.
type Identity struct {
	certificate tls.Certificate
	leaf        *x509.Certificate
	// pinned says the gateway made the certificate itself. No authority
	// vouches for it: a Worker trusts it by its fingerprint, which the
	// member reads from the Control Plane and gives to the Worker.
	pinned bool
}

// Pin is the fingerprint a Worker must be given to trust this gateway:
// "sha256:" and the SHA-256 of the certificate in hex. It is empty for a
// certificate the operator supplied, which Workers verify like any server
// certificate, with the roots of their system.
func (id *Identity) Pin() string {
	if !id.pinned {
		return ""
	}
	return Pin(id.leaf)
}

// Fingerprint is the SHA-256 of the certificate in hex. It is public.
func (id *Identity) Fingerprint() string {
	sum := sha256.Sum256(id.leaf.Raw)
	return hex.EncodeToString(sum[:])
}

// NotAfter is when the certificate expires.
func (id *Identity) NotAfter() time.Time { return id.leaf.NotAfter }

// Pin returns the pin of a certificate: "sha256:" and its SHA-256 in hex.
func Pin(cert *x509.Certificate) string {
	sum := sha256.Sum256(cert.Raw)
	return pinPrefix + hex.EncodeToString(sum[:])
}

// ErrIdentityExists is returned by InitIdentity when the directory already
// holds a gateway certificate.
var ErrIdentityExists = errors.New("gateway: the directory already holds a gateway certificate; use rotate to replace it")

// InitIdentity makes a key and a self-signed certificate for the gateway in
// dir. It refuses to replace one that is there.
func InitIdentity(dir string, now time.Time) (*Identity, error) {
	content, err := newIdentity(now)
	if err != nil {
		return nil, err
	}
	if err := keyfile.Create(filepath.Join(dir, IdentityFile), content); errors.Is(err, keyfile.ErrExists) {
		return nil, ErrIdentityExists
	} else if err != nil {
		return nil, err
	}
	return LoadIdentity(dir, now)
}

// RotateIdentity replaces the gateway certificate in dir with a new one.
// Its fingerprint changes: every Worker that pinned the old one must be
// given the new one. The old certificate need not be valid any more.
func RotateIdentity(dir string, now time.Time) (*Identity, error) {
	if _, err := readIdentity(dir); err != nil {
		return nil, err
	}
	content, err := newIdentity(now)
	if err != nil {
		return nil, err
	}
	if err := keyfile.Replace(filepath.Join(dir, IdentityFile), content); err != nil {
		return nil, err
	}
	return LoadIdentity(dir, now)
}

func newIdentity(now time.Time) ([]byte, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("gateway: generate key: %w", err)
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127))
	if err != nil {
		return nil, fmt.Errorf("gateway: random: %w", err)
	}
	template := &x509.Certificate{
		SerialNumber:          serial.Add(serial, big.NewInt(1)),
		Subject:               pkix.Name{CommonName: "AEOS gateway"},
		DNSNames:              []string{"aeos-gateway"},
		NotBefore:             now.Add(-clockSkew),
		NotAfter:              now.Add(identityLifetime),
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		// A server certificate only. It signs nothing and is no client.
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return nil, fmt.Errorf("gateway: sign certificate: %w", err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("gateway: encode key: %w", err)
	}
	return append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8})...), nil
}

// LoadIdentity reads the certificate the gateway made for itself from dir.
// The file holds a private key and is refused unless only its owner can
// read it. A certificate that is not valid now is refused: rotate it.
func LoadIdentity(dir string, now time.Time) (*Identity, error) {
	id, err := readIdentity(dir)
	if err != nil {
		return nil, err
	}
	if err := id.validAt(now); err != nil {
		return nil, err
	}
	return id, nil
}

func readIdentity(dir string) (*Identity, error) {
	raw, err := keyfile.Read(filepath.Join(dir, IdentityFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, errors.New("gateway: no gateway certificate in the directory; create one with `gateway init` or give --gateway-tls-cert and --gateway-tls-key")
	}
	if err != nil {
		return nil, err
	}
	id, err := parseIdentity(raw, raw)
	if err != nil {
		return nil, err
	}
	// The file must be what InitIdentity wrote: one certificate, its key.
	if len(id.certificate.Certificate) != 1 || !isSelfSigned(id.leaf) {
		return nil, errors.New("gateway: " + IdentityFile + " must hold one self-signed certificate and its key")
	}
	id.pinned = true
	return id, nil
}

// LoadOperatorIdentity reads a certificate and key the operator obtained
// from a certificate authority that Workers already trust. The key file is
// refused unless only its owner can read it.
func LoadOperatorIdentity(certFile, keyFile string, now time.Time) (*Identity, error) {
	certPEM, err := os.ReadFile(certFile)
	if err != nil {
		return nil, fmt.Errorf("gateway: read the certificate file: %w", err)
	}
	keyPEM, err := keyfile.Read(keyFile)
	if err != nil {
		return nil, err
	}
	id, err := parseIdentity(certPEM, keyPEM)
	if err != nil {
		return nil, err
	}
	if err := id.validAt(now); err != nil {
		return nil, err
	}
	// Workers verify this certificate by name against their system roots.
	// One that vouches for itself would be refused by every Worker.
	if isSelfSigned(id.leaf) {
		return nil, errors.New("gateway: the certificate is self-signed; Workers cannot verify it. Use `gateway init` for a certificate that Workers pin")
	}
	if len(id.leaf.DNSNames) == 0 && len(id.leaf.IPAddresses) == 0 {
		return nil, errors.New("gateway: the certificate names no host")
	}
	return id, nil
}

func parseIdentity(certPEM, keyPEM []byte) (*Identity, error) {
	pair, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		// The error of X509KeyPair may quote neither file, but keep it out
		// of reach of a log all the same.
		return nil, errors.New("gateway: the certificate and key cannot be used together or cannot be parsed")
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		return nil, errors.New("gateway: the certificate cannot be parsed")
	}
	if !allows(leaf, x509.ExtKeyUsageServerAuth) {
		return nil, errors.New("gateway: the certificate is not a server certificate")
	}
	pair.Leaf = leaf
	return &Identity{certificate: pair, leaf: leaf}, nil
}

func (id *Identity) validAt(now time.Time) error {
	if now.Before(id.leaf.NotBefore) || !now.Before(id.leaf.NotAfter) {
		return errors.New("gateway: the gateway certificate is not valid now; replace it")
	}
	return nil
}

func isSelfSigned(cert *x509.Certificate) bool {
	return bytes.Equal(cert.RawSubject, cert.RawIssuer) && cert.CheckSignature(cert.SignatureAlgorithm, cert.RawTBSCertificate, cert.Signature) == nil
}

// allows reports whether cert may be used for usage. A certificate that
// lists no extended usage may be used for any.
func allows(cert *x509.Certificate, usage x509.ExtKeyUsage) bool {
	if len(cert.ExtKeyUsage) == 0 && len(cert.UnknownExtKeyUsage) == 0 {
		return true
	}
	for _, u := range cert.ExtKeyUsage {
		if u == usage || u == x509.ExtKeyUsageAny {
			return true
		}
	}
	return false
}

// TLSConfig is the configuration of the gateway listener. A client need
// not present a certificate, because a Worker that is enrolling has none
// yet; one that is presented must chain to clientCAs. Connect requires a
// certificate and checks it against the registry itself.
func (id *Identity) TLSConfig(clientCAs *x509.CertPool) *tls.Config {
	return &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{id.certificate},
		ClientAuth:   tls.VerifyClientCertIfGiven,
		ClientCAs:    clientCAs,
		NextProtos:   []string{"h2", "http/1.1"},
	}
}
