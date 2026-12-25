package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/worker"
	"github.com/heracles-jo/ai-engineering-os/internal/worker/configsync"
)

// spelledTree is a state directory d with an enrollment in it (no private
// key: no command here gets that far), and a link d/alias to e/sub. The
// system takes "d/alias/.." to e, which holds what no command may read as
// d's: a worker.json that cannot be parsed and a configuration record that
// cannot be either.
// noRecordYet is what config status says of a directory with no
// configuration record.
const noRecordYet = "Configuration: nothing applied yet"

// eScope names e's configuration record, as the Worker names it.
const eScope = "0c5e3f4a-1c2d-4e5f-8a9b-0c1d2e3f4a5b"

type spelledTree struct {
	base, d, e, workerID string
}

func newSpelledTree(t *testing.T) spelledTree {
	t.Helper()
	base := t.TempDir()
	tr := spelledTree{base: base, d: filepath.Join(base, "d"), e: filepath.Join(base, "e"), workerID: "0b5e3f4a-1c2d-4e5f-8a9b-0c1d2e3f4a5b"}
	for _, dir := range []string{tr.d, filepath.Join(tr.e, "sub"), filepath.Join(tr.e, "config", eScope)} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(tr.e, "sub"), filepath.Join(tr.d, "alias")); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	if err := os.Symlink(tr.d, filepath.Join(base, "link")); err != nil {
		t.Fatal(err)
	}
	keyID := strings.Repeat("ab", 16)
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "w"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	write := func(path, content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(tr.d, keyID+".crt"), string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})))
	write(filepath.Join(tr.d, "worker.json"), `{"version":1,"server":"127.0.0.1:1","tenantId":"0a5e3f4a-1c2d-4e5f-8a9b-0c1d2e3f4a5b","workerId":"`+tr.workerID+`","name":"w","keyStorage":"file","keyId":"`+keyID+`"}`)
	write(filepath.Join(tr.e, "worker.json"), "{")
	// A record ReadStatus reads and cannot parse (the sixth review's
	// B-L17: a file it skips told d from e apart in no way).
	write(filepath.Join(tr.e, "config", eScope, "state.json"), "{")
	return tr
}

// The fourth review's A-N15, B-M5 and B-M14 (ADR-031): every command of
// aeos-worker that takes the state directory decides it once, the same
// way (dirlock.Dir), whatever the spelling: through a link, a link and
// "..", a trailing separator, a relative path, "." and "..", or a
// directory that does not exist yet. Each reads d's enrollment or record,
// never e's, and writes, creates and fails in d.
func TestEveryCommandTakesTheStateDirectoryAsSpelled(t *testing.T) {
	t.Setenv(envEnrollmentCode, testCode)
	sep := string(filepath.Separator)
	pin := "sha256:" + strings.Repeat("c", 64)
	commands := []struct {
		name string
		args []string
		// ok says whether what the command did is what it does with d.
		ok func(tr spelledTree, out string, err error) bool
	}{
		{"status", []string{"status"}, func(tr spelledTree, out string, err error) bool {
			return err == nil && strings.Contains(out, tr.workerID)
		}},
		{"trust-server", []string{"trust-server", "--fingerprint", pin}, func(tr spelledTree, _ string, err error) bool {
			raw, _ := os.ReadFile(filepath.Join(tr.d, "worker.json"))
			return err == nil && strings.Contains(string(raw), pin)
		}},
		{"run", []string{"run"}, keyMissing},
		{"enroll", []string{"enroll", "--server", "127.0.0.1:1"}, func(_ spelledTree, _ string, err error) bool {
			return err != nil && strings.Contains(err.Error(), "already holds an enrollment")
		}},
		{"config add", []string{"config", "add", "x"}, noOwnScope},
		{"config resolve", []string{"config", "resolve", "x", "--mine"}, noOwnScope},
		{"config diff", []string{"config", "diff", "x"}, noOwnScope},
		// The fifth review's B-L17: d has no configuration record; e's
		// cannot be parsed.
		{"config status", []string{"config", "status"}, func(_ spelledTree, out string, err error) bool {
			return err == nil && strings.Contains(out, noRecordYet)
		}},
		{"config history", []string{"config", "history"}, keyMissing},
		{"config rollback", []string{"config", "rollback", "--to", "1"}, keyMissing},
	}
	spellings := []struct {
		name string
		dir  func(tr spelledTree) string
	}{
		{"a link and ..", func(tr spelledTree) string { return tr.d + sep + "alias" + sep + ".." }},
		{"a trailing separator", func(tr spelledTree) string { return tr.d + sep }},
		{"relative", func(tr spelledTree) string { return "d" + sep + "alias" + sep + ".." }},
		{"a link to it", func(tr spelledTree) string { return filepath.Join(tr.base, "link") }},
		{". and .. of what does not exist", func(tr spelledTree) string { return tr.d + sep + "." + sep + "x" + sep + ".." }},
	}
	for _, c := range commands {
		for _, sp := range spellings {
			t.Run(c.name+", "+sp.name, func(t *testing.T) {
				tr := newSpelledTree(t)
				// The tree tells the two apart: e's record cannot be
				// read, d has none.
				if _, err := configsync.ReadStatus(tr.e); err == nil {
					t.Fatal("e's configuration record reads")
				}
				if scopes, err := configsync.ReadStatus(tr.d); err != nil || len(scopes) != 0 {
					t.Fatalf("d's configuration records: %v, %v", scopes, err)
				}
				t.Chdir(tr.base)
				out, err := run(t, "", append(c.args, "--state-dir", sp.dir(tr))...)
				if !c.ok(tr, out, err) {
					t.Fatalf("%q: %v\n%s", sp.dir(tr), err, out)
				}
				if raw, _ := os.ReadFile(filepath.Join(tr.e, "worker.json")); string(raw) != "{" {
					t.Fatalf("e's worker.json was written: %q", raw)
				}
			})
		}
	}

	// A directory that does not exist yet: enroll makes it where the
	// spelling says, as the rest of the command names it; another command
	// finds no enrollment there and makes nothing.
	t.Run("enroll, a directory that does not exist yet", func(t *testing.T) {
		tr := newSpelledTree(t)
		spelled := tr.d + sep + "alias" + sep + ".." + sep + "new"
		if _, err := run(t, "", "enroll", "--server", "127.0.0.1:1", "--state-dir", spelled); err == nil {
			t.Fatal("enrolled with no server")
		}
		if _, err := os.Stat(filepath.Join(tr.d, "new")); err != nil {
			t.Fatalf("d/new: %v", err)
		}
		if _, err := os.Stat(filepath.Join(tr.e, "new")); !os.IsNotExist(err) {
			t.Fatalf("e/new: %v", err)
		}
	})
	t.Run("status, a directory that does not exist", func(t *testing.T) {
		tr := newSpelledTree(t)
		spelled := tr.d + sep + "alias" + sep + ".." + sep + "none"
		if out, err := run(t, "", "status", "--state-dir", spelled); err == nil || !strings.Contains(err.Error(), "not enrolled") {
			t.Fatalf("%v\n%s", err, out)
		}
		for _, dir := range []string{tr.d, tr.e} {
			if _, err := os.Stat(filepath.Join(dir, "none")); !os.IsNotExist(err) {
				t.Fatalf("%s/none: %v", dir, err)
			}
		}
	})
}

// keyMissing is what a command that needs the private key does with d,
// whose enrollment has none.
func keyMissing(_ spelledTree, _ string, err error) bool {
	return err != nil && strings.Contains(err.Error(), "not in its store")
}

// noOwnScope is what a configuration command does with d, which has no
// configuration record.
func noOwnScope(_ spelledTree, _ string, err error) bool {
	return err != nil && strings.Contains(err.Error(), "has not followed its owner's own scope")
}

// B-L13 of the fourth review: the keys a replacement could not remove are
// said even when what was enrolled cannot be read back.
func TestKeysLeftAreSaidWhateverFollows(t *testing.T) {
	left := &worker.KeysLeftError{Storage: worker.StorageOS, KeyIDs: []string{strings.Repeat("ab", 16)}}
	var out bytes.Buffer
	err := enrolled(&out, filepath.Join(t.TempDir(), "none"), left)
	var got *worker.KeysLeftError
	if !errors.As(err, &got) || !errors.Is(err, worker.ErrNotEnrolled) {
		t.Fatalf("%v", err)
	}
}

// ReadStatus cleans the directory again. Inspect the bound flag itself
// to distinguish cleaning at the command boundary from that fallback.
func TestConfigStatusCleansTheFlag(t *testing.T) {
	tr := newSpelledTree(t)
	root := newRootCmd()
	dir := filepath.Join(tr.d, "alias") + string(filepath.Separator) + ".."
	root.SetArgs([]string{"config", "status", "--state-dir", dir})
	var out bytes.Buffer
	root.SetOut(&out)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	got, err := root.PersistentFlags().GetString("state-dir")
	if err != nil || got != tr.d || !strings.Contains(out.String(), noRecordYet) {
		t.Fatalf("config status: directory %q (%v), output %q", got, err, out.String())
	}
}
