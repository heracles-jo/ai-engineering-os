package configrepo

import (
	"bytes"
	"crypto/ed25519"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testRecord() Record {
	r := Record{
		TenantID: testTenant, ScopeID: testScope, Kind: KindUser, RevisionID: testScope, Seq: 2, ParentID: testTenant,
		GitCommit: strings.Repeat("ab", 20), PolicyVersion: PolicyVersion,
	}
	copy(r.ManifestHash[:], bytes.Repeat([]byte{0xcd}, 32))
	return r
}

// The signed text is part of the contract (ADR-014): a verifier in another
// language rebuilds it from the fields of a revision.
func TestRecordText(t *testing.T) {
	want := "aeos-config-revision-v2\n" +
		"tenant:01930000-0000-7000-8000-000000000001\n" +
		"scope:01930000-0000-7000-8000-000000000002\n" +
		"kind:user\n" +
		"revision:01930000-0000-7000-8000-000000000002\n" +
		"seq:2\n" +
		"parent:01930000-0000-7000-8000-000000000001\n" +
		"commit:" + strings.Repeat("ab", 20) + "\n" +
		"manifest-sha256:" + strings.Repeat("cd", 32) + "\n" +
		"policy:1\n"
	if got := string(testRecord().Bytes()); got != want {
		t.Fatalf("record text:\n%s\nwant:\n%s", got, want)
	}
	first := testRecord()
	first.Seq, first.ParentID = 1, [16]byte{}
	if !strings.Contains(string(first.Bytes()), "\nparent:\n") {
		t.Fatalf("the first revision's record: %s", first.Bytes())
	}
}

func TestASignatureCoversEveryField(t *testing.T) {
	signer, err := InitKeys(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	record := testRecord()
	sig := signer.Sign(record)
	if !Verify(signer.PublicKey(), record, sig) {
		t.Fatal("the signature does not verify")
	}
	for name, change := range map[string]func(r *Record){
		"tenant":   func(r *Record) { r.TenantID[15]++ },
		"scope":    func(r *Record) { r.ScopeID[15]++ },
		"kind":     func(r *Record) { r.Kind = KindTenant },
		"revision": func(r *Record) { r.RevisionID[15]++ },
		"seq":      func(r *Record) { r.Seq++ },
		"parent":   func(r *Record) { r.ParentID[15]++ },
		"commit":   func(r *Record) { r.GitCommit = strings.Repeat("ac", 20) },
		"manifest": func(r *Record) { r.ManifestHash[0]++ },
		"policy":   func(r *Record) { r.PolicyVersion = "2" },
	} {
		changed := record
		change(&changed)
		if Verify(signer.PublicKey(), changed, sig) {
			t.Errorf("the signature still verifies with another %s", name)
		}
	}
	other, err := InitKeys(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if Verify(other.PublicKey(), record, sig) || Verify(signer.PublicKey(), record, sig[:63]) || Verify(nil, record, sig) {
		t.Fatal("a signature verifies that should not")
	}
}

func TestSigningKeyFiles(t *testing.T) {
	root := t.TempDir()
	if _, err := LoadSigner(root); !errors.Is(err, ErrNoKey) {
		t.Fatalf("LoadSigner without a key: %v", err)
	}
	if _, err := RotateKey(root); !errors.Is(err, ErrNoKey) {
		t.Fatalf("RotateKey without a key: %v", err)
	}
	first, err := InitKeys(root)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(first.KeyID(), "sha256:") || len(first.KeyID()) != 7+64 || first.KeyID() != KeyID(first.PublicKey()) {
		t.Fatalf("key id %q", first.KeyID())
	}
	info, err := os.Stat(filepath.Join(root, "keys", "signing.pem"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the private key file: %v, %v", info, err)
	}
	// A second init does not replace the key: that would orphan every
	// signature made so far without anyone having asked for it.
	if _, err := InitKeys(root); err == nil {
		t.Fatal("InitKeys replaced a key")
	}
	loaded, err := LoadSigner(root)
	if err != nil || loaded.KeyID() != first.KeyID() {
		t.Fatalf("LoadSigner: %v", err)
	}
	record := testRecord()
	old := first.Sign(record)

	second, err := RotateKey(root)
	if err != nil {
		t.Fatal(err)
	}
	if second.KeyID() == first.KeyID() {
		t.Fatal("the key did not change")
	}
	// What the old key signed is still verifiable, by its id.
	loaded, err = LoadSigner(root)
	if err != nil || loaded.KeyID() != second.KeyID() {
		t.Fatalf("LoadSigner after rotation: %v", err)
	}
	keys := loaded.PublicKeys()
	if len(keys) != 2 || !Verify(keys[first.KeyID()], record, old) || Verify(keys[second.KeyID()], record, old) {
		t.Fatalf("public keys after rotation: %d", len(keys))
	}

	t.Run("a key file others can read is refused", func(t *testing.T) {
		root := t.TempDir()
		if _, err := InitKeys(root); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(filepath.Join(root, "keys", "signing.pem"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadSigner(root); err == nil {
			t.Fatal("loaded")
		}
	})
	t.Run("a public key under another key's name is refused", func(t *testing.T) {
		root := t.TempDir()
		signer, err := InitKeys(root)
		if err != nil {
			t.Fatal(err)
		}
		pub, _, _ := ed25519.GenerateKey(nil)
		mine := filepath.Join(root, "keys", strings.TrimPrefix(signer.KeyID(), "sha256:")+".pub")
		raw, err := os.ReadFile(mine)
		if err != nil {
			t.Fatal(err)
		}
		forged := filepath.Join(root, "keys", strings.TrimPrefix(KeyID(pub), "sha256:")+".pub")
		if err := os.WriteFile(forged, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadSigner(root); err == nil {
			t.Fatal("loaded")
		}
	})
	t.Run("a private key that is not a key is refused", func(t *testing.T) {
		root := t.TempDir()
		if _, err := InitKeys(root); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, "keys", "signing.pem")
		if err := os.WriteFile(path, []byte("not a key\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := LoadSigner(root)
		if err == nil || strings.Contains(err.Error(), "not a key") {
			t.Fatalf("got %v", err)
		}
	})
}
