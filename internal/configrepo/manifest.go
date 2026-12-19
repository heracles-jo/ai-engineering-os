package configrepo

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
)

// Manifest is the file at ManifestPath: what the commit holds, by SHA-256.
// The client writes it. The control plane checks it against the commit and
// refuses a commit it does not describe exactly.
type Manifest struct {
	SchemaVersion int             `json:"schemaVersion"`
	PolicyVersion string          `json:"policyVersion"`
	Entries       []ManifestEntry `json:"entries"`
}

// ManifestEntry describes one file. Type is "file" and Mode is "0644":
// nothing else can be in a revision under policy version 1.
type ManifestEntry struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Type   string `json:"type"`
	Mode   string `json:"mode"`
}

const (
	manifestSchema = 1
	entryTypeFile  = "file"
	entryModeFile  = "0644"
)

// parseManifest reads a manifest. Unknown fields are refused: a field this
// version does not know may carry a meaning it would ignore.
func parseManifest(raw []byte) (Manifest, bool) {
	var m Manifest
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, false
	}
	if _, err := dec.Token(); err != io.EOF {
		return Manifest{}, false
	}
	return m, true
}

// checkManifest adds what the manifest breaks against the files of the
// commit. files maps each path, the manifest's own excluded, to the
// SHA-256 of its content.
func checkManifest(v *violations, raw []byte, files map[string][32]byte) {
	m, ok := parseManifest(raw)
	if !ok || m.SchemaVersion != manifestSchema {
		v.add("manifest.invalid", ManifestPath, 0)
		return
	}
	if m.PolicyVersion != PolicyVersion {
		v.add("manifest.policy_version", ManifestPath, 0)
		return
	}
	seen := make(map[string]bool, len(m.Entries))
	for _, e := range m.Entries {
		sum, exists := files[e.Path]
		switch {
		case seen[e.Path]:
			v.add("manifest.entry_duplicate", e.Path, 0)
		case !exists:
			v.add("manifest.entry_unknown", e.Path, 0)
		case e.Type != entryTypeFile || e.Mode != entryModeFile:
			v.add("manifest.entry_type", e.Path, 0)
		case e.SHA256 != hex.EncodeToString(sum[:]):
			v.add("manifest.hash_mismatch", e.Path, 0)
		}
		seen[e.Path] = true
	}
	var missing []string
	for path := range files {
		if !seen[path] {
			missing = append(missing, path)
		}
	}
	for _, path := range dedupe(missing) {
		v.add("manifest.entry_missing", path, 0)
	}
}

// BuildManifest returns the manifest of files (path to content) as the
// bytes to commit at ManifestPath, and its hash. It is what a client does;
// the control plane only ever checks a manifest.
func BuildManifest(files map[string][]byte) (raw []byte, hash [32]byte) {
	m := Manifest{SchemaVersion: manifestSchema, PolicyVersion: PolicyVersion, Entries: []ManifestEntry{}}
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	for _, path := range dedupe(paths) {
		sum := sha256.Sum256(files[path])
		m.Entries = append(m.Entries, ManifestEntry{Path: path, SHA256: hex.EncodeToString(sum[:]), Type: entryTypeFile, Mode: entryModeFile})
	}
	raw, _ = json.MarshalIndent(m, "", "  ")
	raw = append(raw, '\n')
	return raw, sha256.Sum256(raw)
}
