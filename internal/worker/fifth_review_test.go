package worker

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
	"github.com/heracles-jo/ai-engineering-os/internal/worker/configsync"
)

// stubborn is a keychain that takes a key and gives it back and does not
// let it go: a keychain that refuses deletion.
type stubborn struct {
	osKeyStore
	held    map[string][]byte
	forgets bool // gives nothing back either
}

func (s *stubborn) Put(id string, pkcs8 []byte) error { s.held[id] = pkcs8; return nil }
func (s *stubborn) Delete(string) error               { return errors.New("the keychain is locked") }
func (s *stubborn) Get(id string) ([]byte, error) {
	if key, ok := s.held[id]; ok && !s.forgets {
		return key, nil
	}
	return nil, errors.New("the keychain is locked")
}

func leftOf(t *testing.T, what string, err error) *LeftCredentials {
	t.Helper()
	var left *LeftCredentials
	if !errors.As(err, &left) {
		t.Fatalf("%s: %v; want what could not be removed said", what, err)
	}
	if strings.Contains(err.Error(), "PRIVATE") || strings.Contains(err.Error(), testCode) {
		t.Fatalf("%s: the error carries a secret", what)
	}
	return left
}

// The fifth review's M-10: a key or a certificate an enrollment meant to
// remove and could not is said, with the enrollment's own error kept, and
// named by its key id; it is not left without a word. Every removal of an
// enrollment goes through the same note (cleanup): after a refusal, after
// a failure to record, after a replacement, and when the keychain keeps a
// key Enroll does not use.
func TestEnrollSaysWhatItCouldNotRemove(t *testing.T) {
	p := startPlane(t)
	useKeychain := func(k KeyStore) {
		keychain = k
		t.Cleanup(func() { keychain = osKeyStore{} })
	}

	// Refused, with the new key in a keychain that does not let it go.
	kc := &stubborn{held: map[string][]byte{}}
	useKeychain(kc)
	p.set(func(p *plane) { p.refuse = http.StatusUnauthorized })
	sent := len(p.seen())
	_, err := Enroll(ctx, EnrollOptions{StateDir: filepath.Join(t.TempDir(), "state"), Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageOS})
	left := leftOf(t, "a refused enrollment", err)
	attempted := requestedKeyID(t, p.seen()[sent]["csr"])
	var refusal *ServerError
	if !errors.As(err, &refusal) || refusal.Status != http.StatusUnauthorized || !reflect.DeepEqual(left.Left, []LeftCredential{{StorageOS, attempted}}) {
		t.Fatalf("a refused enrollment: %v, left %+v; want the refusal and the key %s in the keychain", err, left.Left, attempted)
	}
	if _, ok := kc.held[attempted]; !ok || !strings.Contains(err.Error(), attempted) {
		t.Fatalf("the error names the key that is still there: %v", err)
	}

	// Taken, as a replacement, and the replaced key does not go.
	p.set(func(p *plane) { p.refuse = 0 })
	dir := filepath.Join(t.TempDir(), "state")
	first, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageOS})
	if err != nil {
		t.Fatal(err)
	}
	replaced, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageOS, Replace: true})
	left = leftOf(t, "a replacement", err)
	if left.Err != nil || replaced.KeyID == "" || replaced.KeyID == first.KeyID || !reflect.DeepEqual(left.Left, []LeftCredential{{StorageOS, first.KeyID}}) {
		t.Fatalf("a replacement whose old key stays: %+v, %v; want the new enrollment and the old key named", replaced, err)
	}
	if got, err := LoadState(dir); err != nil || got != replaced {
		t.Fatalf("after the replacement worker.json records %+v, %v", got, err)
	}
	if files(t, dir)[first.KeyID+certFileSuffix] != 0 {
		t.Error("the replaced certificate, which could be removed, is still there")
	}
	// And a replaced certificate that cannot be removed: in its place is a
	// directory that holds something.
	stuck := filepath.Join(dir, replaced.KeyID+certFileSuffix)
	if err := os.Remove(stuck); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(stuck, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	again, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageOS, Replace: true})
	left = leftOf(t, "a replacement whose old certificate stays", err)
	if left.Err != nil || again.KeyID == "" || !reflect.DeepEqual(left.Left, []LeftCredential{{StorageOS, replaced.KeyID}, {"certificate", replaced.KeyID}}) {
		t.Fatalf("a replacement whose old key and certificate stay: %+v, %v", again, err)
	}
	if !strings.Contains(err.Error(), replaced.KeyID+certFileSuffix) {
		t.Fatalf("the error names the certificate that is still there: %v", err)
	}

	// A keychain that takes the key, does not give it back and does not let
	// it go: the key is not used, nothing is sent, and it is said.
	useKeychain(&stubborn{held: map[string][]byte{}, forgets: true})
	sent = len(p.seen())
	dir = filepath.Join(t.TempDir(), "state")
	_, err = Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageAuto})
	left = leftOf(t, "a keychain that keeps the key", err)
	if left.Err == nil || len(left.Left) != 1 || left.Left[0].Kind != StorageOS || len(p.seen()) != sent || len(files(t, dir)) != 0 {
		t.Fatalf("a keychain that keeps the key: %v; the plane saw %d requests, the directory holds %v", err, len(p.seen())-sent, files(t, dir))
	}

	// Refused, with the new key in a file that cannot be removed: the
	// directory takes no change by the time the answer comes.
	if os.Geteuid() == 0 {
		t.Skip("root removes files from a directory that takes no change")
	}
	keychain = osKeyStore{}
	dir = filepath.Join(t.TempDir(), "state")
	if err := keyfile.MakeDir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	p.set(func(p *plane) {
		p.refuse = http.StatusServiceUnavailable
		p.refuseCode, p.refuseMessage = "unavailable", "The server is busy. Try again."
		p.arrived = func(map[string]string) { _ = os.Chmod(dir, 0o500) }
	})
	t.Cleanup(func() { p.set(func(p *plane) { p.refuse, p.refuseCode, p.refuseMessage, p.arrived = 0, "", "", nil }) })
	sent = len(p.seen())
	_, err = Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile})
	left = leftOf(t, "a refused enrollment with its key in a file", err)
	attempted = requestedKeyID(t, p.seen()[sent]["csr"])
	if !errors.As(left.Err, &refusal) || refusal.Code != "unavailable" || !reflect.DeepEqual(left.Left, []LeftCredential{{StorageFile, attempted}}) {
		t.Fatalf("a refused enrollment with its key in a file: %v, left %+v", err, left.Left)
	}
	if files(t, dir)[attempted+keyFileSuffix] == 0 || !strings.Contains(err.Error(), attempted+keyFileSuffix) {
		t.Fatalf("the error names the key file that is still there: %v, directory %v", err, files(t, dir))
	}
}

// The fifth review's R5-1. A replacement that the server took and that
// this machine then cannot record leaves the enrollment it was to replace
// as it was, key and certificate byte for byte, and worker.json still
// names it: they go only once worker.json names the new one.
func TestAReplacementThatCannotBeRecordedKeepsTheOldKey(t *testing.T) {
	t.Cleanup(keyring.MockInit)
	keyring.MockInit()
	p := startPlane(t)
	t.Cleanup(func() { readStateFile = keyfile.Read })
	for _, storage := range []string{StorageFile, StorageOS} {
		dir := filepath.Join(t.TempDir(), "state")
		old, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: storage})
		if err != nil {
			t.Fatal(err)
		}
		oldKey, oldCert := credential(t, storage, dir, old.KeyID)
		record := readFile(t, filepath.Join(dir, stateFile))
		// Once the enrollment has read worker.json, its name is taken by a
		// directory: the rename that would record the new enrollment fails.
		// What was read is what the enrollment replaces.
		readStateFile = func(path string) ([]byte, error) {
			raw, err := keyfile.Read(path)
			if err == nil {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				if err := os.MkdirAll(filepath.Join(path, "x"), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			return raw, err
		}
		sent := len(p.seen())
		_, err = Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: storage, Replace: true})
		readStateFile = keyfile.Read
		if err == nil || len(p.seen()) != sent+1 {
			t.Fatalf("%s: a replacement that could not be recorded: %v; the plane saw %d requests, want 1", storage, err, len(p.seen())-sent)
		}
		if key, cert := credential(t, storage, dir, old.KeyID); key != oldKey || cert != oldCert {
			t.Fatalf("%s: the old key is as it was: %v, its certificate: %v", storage, key == oldKey, cert == oldCert)
		}
		attempted := requestedKeyID(t, p.seen()[sent]["csr"])
		if key, cert := credential(t, storage, dir, attempted); key != "" || cert != "" {
			t.Fatalf("%s: the new key is kept: %v, its certificate: %v", storage, key != "", cert != "")
		}
		// worker.json comes back as it was, and names the old enrollment.
		if err := os.RemoveAll(filepath.Join(dir, stateFile)); err != nil {
			t.Fatal(err)
		}
		if err := keyfile.Create(filepath.Join(dir, stateFile), []byte(record)); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadStatus(ctx, dir); err != nil {
			t.Fatalf("%s: the old enrollment after the failed replacement: %v", storage, err)
		}
	}
}

// The fifth review's L-21: an enrollment without --replace in a directory
// whose worker.json is not an enrollment it can read sends nothing, makes
// no key and changes nothing; it says why.
func TestEnrollDoesNotTakeTheDirectoryOfARecordItCannotRead(t *testing.T) {
	t.Cleanup(keyring.MockInit)
	keyring.MockInit()
	p := startPlane(t)
	for _, storage := range []string{StorageFile, StorageOS} {
		for wrong, change := range map[string]func(map[string]any){
			"not JSON":            nil,
			"a worker by no id":   func(r map[string]any) { r["workerId"] = notAnID },
			"a tenant by no id":   func(r map[string]any) { r["tenantId"] = notAnID },
			"an unknown storage":  func(r map[string]any) { r["keyStorage"] = "cloud" },
			"another version":     func(r map[string]any) { r["version"] = stateVersion + 1 },
			"a name with a break": func(r map[string]any) { r["name"] = "lap\ntop" },
		} {
			name := storage + ", " + wrong
			dir := filepath.Join(t.TempDir(), "state")
			old, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: storage})
			if err != nil {
				t.Fatal(err)
			}
			record := "{ not a record"
			if change != nil {
				r := map[string]any{
					"version": stateVersion, "server": old.Server, "serverPin": old.ServerPin, "tenantId": old.TenantID,
					"workerId": old.WorkerID, "name": old.Name, "keyStorage": old.KeyStorage, "keyId": old.KeyID,
				}
				change(r)
				record = jsonOf(t, r)
			}
			if err := keyfile.Replace(filepath.Join(dir, stateFile), []byte(record)); err != nil {
				t.Fatal(err)
			}
			before := files(t, dir)
			oldKey, oldCert := credential(t, storage, dir, old.KeyID)
			sent := len(p.seen())
			_, err = Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: storage})
			if err == nil || errors.Is(err, ErrNotEnrolled) || errors.Is(err, ErrAlreadyEnrolled) {
				t.Fatalf("%s: Enroll without --replace: %v; want why the record cannot be read", name, err)
			}
			if len(p.seen()) != sent || !reflect.DeepEqual(files(t, dir), before) || readFile(t, filepath.Join(dir, stateFile)) != record {
				t.Fatalf("%s: the plane saw %d requests; the directory holds %v (was %v)", name, len(p.seen())-sent, files(t, dir), before)
			}
			if key, cert := credential(t, storage, dir, old.KeyID); key != oldKey || cert != oldCert {
				t.Fatalf("%s: the old key is as it was: %v, its certificate: %v", name, key == oldKey, cert == oldCert)
			}
		}
	}
}

func jsonOf(t *testing.T, v map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// The fifth review's M-11. What the Worker prints and keeps of an answer
// from the server is in its own words: a refusal is said by a sentence of
// the Worker's for a code it knows, a name is kept only when it is a name
// and does not hold the code that was sent, an answer that does not come
// is said without the words of the failure, and the server is an address
// with nothing more in it. A server that echoes the code it was sent, in
// any of those places, does not have the Worker print it.
func TestTheServerCannotHaveTheWorkerPrintTheCode(t *testing.T) {
	for name, refusal := range map[string][2]string{
		"an unknown code that is the code": {testCode, testCode},
		"a known code and the code":        {"invalid_enrollment_code", "Your code " + testCode + " is not valid."},
		"no code, a message":               {"", testCode},
		"a code with a break":              {"invalid_enrollment_code\n" + testCode, "x"},
	} {
		t.Run("refused, "+name, func(t *testing.T) {
			p := startPlane(t)
			p.set(func(p *plane) {
				p.refuse, p.refuseCode, p.refuseMessage = http.StatusUnauthorized, refusal[0], refusal[1]
			})
			dir := filepath.Join(t.TempDir(), "state")
			_, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile})
			var refused *ServerError
			if !errors.As(err, &refused) || refused.Status != http.StatusUnauthorized {
				t.Fatalf("Enroll: %v", err)
			}
			if strings.Contains(err.Error(), testCode) || strings.Contains(err.Error(), "not valid.") {
				t.Fatalf("the refusal is said in the server's words: %v", err)
			}
			if _, known := refusalSentences[refused.Code]; refused.Code != "" && !known {
				t.Fatalf("the refusal keeps the code %q, which is none the Worker knows", refused.Code)
			}
		})
	}
	for name, answered := range map[string]string{
		"the code":                 testCode,
		"the code in another case": "laptop " + strings.ToUpper(testCode),
		"a line break":             "lap\ntop",
		"an escape":                "lap\x1b[2Jtop",
		"more than a name can be":  strings.Repeat("a", maxNameRunes+1),
	} {
		t.Run("named by "+name, func(t *testing.T) {
			p := startPlane(t)
			p.set(func(p *plane) { p.answerName = &answered })
			dir := filepath.Join(t.TempDir(), "state")
			_, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile})
			if err == nil || strings.Contains(err.Error(), testCode) || strings.Contains(err.Error(), answered) {
				t.Fatalf("Enroll: %v; want the answer refused without its name", err)
			}
			if got := files(t, dir); len(got) != 0 {
				t.Fatalf("an answer that was refused left %v", got)
			}
		})
	}
	// A name as people give them is kept as it is.
	p := startPlane(t)
	kept := "노트북 👩‍💻 (office)"
	p.set(func(p *plane) { p.answerName = &kept })
	state, err := Enroll(ctx, EnrollOptions{StateDir: filepath.Join(t.TempDir(), "state"), Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile})
	if err != nil || state.Name != kept {
		t.Fatalf("Enroll with the name %q: %+v, %v", kept, state, err)
	}

	// An answer that does not come is said without the words of the
	// failure: past the handshake they may be the server's (an HTTP/2
	// GOAWAY carries its text).
	for _, failure := range []error{
		fmt.Errorf("http2: server sent GOAWAY and closed the connection; debug=%q", testCode),
		fmt.Errorf("read: %w: %s", errors.New("connection reset"), testCode),
	} {
		if said := unreached("127.0.0.1:1", failure).Error(); strings.Contains(said, testCode) || !strings.Contains(said, "127.0.0.1:1") {
			t.Errorf("an answer that did not come is said as %q", said)
		}
	}

	// The server is an address and nothing more: what would put more of
	// the operator's text into worker.json and every line of the log is
	// refused before anything is kept or sent.
	for _, addr := range []string{
		"fixture-token@127.0.0.1:8443", "127.0.0.1:8443?token=fixture-token", "127.0.0.1:8443/path", "127.0.0.1:8443#x",
		"127.0.0.1:0", "127.0.0.1:65536", "127.0.0.1:+80", "127.0.0.1:080", "gate way:8443", "-gateway:8443", "gateway..test:8443",
		"https://gateway.test:8443", ":8443", "gateway.test:",
	} {
		if err := checkServer(addr); err == nil {
			t.Errorf("checkServer(%q) accepted it", addr)
		}
	}
	for _, addr := range []string{"127.0.0.1:8443", "[::1]:8443", "gateway.test:8443", "gateway.test.:443", "gw-1.example.com:1"} {
		if err := checkServer(addr); err != nil {
			t.Errorf("checkServer(%q): %v", addr, err)
		}
	}
	dir := filepath.Join(t.TempDir(), "state")
	if _, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: "fixture-token@" + p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile}); err == nil || strings.Contains(err.Error(), "fixture-token") {
		t.Fatalf("Enroll with user information in the address: %v", err)
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("an address that was refused left a state directory: %v", err)
	}

	// What config history and config rollback print of a call that failed:
	// the gRPC code, and not what the server wrote with it.
	if said := askFailure(status.Error(codes.Internal, "your code "+testCode)).Error(); strings.Contains(said, testCode) || !strings.Contains(said, "Internal") {
		t.Errorf("a call that failed is said as %q", said)
	}

	// The same, as a rollback the store refuses answers it: through the
	// gateway, as the Worker reads it.
	store := newConfigStore(t)
	cp := startConfigPlane(t, store)
	stateDir := cp.enroll()
	store.publish(configrepo.KindUser, map[string]string{"notes.md": "v1\n"})
	store.publish(configrepo.KindUser, map[string]string{"notes.md": "v2\n"})
	store.mu.Lock()
	store.refuse = &configrepo.RejectedError{Violations: []configrepo.Violation{
		{Rule: "Your code " + testCode, Path: "notes.md"}, {Rule: "secret.generic", Path: "notes.md\n" + testCode},
	}}
	store.mu.Unlock()
	res, err := RollbackConfig(ctx, stateDir, 1)
	if err != nil || len(res.Violations) != 2 || res.Violations[0] != (configsync.Violation{Rule: "rejected", Path: "notes.md"}) ||
		res.Violations[1] != (configsync.Violation{Rule: "secret.generic"}) {
		t.Fatalf("a rollback refused in the server's words: %+v, %v", res, err)
	}

	// What config rollback prints of a refusal: rules as rules are named,
	// and the scope's own paths, and nothing else the server wrote.
	for _, tt := range []struct{ rule, path, wantRule, wantPath string }{
		{"secret.aws", "claude/settings.json", "secret.aws", "claude/settings.json"},
		{testCode + " is not valid", "a", "rejected", "a"},
		{"path.hidden", "a\n" + testCode, "path.hidden", ""},
		{"Rule", "\x1b[2J", "rejected", ""},
	} {
		if got := shownViolation(tt.rule, tt.path); got.Rule != tt.wantRule || got.Path != tt.wantPath {
			t.Errorf("shownViolation(%q, %q) = %+v", tt.rule, tt.path, got)
		}
	}
}
