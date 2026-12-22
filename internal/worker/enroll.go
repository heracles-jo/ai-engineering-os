package worker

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
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

// EnrollOptions is what Enroll needs.
type EnrollOptions struct {
	StateDir string
	// Server is the host:port of the Control Plane's gateway.
	Server string
	// ServerPin is the fingerprint of the gateway certificate, as the
	// Control Plane shows it with the enrollment code. Empty verifies the
	// gateway by name with the roots of this system.
	ServerPin string
	// Code is the one-time enrollment code. It is sent once and not kept.
	Code string
	// KeyStorage is StorageAuto, StorageOS or StorageFile.
	KeyStorage string
	// Replace enrolls again as a new Worker in a directory that already
	// holds an enrollment. The old Worker is not revoked by this.
	Replace bool
	// Now is the clock. Nil means time.Now.
	Now func() time.Time
}

// ErrAlreadyEnrolled is returned by Enroll for a directory that holds an
// enrollment, unless Replace is set.
var ErrAlreadyEnrolled = errors.New("worker: this directory already holds an enrollment")

// ServerError is a refusal by the Control Plane, in its own words. The
// message never contains the code that was sent.
type ServerError struct {
	Status  int
	Code    string
	Message string
}

func (e *ServerError) Error() string {
	if e.Code == "" {
		return fmt.Sprintf("worker: the server answered %d", e.Status)
	}
	return fmt.Sprintf("worker: the server refused: %s (%s)", e.Message, e.Code)
}

const (
	enrollPath       = "/v1/workers/enroll"
	enrollTimeout    = 30 * time.Second
	maxResponseBytes = 64 << 10
)

// Enroll makes a key pair, has the Control Plane sign a certificate for it
// with the one-time code, and records the result in the state directory.
// The private key is made here and never leaves this machine: only a
// signing request with the public key is sent.
func Enroll(ctx context.Context, o EnrollOptions) (State, error) {
	if o.Now == nil {
		o.Now = time.Now
	}
	if err := checkServer(o.Server); err != nil {
		return State{}, err
	}
	pin := ""
	if o.ServerPin != "" {
		var err error
		if pin, err = NormalizePin(o.ServerPin); err != nil {
			return State{}, err
		}
	}
	code := strings.TrimSpace(o.Code)
	if code == "" {
		return State{}, errors.New("worker: an enrollment code is required")
	}
	// The directory is resolved once, and the lock, worker.json, the
	// certificates and a file key store are all of what it names.
	dir, err := resolveDir(o.StateDir)
	if err != nil {
		return State{}, err
	}
	o.StateDir = dir
	if err := keyfile.MakeDir(o.StateDir); err != nil {
		return State{}, err
	}
	// The lock of the state directory is held from the one reading of
	// worker.json to the last write (ADR-031): a running Worker does not
	// renew the enrollment this one replaces while it is replaced.
	unlock, err := lockForCommand(ctx, o.StateDir)
	if err != nil {
		return State{}, err
	}
	defer unlock()
	// worker.json is read once. Whether this enrollment may go on, and
	// which key it replaces if it was asked to replace one, are both said
	// by that one reading (the fourth review's M-8): read twice, another
	// enrollment that finished between the two readings would be let
	// through by the first and lose its key by the second.
	record, err := readRecord(o.StateDir)
	if err == nil {
		_, err = decodeState(record)
	}
	switch {
	case err == nil && !o.Replace:
		return State{}, ErrAlreadyEnrolled
	case err != nil && !errors.Is(err, ErrNotEnrolled) && !o.Replace:
		return State{}, err
	}
	oldStorage, oldKeyIDs := replacedKeys(record, o.Replace)

	key, pkcs8, keyID, err := makeKey()
	if err != nil {
		return State{}, err
	}
	csr, err := signingRequest(key)
	if err != nil {
		return State{}, err
	}

	// The key is stored before the request is sent. If the answer came
	// first and storing failed, the certificate would be for a key that is
	// gone, and the code would be spent.
	store, err := chooseKeyStore(o.KeyStorage, o.StateDir, keyID, pkcs8)
	if err != nil {
		return State{}, err
	}
	enrolled, err := requestCertificate(ctx, o.Server, pin, code, csr, o.Now)
	if err == nil {
		err = enrolled.check(&key.PublicKey, o.Now())
	}
	if err != nil {
		_ = store.Delete(keyID)
		return State{}, err
	}

	state := State{
		Version: stateVersion, Server: o.Server, ServerPin: pin,
		TenantID: enrolled.Worker.TenantID, WorkerID: enrolled.Worker.ID, Name: enrolled.Worker.Name,
		KeyStorage: store.Kind(), KeyID: keyID,
	}
	// The certificate goes beside the one in use, and worker.json switches
	// to it in one rename. Until then an enrollment that was here is
	// untouched; if either write fails, nothing of the new one stays.
	certFile, err := certPath(o.StateDir, keyID)
	if err == nil {
		err = keyfile.Create(certFile, []byte(enrolled.Certificate))
	}
	if err != nil {
		_ = store.Delete(keyID)
		return State{}, err
	}
	if err := saveState(o.StateDir, state); err != nil {
		_ = os.Remove(certFile)
		_ = store.Delete(keyID)
		return State{}, err
	}
	// The key and certificate of the enrollment this one was asked to
	// replace are of no use any more. Nothing else is removed: not what an
	// enrollment without --replace finds here, and not what another
	// enrollment put here after this one read worker.json.
	// That is the key in use and, after a renewal began or ended (ADR-031),
	// the key made for the next certificate and the one it replaced.
	// A key that cannot be removed now is not forgotten: when it is in the
	// store of the new enrollment, worker.json names it and the Worker
	// removes it when it connects; either way Enroll says so.
	var left []string
	for _, oldKeyID := range oldKeyIDs {
		if oldKeyID == keyID {
			continue
		}
		if err := removeKey(oldStorage, o.StateDir, oldKeyID); err != nil {
			left = append(left, oldKeyID)
		}
	}
	if len(left) == 0 {
		return state, nil
	}
	kept := false
	if oldStorage == state.KeyStorage {
		next := state
		next.StaleKeyIDs = left
		if saveState(o.StateDir, next) == nil {
			state, kept = next, true
		}
	}
	return state, &KeysLeftError{Storage: oldStorage, KeyIDs: left, Kept: kept}
}

// KeysLeftError says an enrollment that replaced another succeeded, and
// that keys of the one it replaced could not be removed.
type KeysLeftError struct {
	// Storage is the store they are in, and KeyIDs their ids.
	Storage string
	KeyIDs  []string
	// Kept says worker.json names them: the Worker removes them when it
	// connects. Otherwise they must be removed by hand.
	Kept bool
}

func (e *KeysLeftError) Error() string {
	where := "remove them by hand"
	if e.Kept {
		where = "worker.json names them and the Worker removes them when it connects"
	}
	return fmt.Sprintf("worker: enrolled, but %d key(s) of the replaced enrollment could not be removed from the %s key store (%s): %s",
		len(e.KeyIDs), e.Storage, where, strings.Join(e.KeyIDs, ", "))
}

// removeKey removes the key with id from the store storage names and its
// certificate from dir. A key or a certificate that is not there is
// removed already.
func removeKey(storage, dir, id string) error {
	store, err := openKeyStore(storage, dir)
	if err != nil {
		return err
	}
	if err := store.Delete(id); err != nil {
		return err
	}
	path, err := certPath(dir, id)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("worker: remove a certificate: %w", err)
	}
	return nil
}

// makeKey makes a key pair for a certificate: the private key, its PKCS#8
// encoding and its key id, the first 16 bytes of the SHA-256 of its public
// key in hex.
func makeKey() (*ecdsa.PrivateKey, []byte, string, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, "", fmt.Errorf("worker: generate key: %w", err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, nil, "", fmt.Errorf("worker: encode key: %w", err)
	}
	return key, pkcs8, keyIDOf(&key.PublicKey), nil
}

// keyIDOf is the key id of a public key.
func keyIDOf(public *ecdsa.PublicKey) string {
	spki, err := x509.MarshalPKIXPublicKey(public)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(spki)
	return hex.EncodeToString(sum[:16])
}

// signingRequest is the PEM signing request for key. The server decides
// every name in the certificate; the request carries the public key and
// proves possession of the private one.
func signingRequest(key *ecdsa.PrivateKey) ([]byte, error) {
	der, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{}, key)
	if err != nil {
		return nil, fmt.Errorf("worker: make signing request: %w", err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: der}), nil
}

type enrollResponse struct {
	Worker struct {
		ID       string `json:"id"`
		TenantID string `json:"tenantId"`
		Name     string `json:"name"`
	} `json:"worker"`
	Certificate string `json:"certificate"`
}

// check refuses an answer that is not a certificate for the key this
// Worker just made.
func (r enrollResponse) check(public *ecdsa.PublicKey, now time.Time) error {
	if r.Worker.ID == "" || r.Worker.TenantID == "" {
		return errors.New("worker: the server's answer names no worker")
	}
	// Checked before anything of the answer is kept. The values are not
	// quoted: they are what is being refused.
	if !idPattern.MatchString(r.Worker.ID) || !idPattern.MatchString(r.Worker.TenantID) {
		return errors.New("worker: the server's answer names a worker or a tenant by something that is not an id")
	}
	cert, err := parseCertificate([]byte(r.Certificate))
	if err != nil {
		return err
	}
	if certified, ok := cert.PublicKey.(*ecdsa.PublicKey); !ok || !certified.Equal(public) {
		return errors.New("worker: the server's certificate is not for this Worker's key")
	}
	if !now.Before(cert.NotAfter) {
		return errors.New("worker: the server's certificate has already expired; check this machine's clock")
	}
	return nil
}

func requestCertificate(ctx context.Context, server, pin, code string, csr []byte, now func() time.Time) (enrollResponse, error) {
	body, err := json.Marshal(map[string]string{"code": code, "csr": string(csr)})
	if err != nil {
		return enrollResponse{}, fmt.Errorf("worker: encode request: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, enrollTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://"+server+enrollPath, bytes.NewReader(body))
	if err != nil {
		return enrollResponse{}, errors.New("worker: the server address cannot be used")
	}
	req.Header.Set("Content-Type", "application/json")
	// A proxy of the environment is used as the stream uses it. TLS runs
	// through it to the gateway, which is checked all the same.
	// Enrollment must also work where offering h2 is blocked. Use HTTP/1.1
	// from the outset: a one-time code must never be retried.
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	transport := &http.Transport{Proxy: http.ProxyFromEnvironment, TLSClientConfig: serverTLS(pin, "", now), Protocols: protocols}
	defer transport.CloseIdleConnections()
	// No redirect is followed: the code goes to the server that was named.
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Do(req)
	if err != nil {
		// The error names the server, never the body that was sent.
		return enrollResponse{}, fmt.Errorf("worker: the server could not be reached: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil || len(raw) > maxResponseBytes {
		return enrollResponse{}, errors.New("worker: the server's answer cannot be read")
	}
	if resp.StatusCode != http.StatusCreated {
		var refusal struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}
		_ = json.Unmarshal(raw, &refusal)
		return enrollResponse{}, &ServerError{Status: resp.StatusCode, Code: refusal.Code, Message: refusal.Message}
	}
	var out enrollResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return enrollResponse{}, errors.New("worker: the server's answer cannot be parsed")
	}
	return out, nil
}

// Status describes an enrollment without touching the private key.
type Status struct {
	State
	CertNotAfter    time.Time
	CertFingerprint string
}

// ReadStatus reads the enrollment in dir.
func ReadStatus(dir string) (Status, error) {
	dir, err := resolveDir(dir)
	if err != nil {
		return Status{}, err
	}
	state, err := loadState(dir)
	if err != nil {
		return Status{}, err
	}
	cert, err := loadCertificate(dir, state.KeyID)
	if errors.Is(err, os.ErrNotExist) {
		return Status{}, ErrNotEnrolled
	}
	if err != nil {
		return Status{}, err
	}
	sum := sha256.Sum256(cert.Raw)
	return Status{State: state, CertNotAfter: cert.NotAfter, CertFingerprint: hex.EncodeToString(sum[:])}, nil
}
