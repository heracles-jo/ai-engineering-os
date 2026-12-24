package configsync

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// ScopeStatus is what the record of one scope says, for a person to read.
type ScopeStatus struct {
	ScopeID string
	// Name is the directory of the scope under the directory
	// configuration is applied to: "personal" or "shared".
	Name string
	// Seq is the applied revision, zero for none.
	Seq   int64
	Files int
	// Drift is how many files differed in the directory at the last
	// look.
	Drift int
	// RefusedReason names the rule the newest revision was refused for,
	// "" when it was not.
	RefusedReason string

	// Conflicts are what waits for a person's decision in the scope, by
	// path, as of the Worker's last look: the files changed here and in
	// the scope (the owner's own scope only), and every path whose state
	// the Worker could not establish (ADR-037 A 2), in either scope.
	Conflicts []Conflict
	// Uncertain names the paths of Conflicts that are of the second kind,
	// by path. Such a path is no conflict of two changes: whatever it
	// holds (what the scope has for it included), nothing is published
	// from it and nothing is put there until 'config resolve' names its
	// scope and a side. Name says which scope each is of.
	Uncertain []UncertainPath

	// Of the owner's own scope, as of the Worker's last look.

	// Pending is how many changes of this PC wait to be published.
	Pending int
	// Unsynced are the files that are not sent, by path, with the rule
	// each breaks; "held" is a file that was here before the Worker
	// kept a record and was not added.
	Unsynced map[string]string
	// ProposalRefused names the rule the changes as a whole were refused
	// for by the Control Plane, "" when they were not.
	ProposalRefused string
}

// Held is why a file that was in the directory before the Worker kept a
// record of it is not sent.
const Held = whyHeld

// ReadStatus reads the records under the Worker's state directory. It
// asks nothing of the Control Plane and looks at no file of the directory
// configuration is applied to.
func ReadStatus(stateDir string) ([]ScopeStatus, error) {
	// As the other commands have it.
	stateDir, err := absStateDir(stateDir)
	if errors.Is(err, errNoStateDir) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	root := filepath.Join(stateDir, ledgerDir)
	entries, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []ScopeStatus
	for _, e := range entries {
		if !e.IsDir() || !uuidText.MatchString(e.Name()) {
			continue
		}
		var l ledger
		found, err := readJSON(filepath.Join(root, e.Name(), ledgerFile), &l)
		if err != nil {
			return nil, err
		}
		if !found || l.ScopeID != e.Name() {
			continue
		}
		st := ScopeStatus{ScopeID: l.ScopeID, Name: kindDirs[l.Kind], Seq: l.Seq, Files: len(l.Files), Drift: l.Drift}
		if l.Refused != nil {
			st.RefusedReason = l.Refused.Reason
		}
		st.Conflicts, st.Uncertain = l.shown()
		if l.Kind == "user" {
			st.Pending, st.Unsynced = l.Pending, l.Why
			if l.RefusedProposal != nil {
				st.ProposalRefused = l.RefusedProposal.Rule
			}
		}
		out = append(out, st)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
