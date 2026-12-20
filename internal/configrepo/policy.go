package configrepo

import (
	"bytes"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// PolicyVersion names the rules below. A manifest states the version it
// was written for, and a revision records the version it was accepted
// under. Any change to what is accepted is a new version.
const PolicyVersion = configspec.PolicyVersion

// ManifestPath is where a commit carries its manifest.
const ManifestPath = configspec.ManifestPath

// MaxBundleBytes is the largest bundle an upload may be.
const MaxBundleBytes = 16 << 20

// Limits of one revision (ADR-014).
const (
	maxFileBytes   = configspec.MaxFileBytes
	maxFiles       = configspec.MaxFiles
	maxTotalBytes  = configspec.MaxTotalBytes
	maxBundleBytes = MaxBundleBytes
	maxSegment     = configspec.MaxSegment
	maxDepth       = configspec.MaxDepth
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

func pathChar(c byte) bool { return configspec.PathChar(c) }

// checkPath returns the rule a path breaks, or "". The rules are in
// configspec: a Worker applies the same ones (ADR-015).
func checkPath(path string) string { return configspec.CheckPath(path) }

// caseConflicts returns the paths that collide with an earlier one on a
// file system that ignores case. paths must be sorted.
func caseConflicts(paths []string) []string { return configspec.CaseConflicts(paths) }

// A path that only exists on one machine: a home directory by its full
// name. "~/" and "$HOME" mean the same on every machine and are accepted.
//
// Two forms. The Windows one is unmistakable. The other, /Users/<name>
// and /home/<name>, also occurs inside things that are no path of this
// machine: the path of a URL (https://host/home/news) and a path relative
// to somewhere (docs/home/intro.md). So it counts when it starts the path
// (after a space, a quote, "=", "@", "(" and the like), when the path it
// is in is absolute (/mnt/c/Users/x, /export/home/x) and when it follows
// an option letter (-I/Users/x). A name that is a placeholder (<name>,
// $USER) is no name.
var (
	homePath    = regexp.MustCompile("/(?:Users|home)/[^/\\s\"'`<>|*?:;,()\\[\\]{}$%\\\\]+")
	windowsHome = regexp.MustCompile("(?i)[a-z]:[\\\\/]+users[\\\\/]+[^\\\\/\\s\"'`<>|*?:;,()\\[\\]{}$%]+")
)

func hasDevicePath(line []byte) bool {
	if windowsHome.Match(line) {
		return true
	}
	for _, at := range homePath.FindAllIndex(line, -1) {
		// The path this is part of: back over what a path is made of.
		start := at[0]
		for start > 0 && isPathByte(line[start-1]) {
			start--
		}
		before := line[start:at[0]]
		switch {
		case len(before) == 0:
			return true
		case bytes.HasPrefix(before, []byte("//")) && start > 0 && line[start-1] == ':':
			// scheme://host/home/x. Only a file URL is a path here.
			if bytes.HasSuffix(line[:start], []byte("file:")) {
				return true
			}
		case before[0] == '/' || before[0] == '-':
			return true
		}
	}
	return false
}

func isPathByte(c byte) bool {
	return c == '/' || c == '.' || c == '_' || c == '-' || c == '~' || c == '+' ||
		(c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c >= 0x80
}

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
		if hasDevicePath(text) {
			v.add("content.device_path", name, line)
		}
	}
}
