package configsync

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
	"time"
)

const (
	ledgerFile  = "state.json"
	journalFile = "journal.json"
	repoDir     = "repo.git"
	// lockFile, in the directory of all scopes, is what one process at
	// a time holds while it follows.
	lockFile = "lock"
	// ledgerVersion is the form of the two files below.
	ledgerVersion = 1
)

// ledger is what the Worker knows of one scope between runs: the revision
// its directory follows, by the files the revision holds. It is the
// Worker's record of what the platform put in the directory; a file that
// is not in it is not the platform's.
type ledger struct {
	Version int    `json:"version"`
	ScopeID string `json:"scopeId"`
	Kind    string `json:"kind"`
	// The applied revision. Empty while nothing is applied.
	RevisionID string `json:"revisionId,omitempty"`
	Seq        int64  `json:"seq,omitempty"`
	GitCommit  string `json:"gitCommit,omitempty"`
	// Pack is the pack of the repository that holds the revision.
	Pack string `json:"pack,omitempty"`
	// Files maps each path of the revision to the SHA-256 of its content.
	Files map[string]string `json:"files,omitempty"`
	// Fetched is a revision the repository holds that is not applied yet,
	// and the pack it came in.
	Fetched *fetched `json:"fetched,omitempty"`
	// Refused is the head the Worker would not apply, so that it is not
	// fetched and judged again at every look.
	Refused *refused `json:"refused,omitempty"`
	// Drift is how many files of the revision differed in the directory
	// at the last look.
	Drift int `json:"drift"`
}

type fetched struct {
	GitCommit string `json:"gitCommit"`
	Pack      string `json:"pack"`
}

type refused struct {
	RevisionID string `json:"revisionId"`
	// Statement is the SHA-256 of everything the Control Plane said of
	// the head. A head that says anything else is judged anew.
	Statement string `json:"statement"`
	Reason    string `json:"reason"`
	// At is when it was refused. After refusalRetry it is judged again.
	At time.Time `json:"at"`
}

// change is one thing an application does to the directory. Before says
// what was there: the SHA-256 of the file, "" for none. After says what is
// to be there, "" for none.
type change struct {
	Path   string `json:"path"`
	Before string `json:"before"`
	After  string `json:"after"`
}

// journal is written before the directory is touched and removed when
// the ledger says the new revision is applied. One that is found at the
// start means the application before did not end: its changes are undone.
type journal struct {
	Version int `json:"version"`
	// FromCommit is the revision the changes start from, "" for none.
	FromCommit string   `json:"fromCommit"`
	ToCommit   string   `json:"toCommit"`
	Changes    []change `json:"changes"`
}

func readJSON(path string, into any) (bool, error) {
	raw, err := keyfile.Read(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return false, fmt.Errorf("configsync: %s is not what this Worker wrote: %w", filepath.Base(path), err)
	}
	return true, nil
}

func writeJSON(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return keyfile.Replace(path, append(raw, '\n'))
}

func loadLedger(dir, scopeID, kind string) (ledger, error) {
	var l ledger
	found, err := readJSON(filepath.Join(dir, ledgerFile), &l)
	if err != nil {
		return ledger{}, err
	}
	if !found {
		return ledger{Version: ledgerVersion, ScopeID: scopeID, Kind: kind}, nil
	}
	if l.Version != ledgerVersion || l.ScopeID != scopeID || l.Kind != kind {
		return ledger{}, errors.New("configsync: the record of this scope is of another scope or another version")
	}
	return l, nil
}

func (l ledger) save(dir string) error { return writeJSON(filepath.Join(dir, ledgerFile), l) }

func loadJournal(dir string) (*journal, error) {
	var j journal
	found, err := readJSON(filepath.Join(dir, journalFile), &j)
	if err != nil || !found {
		return nil, err
	}
	if j.Version != ledgerVersion {
		return nil, errors.New("configsync: the journal is of another version")
	}
	return &j, nil
}

func (j journal) save(dir string) error { return writeJSON(filepath.Join(dir, journalFile), j) }

func removeJournal(dir string) error {
	err := os.Remove(filepath.Join(dir, journalFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
