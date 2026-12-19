package configrepo

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

const (
	keysDir        = "keys"
	signingKeyFile = "signing.pem"
	publicKeyExt   = ".pub"
	recordHeader   = "aeos-config-revision-v1"
)

// ErrNoKey means the directory has no signing key yet.
var ErrNoKey = errors.New("configrepo: there is no signing key; run 'controlplane config init'")

// Record is what the control plane signs when it accepts a revision: this
// commit is revision Seq of this scope. The content is bound by the commit
// and, in SHA-256, by the manifest hash.
type Record struct {
	TenantID      tenant.ID
	ScopeID       tenant.ID
	RevisionID    tenant.ID
	Seq           int64
	ParentID      tenant.ID // zero for the first revision
	GitCommit     string
	ManifestHash  [32]byte
	PolicyVersion string
}

// Bytes is the text that is signed. Each field is on its own line and
// every line ends with a line feed.
func (r Record) Bytes() []byte {
	lines := []string{
		recordHeader,
		"tenant:" + tenant.FormatID(r.TenantID),
		"scope:" + tenant.FormatID(r.ScopeID),
		"revision:" + tenant.FormatID(r.RevisionID),
		"seq:" + strconv.FormatInt(r.Seq, 10),
		"parent:" + tenant.FormatID(r.ParentID),
		"commit:" + r.GitCommit,
		"manifest-sha256:" + hex.EncodeToString(r.ManifestHash[:]),
		"policy:" + r.PolicyVersion,
	}
	return []byte(strings.Join(lines, "\n") + "\n")
}

// Verify reports whether sig is the signature of r by the key pub.
func Verify(pub ed25519.PublicKey, r Record, sig []byte) bool {
	return len(pub) == ed25519.PublicKeySize && ed25519.Verify(pub, r.Bytes(), sig)
}

// KeyID names a public key: "sha256:" and the hash of its 32 bytes.
func KeyID(pub ed25519.PublicKey) string {
	sum := sha256.Sum256(pub)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// Signer holds the key that signs revisions and the public keys of every
// key that ever did.
type Signer struct {
	key    ed25519.PrivateKey
	id     string
	public map[string]ed25519.PublicKey
}

// KeyID is the id of the key that signs now.
func (s *Signer) KeyID() string { return s.id }

// PublicKey is the public half of the key that signs now.
func (s *Signer) PublicKey() ed25519.PublicKey { return s.key.Public().(ed25519.PublicKey) }

// PublicKeys returns every known public key by id: the current one and
// those of keys that were rotated out.
func (s *Signer) PublicKeys() map[string]ed25519.PublicKey {
	out := make(map[string]ed25519.PublicKey, len(s.public))
	for id, pub := range s.public {
		out[id] = pub
	}
	return out
}

// Sign signs r with the current key.
func (s *Signer) Sign(r Record) []byte { return ed25519.Sign(s.key, r.Bytes()) }

// InitKeys creates the key directory under root and the first signing
// key. It refuses when there is a key already.
func InitKeys(root string) (*Signer, error) {
	return makeKey(root, false)
}

// RotateKey makes a new signing key. The old private key is gone with it;
// its public key stays, so that what it signed can still be verified.
func RotateKey(root string) (*Signer, error) {
	old, err := LoadSigner(root)
	if err != nil {
		return nil, err
	}
	// The old public key is on disk before the old private key goes:
	// without it nobody could verify what the old key signed.
	if err := writePublicKey(filepath.Join(root, keysDir), old.PublicKey()); err != nil {
		return nil, err
	}
	return makeKey(root, true)
}

func makeKey(root string, replace bool) (*Signer, error) {
	dir := filepath.Join(root, keysDir)
	if err := keyfile.MakeDir(dir); err != nil {
		return nil, err
	}
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("configrepo: make a signing key: %w", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("configrepo: encode the signing key: %w", err)
	}
	encoded := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	path := filepath.Join(dir, signingKeyFile)
	if replace {
		err = keyfile.Replace(path, encoded)
	} else if err = keyfile.Create(path, encoded); errors.Is(err, keyfile.ErrExists) {
		return nil, errors.New("configrepo: there is a signing key already; 'controlplane config rotate-key' replaces it")
	}
	if err != nil {
		return nil, err
	}
	// The public key of the key in use can always be had from the private
	// key (LoadSigner does that); the file is for people and for the day
	// the key is replaced. Nothing is written for a key that was refused.
	if err := writePublicKey(dir, pub); err != nil {
		return nil, err
	}
	return LoadSigner(root)
}

func writePublicKey(dir string, pub ed25519.PublicKey) error {
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return fmt.Errorf("configrepo: encode the public key: %w", err)
	}
	name := strings.TrimPrefix(KeyID(pub), "sha256:") + publicKeyExt
	encoded := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	if err := os.WriteFile(filepath.Join(dir, name), encoded, 0o644); err != nil {
		return fmt.Errorf("configrepo: write the public key: %w", err)
	}
	return nil
}

// LoadSigner reads the signing key under root. The key file must be
// readable by its owner only, in a directory only the owner can write to.
func LoadSigner(root string) (*Signer, error) {
	dir := filepath.Join(root, keysDir)
	raw, err := keyfile.Read(filepath.Join(dir, signingKeyFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoKey
	}
	if err != nil {
		if _, statErr := os.Stat(dir); errors.Is(statErr, os.ErrNotExist) {
			return nil, ErrNoKey
		}
		return nil, err
	}
	block, rest := pem.Decode(raw)
	if block == nil || block.Type != "PRIVATE KEY" || len(strings.TrimSpace(string(rest))) != 0 {
		return nil, errors.New("configrepo: the signing key file is not one PEM private key")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, errors.New("configrepo: the signing key file cannot be parsed")
	}
	key, ok := parsed.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("configrepo: the signing key is not an Ed25519 key")
	}
	s := &Signer{key: key, public: map[string]ed25519.PublicKey{}}
	s.id = KeyID(s.PublicKey())
	s.public[s.id] = s.PublicKey()

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("configrepo: read the key directory: %w", err)
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), publicKeyExt) {
			continue
		}
		pub, err := readPublicKey(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		// A file that does not hold the key it is named after is not
		// trusted to verify anything.
		if strings.TrimPrefix(KeyID(pub), "sha256:")+publicKeyExt != e.Name() {
			return nil, fmt.Errorf("configrepo: the public key file %s does not hold the key it is named after", e.Name())
		}
		s.public[KeyID(pub)] = pub
	}
	return s, nil
}

func readPublicKey(path string) (ed25519.PublicKey, error) {
	name := filepath.Base(path)
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("configrepo: read the public key %s: %w", name, err)
	}
	block, _ := pem.Decode(raw)
	if block == nil || block.Type != "PUBLIC KEY" {
		return nil, fmt.Errorf("configrepo: the public key file %s is not a PEM public key", name)
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("configrepo: the public key file %s cannot be parsed", name)
	}
	pub, ok := parsed.(ed25519.PublicKey)
	if !ok {
		return nil, fmt.Errorf("configrepo: the public key file %s is not an Ed25519 key", name)
	}
	return pub, nil
}
