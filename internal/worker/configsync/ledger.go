package configsync

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

const (
	ledgerFile  = "state.json"
	journalFile = "journal.json"
	// logFile is the journal's record of what the Worker did at each
	// path, one line at a time (journalLog).
	logFile = "journal.log"
	repoDir = "repo.git"
	// lockFile, in the directory of all scopes, is what one process at
	// a time holds while it follows.
	lockFile = "lock"
	// keptDir holds, while an application lasts, the content of the
	// user's files a merge replaces, by SHA-256: what undoing puts back.
	keptDir = "kept"
	// outgoingDir is where a commit to publish is built. Nothing of it
	// stays.
	outgoingDir = "outgoing"
	// whereFile, in the directory of all scopes, names the directory
	// configuration is applied to, for the commands a person runs.
	whereFile = "where.json"
	// ledgerVersion is the form of the ledger this Worker writes. Versions
	// 1 (ADR-015) and 2 (ADR-016) are read and brought forward (readLedger,
	// ledger.forward). A Worker of either of them reads no other version
	// than its own and the one before, so it does nothing in a scope whose
	// record is of this one: it does not rewrite the record without what it
	// does not know of it (the paths that wait for the user, the proposals
	// not answered: Codex R5-H9).
	//
	// Raising the version changes a stored format (ADR-018 decision 5):
	// the owner approved it (decision 29 of 2026-12-26, item 5; ADR-037).
	ledgerVersion = 3
	// journalVersion is the form of the journal: 5 is a head written once
	// (journalFile), with the mark of this journal (Gen), and what was
	// done at each path appended to it (logFile), every record with that
	// mark, and in both the times of making (journal.RootBorn,
	// step.WaysBorn, object.Born, dirEvent.Born). One of version 1, which
	// main's build wrote before this work was merged, says only what was
	// planned: it is taken over only where the application it tells of
	// ended (errOlderBuild).
	// Versions 2 to 4 were written only by Workers built from this work
	// before it was merged, and are refused (loadJournal):
	// docs/runbooks/RECOVERY.md says what to do then. Version 4 is the one
	// the owner approved (decision 29 of 2026-12-26, item 5). It has not
	// the times of making, and a build that reads it would read this
	// journal without them and act on it by identity and content alone,
	// so the form that has them has a number of its own (Codex R11-H2).
	// That number is proposed with them, and waits for the owner.
	journalVersion = 5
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
	// Uncertain are the paths whose state the Worker could not establish
	// (ADR-037 A 2): after it put something there, the path did not hold
	// it (owner decision 28), or after a stop it could not tell what was
	// done there. Of either kind of scope. What such a path holds stays:
	// nothing is published from it, and nothing is put there or taken
	// from it, until the user resolves it (resolve). Unlike a conflict, no
	// look ends one by what the file holds, and neither does a restart: but for
	// one a look made itself, whose Base and Theirs are the content the revision
	// had then, once the path holds what it has now, or neither has a file (nothingToAsk).
	Uncertain map[string]conflict `json:"uncertain,omitempty"`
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
	// (written before P1-003J's second round) has none. One that can land no
	// more is let go when another is made (mayLand).
	Unanswered []proposed `json:"unanswered,omitempty"`
	// Pending and Unsynced are how many changes waited to be published
	// and how many files were not sent, at the last look. Why is the
	// rule each file not sent breaks, by path.
	Pending  int               `json:"pending,omitempty"`
	Unsynced int               `json:"unsynced,omitempty"`
	Why      map[string]reason `json:"why,omitempty"`
}

// conflict is one file that was changed here and in the scope. Each of
// the three is the SHA-256 of a content, "" where there is no file.
type conflict struct {
	Base   string `json:"base"`
	Mine   string `json:"mine"`
	Theirs string `json:"theirs"`
	// In, of a path that waits for the user (ledger.Uncertain), is the
	// directory Mine was found in: tree.self of the tree it was read
	// through, written in the same save as Mine (markUncertain, sees).
	// resolve acts only in that directory (foundHere). "" where the
	// system gives no identity, and in a mark written before. Part of
	// version 3 of this record as the owner approved it (decision 29,
	// item 5).
	In string `json:"in,omitempty"`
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
		Dir: l.Dir, Surveyed: l.Surveyed, Held: l.Held, Conflicts: l.Conflicts, Uncertain: l.Uncertain, RefusedFiles: l.RefusedFiles,
		Proposed: l.Proposed, Unanswered: l.Unanswered,
		Why: maps.Clone(l.Why), Drift: l.Drift, // what the last look found is said until the next one
	}
}

// rebind makes l the record of a directory it was not the record of: one
// that is marked id from now on. What l says of the revision stays. What
// it says of the directory does not: no file of the revision is known to
// be there, and which files were there before is found out anew.
//
// Not while an application that did not end has its journal in dir (the
// record's directory, state): what the record says of the directory is
// what that journal is recovered against, so it waits (errUnfinished)
// until the journal is taken up in its own directory (ADR-037 J5,
// invariant 1; TestR7DirChangesOnlyInRebind).
func (l *ledger) rebind(dir, id string) error {
	if _, err := os.Lstat(filepath.Join(dir, journalFile)); err == nil {
		return errUnfinished
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	l.Dir, l.Unplaced = id, nil
	if len(l.Files) > 0 {
		l.Unplaced = keys(l.Files)
	}
	// What was sent and not answered stays: it may still land, and when
	// it does, what it changed is no change of somebody else's (H6). So
	// does what is uncertain: only the user ends it.
	l.Surveyed, l.Held, l.Conflicts, l.RefusedFiles, l.RefusedProposal = false, nil, nil, nil, nil
	l.Drift, l.Pending, l.Unsynced, l.Why = 0, 0, 0, nil
	return nil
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

// own says that the change makes the file at the path one of its own, with what it
// holds: it was one that has another name too (desk.release).
func (c change) own() bool { return c.Before == c.After && c.After != absent }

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
	// Gen is the mark of this journal, made anew for each: a record of
	// the log is this journal's only if it carries it (ADR-037 A 10).
	Gen string `json:"gen,omitempty"`
	// Root is the identity of the scope's directory the journal is of
	// (tree.self): a recovery takes the journal up only in that
	// directory. "" where the system gives none.
	Root string `json:"root,omitempty"`
	// RootBorn is when that directory was made, as its file system says
	// (bornText), "" where it says none, or where the build that wrote the
	// journal did not store it. With step.WaysBorn, object.Born and
	// dirEvent.Born it is a stored field that is proposed and waits for
	// the owner (ADR-037).
	RootBorn string `json:"rootBorn,omitempty"`
	// Dir is the mark of the owner's own directory the journal is of
	// (tree.mark), "" for the shared one: what binds the journal where
	// the system gives no identity (owns). Part of the journal version 4
	// the owner approved (decision 29 of 2026-12-26, item 5).
	Dir string `json:"dir,omitempty"`
	// Stage is the identity of the staging directory the Worker made,
	// and Steps say, by path, what the Worker did there (ADR-037 A 6):
	// both are read from the log (logFile), not from the head.
	Stage string           `json:"-"`
	Steps map[string]*step `json:"-"`
	// as, where it is not nil, is how the identities of the log are read
	// and written while the scope's directory has another device number
	// than when the journal was begun (renumber).
	as func(id string) string
	// Kept are the names in the kept directory the ending of this
	// journal keeps something as, each recorded before it is used
	// (tree.keeping): what is flushed before the journal goes, also by
	// the recovery after a stop (Codex R5-M1). Read from the log.
	Kept []string `json:"-"`
	// Dirs are the directories the Worker made or removed in this
	// application, in order (ownDirs). Read from the log.
	Dirs []dirEvent `json:"-"`
	// logLen is how much of the log is whole records of this journal:
	// what follows is cut before anything is added (openLog).
	logLen int64
}

// record is one line of the journal's log: the staging directory the
// Worker made (Stage), what is now known of one path (Path, Step), or a
// name in the kept directory something is about to be kept as (Kept),
// whole, with the mark of the journal it is of (G). The last line of a
// path is what is known of it.
type record struct {
	G     string `json:"g,omitempty"`
	Stage string `json:"stage,omitempty"`
	Path  string `json:"path,omitempty"`
	Step  *step  `json:"step,omitempty"`
	Kept  string `json:"kept,omitempty"`
	// Way is a directory the Worker made or removed (ownDirs).
	Way *dirEvent `json:"way,omitempty"`
}

// newGen makes the mark of a journal.
func newGen() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// journalLog is where the placement writes its records: add writes one
// (the system may still hold it), sync makes every one written so far
// durable.
type journalLog interface {
	add(r record) error
	sync() error
}

// fileLog is the journal's log in the directory of a scope's records.
type fileLog struct {
	f *os.File
	// dir is the directory of the scope's records (logSyncFaults).
	dir string
	// gen is the mark of the journal: every record added carries it.
	gen string
	// nosync leaves out the flush to the disk (the tests that stop no
	// machine: tree.unsynced).
	nosync bool
	// as, where it is not nil, is the numbering of the journal's head for
	// the identities added (journal.renumbered).
	as func(id string) string
}

// createLog starts the log of the journal whose mark is gen, empty, and
// makes that durable: before its head is written (started), so that a head
// without a log is damage (loadJournal), and is not read as one of which
// nothing was done. A log left by a journal before (its head went first) is
// emptied here, and whatever of it a stop leaves is not this journal's by its
// mark (replay).
func createLog(dir, gen string) (*fileLog, error) {
	f, err := os.OpenFile(filepath.Join(dir, logFile), os.O_WRONLY|os.O_CREATE|os.O_TRUNC|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	l := &fileLog{f: f, dir: dir, gen: gen, nosync: !synced(dir)}
	if err = l.sync(); err == nil {
		err = syncDir(dir)
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return l, nil
}

// openLog takes up the log of the journal in dir after a stop, to add to
// it. What follows its last whole record (a line a stop cut short, or the
// log of another journal) is cut first, durably: nothing added is hidden
// behind it. A log that is damaged before its end is not added to.
func openLog(dir string) (*fileLog, error) {
	j, err := loadJournal(dir)
	if err != nil {
		return nil, err
	}
	gen, keep := "", int64(0)
	if j != nil {
		gen, keep = j.Gen, j.logLen
	}
	f, err := os.OpenFile(filepath.Join(dir, logFile), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	l := &fileLog{f: f, dir: dir, gen: gen, nosync: !synced(dir)}
	info, err := f.Stat()
	if err == nil && info.Size() != keep {
		err = f.Truncate(keep)
	}
	if err == nil {
		err = l.sync()
	}
	if err == nil {
		err = syncDir(dir)
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return l, nil
}

func (l *fileLog) add(r record) error {
	r.G = l.gen
	if l.as != nil {
		r = r.renumbered(l.as)
	}
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	_, err = l.f.Write(append(raw, '\n'))
	return err
}

func (l *fileLog) sync() error {
	if fault, ok := logSyncFaults.Load(l.dir); ok {
		if err := fault.(func() error)(); err != nil {
			return err
		}
	}
	if l.nosync {
		return nil
	}
	return l.f.Sync()
}

// logSyncFaults, in tests, holds for a directory of records what flushing
// the journal's log there returns (a func() error), before it is flushed.
// In the Worker it is empty.
var logSyncFaults sync.Map

func (l *fileLog) close() {
	if l != nil {
		l.f.Close()
	}
}

// unsyncedDirs are directories, of records, of a scope and of the repository,
// where what is written is not flushed to the disk: the tests that stop no
// machine register theirs. Every step before and after a flush is made as
// ever. In the Worker it is empty: every flush is made.
var unsyncedDirs sync.Map

// synced says whether the writes of records in dir are flushed.
func synced(dir string) bool {
	_, no := unsyncedDirs.Load(dir)
	return !no
}

// syncFaults, in tests, holds for a directory of records what flushing its
// names returns (a func() error): an error that comes after the write it
// follows took effect. In the Worker it is empty.
var syncFaults sync.Map

func syncDir(dir string) error {
	if !synced(dir) {
		return nil
	}
	if fault, ok := syncFaults.Load(dir); ok {
		if err := fault.(func() error)(); err != nil {
			return err
		}
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

// errDamaged: the log of a journal has a line that is no record of it
// with records of it after, so it was not cut short by a stop; or there is no
// log beside its head, and a stop leaves none so (createLog, removeJournal).
var errDamaged = errors.New("configsync: the journal's log is damaged or gone: it is not read, and nothing is added to it: " + wayOut)

// replay reads the records of a log into j, and returns how much of raw
// they are. A record is of j only with its mark (Gen): a log none of whose
// records is of j, and whose first is a whole record of another journal,
// was left by that one, and nothing of it is read. A last line that is cut
// short, or is no record, was not written whole before a stop: what it
// would have said was not yet done (every move is recorded durably before
// it is made). A line that is no record of j, whatever it is and wherever
// it stands, with a record of j after it is damage (errDamaged): what j
// recorded is not read as nothing.
func (j *journal) replay(raw []byte) (int, error) {
	j.Stage, j.Steps, j.Kept, j.Dirs = "", map[string]*step{}, nil, nil
	read := func(line []byte) (record, bool) {
		var r record
		if json.Unmarshal(line, &r) != nil {
			return r, false
		}
		return r, r.Stage != "" || (r.Path != "" && r.Step != nil) || r.Kept != "" || (r.Way != nil && r.Way.Path != "")
	}
	n := 0
	for n < len(raw) {
		end := bytes.IndexByte(raw[n:], '\n')
		if end < 0 {
			break
		}
		r, ok := read(raw[n : n+end])
		if !ok || r.G != j.Gen {
			for rest := raw[n+end+1:]; len(rest) > 0; {
				line, after, whole := bytes.Cut(rest, []byte{'\n'})
				if later, ok := read(line); whole && ok && later.G == j.Gen {
					return 0, errDamaged
				}
				rest = after
			}
			if n == 0 && ok {
				// The log of another journal: no record of this one is
				// in it.
				return 0, nil
			}
			if ok {
				// A record of another journal after records of this one.
				return 0, errDamaged
			}
			break
		}
		switch {
		case r.Stage != "":
			j.Stage = r.Stage
		case r.Kept != "":
			j.Kept = append(j.Kept, r.Kept)
		case r.Way != nil:
			j.Dirs = append(j.Dirs, *r.Way)
		default:
			j.Steps[r.Path] = r.Step
		}
		n += end + 1
	}
	return n, nil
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
	if !synced(filepath.Dir(path)) {
		tmp := path + ".unsynced"
		if err := os.WriteFile(tmp, append(raw, '\n'), 0o600); err != nil {
			return err
		}
		return os.Rename(tmp, path)
	}
	if err := keyfile.Replace(path, append(raw, '\n')); err != nil {
		return err
	}
	// The file is on the disk; its name is, once the directory is.
	return syncDir(filepath.Dir(path))
}

// readLedger is the one reader of a scope's record: the Syncer
// (loadLedger), the commands (records) and the status all read through it,
// so that none of them takes for "no record" what another refuses. It
// reads state.json under dir, the directory of the records of the scope
// scopeID, and returns it as it is written (its version too); found is
// false when there is none yet. A record is an error, and the caller does
// nothing in its scope, when it
//
//   - is no JSON, or is of the version this Worker writes and holds an
//     entry this Worker does not know (a Worker that rewrote it would drop
//     the entry: the record was written by a newer one, or changed);
//   - is of a version this Worker does not read;
//   - says it is of another scope than its directory is of, or of a kind
//     that is none;
//   - is of the version this Worker writes and contradicts itself: files,
//     a number or a commit of a revision where none is applied, or, in the
//     shared scope, what only the owner's own scope has.
//
// A record of version 1 or 2 was written by another build: it is held to
// what that build's own loader held it to (version, scope, kind), and no
// more.
//
// A record of this version with an entry this Worker does not know is not
// read, whatever the entry: also "bound", which development builds wrote
// while it was proposed and which was withdrawn before any release. To
// read it and drop the entry would be to write another build's record
// again without a word of what it meant (Codex R5-H9); such a record is
// dealt with by a person (TestR8ARecordWithTheWithdrawnEntryIsNotRead).
func readLedger(dir, scopeID string) (l ledger, found bool, err error) {
	raw, err := keyfile.Read(filepath.Join(dir, ledgerFile))
	if errors.Is(err, fs.ErrNotExist) {
		return ledger{}, false, nil
	}
	if err != nil {
		return ledger{}, false, err
	}
	invalid := func(why string) (ledger, bool, error) {
		return ledger{}, false, fmt.Errorf("configsync: the record of the scope %s %s: nothing is done in this scope until it is dealt with (docs/runbooks/RECOVERY.md)", scopeID, why)
	}
	var head struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(raw, &head); err != nil {
		return invalid("is not what this Worker wrote (" + err.Error() + ")")
	}
	in := json.NewDecoder(bytes.NewReader(raw))
	switch head.Version {
	case ledgerVersion:
		in.DisallowUnknownFields()
	case 1, 2:
	default:
		return invalid(fmt.Sprintf("is of version %d, which this Worker does not read", head.Version))
	}
	if err := in.Decode(&l); err != nil {
		return invalid("is not what this Worker wrote (" + err.Error() + ")")
	}
	_, kind := kindDirs[l.Kind]
	switch {
	case l.ScopeID != scopeID:
		return invalid("says it is of another scope")
	case !kind:
		return invalid("is of a kind this Worker does not know")
	case l.Version != ledgerVersion:
		return l, true, nil
	case l.RevisionID == "" && (l.GitCommit != "" || l.Seq != 0 || len(l.Files) > 0):
		return invalid("holds files of a revision and names none")
	case l.Kind != "user" && (l.Dir != "" || l.Surveyed || len(l.Unplaced)+len(l.Held)+len(l.Conflicts)+len(l.RefusedFiles)+len(l.Unanswered) > 0 || l.RefusedProposal != nil || l.Proposed != nil):
		return invalid("is of the shared scope and holds what only the owner's own scope has")
	}
	return l, true, nil
}

// loadLedger is the record of the scope scopeID, of kind, as the Syncer
// follows it: the one in dir (readLedger), or a new one when there is none.
// The kind is the one the Control Plane names for the scope: a record of
// another is not this scope's.
func loadLedger(dir, scopeID, kind string) (ledger, error) {
	l, found, err := readLedger(dir, scopeID)
	if err != nil {
		return ledger{}, err
	}
	if !found {
		return ledger{Version: ledgerVersion, ScopeID: scopeID, Kind: kind}, nil
	}
	if l.Kind != kind {
		return ledger{}, fmt.Errorf("configsync: the record of the scope %s is of another kind than the Control Plane names for it: nothing is done in this scope until it is dealt with (docs/runbooks/RECOVERY.md)", scopeID)
	}
	return l, nil
}

// forward makes a record of an older version one of the version this
// Worker writes, and says whether it was older. A record of version 1 says
// nothing of what version 2 added, and that reads as "not yet": the
// directory is surveyed at the next look, as it is for a new record.
// Version 3 added nothing a record of version 2 lacks: only the number.
func (l *ledger) forward() bool {
	if l.Version == ledgerVersion {
		return false
	}
	l.Version = ledgerVersion
	return true
}

// The date of the record is the time of its file (ADR-037, decision 44), and there is one rule for it. It is when the last
// survey began that was written down, and never later: surveyed makes it, and nothing else does (save). writtenAt reads it,
// and where it cannot be that it is unknown (undated). before compares with it: what happened is over before the date when a
// whole step of the clock of the files lies between, and else it may have been after. An error in any of them asks a user
// once too often, and sends nothing.

// writtenAt is the date of the record in dir, and when that was written last, by the clock of the file system it is on;
// zero where there is none. A date of after the file was made is none that surveyed gave it: a program made it anew or
// wrote into it ('touch', a copy that leaves the times), and what the record says is older. One that is still to come is of
// before the clock was set back, and what happens until then has a time of before it.
func writtenAt(dir string) (date, last time.Time, err error) {
	path := filepath.Join(dir, ledgerFile)
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return time.Time{}, time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	date, last = info.ModTime(), touched(info)
	if since, err := sinceMade(path, info); err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("configsync: read the date of the record: %w", err)
	} else if since || date.After(time.Now()) {
		date = undated
	}
	return date, last, nil
}

// undated is the date of a record of which it is not known: any file may have been moved since, and any may have been made
// since (writtenAt). So it is with one that an older version of this Worker wrote: that one dates it when it writes it,
// whatever it wrote (save). It is a time, and not none, for it is kept until a survey is written down, also where this
// Worker ends before; and it is as early as the margin can be taken from.
var undated = time.Unix(int64(lookMargin/time.Second), 0)

// textOf is the time at, and by more, as a time of making is told (bornText), "" for none.
func textOf(at time.Time, by time.Duration) string {
	if at.IsZero() {
		return ""
	}
	at = at.Add(by)
	return bornText(at.Unix(), int64(at.Nanosecond()))
}

// sooner says that a is before b, both as bornText has them ("" is before all). They are of the
// clock of this PC, which may have begun at 1970 or before.
func sooner(a, b string) bool {
	sec, nsec, _ := strings.Cut(a, ".")
	than, rest, _ := strings.Cut(b, ".")
	minus := strings.HasPrefix(a, "-")
	switch {
	case a == "" || b == "" || sec == than:
		return sec < than || sec == than && nsec < rest
	case minus != strings.HasPrefix(b, "-"):
		return minus
	case minus:
		sec, than = than, sec
	}
	return len(sec) < len(than) || len(sec) == len(than) && sec < than
}

// before says that what happened at stamp, by the clock of the files, was over before date, both as bornText has them; no,
// where one of them is not known. A file has the time of the last step of that clock (clockStep), or of the last second
// where its file system keeps no more: whatever is not a whole step before the date may have been after it.
func before(stamp, date string) bool {
	if stamp == "" || date == "" || sooner(date, stamp) {
		return false
	}
	sec, nsec, _ := strings.Cut(stamp, ".")
	s, err := strconv.ParseInt(sec, 10, 64)
	n, errNsec := strconv.ParseInt(nsec, 10, 64)
	step := clockStep
	if n == 0 {
		step = time.Second
	}
	return err == nil && errNsec == nil && !sooner(date, textOf(time.Unix(s, n), step))
}

// save writes the record and leaves it the date it had. The date says since when the record may not tell where a file
// is (tree.touched): only a survey finds that out (surveyed), and not a command, nor a revision that is put there.
func (l ledger) save(dir string) error {
	at, _, err := writtenAt(dir)
	if err != nil {
		return err
	}
	return l.write(dir, func(time.Time) time.Time { return at }) // (zero where there is none yet, and that is now)
}

// start is that of a survey: at, by the clocks of this PC, and after, a time by the clock of the file system the record is
// on that was past then, zero for none.
type start struct{ at, after time.Time }

// starts is the start of a survey, now, of which the record was written last at last. Where that was just now, by a
// revision that was put here, the files it put are of the same step of the clock as anything that comes next. So two steps
// are waited for, and the date can lie between (before).
func starts(last time.Time) start {
	if clockStep > 0 && time.Since(last).Abs() < 2*clockStep {
		time.Sleep(2 * clockStep)
		last = last.Add(clockStep)
	}
	return start{time.Now(), last}
}

// surveyed is save after a survey: the date of the record is when that began, by the clock of the file system the record
// is on, or a moment before. It is reckoned back from when the file of the record is made, by the clock that says more:
// the one on the wall may have been set back since, and the other stands still while the PC sleeps. It is not before
// after (one that is still to come is of before the clock was set back), and always before the file was made, which tells
// it from a date that another program gave (writtenAt).
func (l ledger) surveyed(dir string, began start) error {
	return l.write(dir, func(made time.Time) time.Time {
		at := made.Add(-max(time.Since(began.at), time.Now().Round(0).Sub(began.at.Round(0))))
		if at.Before(began.after) && !made.Before(began.after) {
			at = began.after
		}
		if !at.Before(made) {
			at = made.Add(-1)
		}
		return at
	})
}

// write puts the record in dir, with the date that date makes of now: when the file was made that gets its name, and not
// when that was written. The clock of the file system may go a step in between, and a date of after the making is taken
// for another program's (writtenAt). It has the date before it has its name, and is flushed with it: whatever fails or
// ends in between leaves the record there was, and its date.
func (l ledger) write(dir string, date func(now time.Time) time.Time) error {
	raw, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	if err := keyfile.CheckDir(dir); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "."+ledgerFile+".*")
	if err != nil {
		return fmt.Errorf("configsync: write the record: %w", err)
	}
	defer os.Remove(f.Name()) // a no-op once it is renamed
	at, err := madeAt(f)
	if at = date(at); err == nil {
		err = f.Chmod(0o600)
	}
	if err == nil {
		_, err = f.Write(append(raw, '\n'))
	}
	if err == nil {
		err = setDate(f, at)
	}
	if err == nil && synced(dir) {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(f.Name(), filepath.Join(dir, ledgerFile))
	}
	if err != nil {
		return fmt.Errorf("configsync: write the record: %w", err)
	}
	// The file is on the disk; its name is, once the directory is.
	return syncDir(dir)
}

var (
	madeAt    = madeNow          // (tests have the clock be another)
	setDate   = redate           // (tests have it fail)
	sinceMade = writtenSinceMade // (tests have it believe the dates they set)
)

// madeNow is when the file was made, just now, by the clock of its file system.
func madeNow(f *os.File) (time.Time, error) {
	info, err := f.Stat()
	if err != nil {
		return time.Time{}, err
	}
	return info.ModTime(), nil
}

// redate gives the file the date at; none, and it is of when it was written.
func redate(f *os.File, at time.Time) error { return os.Chtimes(f.Name(), time.Time{}, at) }

// errOlderBuild: main's build (journal version 1) stopped in an application
// that did not end. Its journal says what was planned and nothing of what
// was done, so nothing tells what of the scope is the Worker's and what the
// user's. That build goes by the paths of the plan, and published the half
// of a revision under the new name of a directory the user had renamed
// (Codex R12-H1); so did this one while it finished such a journal. It is
// left as it is, with the record of before beside it, so that the build
// that wrote both can still go on.
var errOlderBuild = errors.New("configsync: an application that the Worker of before began did not end, and its journal does not say what was done: nothing is done in this scope, and what is stored of it is as that Worker left it")

// loadJournal reads the journal in dir, nil where there is none. One of
// version 1 is read only where the record beside it names its revision: the
// application ended, and only the journal was left behind.
func loadJournal(dir string) (*journal, error) {
	var j journal
	found, err := readJSON(filepath.Join(dir, journalFile), &j)
	if err != nil || !found {
		return nil, err
	}
	if j.Version != journalVersion && j.Version != 1 {
		return nil, fmt.Errorf("configsync: the journal is of version %d, which this Worker does not read: nothing is done in this scope until it is dealt with: %s", j.Version, wayOut)
	}
	if j.Version == 1 {
		var l struct{ GitCommit string }
		if _, err := readJSON(filepath.Join(dir, ledgerFile), &l); err != nil {
			return nil, err
		}
		if j.ToCommit != l.GitCommit {
			return nil, fmt.Errorf("%w: %s", errOlderBuild, wayOut)
		}
	}
	j.Steps = map[string]*step{}
	// The log is read whatever the version of the head: a journal of
	// version 1 had none when its Worker wrote it, and has the records of
	// the recovery that took it over since (what it kept aside), under no mark of a journal, as its head has none. Not
	// read, they were cut off by the next recovery, and with them what
	// that one owed (Codex R5-M1 in the eighth review).
	raw, err := os.ReadFile(filepath.Join(dir, logFile))
	if gone := errors.Is(err, fs.ErrNotExist); gone && j.Version != 1 {
		return nil, errDamaged
	} else if err != nil && !gone {
		return nil, err
	}
	n, err := j.replay(raw)
	if err != nil {
		return nil, err
	}
	j.logLen = int64(n)
	return &j, nil
}

// save writes the head of the journal (what is planned), durably. What is
// done is written to the log, which is there before the head is (createLog).
func (j *journal) save(dir string) error {
	return writeJSON(filepath.Join(dir, journalFile), j)
}

// removeJournal removes the head, durably, and then the log: without its
// head a log is no journal, and the next one starts it anew. A head is
// never left with a log that is gone by this: the head is gone from the
// disk before the log is touched.
func removeJournal(dir string) error {
	err := os.Remove(filepath.Join(dir, journalFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := syncDir(dir); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(dir, logFile)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return syncDir(dir)
}
