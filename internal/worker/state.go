// Package worker is the Worker's side of enrollment and of the stream to
// the Control Plane (ADR-011, ADR-013).
package worker

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

const (
	stateFile = "worker.json"
	// The certificate of a key is in <key id>.crt. Named after its key, a
	// new certificate never overwrites the one in use: the enrollment
	// changes hands when worker.json does, in one rename.
	certFileSuffix = ".crt"

	stateVersion = 1
)

// ErrNotEnrolled is returned when the state directory holds no enrollment.
var ErrNotEnrolled = errors.New("worker: not enrolled; run `enroll` first")

// State is what a Worker remembers between runs. It holds no secret: the
// private key is in the key store it names.
type State struct {
	Version int `json:"version"`
	// Server is the host:port of the Control Plane's gateway.
	Server string `json:"server"`
	// ServerPin is the fingerprint of the gateway certificate this Worker
	// trusts, "sha256:<hex>". Empty means the gateway is verified by name
	// with the roots of this system.
	ServerPin string `json:"serverPin,omitempty"`
	TenantID  string `json:"tenantId"`
	WorkerID  string `json:"workerId"`
	Name      string `json:"name"`
	// KeyStorage says where the private key is: "os" or "file".
	KeyStorage string `json:"keyStorage"`
	// KeyID names the key in that store.
	KeyID string `json:"keyId"`
}

var pinPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

// idPattern is the one form in which the Control Plane writes the id of a
// tenant or a Worker (tenant.FormatID). The Worker keeps nothing else as
// one: the Worker id goes on every line of its log, and what the server
// answered is not the Worker's to trust (ADR-024).
var idPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// NormalizePin accepts a fingerprint as the Control Plane prints it, with
// or without the "sha256:" prefix, in either case, with or without the
// colons openssl puts between bytes, and returns it as "sha256:<hex>".
func NormalizePin(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimPrefix(s, "sha256:")
	s = "sha256:" + strings.ReplaceAll(s, ":", "")
	if !pinPattern.MatchString(s) {
		return "", errors.New("worker: the server fingerprint must be the 64 hex digits of a SHA-256")
	}
	return s, nil
}

// hostPattern is a host name as DNS has it: labels of letters, digits and
// hyphens, joined by dots.
var hostPattern = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?)*\.?$`)

// checkServer accepts a host name or an IP address, and a port number, and
// nothing else (the fifth review's M-11): the address is kept in
// worker.json and goes on every line of the Worker's log and into what its
// commands print, so what would put more there (user information before
// an "@", a query, a path) is refused before it is kept.
func checkServer(addr string) error {
	bad := errors.New("worker: the server must be host:port, a host name or an IP address and a port number")
	host, port, err := net.SplitHostPort(addr)
	if err != nil || host == "" || port == "" {
		return bad
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 || strconv.Itoa(n) != port {
		return bad
	}
	if net.ParseIP(host) == nil && (len(host) > 253 || !hostPattern.MatchString(host)) {
		return bad
	}
	return nil
}

// maxNameRunes is the longest name the Control Plane gives a Worker
// (enrollment.maxNameRunes).
const maxNameRunes = 100

// validName is what a Worker keeps and shows as its name: text of at most
// maxNameRunes characters without control characters, as the Control
// Plane makes names. What else a server answers there is not kept.
func validName(name string) bool {
	return utf8.ValidString(name) && !strings.ContainsFunc(name, unicode.IsControl) && utf8.RuneCountInString(name) <= maxNameRunes
}

func (s State) validate() error {
	switch {
	case s.Version != stateVersion:
		return fmt.Errorf("worker: %s has version %d; this build reads version %d", stateFile, s.Version, stateVersion)
	case checkServer(s.Server) != nil:
		return fmt.Errorf("worker: %s names no server", stateFile)
	case s.ServerPin != "" && !pinPattern.MatchString(s.ServerPin):
		return fmt.Errorf("worker: %s holds a malformed server fingerprint", stateFile)
	case s.TenantID == "" || s.WorkerID == "" || s.KeyID == "":
		return fmt.Errorf("worker: %s is incomplete", stateFile)
	case !idPattern.MatchString(s.TenantID) || !idPattern.MatchString(s.WorkerID):
		return fmt.Errorf("worker: %s holds a tenant or a worker id that is not an id", stateFile)
	case s.KeyStorage != StorageOS && s.KeyStorage != StorageFile:
		return fmt.Errorf("worker: %s names an unknown key storage", stateFile)
	case !validName(s.Name):
		return fmt.Errorf("worker: %s holds a name that is not one the Control Plane gives", stateFile)
	}
	return nil
}

// readStateFile reads worker.json. Tests put their own reader here, to
// have something happen at a known moment after the file was read; nothing
// else writes it.
var readStateFile = keyfile.Read

// readRecord reads worker.json in dir, once, as it is. A directory without
// one, or no directory, is ErrNotEnrolled.
func readRecord(dir string) ([]byte, error) {
	raw, err := readStateFile(filepath.Join(dir, stateFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotEnrolled
	}
	if err != nil {
		// A state directory that does not exist is no enrollment either.
		if _, statErr := os.Stat(dir); errors.Is(statErr, os.ErrNotExist) {
			return nil, ErrNotEnrolled
		}
		return nil, err
	}
	return raw, nil
}

// decodeState is the enrollment a worker.json records, or why it is none.
func decodeState(record []byte) (State, error) {
	var s State
	if err := json.Unmarshal(record, &s); err != nil {
		return State{}, fmt.Errorf("worker: %s cannot be parsed", stateFile)
	}
	if err := s.validate(); err != nil {
		return State{}, err
	}
	return s, nil
}

// LoadState reads the enrollment in dir.
func LoadState(dir string) (State, error) {
	record, err := readRecord(dir)
	if err != nil {
		return State{}, err
	}
	return decodeState(record)
}

// replacedKey returns the key that goes once an enrollment has taken the
// place of the one record describes: where that worker.json says the
// private key is and which key it is. It returns nothing unless the
// enrollment was asked to replace (--replace): an enrollment that was not
// removes no key but its own, whatever is in the directory by then.
//
// record is the worker.json as Enroll read it, the one time it reads it,
// and never a later reading: what another enrollment wrote in the meantime
// is not what this one was asked to replace. It asks less of the record
// than decodeState does: the two values must be what a key store and a key
// id are, and nothing else is looked at. A record that names a Worker by
// something that is no id does not start a Worker (LoadState), and its key
// is still the key to remove.
func replacedKey(record []byte, replace bool) (storage, keyID string) {
	if !replace {
		return "", ""
	}
	var s struct {
		KeyStorage string `json:"keyStorage"`
		KeyID      string `json:"keyId"`
	}
	if json.Unmarshal(record, &s) != nil || !keyIDPattern.MatchString(s.KeyID) || (s.KeyStorage != StorageOS && s.KeyStorage != StorageFile) {
		return "", ""
	}
	return s.KeyStorage, s.KeyID
}

func saveState(dir string, s State) error {
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("worker: encode state: %w", err)
	}
	return keyfile.Replace(filepath.Join(dir, stateFile), append(raw, '\n'))
}

func certPath(dir, keyID string) (string, error) {
	if !keyIDPattern.MatchString(keyID) {
		return "", errors.New("worker: malformed key id")
	}
	return filepath.Join(dir, keyID+certFileSuffix), nil
}

// loadCertificate reads the certificate of the key with keyID from dir.
func loadCertificate(dir, keyID string) (*x509.Certificate, error) {
	path, err := certPath(dir, keyID)
	if err != nil {
		return nil, err
	}
	raw, err := keyfile.Read(path)
	if err != nil {
		return nil, err
	}
	return parseCertificate(raw)
}

func parseCertificate(raw []byte) (*x509.Certificate, error) {
	block, rest := pem.Decode(raw)
	if block == nil || block.Type != "CERTIFICATE" || len(strings.TrimSpace(string(rest))) != 0 {
		return nil, errors.New("worker: the certificate is not one PEM certificate")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, errors.New("worker: the certificate cannot be parsed")
	}
	return cert, nil
}

// systemRoots is nil, which means the roots of the system. Tests put
// their own authority here; nothing else writes it.
var systemRoots *x509.CertPool

// What a check of a pinned gateway certificate finds. They are this
// Worker's own words, and say "certificate".
var (
	errNoCertificate = errors.New("worker: the server presented no certificate")
	errPinMismatch   = errors.New("worker: the server's certificate is not the one this Worker trusts (fingerprint mismatch)")
	errNotValidNow   = errors.New("worker: the server's certificate is not valid now")
)

// serverTLS is how this Worker checks the gateway. With a pin it accepts
// exactly the certificate with that fingerprint, inside its validity
// period, and nothing else: no authority can vouch for another one. Without
// a pin it verifies the certificate by name with the roots of the system.
func serverTLS(pin string, now func() time.Time) *tls.Config {
	cfg := &tls.Config{MinVersion: tls.VersionTLS13}
	if pin == "" {
		cfg.RootCAs = systemRoots
		return cfg
	}
	// The chain is not verified by the TLS library, because a pinned
	// certificate chains to nothing. VerifyConnection takes its place and
	// runs on every handshake, resumed ones too.
	cfg.InsecureSkipVerify = true
	cfg.VerifyConnection = func(cs tls.ConnectionState) error {
		if len(cs.PeerCertificates) == 0 {
			return errNoCertificate
		}
		leaf := cs.PeerCertificates[0]
		sum := sha256.Sum256(leaf.Raw)
		if "sha256:"+hex.EncodeToString(sum[:]) != pin {
			return errPinMismatch
		}
		if t := now(); t.Before(leaf.NotBefore) || !t.Before(leaf.NotAfter) {
			return errNotValidNow
		}
		return nil
	}
	return cfg
}

// TrustServer changes how this Worker checks the gateway: by the
// fingerprint pin, or with an empty pin by name with the roots of the
// system. It is what a Worker is told after the gateway certificate
// changed.
//
// It reads worker.json and writes it back holding the lock of the state
// directory, as enroll does (the fifth review's M-12): an enrollment that
// replaced this one in the meantime is not undone by writing back what was
// read before it.
func TrustServer(ctx context.Context, dir, pin string) (State, error) {
	if pin != "" {
		var err error
		if pin, err = NormalizePin(pin); err != nil {
			return State{}, err
		}
	}
	var state State
	err := withStateLock(ctx, dir, true, func() error {
		var err error
		if state, err = LoadState(dir); err != nil {
			return err
		}
		state.ServerPin = pin
		return saveState(dir, state)
	})
	if err != nil {
		return State{}, err
	}
	return state, nil
}
