package configrepo

import (
	"sort"
	"strings"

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
	maxPathBytes   = configspec.MaxPathBytes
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
// becomes '?', and one longer than a path may be is cut. A path the rules
// allow is shown whole: a Worker finds its file by it.
func printable(path string) string {
	if len(path) > 400 {
		path = path[:400]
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

// hasDevicePath reports whether a line names a home directory of one
// machine. The rule is in configspec: a Worker checks it before it sends a
// file (ADR-016).
func hasDevicePath(line []byte) bool { return configspec.HasDevicePath(line) }

// checkContent adds what the content of one file breaks. name is how the
// file is reported.
func checkContent(v *violations, name string, content []byte) {
	for _, found := range configspec.CheckContent(content) {
		v.add(found.Rule, name, found.Line)
	}
}
