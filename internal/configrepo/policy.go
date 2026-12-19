package configrepo

import (
	"bytes"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// PolicyVersion names the rules below. A manifest states the version it
// was written for, and a revision records the version it was accepted
// under. Any change to what is accepted is a new version.
const PolicyVersion = "1"

// ManifestPath is where a commit carries its manifest.
const ManifestPath = ".aeos/manifest.json"

// MaxBundleBytes is the largest bundle an upload may be.
const MaxBundleBytes = 16 << 20

// Limits of one revision (ADR-014).
const (
	maxFileBytes   = 1 << 20
	maxFiles       = 2000
	maxTotalBytes  = 16 << 20
	maxBundleBytes = MaxBundleBytes
	maxPathBytes   = 400
	maxSegment     = 100
	maxDepth       = 16
	maxCommitBytes = 8 << 10
	// MaxViolations is how many violations a rejection reports.
	MaxViolations = 50
)

// Violation is one rule a revision broke. It names the rule and where, and
// never repeats the content that broke it.
type Violation struct {
	Rule string `json:"rule"`
	Path string `json:"path,omitempty"`
	Line int    `json:"line,omitempty"`
}

// RejectedError is a revision that the rules refuse.
type RejectedError struct {
	Violations []Violation
}

func (e *RejectedError) Error() string {
	rules := make([]string, 0, len(e.Violations))
	for _, v := range e.Violations {
		rules = append(rules, v.Rule)
	}
	return "configrepo: the revision breaks the rules: " + strings.Join(dedupe(rules), ", ")
}

// Rules lists the rules that were broken, each once, sorted.
func (e *RejectedError) Rules() []string {
	rules := make([]string, 0, len(e.Violations))
	for _, v := range e.Violations {
		rules = append(rules, v.Rule)
	}
	return dedupe(rules)
}

func dedupe(in []string) []string {
	sort.Strings(in)
	out := in[:0]
	for i, s := range in {
		if i == 0 || s != in[i-1] {
			out = append(out, s)
		}
	}
	return out
}

func rejected(rule string) *RejectedError {
	return &RejectedError{Violations: []Violation{{Rule: rule}}}
}

// violations collects what a revision breaks, up to MaxViolations.
type violations struct {
	list []Violation
}

func (v *violations) add(rule, path string, line int) {
	if len(v.list) < MaxViolations {
		v.list = append(v.list, Violation{Rule: rule, Path: printable(path), Line: line})
	}
}

func (v *violations) err() error {
	if len(v.list) == 0 {
		return nil
	}
	return &RejectedError{Violations: v.list}
}

// printable makes a path safe to show: what is not a path character
// becomes '?', and a long one is cut.
func printable(path string) string {
	if len(path) > 200 {
		path = path[:200]
	}
	out := []byte(path)
	for i, c := range out {
		if !pathChar(c) && c != '/' {
			out[i] = '?'
		}
	}
	return string(out)
}

func pathChar(c byte) bool {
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

// checkPath returns the rule a path breaks, or "".
func checkPath(path string) string {
	if path == "" || len(path) > maxPathBytes {
		return "path.length"
	}
	segments := strings.Split(path, "/")
	if len(segments) > maxDepth {
		return "path.depth"
	}
	for i, seg := range segments {
		last := i == len(segments)-1
		if seg == "" {
			return "path.charset"
		}
		if len(seg) > maxSegment {
			return "path.length"
		}
		for j := 0; j < len(seg); j++ {
			if !pathChar(seg[j]) {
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

// caseConflicts returns the paths that collide with an earlier one on a
// file system that ignores case: two files, two directories, or a file and
// a directory whose names differ in case only. paths must be sorted.
func caseConflicts(paths []string) []string {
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
	return dedupe(out)
}

// A path that only exists on one machine: a home directory by its full
// name. "~/" and "$HOME" mean the same on every machine and are accepted.
var devicePath = regexp.MustCompile(`(?:^|[\s"'=:,(\[{<>|/])/(?:Users|home)/[A-Za-z0-9._-]+(?:/|["'\s]|$)|[A-Za-z]:\\+Users\\+[^\\\s"']+`)

// checkContent adds what the content of one file breaks. name is how the
// file is reported.
func checkContent(v *violations, name string, content []byte) {
	if !utf8.Valid(content) || bytes.IndexByte(content, 0) >= 0 {
		v.add("content.not_text", name, 0)
		return
	}
	line := 0
	for len(content) > 0 {
		line++
		var text []byte
		if i := bytes.IndexByte(content, '\n'); i >= 0 {
			text, content = content[:i], content[i+1:]
		} else {
			text, content = content, nil
		}
		if devicePath.Match(text) {
			v.add("content.device_path", name, line)
		}
	}
}
