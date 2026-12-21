package worker

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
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
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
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

// ServerError is a refusal by the Control Plane. What it says is this
// Worker's own words for the code of the refusal, and nothing the server
// wrote (the fifth review's M-11): the server's message is not kept, and a
// code that is not one of the server's known codes is not kept either. A
// server, or something that stands in its place, cannot have the Worker
// print anything through it, not the enrollment code it was sent.
type ServerError struct {
	Status int
	// Code is the server's code for the refusal when it is one of those
	// the enrollment API answers (refusalSentences), and "" otherwise.
	Code string
}

// refusalSentences are the codes the enrollment API refuses with
// (internal/controlplane), each with what this Worker says for it.
var refusalSentences = map[string]string{
	"invalid_enrollment_code": "the enrollment code is invalid, expired or already used",
	"public_key_reused":       "the key of the request already has a certificate",
	"invalid_request":         "the server did not take the request as it was sent",
	"unavailable":             "the server is busy; try again",
	"internal":                "the server failed to complete the request; try again",
}

func (e *ServerError) Error() string {
	if sentence, ok := refusalSentences[e.Code]; ok {
		return fmt.Sprintf("worker: the server refused: %s (%s, HTTP %d)", sentence, e.Code, e.Status)
	}
	return fmt.Sprintf("worker: the server answered HTTP %d", e.Status)
}

// LeftCredentials is an enrollment that left a private key or a
// certificate it meant to remove (the fifth review's M-10): a key it made
// and did not use, after the enrollment failed, or the key and the
// certificate of the enrollment it replaced, after it succeeded. The store
// refused to remove it; the enrollment says so instead of leaving it
// without a word. Its text names each by its key id (the hash of the
// public key, not a secret) and where it is.
type LeftCredentials struct {
	// Err is why the enrollment failed. It is nil when the enrollment
	// succeeded: Enroll then returns the new enrollment with this error.
	Err  error
	Left []LeftCredential
}

// LeftCredential is one private key or certificate that is still there.
type LeftCredential struct {
	// Kind is StorageOS or StorageFile for a private key, and
	// "certificate" for a certificate file.
	Kind  string
	KeyID string
}

func (e *LeftCredentials) Error() string {
	var b strings.Builder
	if e.Err != nil {
		b.WriteString(e.Err.Error())
		b.WriteString("; and what this enrollment meant to remove is still there: ")
	} else {
		b.WriteString("worker: enrolled, but what the replaced enrollment kept is still there: ")
	}
	for i, left := range e.Left {
		if i > 0 {
			b.WriteString(", ")
		}
		switch left.Kind {
		case StorageOS:
			fmt.Fprintf(&b, "the private key %s in the OS keychain (service %s)", left.KeyID, keyringService)
		case StorageFile:
			fmt.Fprintf(&b, "the private key file %s%s", left.KeyID, keyFileSuffix)
		default:
			fmt.Fprintf(&b, "the certificate %s%s", left.KeyID, certFileSuffix)
		}
	}
	b.WriteString(" in the state directory; remove it by hand (docs/runbooks/RECOVERY.md)")
	return b.String()
}

func (e *LeftCredentials) Unwrap() error { return e.Err }

// cleanup removes the credentials an enrollment no longer wants and keeps
// a note of each it could not remove.
type cleanup struct{ left []LeftCredential }

func (c *cleanup) key(store KeyStore, keyID string) {
	if store.Delete(keyID) != nil {
		c.left = append(c.left, LeftCredential{Kind: store.Kind(), KeyID: keyID})
	}
}

func (c *cleanup) cert(dir, keyID string) {
	path, err := certPath(dir, keyID)
	if err == nil {
		if err = os.Remove(path); errors.Is(err, os.ErrNotExist) {
			err = nil
		}
	}
	if err != nil {
		c.left = append(c.left, LeftCredential{Kind: "certificate", KeyID: keyID})
	}
}

// result is err, with what could not be removed when there is any.
func (c *cleanup) result(err error) error {
	if len(c.left) == 0 {
		return err
	}
	return &LeftCredentials{Err: err, Left: c.left}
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
//
// It holds the lock of the state directory from its reading of worker.json
// to its last removal (the fifth review's M-12): another enroll or a
// trust-server in the same directory waits for it, or gives up after
// stateLockWait with ErrStateBusy, and none of them writes back what it
// read before this one changed the enrollment.
//
// A key or certificate it meant to remove and could not is a
// *LeftCredentials, with the enrollment's own error, or with nil and the
// new enrollment when it succeeded.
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
	if err := keyfile.MakeDir(o.StateDir); err != nil {
		return State{}, err
	}
	var state State
	err := withStateLock(ctx, o.StateDir, true, func() error {
		var err error
		state, err = enrollLocked(ctx, o, pin, code)
		return err
	})
	var left *LeftCredentials
	if err != nil && !(errors.As(err, &left) && left.Err == nil) {
		return State{}, err
	}
	return state, err
}

func enrollLocked(ctx context.Context, o EnrollOptions, pin, code string) (State, error) {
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
	oldStorage, oldKeyID := replacedKey(record, o.Replace)

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return State{}, fmt.Errorf("worker: generate key: %w", err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return State{}, fmt.Errorf("worker: encode key: %w", err)
	}
	spki, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return State{}, fmt.Errorf("worker: encode public key: %w", err)
	}
	// The server decides every name in the certificate; the request
	// carries the public key and proves possession of the private one.
	csrDER, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{}, key)
	if err != nil {
		return State{}, fmt.Errorf("worker: make signing request: %w", err)
	}
	csr := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: csrDER})

	// The key is stored before the request is sent. If the answer came
	// first and storing failed, the certificate would be for a key that is
	// gone, and the code would be spent.
	sum := sha256.Sum256(spki)
	keyID := hex.EncodeToString(sum[:16])
	store, err := chooseKeyStore(o.KeyStorage, o.StateDir, keyID, pkcs8)
	if err != nil {
		return State{}, err
	}
	var clean cleanup
	enrolled, err := requestCertificate(ctx, o.Server, pin, code, csr, o.Now)
	if err == nil {
		err = enrolled.check(&key.PublicKey, code, o.Now())
	}
	if err != nil {
		clean.key(store, keyID)
		return State{}, clean.result(err)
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
		clean.key(store, keyID)
		return State{}, clean.result(err)
	}
	if err := saveState(o.StateDir, state); err != nil {
		clean.cert(o.StateDir, keyID)
		clean.key(store, keyID)
		return State{}, clean.result(err)
	}
	// The key and certificate of the enrollment this one was asked to
	// replace are of no use any more. Nothing else is removed: not what an
	// enrollment without --replace finds here, and not what another
	// enrollment put here after this one read worker.json.
	if oldKeyID != "" && oldKeyID != keyID {
		if old, err := openKeyStore(oldStorage, o.StateDir); err == nil {
			clean.key(old, oldKeyID)
		}
		clean.cert(o.StateDir, oldKeyID)
	}
	return state, clean.result(nil)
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
// Worker just made, and one whose name it would not keep or show: one that
// is not a name as the Control Plane makes them, or that holds the code
// this Worker sent (the fifth review's M-11: the name is kept in
// worker.json and printed by enroll and status).
func (r enrollResponse) check(public *ecdsa.PublicKey, code string, now time.Time) error {
	if r.Worker.ID == "" || r.Worker.TenantID == "" {
		return errors.New("worker: the server's answer names no worker")
	}
	// Not quoted either: it is what is being refused.
	if !validName(r.Worker.Name) || strings.Contains(strings.ToLower(r.Worker.Name), strings.ToLower(code)) {
		return errors.New("worker: the server's answer names the worker by something this Worker does not keep as a name")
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
	transport := &http.Transport{Proxy: http.ProxyFromEnvironment, TLSClientConfig: serverTLS(pin, now), ForceAttemptHTTP2: true}
	defer transport.CloseIdleConnections()
	// No redirect is followed: the code goes to the server that was named.
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Do(req)
	if err != nil {
		return enrollResponse{}, unreached(server, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil || len(raw) > maxResponseBytes {
		return enrollResponse{}, errors.New("worker: the server's answer cannot be read")
	}
	if resp.StatusCode != http.StatusCreated {
		var refusal struct {
			Code string `json:"code"`
		}
		_ = json.Unmarshal(raw, &refusal)
		refused := &ServerError{Status: resp.StatusCode}
		if _, known := refusalSentences[refusal.Code]; known {
			refused.Code = refusal.Code
		}
		return enrollResponse{}, refused
	}
	var out enrollResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return enrollResponse{}, errors.New("worker: the server's answer cannot be parsed")
	}
	return out, nil
}

// unreached is the error of a request that got no answer. It is said in
// this Worker's words, with the server as it was given (checkServer) and
// the class of the failure, and never in the words of the error: past the
// handshake, they can carry what the server sent (an HTTP/2 GOAWAY carries
// the server's text), and the code was sent by then (the fifth review's
// M-11). A server that fails the check of its certificate is said so,
// with "certificate" in it, for the hint enroll gives.
func unreached(server string, err error) error {
	var byName *tls.CertificateVerificationError
	switch {
	case errors.Is(err, errPinMismatch), errors.Is(err, errNotValidNow), errors.Is(err, errNoCertificate):
		for _, known := range []error{errPinMismatch, errNotValidNow, errNoCertificate} {
			if errors.Is(err, known) {
				return fmt.Errorf("worker: the server %s could not be trusted: %w", server, known)
			}
		}
	case errors.As(err, &byName):
		return fmt.Errorf("worker: the server %s could not be trusted: its certificate is not one this system's roots vouch for, for that name", server)
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("worker: the server %s did not answer in time", server)
	}
	return fmt.Errorf("worker: the server %s could not be reached (%s)", server, telemetry.Class(err))
}

// Status describes an enrollment without touching the private key.
type Status struct {
	State
	CertNotAfter    time.Time
	CertFingerprint string
}

// ReadStatus reads the enrollment in dir. It reads worker.json and the
// certificate it names holding the lock of the state directory, shared, so
// that an enroll or a trust-server does not change one between the two.
func ReadStatus(ctx context.Context, dir string) (Status, error) {
	var out Status
	err := withStateLock(ctx, dir, false, func() error {
		state, err := LoadState(dir)
		if err != nil {
			return err
		}
		cert, err := loadCertificate(dir, state.KeyID)
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotEnrolled
		}
		if err != nil {
			return err
		}
		sum := sha256.Sum256(cert.Raw)
		out = Status{State: state, CertNotAfter: cert.NotAfter, CertFingerprint: hex.EncodeToString(sum[:])}
		return nil
	})
	if err != nil {
		return Status{}, err
	}
	return out, nil
}
