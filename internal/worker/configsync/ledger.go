package configsync

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

const (
	ledgerFile  = "state.json"
	journalFile = "journal.json"
	repoDir     = "repo.git"
	// lockFile, in the directory of all scopes, is what one process at
	// a time holds while it follows.
	lockFile = "lock"
	// keptDir holds, while an application lasts, the content of the
	// user's files a merge replaces, by SHA-256: what undoing puts back.
	keptDir = "kept"
	// outgoingDir is where a commit to publish is built. Nothing of it
	// stays.
	outgoingDir = "outgoing"
	// sentFile is the bundle of the proposal sent last (ledger.Proposed),
	// kept to be sent again as the same commit while its answer is not
	// known (publish).
	sentFile = "sent.bundle"
	// whereFile, in the directory of all scopes, names the directory
	// configuration is applied to, for the commands a person runs.
	whereFile = "where.json"
	// ledgerVersion is the form of the ledger. Version 1 was that of
	// ADR-015: it is read and brought forward. A Worker of that version
	// does not read this one, and so does not follow with a record it
	// would misread.
	ledgerVersion = 2
	// journalVersion is the form of the journal: 2 says what was done at
	// each path (Steps). One of version 1, which an older Worker wrote,
	// is undone from its staging directory alone.
	journalVersion = 2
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

	// What follows is of the owner's own scope only (ADR-016).

	// Dir is what the mark in the directory says when the directory is
	// the one this record is of (see markFile). Absence means something
	// only there: a file that is not in the directory this record
	// describes was not removed.
	Dir string `json:"dir,omitempty"`
	// Unplaced are the files of the revision that the Worker did not put
	// in the directory: something was in the way, or the directory is
	// another than the one the record was of. Where one is absent it is
	// written, and not taken for a file that was removed; where another
	// file is, the two conflict.
	Unplaced map[string]bool `json:"unplaced,omitempty"`

	// Surveyed says the directory was looked at for the files that were
	// in it before this record was kept. Held names them: they are not
	// the platform's and are not published until their owner adds them.
	Surveyed bool            `json:"surveyed,omitempty"`
	Held     map[string]bool `json:"held,omitempty"`
	// Conflicts are the files changed here and in the scope in ways that
	// do not merge, by path. They stay as they are and are not published.
	Conflicts map[string]conflict `json:"conflicts,omitempty"`
	// RefusedFiles are the files the Control Plane would not take, by
	// path, with the content it refused: they are left out while they
	// hold it.
	RefusedFiles map[string]refusedFile `json:"refusedFiles,omitempty"`
	// RefusedProposal is a set of changes the Control Plane refused
	// without naming a file of it.
	RefusedProposal *refusedProposal `json:"refusedProposal,omitempty"`
	// Proposed is the commit this Worker sent last, with the changes it
	// holds, while the answer is not known: when it is the head or under
	// it (accepted), what it changed is not somebody else's change,
	// whatever became of the files since. A refusal of it, or a revision
	// applied, drops it; an answer that the head moved does not (it may
	// have become the head on an earlier sending).
	Proposed *proposed `json:"proposed,omitempty"`
	// Unanswered are the commits this Worker sent before Proposed, on the
	// same revision, whose answer did not come either (the connection
	// broke, the time ran out): any of them may still be published, and
	// the Control Plane takes at most one, the first to come while the
	// head is that revision. Each is kept until it is known to be in the
	// line of the head (then what it sent is what came before), or until
	// it can no longer be published: a revision is applied (the head
	// moved, and the Control Plane takes no commit whose parent is not
	// the head), or the Control Plane answered it in a way only a
	// commit that cannot land is answered (publish). Making the directory
	// the record's again (rebind) does not drop it. A ledger without it
	// (written before P1-003J's second round) has none. With Proposed,
	// at most maxUnanswered in all: while any is not answered, the last
	// is sent again and nothing new is made (publish).
	Unanswered []proposed `json:"unanswered,omitempty"`
	// Pending and Unsynced are how many changes waited to be published
	// and how many files were not sent, at the last look. Why is the
	// rule each file not sent breaks, by path.
	Pending  int               `json:"pending,omitempty"`
	Unsynced int               `json:"unsynced,omitempty"`
	Why      map[string]string `json:"why,omitempty"`
}

// conflict is one file that was changed here and in the scope. Each of
// the three is the SHA-256 of a content, "" where there is no file.
type conflict struct {
	Base   string `json:"base"`
	Mine   string `json:"mine"`
	Theirs string `json:"theirs"`
}

// proposed is a commit the Worker sent to be published. Changes is by
// path the SHA-256 of the content sent, "" for a file it removes.
type proposed struct {
	Commit  string            `json:"commit"`
	Changes map[string]string `json:"changes"`
	// At is the time the commit says it was made (Unix seconds): the same
	// changes sent again on the same revision are the same commit (none
	// in a ledger written before P1-003J's second round).
	At int64 `json:"at,omitempty"`
}

// maxUnanswered is how many sent proposals whose answer did not come the
// ledger of a scope keeps, the last (Proposed) included.
const maxUnanswered = 8

// proposals are the proposals of l whose answer is not known, the last
// sent last.
func (l ledger) proposals() []proposed {
	out := slices.Clone(l.Unanswered)
	if l.Proposed != nil {
		out = append(out, *l.Proposed)
	}
	return out
}

// changes is p.Changes, none for no proposal.
func (p *proposed) changes() map[string]string {
	if p == nil {
		return nil
	}
	return p.Changes
}

type refusedFile struct {
	SHA256 string `json:"sha256"`
	Rule   string `json:"rule"`
}

// where is whereFile: the directory configuration is applied to.
type where struct {
	SyncDir string `json:"syncDir"`
}

type refusedProposal struct {
	// Statement is the SHA-256 of the changes and what they were made on.
	Statement string    `json:"statement"`
	Rule      string    `json:"rule"`
	At        time.Time `json:"at"`
}

// carry returns a ledger for another revision of the same scope with
// everything of l that is not about the revision it follows.
func (l ledger) carry() ledger {
	return ledger{
		Version: ledgerVersion, ScopeID: l.ScopeID, Kind: l.Kind,
		Dir: l.Dir, Surveyed: l.Surveyed, Held: l.Held, Conflicts: l.Conflicts, RefusedFiles: l.RefusedFiles,
		Proposed: l.Proposed, Unanswered: l.Unanswered,
	}
}

// rebind makes l the record of a directory it was not the record of: one
// that is marked id from now on. What l says of the revision stays. What
// it says of the directory does not: no file of the revision is known to
// be there, and which files were there before is found out anew.
func (l *ledger) rebind(id string) {
	l.Dir, l.Unplaced = id, nil
	if len(l.Files) > 0 {
		l.Unplaced = keys(l.Files)
	}
	// What was sent and not answered stays: it may still land, and when
	// it does, what it changed is no change of somebody else's (H6).
	l.Surveyed, l.Held, l.Conflicts, l.RefusedFiles, l.RefusedProposal = false, nil, nil, nil, nil
	l.Drift, l.Pending, l.Unsynced, l.Why = 0, 0, 0, nil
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
	FromCommit string `json:"fromCommit"`
	ToCommit   string `json:"toCommit"`
	// ToRevision is the id of the revision being applied ("" in a
	// journal an older Worker wrote): what a failure to undo it names.
	ToRevision string   `json:"toRevision,omitempty"`
	Changes    []change `json:"changes"`
	// Kind is "put" for files written where none was, from the revision
	// followed (nothing of it is undone), "" for an application.
	Kind string `json:"kind,omitempty"`
	// Stage is the identity of the staging directory the Worker made.
	Stage string `json:"stage,omitempty"`
	// Steps say, by path, what the Worker did there (ADR-037 A 6): what
	// it made, took out and put in place, each written before anybody
	// else could replace it.
	Steps map[string]*step `json:"steps,omitempty"`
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
	if (l.Version != ledgerVersion && l.Version != 1) || l.ScopeID != scopeID || l.Kind != kind {
		return ledger{}, errors.New("configsync: the record of this scope is of another scope or another version")
	}
	// A record of version 1 says nothing of what version 2 added, and
	// that reads here as "not yet": the directory is surveyed at the
	// next look, as it is for a new record.
	l.Version = ledgerVersion
	return l, nil
}

func (l ledger) save(dir string) error { return writeJSON(filepath.Join(dir, ledgerFile), l) }

func loadJournal(dir string) (*journal, error) {
	var j journal
	found, err := readJSON(filepath.Join(dir, journalFile), &j)
	if err != nil || !found {
		return nil, err
	}
	if j.Version != journalVersion && j.Version != 1 {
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
