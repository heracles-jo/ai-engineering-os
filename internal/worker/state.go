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
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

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
	// NextServerPin is the fingerprint of the certificate the gateway will
	// present after its rotation, as the gateway told it (ADR-031). It is
	// trusted besides ServerPin, and takes its place once a handshake
	// shows it. Empty when no rotation is prepared or ServerPin is empty.
	NextServerPin string `json:"nextServerPin,omitempty"`
	// ControlSeq is the seq of the last control update this Worker kept.
	ControlSeq uint64 `json:"controlSeq,omitempty"`
	// PendingKeyID names the key made for the next certificate, in
	// KeyStorage, while a renewal is under way.
	PendingKeyID string `json:"pendingKeyId,omitempty"`
	// RetiredKeyID names the key of the certificate a renewal replaced. It
	// is removed, with its certificate, once a stream opened with the new
	// one.
	RetiredKeyID string `json:"retiredKeyId,omitempty"`
	// StaleKeyIDs name keys, in KeyStorage, that this enrollment no longer
	// uses and that could not be removed yet. They are removed, with their
	// certificates, each time a stream opens.
	StaleKeyIDs []string `json:"staleKeyIds,omitempty"`
}

// equal reports whether two states say the same.
func (s State) equal(o State) bool {
	a, b := s, o
	a.StaleKeyIDs, b.StaleKeyIDs = nil, nil
	return reflect.DeepEqual(a, b) && slices.Equal(s.StaleKeyIDs, o.StaleKeyIDs)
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

func checkServer(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || host == "" || port == "" {
		return errors.New("worker: the server must be host:port")
	}
	return nil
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
	case s.NextServerPin != "" && (s.ServerPin == "" || !pinPattern.MatchString(s.NextServerPin)):
		return fmt.Errorf("worker: %s holds a malformed next server fingerprint", stateFile)
	case s.PendingKeyID != "" && (!keyIDPattern.MatchString(s.PendingKeyID) || s.PendingKeyID == s.KeyID):
		return fmt.Errorf("worker: %s holds a malformed pending key id", stateFile)
	case s.RetiredKeyID != "" && (!keyIDPattern.MatchString(s.RetiredKeyID) || s.RetiredKeyID == s.KeyID || s.RetiredKeyID == s.PendingKeyID):
		return fmt.Errorf("worker: %s holds a malformed retired key id", stateFile)
	}
	// A key has one role: in use, made for the next certificate, replaced
	// by a renewal, or left to remove.
	for i, id := range s.StaleKeyIDs {
		if !keyIDPattern.MatchString(id) || id == s.KeyID || id == s.PendingKeyID || id == s.RetiredKeyID || slices.Contains(s.StaleKeyIDs[:i], id) {
			return fmt.Errorf("worker: %s holds a malformed stale key id", stateFile)
		}
	}
	return nil
}

// resolveDir is the state directory dir as the system finds it: absolute,
// with every symbolic link followed where the system follows it, so that
// "d/link/.." is the parent of where link points, as open(2) has it, and
// not "d", as filepath.Clean has it (the third review's B-M5). Every
// command resolves it once and uses that for the lock, worker.json, the
// certificates and the key files: two spellings of one directory are one
// lock. What does not exist yet is kept as it is spelled, cleaned: it
// holds no link.
func resolveDir(dir string) (string, error) {
	if dir == "" {
		dir = "."
	}
	if !filepath.IsAbs(dir) {
		wd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("worker: resolve the state directory: %w", err)
		}
		// Not filepath.Join, which would clean dir before it is resolved.
		dir = wd + string(filepath.Separator) + dir
	}
	var missing []string
	for {
		resolved, err := filepath.EvalSymlinks(dir)
		if err == nil {
			return filepath.Join(append([]string{resolved}, missing...)...), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("worker: resolve the state directory: %w", err)
		}
		parent, name := splitLast(dir)
		if parent == "" {
			return "", fmt.Errorf("worker: resolve the state directory: %w", err)
		}
		missing = append([]string{name}, missing...)
		dir = parent
	}
}

// splitLast splits the last name off path as it is spelled. parent is ""
// when there is none.
func splitLast(path string) (parent, name string) {
	end := len(path)
	for end > 0 && os.IsPathSeparator(path[end-1]) {
		end--
	}
	i := end - 1
	for i >= 0 && !os.IsPathSeparator(path[i]) {
		i--
	}
	if i < 0 || end == 0 || i == end-1 {
		return "", ""
	}
	parent = path[:i]
	if parent == "" || filepath.VolumeName(path) == parent {
		parent += string(filepath.Separator)
	}
	return parent, path[i+1 : end]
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
	dir, err := resolveDir(dir)
	if err != nil {
		return State{}, err
	}
	return loadState(dir)
}

// loadState is LoadState for a resolved state directory.
func loadState(dir string) (State, error) {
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
	storage, ids := replacedKeys(record, replace)
	if len(ids) == 0 {
		return "", ""
	}
	return storage, ids[0]
}

// replacedKeys is replacedKey with the keys a renewal made (ADR-031): the
// key in use first, then the one made for the next certificate, the one a
// renewal replaced and those that could not be removed yet, each only when
// it is what a key id is. Each field is read by itself: one that is
// damaged does not keep the others from going.
func replacedKeys(record []byte, replace bool) (storage string, ids []string) {
	if !replace {
		return "", nil
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(record, &fields) != nil {
		return "", nil
	}
	text := func(name string) string {
		var v string
		if json.Unmarshal(fields[name], &v) != nil {
			return ""
		}
		return v
	}
	// Without a known store no key can be found. With one, every name
	// that reads as a key id is one to remove, whatever the others are:
	// a damaged key in use does not keep the keys of a renewal (the third
	// review's A-N8, B-M6).
	storage = text("keyStorage")
	if storage != StorageOS && storage != StorageFile {
		return "", nil
	}
	more := []string{text("keyId"), text("pendingKeyId"), text("retiredKeyId")}
	var stale []json.RawMessage
	_ = json.Unmarshal(fields["staleKeyIds"], &stale)
	for _, raw := range stale {
		var id string
		if json.Unmarshal(raw, &id) == nil {
			more = append(more, id)
		}
	}
	for _, id := range more {
		if keyIDPattern.MatchString(id) && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return "", nil
	}
	return storage, ids
}

func saveState(dir string, s State) error {
	// What could not be read back is not written: a writer that would
	// give one key two roles stops here (ADR-031 decision 10).
	if err := s.validate(); err != nil {
		return err
	}
	return writeState(dir, s)
}

// writeState writes s as it is. Only saveState and tests that need a
// worker.json no writer would write call it.
func writeState(dir string, s State) error {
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

// serverTLS is how this Worker checks the gateway. With a pin it accepts
// exactly the certificate with that fingerprint, or with next, the one the
// gateway said it presents after its rotation, inside its validity period,
// and nothing else: no authority can vouch for another one. Without a pin
// it verifies the certificate by name with the roots of the system, and
// next is not looked at.
func serverTLS(pin, next string, now func() time.Time) *tls.Config {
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
			return errors.New("worker: the server presented no certificate")
		}
		leaf := cs.PeerCertificates[0]
		sum := sha256.Sum256(leaf.Raw)
		got := "sha256:" + hex.EncodeToString(sum[:])
		if got != pin && (next == "" || got != next) {
			return errors.New("worker: the server's certificate is not the one this Worker trusts (fingerprint mismatch)")
		}
		if t := now(); t.Before(leaf.NotBefore) || !t.Before(leaf.NotAfter) {
			return errors.New("worker: the server's certificate is not valid now")
		}
		return nil
	}
	return cfg
}

// TrustServer changes how this Worker checks the gateway: by the
// fingerprint pin, or with an empty pin by name with the roots of the
// system. It is what a Worker is told after the gateway certificate
// changed. It holds the lock of the state directory while it reads and
// writes, as every writer of worker.json does: a running Worker does not
// write over it, and it does not write over the Worker.
func TrustServer(dir, pin string) (State, error) {
	if pin != "" {
		var err error
		if pin, err = NormalizePin(pin); err != nil {
			return State{}, err
		}
	}
	dir, err := resolveDir(dir)
	if err != nil {
		return State{}, err
	}
	unlock, err := lockForCommand(context.Background(), dir)
	if err != nil {
		return State{}, err
	}
	defer unlock()
	state, err := loadState(dir)
	if err != nil {
		return State{}, err
	}
	// What the gateway said it presents next is forgotten with the rest:
	// whoever runs this decides what the Worker trusts.
	state.ServerPin, state.NextServerPin = pin, ""
	if err := saveState(dir, state); err != nil {
		return State{}, err
	}
	return state, nil
}
