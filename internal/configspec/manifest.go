package configspec

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"slices"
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

// What a manifest of this version says of itself and of every file.
const (
	ManifestSchema = 1
	EntryTypeFile  = "file"
	EntryModeFile  = "0644"
)

// ParseManifest reads a manifest. Unknown fields are refused: a field this
// version does not know may carry a meaning it would ignore.
//
// The manifest is signed by its hash, so it must read the same to every
// program that reads it. A name given twice (which one counts?), a name
// in other letter case (is it the field?) and entries that are null are
// refused for that reason, though Go would read them.
func ParseManifest(raw []byte) (Manifest, bool) {
	var m Manifest
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, false
	}
	if _, err := dec.Token(); err != io.EOF {
		return Manifest{}, false
	}
	if m.Entries == nil || !exactNames(json.NewDecoder(bytes.NewReader(raw)), 0) {
		return Manifest{}, false
	}
	return m, true
}

// The names a manifest may use, by how deep the object is: the manifest
// itself, then an entry.
var manifestNames = [][]string{
	{"schemaVersion", "policyVersion", "entries"},
	{"path", "sha256", "type", "mode"},
}

// exactNames reads one JSON value and reports whether every object in it
// uses only the names of its depth, spelled exactly, each at most once.
func exactNames(dec *json.Decoder, depth int) bool {
	tok, err := dec.Token()
	if err != nil {
		return false
	}
	delim, _ := tok.(json.Delim)
	switch delim {
	case '{':
		if depth >= len(manifestNames) {
			return false
		}
		seen := map[string]bool{}
		for dec.More() {
			name, err := dec.Token()
			key, isName := name.(string)
			if err != nil || !isName || seen[key] || !slices.Contains(manifestNames[depth], key) {
				return false
			}
			seen[key] = true
			if !exactNames(dec, depth+1) {
				return false
			}
		}
	case '[':
		for dec.More() {
			if !exactNames(dec, depth) {
				return false
			}
		}
	default:
		return true // a string, a number, true, false or null
	}
	_, err = dec.Token() // the closing bracket
	return err == nil
}

// BuildManifest returns the manifest of files (path to content) as the
// bytes to commit at ManifestPath, and its hash. It is what a client does;
// the control plane only ever checks a manifest.
func BuildManifest(files map[string][]byte) (raw []byte, hash [32]byte) {
	sums := make(map[string]string, len(files))
	for path, content := range files {
		sum := sha256.Sum256(content)
		sums[path] = hex.EncodeToString(sum[:])
	}
	return BuildManifestOfSums(sums)
}

// BuildManifestOfSums is BuildManifest for files that are known by the
// SHA-256 of their content, in hex.
func BuildManifestOfSums(sums map[string]string) (raw []byte, hash [32]byte) {
	m := Manifest{SchemaVersion: ManifestSchema, PolicyVersion: PolicyVersion, Entries: []ManifestEntry{}}
	paths := make([]string, 0, len(sums))
	for path := range sums {
		paths = append(paths, path)
	}
	for _, path := range sortedUnique(paths) {
		m.Entries = append(m.Entries, ManifestEntry{Path: path, SHA256: sums[path], Type: EntryTypeFile, Mode: EntryModeFile})
	}
	raw, _ = json.MarshalIndent(m, "", "  ")
	raw = append(raw, '\n')
	return raw, sha256.Sum256(raw)
}
