package configrepo

import (
	"encoding/hex"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// Manifest is the file at ManifestPath: what the commit holds, by SHA-256.
// The client writes it. The control plane checks it against the commit and
// refuses a commit it does not describe exactly. Its form is in configspec.
type Manifest = configspec.Manifest

// ManifestEntry describes one file.
type ManifestEntry = configspec.ManifestEntry

const (
	manifestSchema = configspec.ManifestSchema
	entryTypeFile  = configspec.EntryTypeFile
	entryModeFile  = configspec.EntryModeFile
)

func parseManifest(raw []byte) (Manifest, bool) { return configspec.ParseManifest(raw) }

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
	return configspec.BuildManifest(files)
}
