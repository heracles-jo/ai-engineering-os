package configspec

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strconv"
	"strings"
)

// The text is version 2 (ADR-016): it names the kind of the scope. Version
// 1 did not, and whoever could change the kind of a scope in the database
// could have a Worker treat the shared scope as its owner's own. No text
// of version 1 is accepted.
const recordHeader = "aeos-config-revision-v2"

// Record is what the Control Plane signs when it accepts a revision: this
// commit is revision Seq of this scope. The content is bound by the commit
// and, in SHA-256, by the manifest hash. Ids are UUIDs as the API prints
// them. ParentID is empty for the first revision of a scope and for no
// other. Kind is the kind of the scope, "user" or "tenant": a Worker puts
// the two in different directories and publishes to one of them only.
type Record struct {
	TenantID      string
	ScopeID       string
	Kind          string
	RevisionID    string
	Seq           int64
	ParentID      string
	GitCommit     string
	ManifestHash  [32]byte
	PolicyVersion string
}

var (
	uuidText   = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	commitText = regexp.MustCompile(`^[0-9a-f]{40}$`)
	policyText = regexp.MustCompile(`^[A-Za-z0-9._-]{1,32}$`)
)

// Valid reports whether every field has the form the signed text gives
// it. Whoever builds a Record from what it was sent checks this first: a
// field with a line break in it would read as two.
func (r Record) Valid() bool {
	first := r.Seq == 1
	return uuidText.MatchString(r.TenantID) && uuidText.MatchString(r.ScopeID) &&
		(r.Kind == "user" || r.Kind == "tenant") &&
		uuidText.MatchString(r.RevisionID) && r.Seq >= 1 &&
		first == (r.ParentID == "") && (first || uuidText.MatchString(r.ParentID)) &&
		commitText.MatchString(r.GitCommit) && policyText.MatchString(r.PolicyVersion)
}

// Bytes is the text that is signed. Each field is on its own line and
// every line ends with a line feed.
func (r Record) Bytes() []byte {
	lines := []string{
		recordHeader,
		"tenant:" + r.TenantID,
		"scope:" + r.ScopeID,
		"kind:" + r.Kind,
		"revision:" + r.RevisionID,
		"seq:" + strconv.FormatInt(r.Seq, 10),
		"parent:" + r.ParentID,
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
