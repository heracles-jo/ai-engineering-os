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
}

// ReadStatus reads the records under the Worker's state directory. It
// asks nothing of the Control Plane and looks at no file of the directory
// configuration is applied to.
func ReadStatus(stateDir string) ([]ScopeStatus, error) {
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
		out = append(out, st)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
