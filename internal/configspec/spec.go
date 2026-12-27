// Package configspec is what the Control Plane and a Worker must agree on
// about a configuration revision: the paths it may hold, its manifest, the
// text the Control Plane signs, and what a Git pack may ask of whoever
// reads it (ADR-014, ADR-015). It depends on nothing but the standard
// library, so a Worker carries no part of the server with it.
package configspec

import (
	"sort"
	"strings"
)

// PolicyVersion names the rules. A manifest states the version it was
// written for, and a revision records the version it was accepted under.
// Any change to what is accepted is a new version.
const PolicyVersion = "1"

// ManifestPath is where a commit carries its manifest.
const ManifestPath = ".aeos/manifest.json"

// Limits of one revision (ADR-014).
const (
	MaxFileBytes  = 1 << 20
	MaxFiles      = 2000
	MaxTotalBytes = 16 << 20
	// MaxSegment is the longest name and MaxDepth the most names a path
	// may have, MaxPathBytes the longest path.
	MaxSegment   = 100
	MaxDepth     = 16
	MaxPathBytes = 400
)

// PathChar reports whether c may be in a name of a path.
func PathChar(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '.' || c == '_' || c == '-'
}

var (
	// Names Windows keeps for devices, with or without an extension.
	reservedNames = map[string]bool{
		"CON": true, "PRN": true, "AUX": true, "NUL": true,
		"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true, "COM6": true, "COM7": true, "COM8": true, "COM9": true,
		"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true, "LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
	}
	// Files that hold a credential by name. auth.json is the Codex CLI's
	// plain-text token file (docs/CLI_CAPABILITY_MATRIX.md).
	secretNames      = map[string]bool{"auth.json": true, "credentials.json": true, "oauth_creds.json": true}
	secretPrefixes   = []string{"id_rsa", "id_ed25519", "id_ecdsa", "id_dsa"}
	secretExtensions = []string{".pem", ".key", ".p12", ".pfx", ".jks", ".keystore"}
	// Where the AI tools keep what was said in a session.
	sessionDirs  = map[string]bool{"sessions": true, "transcripts": true}
	sessionFiles = map[string]bool{"history.jsonl": true}
)

// CheckPath returns the rule a path breaks, or "".
func CheckPath(path string) string {
	if path == "" || len(path) > MaxPathBytes {
		return "path.length"
	}
	segments := strings.Split(path, "/")
	if len(segments) > MaxDepth {
		return "path.depth"
	}
	for i, seg := range segments {
		last := i == len(segments)-1
		if seg == "" {
			return "path.charset"
		}
		if len(seg) > MaxSegment {
			return "path.length"
		}
		for j := 0; j < len(seg); j++ {
			if !PathChar(seg[j]) {
				return "path.charset"
			}
		}
		if seg[0] == '.' {
			// The one hidden name is the platform's own directory, and
			// the manifest is the one thing in it.
			if path != ManifestPath {
				return "path.hidden"
			}
			continue
		}
		if seg[len(seg)-1] == '.' {
			return "path.reserved"
		}
		stem, _, _ := strings.Cut(seg, ".")
		if reservedNames[strings.ToUpper(stem)] {
			return "path.reserved"
		}
		lower := strings.ToLower(seg)
		if !last {
			if sessionDirs[lower] {
				return "path.session"
			}
			continue
		}
		if sessionFiles[lower] {
			return "path.session"
		}
		if secretNames[lower] {
			return "path.secret_name"
		}
		for _, p := range secretPrefixes {
			if strings.HasPrefix(lower, p) {
				return "path.secret_name"
			}
		}
		for _, ext := range secretExtensions {
			if strings.HasSuffix(lower, ext) {
				return "path.secret_name"
			}
		}
	}
	return ""
}

// CaseConflicts returns the paths that collide with an earlier one on a
// file system that ignores case: two files, two directories, or a file and
// a directory whose names differ in case only. paths must be sorted.
func CaseConflicts(paths []string) []string {
	spelling := map[string]string{} // lower-case name -> the spelling first seen
	isDir := map[string]bool{}
	var out []string
	note := func(name string, dir bool, path string) {
		lower := strings.ToLower(name)
		seen, ok := spelling[lower]
		switch {
		case !ok:
			spelling[lower], isDir[lower] = name, dir
		case seen != name || isDir[lower] != dir:
			out = append(out, path)
		}
	}
	for _, path := range paths {
		for i := 0; i < len(path); i++ {
			if path[i] == '/' {
				note(path[:i], true, path)
			}
		}
		note(path, false, path)
	}
	return sortedUnique(out)
}

// sortedUnique sorts in and drops what is repeated.
func sortedUnique(in []string) []string {
	sort.Strings(in)
	out := in[:0]
	for i, s := range in {
		if i == 0 || s != in[i-1] {
			out = append(out, s)
		}
	}
	return out
}
