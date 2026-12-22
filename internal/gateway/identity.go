// Package gateway is the Control Plane end of the Worker stream (ADR-013):
// the TLS listener Workers dial, the certificate it presents, and the
// handler of WorkerGateway.Connect.
package gateway

import (
	"bytes"
	"context"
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

	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

const (
	// IdentityFile holds the certificate the gateway made for itself and
	// its private key, in the CA directory.
	IdentityFile = "gateway.pem"
	// NextIdentityFile holds the certificate prepared to replace it, in the
	// same form (ADR-031). Workers are told its pin while the gateway still
	// presents the one in IdentityFile; rotate puts it in its place.
	NextIdentityFile = "gateway-next.pem"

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

// RotateIdentity replaces the gateway certificate in dir. With a
// certificate prepared by PrepareIdentity it is that one, whose pin the
// connected Workers have been told; without one it is a new certificate,
// and every Worker that pinned the old one must be given the new pin by
// hand. The old certificate need not be valid any more. prepared says
// which it was.
func RotateIdentity(dir string, clock func() time.Time) (id *Identity, prepared bool, err error) {
	unlock, now, err := lockIdentitiesAt(dir, clock)
	if err != nil {
		return nil, false, err
	}
	defer unlock()
	if _, err := readIdentity(dir); err != nil {
		return nil, false, err
	}
	nextPath := filepath.Join(dir, NextIdentityFile)
	content, err := keyfile.Read(nextPath)
	rotationRead()
	switch {
	case err == nil:
		next, err := parseStoredIdentity(content, NextIdentityFile)
		if err != nil {
			return nil, false, err
		}
		if err := next.validAt(now); err != nil {
			return nil, false, errors.New("gateway: the prepared certificate is not valid now; remove " + NextIdentityFile + " and prepare another")
		}
		prepared = true
	case errors.Is(err, os.ErrNotExist):
		if content, err = newIdentity(now); err != nil {
			return nil, false, err
		}
	default:
		return nil, false, err
	}
	if err := keyfile.Replace(filepath.Join(dir, IdentityFile), content); err != nil {
		return nil, false, err
	}
	// Removed after it took its place: a rotation that stops between the
	// two leaves the same certificate in both, which is told as no next.
	// Only the certificate this rotation read is removed: another one
	// prepared meanwhile (after another rotation took this one) stays.
	if prepared {
		now, err := keyfile.Read(nextPath)
		switch {
		case errors.Is(err, os.ErrNotExist):
		case err != nil:
			return nil, false, err
		case bytes.Equal(now, content):
			rotationRemoving()
			if err := os.Remove(nextPath); err != nil && !errors.Is(err, os.ErrNotExist) {
				return nil, false, fmt.Errorf("gateway: remove the prepared certificate: %w", err)
			}
		}
	}
	id, err = LoadIdentity(dir, now)
	return id, prepared, err
}

// identityLockWait is how long prepare and rotate wait for one another.
// Tests shorten it.
var identityLockWait = time.Minute

// ErrIdentityBusy says another prepare or rotate held the directory for
// longer than identityLockWait.
var ErrIdentityBusy = errors.New("gateway: another gateway prepare or rotate is changing the directory; try again when it is done")

// lockIdentities takes the lock of the CA directory dir for a prepare, a
// rotate or a server that starts, so that the certificates are changed one
// at a time (the third review's B-L5, A-N9): what a rotation read is what
// it puts in place and removes, and what a server reads is of one moment
// (the fourth review's B-M16). The lock is of the directory the files
// filepath.Join names in dir are in (dirlock.Dir), as the files are.
func lockIdentities(dir string) (func(), error) {
	ctx, cancel := context.WithTimeout(context.Background(), identityLockWait)
	defer cancel()
	unlock, err := dirlock.Lock(ctx, dir, "gateway.lock")
	if errors.Is(err, dirlock.ErrBusy) {
		return nil, ErrIdentityBusy
	}
	if err != nil {
		return nil, err
	}
	return unlock, nil
}

// lockIdentitiesAt is lockIdentities for an operation that checks
// validity: it reads the clock once it holds the lock, so that what is
// checked is checked at the time the operation runs, by the wall clock
// (the fifth review's B-L18; the sixth review's B-L18: a time read before,
// moved on by a monotonic wait, missed a caller delayed before it asked
// and a wall clock that moved on its own). Tests give a clock of their own.
func lockIdentitiesAt(dir string, clock func() time.Time) (func(), time.Time, error) {
	identitiesLocking()
	unlock, err := lockIdentities(dir)
	if err != nil {
		return nil, time.Time{}, err
	}
	return unlock, clock(), nil
}

// identitiesLocking runs when an operation is about to wait for the lock
// of the gateway's certificates. Tests put their own here, as for
// rotationRead.
var identitiesLocking = func() {}

// LoadIdentities reads the certificate the gateway made for itself and the
// one prepared to replace it, as LoadIdentity and LoadNextIdentity do, at
// one moment: under the lock prepare and rotate hold, so that a rotation
// that runs meanwhile is not read half (the fourth review's B-M16). next is
// nil when none is prepared.
func LoadIdentities(dir string, clock func() time.Time) (current, next *Identity, err error) {
	unlock, now, err := lockIdentitiesAt(dir, clock)
	if err != nil {
		return nil, nil, err
	}
	defer unlock()
	if current, err = LoadIdentity(dir, now); err != nil {
		return nil, nil, err
	}
	identitiesRead()
	if next, err = LoadNextIdentity(dir, now); err != nil {
		return nil, nil, err
	}
	return current, next, nil
}

// identitiesRead runs when LoadIdentities has read the certificate in use,
// as rotationRead does.
var identitiesRead = func() {}

// rotationRead runs when RotateIdentity has read the prepared certificate.
// Tests put their own here, to have something happen at that moment;
// nothing else writes it.
var rotationRead = func() {}

// rotationRemoving runs when RotateIdentity is about to remove the prepared
// certificate it read, as rotationRead does.
var rotationRemoving = func() {}

// ErrNextExists is returned by PrepareIdentity when a certificate is
// prepared already.
var ErrNextExists = errors.New("gateway: a certificate is prepared already; rotate to it, or remove " + NextIdentityFile + " to prepare another")

// PrepareIdentity makes the key and self-signed certificate that will
// replace the gateway certificate in dir, and keeps it beside it until
// RotateIdentity puts it in its place. A server started meanwhile tells
// its pin to every Worker that pins the gateway (ADR-031).
func PrepareIdentity(dir string, clock func() time.Time) (*Identity, error) {
	unlock, now, err := lockIdentitiesAt(dir, clock)
	if err != nil {
		return nil, err
	}
	defer unlock()
	if _, err := readIdentity(dir); err != nil {
		return nil, err
	}
	content, err := newIdentity(now)
	if err != nil {
		return nil, err
	}
	if err := keyfile.Create(filepath.Join(dir, NextIdentityFile), content); errors.Is(err, keyfile.ErrExists) {
		return nil, ErrNextExists
	} else if err != nil {
		return nil, err
	}
	// What was written, not what the file holds by now: a rotation may
	// have taken it already.
	return parseStoredIdentity(content, NextIdentityFile)
}

// LoadNextIdentity reads the certificate prepared to replace the gateway
// certificate in dir, or returns nil when none is. Like the one in use it
// must be valid now and readable by its owner only.
func LoadNextIdentity(dir string, now time.Time) (*Identity, error) {
	raw, err := keyfile.Read(filepath.Join(dir, NextIdentityFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	id, err := parseStoredIdentity(raw, NextIdentityFile)
	if err != nil {
		return nil, err
	}
	if err := id.validAt(now); err != nil {
		return nil, errors.New("gateway: the prepared certificate is not valid now; remove " + NextIdentityFile + " and prepare another")
	}
	return id, nil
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
	return parseStoredIdentity(raw, IdentityFile)
}

// parseStoredIdentity reads what InitIdentity or PrepareIdentity wrote to
// the file name: one self-signed certificate and its key.
func parseStoredIdentity(raw []byte, name string) (*Identity, error) {
	id, err := parseIdentity(raw, raw)
	if err != nil {
		return nil, err
	}
	if len(id.certificate.Certificate) != 1 || !isSelfSigned(id.leaf) {
		return nil, errors.New("gateway: " + name + " must hold one self-signed certificate and its key")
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
