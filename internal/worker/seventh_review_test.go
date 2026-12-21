package worker

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/zalando/go-keyring"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

// The seventh review's R7-1, A-L3 and B-L16: the tests of the fifth round
// that guard what this task keeps (decisions 6, 14, 17 and 22 of ADR-024:
// worker.json is read once, an id is a lowercase UUID, and a replacement
// that fails leaves the enrollment it was to replace as it was), restored
// as they were in 2702c8a; and what those did not ask.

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
		if _, err := ReadStatus(dir); err != nil {
			t.Fatalf("%s: the old enrollment after the failed replacement: %v", storage, err)
		}
	}
}

// The fifth review's L-21, as far as what this task keeps says it (of a
// name with a line break in it, proposal A says): an enrollment without
// --replace in a directory whose worker.json is not an enrollment it can
// read sends nothing, makes no key and changes nothing; it says why.
func TestEnrollDoesNotTakeTheDirectoryOfARecordItCannotRead(t *testing.T) {
	t.Cleanup(keyring.MockInit)
	keyring.MockInit()
	p := startPlane(t)
	for _, storage := range []string{StorageFile, StorageOS} {
		for wrong, change := range map[string]func(map[string]any){
			"not JSON":             nil,
			"a worker by no id":    func(r map[string]any) { r["workerId"] = notAnID },
			"a tenant by no id":    func(r map[string]any) { r["tenantId"] = notAnID },
			"an id after a prefix": func(r map[string]any) { r["workerId"] = "x" + r["workerId"].(string) },
			"an unknown storage":   func(r map[string]any) { r["keyStorage"] = "cloud" },
			"another version":      func(r map[string]any) { r["version"] = stateVersion + 1 },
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

// B-L16: a replacement into another storage removes the old key from the
// storage it is in, and keeps the new one in its own.
func TestAReplacementIntoAnotherStorageRemovesTheOldKeyWhereItIs(t *testing.T) {
	t.Cleanup(keyring.MockInit)
	keyring.MockInit()
	p := startPlane(t)
	for _, from := range []string{StorageFile, StorageOS} {
		to := map[string]string{StorageFile: StorageOS, StorageOS: StorageFile}[from]
		dir := filepath.Join(t.TempDir(), "state")
		old, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: from})
		if err != nil {
			t.Fatal(err)
		}
		state, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: to, Replace: true})
		if err != nil || state.KeyStorage != to {
			t.Fatalf("%s to %s: %+v, %v", from, to, state, err)
		}
		if key, cert := credential(t, from, dir, old.KeyID); key != "" || cert != "" {
			t.Errorf("%s to %s: the old key is still there: %v, its certificate: %v", from, to, key != "", cert != "")
		}
		if key, cert := credential(t, to, dir, state.KeyID); key == "" || cert == "" {
			t.Errorf("%s to %s: the new key is there: %v, its certificate: %v", from, to, key != "", cert != "")
		}
	}
}

// B-L17: a gateway that says it speaks a version that is not one is
// incompatible, and the Worker does not repeat what it said.
func TestAVersionThatIsNotOneIsNotRepeated(t *testing.T) {
	for _, said := range []string{"this gateway speaks 1.2.3.4", "this gateway speaks 2x", "this gateway speaks 123456", "this gateway speaks 2 private-fixture"} {
		p, _ := startScripted(t, func(_ int, _ serverStream) error {
			return status.Error(codes.FailedPrecondition, said)
		})
		r := start(t, p.enroll(), nil)
		if err := r.wait(); err != ErrIncompatible {
			t.Errorf("%q: Run: %v, want %v and nothing more", said, err, ErrIncompatible)
		}
	}
}
