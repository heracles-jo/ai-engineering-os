package worker

import (
	"crypto/ecdsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/zalando/go-keyring"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
)

func readFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func files(t *testing.T, dir string) map[string]os.FileMode {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]os.FileMode{}
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			t.Fatal(err)
		}
		out[e.Name()] = info.Mode().Perm()
	}
	return out
}

// credential is the private key and the certificate kept under keyID, as
// they are stored, or "" for the one that is not there. Tests compare what
// it returns and never print it.
func credential(t *testing.T, storage, dir, keyID string) (key, cert string) {
	t.Helper()
	if storage == StorageOS {
		stored, err := keyring.Get(keyringService, keyID)
		if err != nil && !errors.Is(err, keyring.ErrNotFound) {
			t.Fatal(err)
		}
		key = stored
	} else if raw, err := os.ReadFile(filepath.Join(dir, keyID+keyFileSuffix)); err == nil {
		key = string(raw)
	} else if !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, keyID+certFileSuffix))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return key, string(raw)
}

// requestedKeyID is the id of the key a signing request the plane saw was
// made for: the name under which the Worker that sent it stored that key.
func requestedKeyID(t *testing.T, csrPEM string) string {
	t.Helper()
	block, _ := pem.Decode([]byte(csrPEM))
	if block == nil {
		t.Fatal("the plane saw no signing request")
	}
	request, err := x509.ParseCertificateRequest(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	spki, err := x509.MarshalPKIXPublicKey(request.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(spki)
	return hex.EncodeToString(sum[:16])
}

// AT-004, key 보관: the key is made on the Worker and only a signing
// request leaves it; what stays is readable by its owner only.
func TestEnroll(t *testing.T) {
	p := startPlane(t)
	dir := filepath.Join(t.TempDir(), "state")
	// The pin is accepted as people paste it.
	pasted := " SHA256:" + strings.ToUpper(strings.TrimPrefix(p.pin, "sha256:")) + "\n"
	state, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: pasted, Code: " " + testCode + "\n", KeyStorage: StorageFile})
	if err != nil {
		t.Fatal(err)
	}
	want := State{
		Version: 1, Server: p.addr, ServerPin: p.pin, TenantID: tenant.FormatID(testTenant), WorkerID: tenant.FormatID(testWorker),
		Name: "laptop", KeyStorage: StorageFile, KeyID: state.KeyID,
	}
	if !state.equal(want) {
		t.Fatalf("state = %+v, want %+v", state, want)
	}
	if loaded, err := LoadState(dir); err != nil || !loaded.equal(state) {
		t.Fatalf("LoadState = %+v, %v", loaded, err)
	}

	// What the server got: the code once, and a request without a key.
	seen := p.seen()
	if len(seen) != 1 || seen[0]["code"] != testCode || len(seen[0]) != 2 {
		t.Fatalf("the server saw %d requests: %v", len(seen), seen)
	}
	if !strings.Contains(seen[0]["csr"], "CERTIFICATE REQUEST") || strings.Contains(seen[0]["csr"], "PRIVATE") {
		t.Fatalf("the request carries %q", seen[0]["csr"])
	}

	// What is on disk.
	if info, err := os.Stat(dir); err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("state directory: %v, mode %v; want 0700", err, info.Mode().Perm())
	}
	keyName := state.KeyID + ".key"
	got := files(t, dir)
	if len(got) != 3 || got["worker.json"] != 0o600 || got[state.KeyID+".crt"] != 0o600 || got[keyName] != 0o600 {
		t.Fatalf("state directory holds %v", got)
	}
	stateJSON, _ := os.ReadFile(filepath.Join(dir, "worker.json"))
	if strings.Contains(string(stateJSON), testCode) || strings.Contains(string(stateJSON), "PRIVATE") {
		t.Fatalf("worker.json holds a secret:\n%s", stateJSON)
	}
	pkcs8, _ := os.ReadFile(filepath.Join(dir, keyName))
	parsed, err := x509.ParsePKCS8PrivateKey(pkcs8)
	if err != nil {
		t.Fatalf("the key file: %v", err)
	}
	key := parsed.(*ecdsa.PrivateKey)
	certPEM, _ := os.ReadFile(filepath.Join(dir, state.KeyID+".crt"))
	block, _ := pem.Decode(certPEM)
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if !cert.PublicKey.(*ecdsa.PublicKey).Equal(&key.PublicKey) {
		t.Fatal("the stored certificate is not for the stored key")
	}
	spki, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
	sum := sha256.Sum256(spki)
	if state.KeyID != hex.EncodeToString(sum[:16]) {
		t.Errorf("key id %q does not name the key", state.KeyID)
	}

	st, err := ReadStatus(dir)
	fingerprint := sha256.Sum256(cert.Raw)
	if err != nil || !st.State.equal(state) || !st.CertNotAfter.Equal(cert.NotAfter) || st.CertFingerprint != hex.EncodeToString(fingerprint[:]) {
		t.Fatalf("ReadStatus = %+v, %v", st, err)
	}

	// A directory that holds an enrollment is left alone, and the code is
	// not spent on finding that out.
	if _, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile}); !errors.Is(err, ErrAlreadyEnrolled) {
		t.Fatalf("a second enrollment: %v, want ErrAlreadyEnrolled", err)
	}
	if len(p.seen()) != 1 || len(files(t, dir)) != 3 {
		t.Fatalf("a refused enrollment sent %d requests and left %v", len(p.seen())-1, files(t, dir))
	}

	// Replace enrolls as a new Worker and removes the key it replaced.
	replaced, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile, Replace: true})
	if err != nil {
		t.Fatal(err)
	}
	got = files(t, dir)
	if replaced.KeyID == state.KeyID || len(got) != 3 || got[replaced.KeyID+".key"] != 0o600 {
		t.Fatalf("after replacing: key id %q (was %q), directory %v", replaced.KeyID, state.KeyID, got)
	}
}

// The Worker checks the server before the code leaves it.
func TestEnrollChecksTheServerFirst(t *testing.T) {
	p := startPlane(t)
	other := startPlane(t)
	for name, tt := range map[string]struct {
		o    EnrollOptions
		want string
	}{
		"the pin of another server":                    {EnrollOptions{Server: p.addr, ServerPin: other.pin, Code: testCode}, "fingerprint mismatch"},
		"no pin and a certificate no authority signed": {EnrollOptions{Server: p.addr, Code: testCode}, "certificate"},
		"a certificate that has expired": {EnrollOptions{Server: p.addr, ServerPin: p.pin, Code: testCode,
			Now: func() time.Time { return time.Now().Add(11 * 365 * 24 * time.Hour) }}, "not valid now"},
		"a certificate that is not valid yet": {EnrollOptions{Server: p.addr, ServerPin: p.pin, Code: testCode,
			Now: func() time.Time { return time.Now().Add(-24 * time.Hour) }}, "not valid now"},
		"a malformed pin":       {EnrollOptions{Server: p.addr, ServerPin: "sha256:1234", Code: testCode}, "64 hex digits"},
		"a server with no port": {EnrollOptions{Server: "localhost", ServerPin: p.pin, Code: testCode}, "host:port"},
		"no code":               {EnrollOptions{Server: p.addr, ServerPin: p.pin, Code: " \n"}, "code is required"},
		"an unknown storage":    {EnrollOptions{Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: "cloud"}, "key storage"},
	} {
		t.Run(name, func(t *testing.T) {
			tt.o.StateDir = filepath.Join(t.TempDir(), "state")
			if tt.o.KeyStorage == "" {
				tt.o.KeyStorage = StorageFile
			}
			_, err := Enroll(ctx, tt.o)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Enroll: %v, want an error about %q", err, tt.want)
			}
			if strings.Contains(err.Error(), testCode) {
				t.Errorf("the error quotes the code: %v", err)
			}
			if got := files(t, tt.o.StateDir); len(got) != 0 {
				t.Errorf("a failed enrollment left %v", got)
			}
		})
	}
	if len(p.seen())+len(other.seen()) != 0 {
		t.Fatalf("the code reached a server: %v %v", p.seen(), other.seen())
	}
}

// A refusal, or an answer that is not what was asked for, leaves nothing
// behind.
// What a server might put where an id belongs: a path, a credential.
const notAnID = "/srv/private-fixture"

func notNamedByAnID(t *testing.T, err error) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), "not an id") || strings.Contains(err.Error(), "private-fixture") {
		t.Fatalf("Enroll: %v", err)
	}
}

func TestEnrollRefusedOrAnsweredWrongly(t *testing.T) {
	elsewhere := startPlane(t)
	for name, tt := range map[string]struct {
		change func(*plane)
		check  func(*testing.T, error)
	}{
		"the code is refused": {func(p *plane) { p.refuse = http.StatusUnauthorized }, func(t *testing.T, err error) {
			var refusal *ServerError
			if !errors.As(err, &refusal) || refusal.Status != http.StatusUnauthorized || refusal.Code != "invalid_enrollment_code" ||
				!strings.Contains(err.Error(), "The code is not valid.") {
				t.Fatalf("Enroll: %v", err)
			}
		}},
		"a redirect is not followed": {func(p *plane) { p.redirect = "https://" + elsewhere.addr + enrollPath }, func(t *testing.T, err error) {
			var refusal *ServerError
			if !errors.As(err, &refusal) || refusal.Status != http.StatusTemporaryRedirect {
				t.Fatalf("Enroll: %v", err)
			}
		}},
		"a certificate for another key": {func(p *plane) { p.otherKey = true }, func(t *testing.T, err error) {
			if err == nil || !strings.Contains(err.Error(), "not for this Worker's key") {
				t.Fatalf("Enroll: %v", err)
			}
		}},
		"a certificate that has expired": {func(p *plane) { p.lifetime = -time.Minute }, func(t *testing.T, err error) {
			if err == nil || !strings.Contains(err.Error(), "already expired") {
				t.Fatalf("Enroll: %v", err)
			}
		}},
		"an answer larger than a Worker reads": {func(p *plane) { p.flood = true }, func(t *testing.T, err error) {
			if err == nil || !strings.Contains(err.Error(), "cannot be read") {
				t.Fatalf("Enroll: %v", err)
			}
		}},
		// The Worker id goes on every line of the Worker's log, and the
		// tenant id into its requests: neither is kept unless it is an id.
		"a worker that is named by no id": {func(p *plane) { p.answerWorker = notAnID }, notNamedByAnID},
		"a tenant that is named by no id": {func(p *plane) { p.answerTenant = notAnID }, notNamedByAnID},
		"a worker id in another form":     {func(p *plane) { p.answerWorker = strings.ToUpper(tenant.FormatID(testWorker)) }, notNamedByAnID},
		"a worker id with more after it":  {func(p *plane) { p.answerWorker = tenant.FormatID(testWorker) + "\n" + notAnID }, notNamedByAnID},
	} {
		t.Run(name, func(t *testing.T) {
			p := startPlane(t)
			p.set(tt.change)
			dir := filepath.Join(t.TempDir(), "state")
			_, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile})
			tt.check(t, err)
			if strings.Contains(err.Error(), testCode) {
				t.Errorf("the error quotes the code: %v", err)
			}
			if got := files(t, dir); len(got) != 0 {
				t.Errorf("a failed enrollment left %v", got)
			}
			if _, err := LoadState(dir); !errors.Is(err, ErrNotEnrolled) {
				t.Errorf("LoadState after a failed enrollment: %v", err)
			}
		})
	}
	if len(elsewhere.seen()) != 0 {
		t.Fatal("the code followed a redirect")
	}

	// A failed replacement keeps the enrollment that was there.
	p := startPlane(t)
	dir := p.enroll()
	before, _ := LoadState(dir)
	p.set(func(p *plane) { p.refuse = http.StatusUnauthorized })
	if _, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile, Replace: true}); err == nil {
		t.Fatal("a refused replacement succeeded")
	}
	after, err := LoadState(dir)
	if err != nil || !after.equal(before) || files(t, dir)[before.KeyID+".key"] != 0o600 || len(files(t, dir)) != 3 {
		t.Fatalf("after a refused replacement: %+v, %v, %v", after, err, files(t, dir))
	}
}

// ADR-013: a gateway with a certificate from an authority the system
// trusts needs no pin, and is then verified by name.
func TestSystemRoots(t *testing.T) {
	p, roots := startOperatorPlane(t)
	if p.pin != "" {
		t.Fatalf("an operator's certificate has pin %q", p.pin)
	}
	dir := filepath.Join(t.TempDir(), "state")
	// The test authority is not among the roots of this system.
	if _, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, Code: testCode, KeyStorage: StorageFile}); err == nil {
		t.Fatal("a certificate of an unknown authority was accepted")
	}
	systemRoots = roots
	t.Cleanup(func() { systemRoots = nil })
	// By name: the certificate is for 127.0.0.1, not for localhost.
	_, port, _ := strings.Cut(p.addr, ":")
	if _, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: "localhost:" + port, Code: testCode, KeyStorage: StorageFile}); err == nil {
		t.Fatal("a certificate for another name was accepted")
	}
	if len(p.seen()) != 0 {
		t.Fatal("the code reached a server that was not verified")
	}
	state, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, Code: testCode, KeyStorage: StorageFile})
	if err != nil || state.ServerPin != "" {
		t.Fatalf("Enroll = %+v, %v", state, err)
	}
	for i, tr := range []Transport{GRPC, WSS} {
		r := start(t, dir, func(o *RunOptions) { o.Transport = tr })
		waitFor(t, "the Worker to connect via "+string(tr), func() bool { _, opened, _, _ := p.reg.counts(); return opened == i+1 })
		r.stop()
	}
}

// ADR-009 C-3: the OS keychain when there is one, a file when there is
// not, and the Worker says which.
func TestKeyStorage(t *testing.T) {
	t.Cleanup(keyring.MockInit)
	p := startPlane(t)

	keyring.MockInit()
	dir := filepath.Join(t.TempDir(), "state")
	state, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageAuto})
	if err != nil {
		t.Fatal(err)
	}
	if got := files(t, dir); state.KeyStorage != StorageOS || len(got) != 2 || got[state.KeyID+".key"] != 0 {
		t.Fatalf("with a keychain: storage %q, directory %v", state.KeyStorage, got)
	}
	if stored, err := keyring.Get(keyringService, state.KeyID); err != nil || strings.Contains(stored, "PRIVATE") || stored == "" {
		t.Fatalf("the keychain entry: %v", err)
	}
	r := start(t, dir, nil)
	waitFor(t, "the Worker to connect", func() bool { _, opened, _, _ := p.reg.counts(); return opened == 1 })
	r.stop()
	if got := p.reg.hello(0).CapabilityIDs; len(got) != 1 || got[0] != workerproto.CapabilityKeyOS {
		t.Errorf("capabilities = %v, want %s", got, workerproto.CapabilityKeyOS)
	}
	// Replacing removes the old key from the keychain.
	replaced, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageOS, Replace: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := keyring.Get(keyringService, state.KeyID); !errors.Is(err, keyring.ErrNotFound) {
		t.Errorf("the replaced key is still in the keychain: %v", err)
	}
	if _, err := keyring.Get(keyringService, replaced.KeyID); err != nil {
		t.Errorf("the new key is not in the keychain: %v", err)
	}
	// A refused enrollment leaves no key in the keychain either.
	p.set(func(p *plane) { p.refuse = http.StatusUnauthorized })
	refusedDir := filepath.Join(t.TempDir(), "state")
	sent := len(p.seen())
	if _, err := Enroll(ctx, EnrollOptions{StateDir: refusedDir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageOS}); err == nil {
		t.Fatal("a refused enrollment succeeded")
	}
	csr, _ := pem.Decode([]byte(p.seen()[sent]["csr"]))
	request, err := x509.ParseCertificateRequest(csr.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	spki, _ := x509.MarshalPKIXPublicKey(request.PublicKey)
	sum := sha256.Sum256(spki)
	if _, err := keyring.Get(keyringService, hex.EncodeToString(sum[:16])); !errors.Is(err, keyring.ErrNotFound) {
		t.Errorf("the key of a refused enrollment is still in the keychain: %v", err)
	}
	p.set(func(p *plane) { p.refuse = 0 })

	// No keychain: a headless Linux machine.
	keyring.MockInitWithError(errors.New("no secret service"))
	sent = len(p.seen())
	if _, err := Enroll(ctx, EnrollOptions{StateDir: filepath.Join(t.TempDir(), "state"), Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageOS}); err == nil ||
		!strings.Contains(err.Error(), "keychain") {
		t.Fatalf("asking for a keychain that is not there: %v", err)
	}
	if len(p.seen()) != sent {
		t.Fatal("the code was spent though the key could not be stored")
	}
	dir = filepath.Join(t.TempDir(), "state")
	state, err = Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode})
	if err != nil {
		t.Fatal(err)
	}
	if got := files(t, dir); state.KeyStorage != StorageFile || got[state.KeyID+".key"] != 0o600 {
		t.Fatalf("without a keychain: storage %q, directory %v", state.KeyStorage, got)
	}
	_, before, _, _ := p.reg.counts()
	r = start(t, dir, nil)
	waitFor(t, "the Worker to connect", func() bool { _, opened, _, _ := p.reg.counts(); return opened == before+1 })
	r.stop()
	if got := p.reg.hello(before).CapabilityIDs; len(got) != 1 || got[0] != workerproto.CapabilityKeyWeak {
		t.Errorf("capabilities = %v, want %s", got, workerproto.CapabilityKeyWeak)
	}
	if Capability(StorageOS) != workerproto.CapabilityKeyOS || Capability(StorageFile) != workerproto.CapabilityKeyWeak {
		t.Error("Capability does not tell the storages apart")
	}
}

// --replace removes the key and the certificate of the enrollment it
// replaces also when worker.json is one that LoadState refuses (the third
// review's M-7): what says which key that is, is read by itself. A
// replacement that is refused leaves the old enrollment as it was.
func TestReplacingAnEnrollmentThatCannotBeLoaded(t *testing.T) {
	t.Cleanup(keyring.MockInit)
	keyring.MockInit()
	p := startPlane(t)
	held := func(storage, dir, keyID string) (key, cert bool) {
		t.Helper()
		if storage == StorageOS {
			_, err := keyring.Get(keyringService, keyID)
			key = err == nil
		} else {
			key = files(t, dir)[keyID+".key"] != 0
		}
		return key, files(t, dir)[keyID+".crt"] != 0
	}
	for _, storage := range []string{StorageFile, StorageOS} {
		for wrong, change := range map[string]func(*State){
			"a worker by no id": func(s *State) { s.WorkerID = notAnID },
			"a tenant by no id": func(s *State) { s.TenantID = notAnID },
			"another version":   func(s *State) { s.Version = stateVersion + 1 },
			"no server":         func(s *State) { s.Server = "" },
		} {
			name := storage + ", " + wrong
			p.set(func(p *plane) { p.refuse = 0 })
			dir := filepath.Join(t.TempDir(), "state")
			old, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: storage})
			if err != nil {
				t.Fatal(err)
			}
			broken := old
			change(&broken)
			if err := writeState(dir, broken); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadState(dir); err == nil || errors.Is(err, ErrNotEnrolled) {
				t.Fatalf("%s: LoadState = %v", name, err)
			}
			before, record := files(t, dir), readFile(t, filepath.Join(dir, stateFile))
			oldKey, oldCert := credential(t, storage, dir, old.KeyID)
			if oldKey == "" || oldCert == "" {
				t.Fatalf("%s: the first enrollment keeps a key: %v, a certificate: %v", name, oldKey != "", oldCert != "")
			}

			// Refused: the key and the certificate that were here stay, byte
			// for byte, and nothing of the new one does: the key the attempt
			// made, named by the request the plane saw, is in neither store.
			p.set(func(p *plane) { p.refuse = http.StatusUnauthorized })
			sent := len(p.seen())
			if _, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: storage, Replace: true}); err == nil {
				t.Fatalf("%s: a refused replacement succeeded", name)
			}
			if key, cert := credential(t, storage, dir, old.KeyID); key != oldKey || cert != oldCert || !reflect.DeepEqual(files(t, dir), before) || readFile(t, filepath.Join(dir, stateFile)) != record {
				t.Fatalf("%s: after a refused replacement the old key is as it was: %v, its certificate: %v, directory %v (was %v)", name, key == oldKey, cert == oldCert, files(t, dir), before)
			}
			if len(p.seen()) != sent+1 {
				t.Fatalf("%s: the plane saw %d requests of the refused replacement, want 1", name, len(p.seen())-sent)
			}
			failed := requestedKeyID(t, p.seen()[sent]["csr"])
			for _, store := range []string{StorageFile, StorageOS} {
				if key, cert := credential(t, store, dir, failed); failed == old.KeyID || key != "" || cert != "" {
					t.Fatalf("%s: the key of the refused replacement is kept in %q: %v, a certificate for it: %v", name, store, key != "", cert != "")
				}
			}

			// Taken: they go, in the file and in the keychain alike.
			p.set(func(p *plane) { p.refuse = 0 })
			replaced, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: storage, Replace: true})
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if key, cert := held(storage, dir, old.KeyID); key || cert {
				t.Errorf("%s: after the replacement the old key is still kept: %v, its certificate: %v, directory %v", name, key, cert, files(t, dir))
			}
			if key, cert := held(storage, dir, replaced.KeyID); !key || !cert || len(files(t, dir)) != len(before) {
				t.Errorf("%s: after the replacement the new key is kept: %v, its certificate: %v, directory %v", name, key, cert, files(t, dir))
			}
			if got, err := LoadState(dir); err != nil || !got.equal(replaced) {
				t.Errorf("%s: LoadState after the replacement = %+v, %v", name, got, err)
			}
		}
	}

	// What says where the key is must itself be what it should be: nothing
	// is removed on the word of a record that names no key store.
	dir := filepath.Join(t.TempDir(), "state")
	old, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile})
	if err != nil {
		t.Fatal(err)
	}
	broken := old
	broken.KeyStorage = "cloud"
	if err := writeState(dir, broken); err != nil {
		t.Fatal(err)
	}
	if _, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile, Replace: true}); err != nil {
		t.Fatal(err)
	}
	if key, cert := held(StorageFile, dir, old.KeyID); !key || !cert || len(files(t, dir)) != 5 {
		t.Errorf("a record that names no key store: the old key is kept: %v, its certificate: %v, directory %v", key, cert, files(t, dir))
	}

	// The fourth review's B-M6: a record the Worker reads, whose names are
	// spelled in another case, names the keys a replacement removes.
	for _, storage := range []string{StorageFile, StorageOS} {
		dir := filepath.Join(t.TempDir(), "state")
		old, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: storage})
		if err != nil {
			t.Fatal(err)
		}
		record := readFile(t, filepath.Join(dir, stateFile))
		for _, name := range []string{"keyStorage", "keyId"} {
			record = strings.Replace(record, `"`+name+`"`, `"`+strings.ToUpper(name[:1])+name[1:]+`"`, 1)
		}
		if err := keyfile.Replace(filepath.Join(dir, stateFile), []byte(record)); err != nil {
			t.Fatal(err)
		}
		if got, err := LoadState(dir); err != nil || got.KeyID != old.KeyID || got.KeyStorage != storage {
			t.Fatalf("%s: the Worker reads %+v, %v", storage, got, err)
		}
		replaced, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: storage, Replace: true})
		if err != nil {
			t.Fatalf("%s: %v", storage, err)
		}
		if key, cert := held(storage, dir, old.KeyID); key || cert {
			t.Errorf("%s, names in another case: the old key is still kept: %v, its certificate: %v", storage, key, cert)
		}
		if key, cert := held(storage, dir, replaced.KeyID); !key || !cert {
			t.Errorf("%s, names in another case: the new key is kept: %v, its certificate: %v", storage, key, cert)
		}
	}

	// The fifth review's B-M6: a name the record gives twice, the second
	// time in another case and null. The Worker reads the first (null
	// leaves a string as it is); so does a replacement, which removes the
	// key and certificate the Worker would have used.
	for _, storage := range []string{StorageFile, StorageOS} {
		for _, name := range []string{"keyStorage", "keyId"} {
			dir := filepath.Join(t.TempDir(), "state")
			old, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: storage})
			if err != nil {
				t.Fatal(err)
			}
			record := readFile(t, filepath.Join(dir, stateFile))
			record = strings.TrimSuffix(strings.TrimSpace(record), "}") + `,"` + strings.ToUpper(name[:1]) + name[1:] + `":null}`
			if err := keyfile.Replace(filepath.Join(dir, stateFile), []byte(record)); err != nil {
				t.Fatal(err)
			}
			if got, err := LoadState(dir); err != nil || got.KeyID != old.KeyID || got.KeyStorage != storage {
				t.Fatalf("%s, %s and null: the Worker reads %+v, %v", storage, name, got, err)
			}
			replaced, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: storage, Replace: true})
			if err != nil {
				t.Fatalf("%s, %s and null: %v", storage, name, err)
			}
			if key, cert := held(storage, dir, old.KeyID); key || cert {
				t.Errorf("%s, %s and null: the old key is still kept: %v, its certificate: %v", storage, name, key, cert)
			}
			if key, cert := held(storage, dir, replaced.KeyID); !key || !cert {
				t.Errorf("%s, %s and null: the new key is kept: %v, its certificate: %v", storage, name, key, cert)
			}
		}
	}

	keyID := strings.Repeat("0a", 16)
	for name, tt := range map[string]struct {
		record      string
		storage, id string
	}{
		"a file key":              {`{"keyStorage":"file","keyId":"` + keyID + `"}`, StorageFile, keyID},
		"a keychain key":          {`{"keyStorage":"os","keyId":"` + keyID + `","workerId":"` + notAnID + `"}`, StorageOS, keyID},
		"an unknown storage":      {`{"keyStorage":"cloud","keyId":"` + keyID + `"}`, "", ""},
		"no storage":              {`{"keyId":"` + keyID + `"}`, "", ""},
		"a key id that is a path": {`{"keyStorage":"file","keyId":"../` + keyID + `"}`, "", ""},
		"a key id and more":       {`{"keyStorage":"file","keyId":"` + keyID + `0"}`, "", ""},
		"a key id in capitals":    {`{"keyStorage":"file","keyId":"` + strings.ToUpper(keyID) + `"}`, "", ""},
		"no key id":               {`{"keyStorage":"file"}`, "", ""},
		"not a record":            {`keyStorage file keyId ` + keyID, "", ""},
		"nothing":                 {"", "", ""},
	} {
		if storage, id := replacedKey([]byte(tt.record), true); storage != tt.storage || id != tt.id {
			t.Errorf("%s: replacedKey = %q, %q; want %q, %q", name, storage, id, tt.storage, tt.id)
		}
		// An enrollment that was not asked to replace is told of no key to
		// remove, whatever the record says (the fourth review's M-8).
		if storage, id := replacedKey([]byte(tt.record), false); storage != "" || id != "" {
			t.Errorf("%s: without --replace replacedKey = %q, %q; want nothing", name, storage, id)
		}
	}
}

// The fourth review's M-8, and ADR-031. Enroll reads worker.json once, and
// that reading says both whether it may go on and which key it replaces.
// It holds the lock of the state directory from that reading to its last
// write: an enrollment that starts meanwhile waits, and then reads what
// this one wrote. Without --replace it is refused; with it, it replaces
// this one, and only this one.
func TestAnEnrollmentRemovesOnlyTheKeyItWasAskedToReplace(t *testing.T) {
	t.Cleanup(keyring.MockInit)
	keyring.MockInit()
	p := startPlane(t)
	t.Cleanup(func() { readStateFile = keyfile.Read })
	for _, storage := range []string{StorageFile, StorageOS} {
		for _, replace := range []bool{false, true} {
			name := storage + ", --replace " + map[bool]string{false: "not given", true: "given"}[replace]
			dir := filepath.Join(t.TempDir(), "state")
			var first State
			if replace {
				var err error
				if first, err = Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: storage}); err != nil {
					t.Fatal(err)
				}
			}

			// The other enrollment starts at the moment this one has read
			// worker.json and done nothing else yet.
			var (
				other    State
				otherErr error
				reads    int
				done     = make(chan struct{})
				// The two enrollments are ordered by the lock of the
				// state directory, a kernel lock the race detector does
				// not see; both use the one in-memory keychain of
				// keyring.MockInit. The other one's reading (made under
				// the lock, so after this one let go of it) waits for this
				// one to have returned, which the detector does see.
				thisReturned = make(chan struct{})
				// The other one's reading has begun: closed before that
				// wait, so that it shows an overlap the wait would hide
				// (the sixth review's B-L20).
				otherRead = make(chan struct{})
			)
			readStateFile = func(path string) ([]byte, error) {
				raw, err := keyfile.Read(path)
				if reads++; reads == 2 {
					close(otherRead)
					<-thisReturned
				}
				if reads == 1 {
					go func() {
						defer close(done)
						other, otherErr = Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: storage, Replace: replace})
					}()
					waitForStateLock(t)
					select {
					case <-otherRead:
						t.Errorf("%s: the other enrollment read worker.json while this one held what it read", name)
					case <-done:
						t.Errorf("%s: the other enrollment ran while this one held what it read", name)
					default:
					}
				}
				return raw, err
			}
			state, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: storage, Replace: replace})
			close(thisReturned)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			<-done
			readStateFile = keyfile.Read
			if reads != 2 {
				t.Errorf("%s: two enrollments read worker.json %d times; each reads it once", name, reads)
			}
			key, cert := credential(t, storage, dir, state.KeyID)
			if !replace {
				// It read this one's worker.json: there is an enrollment.
				if !errors.Is(otherErr, ErrAlreadyEnrolled) {
					t.Fatalf("%s: the other enrollment: %v", name, otherErr)
				}
				if key == "" || cert == "" {
					t.Errorf("%s: this enrollment keeps a key: %v, a certificate: %v", name, key != "", cert != "")
				}
				if got, err := LoadState(dir); err != nil || !got.equal(state) {
					t.Errorf("%s: LoadState = %+v, %v; want %+v", name, got, err, state)
				}
				continue
			}
			if otherErr != nil {
				t.Fatalf("%s: the other enrollment: %v", name, otherErr)
			}
			// It replaced this one, which had replaced the first: the last
			// is recorded (ADR-013), and the keys of both before it are gone.
			if got, err := LoadState(dir); err != nil || !got.equal(other) {
				t.Errorf("%s: LoadState = %+v, %v; want %+v", name, got, err, other)
			}
			if key, cert := credential(t, storage, dir, other.KeyID); key == "" || cert == "" {
				t.Errorf("%s: the last enrollment keeps a key: %v, a certificate: %v", name, key != "", cert != "")
			}
			for _, gone := range []State{first, state} {
				if key, cert := credential(t, storage, dir, gone.KeyID); key != "" || cert != "" {
					t.Errorf("%s: a replaced enrollment still has a key: %v, a certificate: %v", name, key != "", cert != "")
				}
			}
			want := map[string]int{StorageFile: 3, StorageOS: 2}[storage]
			if got := files(t, dir); len(got) != want {
				t.Errorf("%s: the directory holds %v, want %d files", name, got, want)
			}
		}
	}
}

// AT-004: the server has enrolled the Worker, and then this machine cannot
// record it. Nothing of the new enrollment stays, key included, and an
// enrollment that was being replaced still works.
func TestEnrollThatCannotBeRecorded(t *testing.T) {
	t.Cleanup(keyring.MockInit)
	keyring.MockInit()
	p := startPlane(t)

	// worker.json cannot be written: its name is taken by a directory.
	dir := filepath.Join(t.TempDir(), "state")
	if err := os.MkdirAll(filepath.Join(dir, "worker.json", "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile, Replace: true})
	if err == nil {
		t.Fatal("an enrollment that could not be recorded succeeded")
	}
	if got := files(t, dir); len(got) != 1 {
		t.Fatalf("after %v the directory holds %v; want nothing but what was there", err, got)
	}

	// The certificate cannot be written: the directory takes no new file.
	// The key is in the keychain, so storing it does not fail first.
	if os.Geteuid() == 0 {
		t.Skip("root can write to a directory that takes no new file; the rest needs a user who cannot")
	}
	dir = filepath.Join(t.TempDir(), "state")
	old, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageOS})
	if err != nil {
		t.Fatal(err)
	}
	before := files(t, dir)
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	sent := len(p.seen())
	if _, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageOS, Replace: true}); err == nil {
		t.Fatal("an enrollment whose certificate could not be stored succeeded")
	}
	if len(p.seen()) != sent+1 {
		t.Fatalf("the server saw %d requests; the failure must come after its answer", len(p.seen())-sent)
	}
	csr, _ := pem.Decode([]byte(p.seen()[sent]["csr"]))
	request, err := x509.ParseCertificateRequest(csr.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	spki, _ := x509.MarshalPKIXPublicKey(request.PublicKey)
	sum := sha256.Sum256(spki)
	if _, err := keyring.Get(keyringService, hex.EncodeToString(sum[:16])); !errors.Is(err, keyring.ErrNotFound) {
		t.Errorf("the key of the enrollment that failed is still in the keychain: %v", err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if after := files(t, dir); !reflect.DeepEqual(after, before) {
		t.Fatalf("the directory holds %v, before the attempt %v", after, before)
	}
	// The enrollment that was to be replaced still connects.
	if loaded, err := LoadState(dir); err != nil || !loaded.equal(old) {
		t.Fatalf("the earlier enrollment: %+v, %v", loaded, err)
	}
	_, opened, _, _ := p.reg.counts()
	r := start(t, dir, nil)
	waitFor(t, "the earlier enrollment to connect", func() bool { _, now, _, _ := p.reg.counts(); return now == opened+1 })
	r.stop()
}

// forgetful is a keychain that takes a key and does not give it back, as a
// locked keychain or a broken Secret Service may.
type forgetful struct {
	osKeyStore
	held    map[string]bool
	damaged bool
}

func (f *forgetful) Put(id string, _ []byte) error { f.held[id] = true; return nil }
func (f *forgetful) Delete(id string) error        { delete(f.held, id); return nil }
func (f *forgetful) Get(string) ([]byte, error) {
	if f.damaged {
		return []byte("not the key"), nil
	}
	return nil, errors.New("the keychain is locked")
}

// A keychain is used only if it gives the key back. One that does not must
// not be left holding a copy of the key the Worker goes on to use.
func TestKeyStorageChecksTheKeychain(t *testing.T) {
	p := startPlane(t)
	for name, damaged := range map[string]bool{"the key is not returned": false, "another key is returned": true} {
		t.Run(name, func(t *testing.T) {
			faulty := &forgetful{held: map[string]bool{}, damaged: damaged}
			keychain = faulty
			t.Cleanup(func() { keychain = osKeyStore{} })
			dir := filepath.Join(t.TempDir(), "state")
			state, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode})
			if err != nil {
				t.Fatal(err)
			}
			if got := files(t, dir); state.KeyStorage != StorageFile || got[state.KeyID+".key"] != 0o600 {
				t.Fatalf("storage %q, directory %v; want the key in a file", state.KeyStorage, got)
			}
			if len(faulty.held) != 0 {
				t.Errorf("the keychain was left holding %d keys", len(faulty.held))
			}
		})
	}
}

// AT-004, heartbeat: the Worker says who it is, then reports in until it
// is stopped.
func TestRunConnectsAndHeartbeats(t *testing.T) {
	p := startPlane(t)
	r := start(t, p.enroll(), nil)
	waitFor(t, "three heartbeats", func() bool { _, _, beats, _ := p.reg.counts(); return beats >= 3 })
	hello := p.reg.hello(0)
	if hello.ProtocolVersion != workerproto.Version || hello.WorkerVersion != "1.2.3" || hello.OSArch != runtime.GOOS+"/"+runtime.GOARCH ||
		len(hello.CapabilityIDs) != 1 || hello.CapabilityIDs[0] != workerproto.CapabilityKeyWeak {
		t.Fatalf("Hello = %+v", hello)
	}
	r.stillRunning()
	r.stop()
	waitFor(t, "the session to be closed", func() bool { _, _, _, closed := p.reg.counts(); return closed == 1 })
	if _, opened, _, _ := p.reg.counts(); opened != 1 {
		t.Errorf("%d streams were opened, want 1", opened)
	}
	if logs := r.logs.String(); !strings.Contains(logs, `"msg":"connected"`) || strings.Contains(logs, "PRIVATE") {
		t.Errorf("the log:\n%s", logs)
	}

	// A version that cannot be a label is not sent.
	r = start(t, p.enroll(), func(o *RunOptions) { o.Version = "dev build!" })
	waitFor(t, "the second Worker to connect", func() bool { _, opened, _, _ := p.reg.counts(); return opened == 2 })
	r.stop()
	if got := p.reg.hello(1).WorkerVersion; got != "unknown" {
		t.Errorf("worker version = %q, want unknown", got)
	}
}

// AT-004, 폐기 후 접속 실패: a Worker whose certificate is revoked loses
// its stream at the next heartbeat, stops, and is refused when started
// again.
func TestRunStopsWhenRevoked(t *testing.T) {
	p := startPlane(t)
	dir := p.enroll()
	r := start(t, dir, nil)
	waitFor(t, "a heartbeat", func() bool { _, _, beats, _ := p.reg.counts(); return beats >= 1 })
	p.reg.set(func(f *fakeRegistry) { f.verifyErr = rejected("it is revoked") })
	revoked := time.Now()
	if err := r.wait(); !errors.Is(err, ErrRefused) {
		t.Fatalf("Run after revocation: %v, want ErrRefused", err)
	}
	if took := time.Since(revoked); took > 20*testInterval {
		t.Errorf("the Worker stopped %s after revocation; the heartbeat interval is %s", took, testInterval)
	}
	if !strings.Contains(r.logs.String(), "refused by the Control Plane") {
		t.Errorf("the log:\n%s", r.logs)
	}
	_, opened, _, _ := p.reg.counts()
	if err := start(t, dir, nil).wait(); !errors.Is(err, ErrRefused) {
		t.Fatalf("Run with a revoked certificate: %v, want ErrRefused", err)
	}
	if _, after, _, _ := p.reg.counts(); after != opened {
		t.Error("a revoked Worker opened a session")
	}
}

// A connection that breaks is made again.
func TestRunReconnects(t *testing.T) {
	p := startPlane(t)
	dir := p.enroll()
	r := start(t, dir, nil)
	waitFor(t, "the Worker to connect", func() bool { _, _, beats, _ := p.reg.counts(); return beats >= 1 })
	p.stop()
	waitFor(t, "the Worker to notice", func() bool { return strings.Count(r.logs.String(), "connecting again") >= 2 })
	r.stillRunning()
	pin := p.pin
	p.serveSame()
	if p.pin != pin {
		t.Fatal("the gateway came back with another certificate")
	}
	waitFor(t, "the Worker to connect again", func() bool { _, opened, _, _ := p.reg.counts(); return opened >= 2 })
	waitFor(t, "a heartbeat on the new stream", func() bool { return strings.Count(r.logs.String(), `"msg":"connected"`) >= 2 })
	r.stop()
}

// ADR-013: after `gateway rotate` a Worker that pinned the old certificate
// does not talk to the new one until it is told the new fingerprint.
func TestRunAfterTheGatewayCertificateChanged(t *testing.T) {
	p := startPlane(t)
	dir := p.enroll()
	r := start(t, dir, nil)
	waitFor(t, "the Worker to connect", func() bool { _, _, beats, _ := p.reg.counts(); return beats >= 1 })
	pin := p.rotate()
	waitFor(t, "the Worker to refuse the new certificate", func() bool { return strings.Count(r.logs.String(), "fingerprint mismatch") >= 2 })
	// It keeps trying: the operator may yet put the old certificate back.
	r.stillRunning()
	r.stop()
	if _, opened, _, _ := p.reg.counts(); opened != 1 {
		t.Fatalf("%d sessions were opened, want only the one before the rotation", opened)
	}

	if _, err := TrustServer(dir, "not a fingerprint"); err == nil {
		t.Fatal("a malformed fingerprint was accepted")
	}
	state, err := TrustServer(dir, strings.ToUpper(strings.TrimPrefix(pin, "sha256:")))
	if err != nil || state.ServerPin != pin {
		t.Fatalf("TrustServer = %+v, %v", state, err)
	}
	if got := files(t, dir); got["worker.json"] != 0o600 || len(got) != 3 {
		t.Fatalf("after TrustServer the directory holds %v", got)
	}
	r = start(t, dir, nil)
	waitFor(t, "the Worker to connect with the new pin", func() bool { _, opened, _, _ := p.reg.counts(); return opened == 2 })
	r.stop()

	// An empty pin means the roots of the system, which do not know it.
	if state, err := TrustServer(dir, ""); err != nil || state.ServerPin != "" {
		t.Fatalf("TrustServer with no pin = %+v, %v", state, err)
	}
	r = start(t, dir, nil)
	waitFor(t, "the Worker to refuse an unknown authority", func() bool { return strings.Count(r.logs.String(), "connecting again") >= 2 })
	r.stop()
	if _, opened, _, _ := p.reg.counts(); opened != 2 {
		t.Fatal("a Worker without a pin connected to a certificate no authority signed")
	}
	if _, err := TrustServer(filepath.Join(t.TempDir(), "none"), pin); !errors.Is(err, ErrNotEnrolled) {
		t.Fatalf("TrustServer without an enrollment: %v", err)
	}
}

type serverStream = grpc.BidiStreamingServer[workerv1.WorkerEnvelope, workerv1.ControlEnvelope]

func ack(stream serverStream, seq uint64) error {
	return stream.Send(&workerv1.ControlEnvelope{Seq: seq, Payload: &workerv1.ControlEnvelope_Ack{Ack: &workerv1.Ack{Seq: seq}}})
}

// AT-004, version 불일치 종료: what trying again cannot change ends the
// Worker; everything else is tried again.
func TestRunTellsRefusalsFromFaults(t *testing.T) {
	const said = "private-fixture: the protocol version is not supported"
	for name, tt := range map[string]struct {
		code codes.Code
		want error
	}{
		"no client certificate accepted": {codes.Unauthenticated, ErrRefused},
		"the scope of another worker":    {codes.PermissionDenied, ErrRefused},
		"a protocol version not spoken":  {codes.FailedPrecondition, ErrIncompatible},
		"a message found malformed":      {codes.InvalidArgument, ErrIncompatible},
		"a gateway without this service": {codes.Unimplemented, ErrIncompatible},
		"the registry is down":           {codes.Unavailable, nil},
		"the lease ran out":              {codes.DeadlineExceeded, nil},
		"replaced by a newer stream":     {codes.Aborted, nil},
		"an error inside the gateway":    {codes.Internal, nil},
		"the stream was closed cleanly":  {codes.OK, nil},
	} {
		t.Run(name, func(t *testing.T) {
			p, script := startScripted(t, func(_ int, _ serverStream) error {
				if tt.code == codes.OK {
					return nil
				}
				// The gateway's own sentence (internal/gateway/server.go),
				// after text the Worker does not repeat (the seventh
				// review's B-L17).
				return status.Error(tt.code, said+"; this gateway speaks "+workerproto.Version)
			})
			r := start(t, p.enroll(), beforeHeartbeats)
			if tt.want != nil {
				err := r.wait()
				if !errors.Is(err, tt.want) {
					t.Fatalf("Run: %v, want %v", err, tt.want)
				}
				if tt.want == ErrIncompatible && !strings.Contains(err.Error(), "the gateway speaks "+workerproto.Version) {
					t.Errorf("the error does not say what the gateway speaks: %v", err)
				}
				want := tt.want.Error()
				if tt.want == ErrIncompatible {
					want += ": the gateway speaks " + workerproto.Version
				}
				if err.Error() != want {
					t.Errorf("error %q, want %q", err, want)
				}
				var found bool
				for _, line := range strings.Split(strings.TrimSpace(r.logs.String()), "\n") {
					var fields map[string]any
					if e := json.Unmarshal([]byte(line), &fields); e != nil {
						t.Fatal(e)
					}
					for key, value := range fields {
						if strings.Contains(key, "private-fixture") || strings.Contains(fmt.Sprint(value), "private-fixture") || strings.Contains(fmt.Sprint(value), "not supported") {
							t.Errorf("gateway text in log field %s", key)
						}
					}
					if fields["level"] == "ERROR" && fields["code"] == tt.code.String() {
						found = true
					}
				}
				if !found {
					t.Errorf("missing fatal code %s", tt.code)
				}
				if n := len(script.times()); n != 1 {
					t.Errorf("%d attempts were made, want 1", n)
				}
				return
			}
			waitFor(t, "a third attempt", func() bool { return len(script.times()) >= 3 })
			r.stillRunning()
			r.stop()
			if said := strings.Contains(r.logs.String(), "second copy"); said != (tt.code == codes.Aborted) {
				t.Errorf("the log mentions a second copy: %v\n%s", said, r.logs)
			}
		})
	}
}

// What the gateway sends is another program's text. Of an acknowledgement
// the log keeps a trace id that is one; of a status, its code.
func TestTheLogDoesNotRepeatTheGateway(t *testing.T) {
	const said = "private-fixture"
	trace := strings.Repeat("ab", 16)
	p, script := startScripted(t, func(attempt int, stream serverStream) error {
		id := said
		if attempt > 1 {
			id = trace
		}
		err := stream.Send(&workerv1.ControlEnvelope{Seq: 1, TraceId: id, Payload: &workerv1.ControlEnvelope_Ack{Ack: &workerv1.Ack{Seq: 1}}})
		if err != nil {
			return err
		}
		return status.Error(codes.Unavailable, said)
	})
	r := start(t, p.enroll(), nil)
	waitFor(t, "a third attempt", func() bool { return len(script.times()) >= 3 })
	r.stillRunning()
	r.stop()
	logs := r.logs.String()
	for _, want := range []string{`"traceId":""`, `"traceId":"` + trace + `"`, `"error":"Unavailable"`} {
		if !strings.Contains(logs, want) {
			t.Errorf("the log lacks %s:\n%s", want, logs)
		}
	}
	if strings.Contains(logs, said) {
		t.Errorf("the log repeats what the gateway sent:\n%s", logs)
	}
}

// What the log says of a lost connection is a gRPC code, one of three fixed
// sentences or a class (telemetry.Class): never the text of the error, which
// may name a path, an address or what the other side wrote.
func TestALostConnectionIsDescribedWithoutItsText(t *testing.T) {
	const private = "private-fixture"
	for name, c := range map[string]struct {
		err  error
		want string
	}{
		"the stream ended":      {nil, "the server closed the stream"},
		"no heartbeats":         {errStalled, "no answer to the last heartbeats"},
		"a status":              {status.Error(codes.PermissionDenied, private), "PermissionDenied"},
		"another certificate":   {errors.New(private + ": fingerprint mismatch"), "fingerprint mismatch"},
		"a file it cannot read": {&os.PathError{Op: "open", Path: private, Err: os.ErrPermission}, "fs.permission"},
		"anything else":         {errors.New(private), "internal"},
	} {
		if got := describe(c.err); got != c.want {
			t.Errorf("%s: the log would say %q, want %q", name, got, c.want)
		}
	}
}

// AT-004, heartbeat 끊김 감지: a gateway that stops answering is taken for
// gone after two intervals, though the connection is still open.
func TestRunReconnectsWhenHeartbeatsGoUnanswered(t *testing.T) {
	p, script := startScripted(t, func(_ int, stream serverStream) error {
		if err := ack(stream, 1); err != nil {
			return err
		}
		for {
			if _, err := stream.Recv(); err != nil {
				return err
			}
		}
	})
	r := start(t, p.enroll(), nil)
	waitFor(t, "a second attempt", func() bool { return len(script.times()) >= 2 })
	times := script.times()
	if gap := times[1].Sub(times[0]); gap < 2*testInterval {
		t.Errorf("the Worker gave up after %s; it waits two intervals of %s", gap, testInterval)
	}
	if !strings.Contains(r.logs.String(), "no answer to the last heartbeats") {
		t.Errorf("the log:\n%s", r.logs)
	}
	r.stillRunning()
	r.stop()
}

// The wait between attempts doubles up to its ceiling and starts over once
// a stream was accepted.
func TestRunBacksOff(t *testing.T) {
	const min, max = 20 * time.Millisecond, 80 * time.Millisecond
	p, script := startScripted(t, func(_ int, _ serverStream) error { return status.Error(codes.Unavailable, "down") })
	// gRPC only: the default auto, which alternates with WSS, is
	// TestAutoBacksOffAcrossTransports.
	dir := p.enroll()
	r := start(t, dir, func(o *RunOptions) {
		beforeHeartbeats(o)
		o.Transport, o.MinBackoff, o.MaxBackoff = GRPC, min, max
	})
	waitFor(t, "eight attempts", func() bool { return len(script.times()) >= 8 })
	r.stop()
	times := script.times()
	// 80% of 20, 40, 80, 80, ... milliseconds at least.
	for i, least := range []time.Duration{min, 2 * min, 4 * min, max, max, max, max} {
		gap := times[i+1].Sub(times[i])
		if gap < least*8/10 {
			t.Errorf("attempt %d came %s after the one before; want at least %s", i+2, gap, least*8/10)
		}
	}
	checkRetryClock(t, dir, GRPC)

	// Six refusals, then a stream that is accepted and breaks.
	const failures = 6
	withResponsiveStream(t, func(interval time.Duration) bool {
		beat := make(chan struct{}, 1)
		p, script := startScripted(t, func(attempt int, stream serverStream) error {
			if attempt <= failures {
				return status.Error(codes.Unavailable, "down")
			}
			if err := ack(stream, 1); err != nil {
				return err
			}
			// Break the accepted stream only after a heartbeat arrives.
			if msg, err := stream.Recv(); err != nil || msg.GetHeartbeat() == nil {
				return status.Error(codes.Internal, "missing heartbeat")
			}
			if attempt == failures+1 {
				beat <- struct{}{}
			}
			return status.Error(codes.Unavailable, "restarting")
		})
		r := start(t, p.enroll(), func(o *RunOptions) {
			o.HeartbeatInterval = interval
			o.Transport, o.MinBackoff, o.MaxBackoff = GRPC, min, time.Minute
		})
		defer func() {
			t.Logf("attempts=%d heartbeat received=%t; Worker log:\n%s", len(script.times()), len(beat) != 0, r.logs)
		}()
		waitForLogged(t, r, "the attempt after a stream that was accepted", func() bool { return len(script.times()) >= failures+2 || streamInterrupted(r) })
		// Ignore cancellation caused by stopping the next attempt.
		interrupted := streamInterrupted(r)
		r.stop()
		if interrupted {
			return false
		}
		if len(beat) != 1 || !strings.Contains(r.logs.String(), `"msg":"connected"`) {
			t.Fatalf("missing heartbeat or Hello acceptance after %d failures: %s", failures, r.logs)
		}
		waits := saidWaits(t, r.logs.String())
		if len(waits) <= failures || waits[failures] < min*8/10 || waits[failures] > min*12/10 {
			t.Errorf("after acceptance the wait must reset to %s ±20%%: %v", min, waits)
		}
		return true
	})
}

func TestRunNeedsAUsableEnrollment(t *testing.T) {
	p := startPlane(t)
	if err := Run(ctx, RunOptions{StateDir: filepath.Join(t.TempDir(), "none")}); !errors.Is(err, ErrNotEnrolled) {
		t.Fatalf("Run without an enrollment: %v", err)
	}

	// A certificate that ran out is not even presented.
	dir := p.enroll()
	st, _ := ReadStatus(dir)
	r := start(t, dir, func(o *RunOptions) { o.Now = func() time.Time { return st.CertNotAfter } })
	if err := r.wait(); !errors.Is(err, ErrCertificateExpired) {
		t.Fatalf("Run with an expired certificate: %v", err)
	}
	if verified, _, _, _ := p.reg.counts(); verified != 0 {
		t.Error("an expired certificate was presented")
	}

	keyPath := func(dir string) string {
		state, err := LoadState(dir)
		if err != nil {
			t.Fatal(err)
		}
		return filepath.Join(dir, state.KeyID+".key")
	}
	certPath := func(dir string) string { return strings.TrimSuffix(keyPath(dir), ".key") + ".crt" }
	other := p.enroll()
	otherKey, _ := os.ReadFile(keyPath(other))
	for name, tt := range map[string]struct {
		damage func(dir string) error
		want   string
	}{
		"a key file others can read":          {func(dir string) error { return os.Chmod(keyPath(dir), 0o644) }, "0600"},
		"no key file":                         {func(dir string) error { return os.Remove(keyPath(dir)) }, "does not exist"},
		"the key of another Worker":           {func(dir string) error { return os.WriteFile(keyPath(dir), otherKey, 0o600) }, "does not belong"},
		"a key file that holds no key":        {func(dir string) error { return os.WriteFile(keyPath(dir), []byte("key"), 0o600) }, "cannot be parsed"},
		"no certificate":                      {func(dir string) error { return os.Remove(certPath(dir)) }, "does not exist"},
		"a certificate file others can write": {func(dir string) error { return os.Chmod(certPath(dir), 0o666) }, "0600"},
		"a certificate file that holds two": {func(dir string) error {
			one, _ := os.ReadFile(certPath(dir))
			return os.WriteFile(certPath(dir), append(one, one...), 0o600)
		}, "not one PEM certificate"},
		"a state file others can write": {func(dir string) error { return os.Chmod(filepath.Join(dir, "worker.json"), 0o666) }, "0600"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := p.enroll()
			if err := tt.damage(dir); err != nil {
				t.Fatal(err)
			}
			err := start(t, dir, nil).wait()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Run: %v, want an error about %q", err, tt.want)
			}
			if strings.Contains(err.Error(), "BEGIN") {
				t.Errorf("the error quotes a file: %v", err)
			}
		})
	}
	if verified, _, _, _ := p.reg.counts(); verified != 0 {
		t.Error("a Worker without a usable enrollment reached the gateway")
	}
}

func TestState(t *testing.T) {
	hex64 := strings.Repeat("ab", 32)
	for in, want := range map[string]string{
		"sha256:" + hex64:                    "sha256:" + hex64,
		hex64:                                "sha256:" + hex64,
		"  SHA256:" + strings.ToUpper(hex64): "sha256:" + hex64,
		strings.Repeat("AB:", 31) + "AB":     "sha256:" + hex64,
		"":                                   "",
		"sha256:" + hex64[:62]:               "",
		"sha256:" + hex64 + "ab":             "",
		"sha256:" + strings.Repeat("zz", 32): "",
		"sha1:" + hex64:                      "",
	} {
		if got, err := NormalizePin(in); got != want || (err == nil) != (want != "") {
			t.Errorf("NormalizePin(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for addr, ok := range map[string]bool{
		"cp.example:8443": true, "127.0.0.1:8443": true, "[::1]:8443": true,
		"cp.example": false, ":8443": false, "cp.example:": false, "": false, "https://cp.example:8443": false,
	} {
		if err := checkServer(addr); (err == nil) != ok {
			t.Errorf("checkServer(%q) = %v", addr, err)
		}
	}

	valid := State{Version: 1, Server: "cp.example:8443", ServerPin: "sha256:" + hex64, TenantID: tenant.FormatID(testTenant), WorkerID: tenant.FormatID(testWorker), Name: "n", KeyStorage: StorageFile, KeyID: strings.Repeat("0", 32)}
	if err := valid.validate(); err != nil {
		t.Fatal(err)
	}
	stateDir := func() string {
		dir := filepath.Join(t.TempDir(), "state")
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	for name, change := range map[string]func(*State){
		"another version":      func(s *State) { s.Version = 2 },
		"no server":            func(s *State) { s.Server = "" },
		"a malformed pin":      func(s *State) { s.ServerPin = "sha256:12" },
		"no tenant":            func(s *State) { s.TenantID = "" },
		"no worker":            func(s *State) { s.WorkerID = "" },
		"a tenant by no id":    func(s *State) { s.TenantID = notAnID },
		"a worker by no id":    func(s *State) { s.WorkerID = notAnID },
		"a worker id and more": func(s *State) { s.WorkerID += " " + notAnID },
		"no key id":            func(s *State) { s.KeyID = "" },
		"an unknown storage":   func(s *State) { s.KeyStorage = "cloud" },
		// One key, one role (the third review's B-M6).
		"a pending key that is retired": func(s *State) { s.PendingKeyID, s.RetiredKeyID = strings.Repeat("b", 32), strings.Repeat("b", 32) },
		"a stale key that is retired": func(s *State) {
			s.RetiredKeyID, s.StaleKeyIDs = strings.Repeat("b", 32), []string{strings.Repeat("b", 32)}
		},
		"a stale key that is pending": func(s *State) {
			s.PendingKeyID, s.StaleKeyIDs = strings.Repeat("b", 32), []string{strings.Repeat("b", 32)}
		},
		"a stale key twice": func(s *State) { s.StaleKeyIDs = []string{strings.Repeat("b", 32), strings.Repeat("b", 32)} },
	} {
		s := valid
		change(&s)
		dir := stateDir()
		// No writer writes what cannot be read back.
		if err := saveState(dir, s); err == nil {
			t.Errorf("%s: saveState wrote it", name)
		}
		if err := writeState(dir, s); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadState(dir); err == nil || errors.Is(err, ErrNotEnrolled) {
			t.Errorf("%s: LoadState = %v", name, err)
		}
	}
	dir := stateDir()
	if _, err := LoadState(dir); !errors.Is(err, ErrNotEnrolled) {
		t.Errorf("an empty directory: %v", err)
	}
	if _, err := ReadStatus(dir); !errors.Is(err, ErrNotEnrolled) {
		t.Errorf("ReadStatus of an empty directory: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "worker.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadState(dir); err == nil || !strings.Contains(err.Error(), "cannot be parsed") {
		t.Errorf("a damaged state file: %v", err)
	}
	// An enrollment without its certificate is none.
	if err := saveState(dir, valid); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadStatus(dir); !errors.Is(err, ErrNotEnrolled) {
		t.Errorf("ReadStatus without a certificate: %v", err)
	}
	// Key ids come from a file the Worker's account can write; they are
	// never used as a path as they are.
	for _, store := range []KeyStore{fileKeyStore{dir: dir}, osKeyStore{}} {
		for _, id := range []string{"", "../worker", strings.Repeat("0", 31), strings.Repeat("G", 32), "/etc/passwd"} {
			if err := store.Put(id, []byte("k")); err == nil {
				t.Errorf("%s store: Put(%q) succeeded", store.Kind(), id)
			}
			if _, err := store.Get(id); err == nil {
				t.Errorf("%s store: Get(%q) succeeded", store.Kind(), id)
			}
			if err := store.Delete(id); err == nil {
				t.Errorf("%s store: Delete(%q) succeeded", store.Kind(), id)
			}
		}
	}
}

func TestGatewayVersionTwoIsReported(t *testing.T) {
	p, _ := startScripted(t, func(int, serverStream) error { return status.Error(codes.FailedPrecondition, "the gateway speaks 2") })
	err := start(t, p.enroll(), beforeHeartbeats).wait()
	if !errors.Is(err, ErrIncompatible) || err.Error() != ErrIncompatible.Error()+": the gateway speaks 2" {
		t.Fatalf("incompatible gateway version: %v", err)
	}
}

// The script finishes each exchange before a heartbeat is needed.
// Keep both the first tick and silence cancellation beyond the test's
// 10 s failure deadline.
func beforeHeartbeats(o *RunOptions) { o.HeartbeatInterval = time.Minute }

// Run starts its silence timer even before dialing. On a busy host a
// healthy exchange may be interrupted. Repeat only an interrupted setup
// with a fresh enrollment and script, never a failed assertion.
func withResponsiveStream(t *testing.T, exercise func(time.Duration) bool) {
	t.Helper()
	for _, interval := range []time.Duration{testInterval, 3 * testInterval, 9 * testInterval} {
		if exercise(interval) {
			return
		}
		t.Logf("interrupted exchange at %s heartbeat interval", interval)
	}
	t.Fatal("no uninterrupted exchange in three runs")
}

// A silence cut during a state change can return stateError directly,
// bypassing why(err). Count only cancellation of the stream's work,
// never an arbitrary Unavailable or a storage failure.
func streamInterrupted(r *running) bool {
	logs := r.logs.String()
	if strings.Contains(logs, `"error":"`+describe(errStalled)+`"`) {
		return true
	}
	for line := range strings.SplitSeq(logs, "\n") {
		if strings.Contains(line, `"errorClass":"cancelled"`) &&
			(strings.Contains(line, `"msg":"could not record the state"`) ||
				strings.Contains(line, `"msg":"could not keep an update"`) ||
				strings.Contains(line, `"msg":"could not drop a spent key"`)) {
			return true
		}
	}
	return false
}
