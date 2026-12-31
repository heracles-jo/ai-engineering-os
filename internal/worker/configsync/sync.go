// Package configsync is how a Worker follows the configuration of its
// owner (ADR-015): it learns the newest revision of each scope from the
// Control Plane, fetches what the revision holds, checks the Control
// Plane's signature and the content against it, and applies it to a
// directory of its own. An application is whole or undone, and a file that
// was changed in the directory, or that the platform did not put there, is
// never overwritten.
//
// In the owner's own scope it also sends what was changed in the
// directory (ADR-016): a file that was changed, added or removed there
// becomes the next revision. Where the scope changed meanwhile, the two
// are merged, or the file is recorded as a conflict and left for its owner
// to decide.
package configsync

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
)

// Revision is a revision as the Control Plane presents it.
type Revision struct {
	ID            string
	Seq           int64
	ParentID      string
	GitCommit     string
	ManifestHash  string
	PolicyVersion string
	KeyID         string
	Signature     []byte
}

// Scope is one line of revisions the Worker follows. Head is nil while it
// has none.
type Scope struct {
	ID   string
	Kind string
	Head *Revision
}

// Listing is the Control Plane's answer to "what do I follow".
type Listing struct {
	Scopes []Scope
	// Keys are the public keys revisions are signed with, by key id.
	Keys map[string]ed25519.PublicKey
}

// Report is where the Worker stands on one scope.
type Report struct {
	ScopeID           string
	AppliedRevisionID string
	// Failed is set when FailedRevisionID could not be applied; Reason
	// names the rule that stopped it.
	Failed           bool
	FailedRevisionID string
	Reason           string
	Drift            int
	// Of the owner's own scope (ADR-016): how many changes wait to be
	// published, how many files are not sent, and the files that
	// conflict, sorted by path.
	Pending   int
	Unsynced  int
	Conflicts []Conflict
}

// Conflict is one file that was changed here and in the scope in ways
// that do not merge. Each of the three is the SHA-256 of a content in
// hex, "" where there is no file.
type Conflict struct {
	Path   string
	Base   string
	Mine   string
	Theirs string
}

// Violation is a rule a commit the Worker sent breaks, and where. Path is
// empty when the rule is about the commit as a whole.
type Violation struct {
	Rule string
	Path string
}

// Published is the Control Plane's answer to a commit the Worker sent:
// the revision it became, or that the scope's head is another than the
// commit was made on, or the rules it breaks.
type Published struct {
	Revision       *Revision
	ParentMismatch bool
	// NotFound says that there is no such scope, or that the commit does not
	// wait any more. Violations says what it is when it is not the latter.
	NotFound   bool
	Violations []Violation
}

// Source is the Control Plane as the Worker's configuration needs it.
type Source interface {
	List(ctx context.Context) (Listing, error)
	// Fetch returns what the commit holds as a Git pack, at most limit
	// bytes of it.
	Fetch(ctx context.Context, scopeID, commit string, limit int) ([]byte, error)
	Report(ctx context.Context, r Report) error
	// Publish sends a commit, as a bundle, to become the next revision
	// of the owner's own scope after the revision expectedParentID ("" for
	// a scope without one).
	Publish(ctx context.Context, scopeID, expectedParentID string, bundle []byte) (Published, error)
}

// Awaiter is what a Source may also be: one that can wait for the heads
// to move (ADR-034). What it says is a hint and never a reason to trust
// anything: the heads are asked with List and checked as before, and a
// Source that is no Awaiter is asked at the interval.
type Awaiter interface {
	// Await returns changed as soon as the head of a scope the Worker
	// follows is not the one in seen (scope id to revision id, "" for a
	// scope without one), or not changed when the wait the Control Plane
	// allows is over. ErrNoAwait says the Control Plane does not wait.
	Await(ctx context.Context, seen map[string]string) (changed bool, err error)
}

// ErrNoAwait is returned by an Awaiter whose Control Plane does not serve
// the wait. The Worker asks at its interval.
var ErrNoAwait = errors.New("configsync: the Control Plane does not say when the configuration changes")

// ErrAwaitRefused is returned by an Awaiter whose Control Plane refused
// the wait for the moment: the one it replaces is still held there, or
// the Worker asks too often. It is asked for again soon, a few times.
var ErrAwaitRefused = errors.New("configsync: the Control Plane refused the wait for now")

// ErrUnavailable is returned by a Source when the Control Plane has no
// configuration store. It is not a fault: there is nothing to follow.
var ErrUnavailable = errors.New("configsync: the Control Plane has no configuration store")

// The scope kinds of the Control Plane and the directories they have here.
var kindDirs = map[string]string{"user": "personal", "tenant": "shared"}

const (
	// DefaultInterval is how often the Worker asks for the heads and
	// reads the directories in full (±20%: at most 4.8 s after the look
	// before began). It is the safety net of ADR-034 and ADR-037 C: a save
	// no glance finds is found by the look at the interval, and another
	// PC whose word of the Control Plane is lost, or whose Control Plane
	// does not wait, takes it at its own. With the unsure time (12 s) and
	// a look that ends just before a change may go alone, the slowest row
	// of the bound table of ADR-037 is 4.8 + 16 + 4.8 s and 2 s of work:
	// 27.6 s, within 30 s (TestTheProductsPace). 4 s is the largest round
	// value that keeps every row at or under 28 s (the bound is 4.17 s).
	// One look answered that the head moved (another PC published
	// meanwhile) adds a look at once for each such answer: one stretch of
	// work and no pause (Run). The heartbeat
	// (workerproto.HeartbeatInterval) is another interval.
	DefaultInterval = 4 * time.Second
	// maxPackBytes is the largest pack the Worker takes. A revision is at
	// most configspec.MaxTotalBytes of files.
	maxPackBytes = 2 * configspec.MaxTotalBytes
	ledgerDir    = "config"
	// refusalRetry is how long a refused head is not judged again. A
	// revision never changes, so a head that was refused stays refused;
	// but what was sent for it may have been at fault, and a repository
	// of the Control Plane that was repaired should not need every Worker
	// restarted.
	refusalRetry = time.Hour
)

// Options configures a Syncer.
type Options struct {
	// StateDir is the Worker's state directory. The record of what is
	// applied is kept under it.
	StateDir string
	// SyncDir is the directory the configuration is applied to.
	SyncDir string
	// TenantID is the tenant of the Worker's certificate. A revision of
	// any other tenant does not verify.
	TenantID string
	Source   Source
	Logger   *slog.Logger
	// Interval is the time between two looks. Zero means DefaultInterval.
	Interval time.Duration
	// Memory, when set, keeps what the looks found of the changes of the
	// directory, and since when, for the next Syncer of this process on the
	// same directories (NewMemory).
	Memory *Memory
	// Unpublished is what the Syncer before this one remembered. It must have
	// ended. Nil: there was none.
	Unpublished Unpublished
}

// Memory is what the looks of a Syncer found of the changes of its
// directory, and since when (Syncer.ages), and where they last saw each file of
// the revision (Syncer.last), kept for the next Syncer of the
// same process: one made for another connection does not begin the quiet
// time of every change again (N4). It is not written to the disk: a
// process that starts begins it again (ADR-037 C). Where a look's stamp
// cannot tell a file written again (stampsTell), it is not kept.
type Memory struct {
	mu   sync.Mutex
	dirs string
	ages map[string]map[string]pathAge
	last map[string]map[string]sighting
}

// NewMemory returns an empty Memory.
func NewMemory() *Memory { return &Memory{} }

// take hands what m keeps of the directories of o to a Syncer that runs,
// and keeps nothing meanwhile.
func (m *Memory) take(o Options) (ages map[string]map[string]pathAge, last map[string]map[string]sighting) {
	if m == nil || !stampsTell() {
		return nil, nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	ages, last = m.ages, m.last
	m.ages, m.last = nil, nil
	if m.dirs != o.StateDir+"\x00"+o.SyncDir {
		return nil, nil
	}
	return ages, last
}

// give keeps ages and last, of the directories of o, when a Syncer stops
// running.
func (m *Memory) give(o Options, ages map[string]map[string]pathAge, last map[string]map[string]sighting) {
	if m == nil || !stampsTell() {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.dirs, m.ages, m.last = o.StateDir+"\x00"+o.SyncDir, ages, last
}

// stampsTell says whether a look's stamp (stampOf) tells a file written
// again, whatever it holds: where the file system gives its inode change
// time.
func stampsTell() bool { return runtime.GOOS == "darwin" || runtime.GOOS == "linux" }

// Syncer follows the configuration for one Worker.
type Syncer struct {
	o    Options
	git  gitexec.Git
	log  *slog.Logger
	sent map[string]Report
	// logged is, by scope, the failure that was last logged, for as long
	// as the scope fails. It is kept apart from sent: a failure is logged
	// once whether or not the report of it arrived, and the report does
	// not carry the cause.
	logged map[string]failure
	// maxBundle is the largest bundle that is sent. Tests set it.
	maxBundle int
	// fault is passed to the directory operations. Tests set it.
	fault func(step, path string) error
	// observe is passed to the directory's looks (tree.observe). Tests set it.
	observe func(call, p string) error
	// flushed is told each flush of a journal's log. Tests set it.
	flushed func()
	// now is the clock. Tests set it.
	now func() time.Time
	// chanceOf, when set, is where Run's jitter falls in its range, in
	// [0, 1) (chance). Tests set it.
	chanceOf func() float64
	// ages is, by scope and changed path, what the last look found there
	// and when a look first found that (ADR-016 decision 4, ADR-034
	// decision 2). A change is ripe when the look before found it too, it
	// is at least confirmAge old, and it was not changing while it was
	// read; whatever made the Worker look. A glance that contradicts it, or
	// finds its path changed and the file holding something else, makes
	// the next look find it anew (observed): content a look found, that was
	// then seen to change, is not the same content when a look finds it
	// again.
	ages map[string]map[string]pathAge
	// folded is folds, by scope.
	folded map[string]map[string][]string
	// last is, by scope, what the surveys remember of the files of its
	// revision (tree.wentTo).
	last map[string]map[string]sighting
	// unsureAge is the age a change must have that puts a file at its
	// path: New and Run make it the unsure time of Run; tests that call
	// Once themselves set it to zero with confirmAge (ADR-037 C).
	unsureAge time.Duration
	// found is the paths the last look found changed in the owner's own
	// scope (Run.freshIn).
	found map[string]bool
	// groupWait is how long a ripe change waits for the other changes of
	// its scope to ripen too, counted from when a look first found it:
	// after that the ripe ones are published without them. Files that
	// ripen within it go together; files written together do not always
	// (one written again goes later). A file that is done is not held for
	// one that keeps changing. New and Run make it deferMost quiet times.
	groupWait time.Duration
	// began is when the look that runs began: the memories of failures
	// count from it, as the interval does.
	began time.Time
	// look names the look that runs, among all the looks of the process
	// (looks): an age tells by it which look began it (pathAge.look).
	look uint64
	// failed is, by scope, a publication that failed (no refusal: the
	// Control Plane could not be reached, or the commit not be made) and
	// when the same changes on the same revision may be sent again
	// (ADR-034, decision 5). Another look, for a hint say, applies what
	// is new but does not send them again before then.
	failed Unpublished
	// handed has the scopes whose failure is one of a connection before, until
	// a publication is tried here, and resume, when it is not zero, the first
	// time at which changes that such a failure kept back in the last look may
	// be sent: Run looks then, and not at the interval after that look.
	handed map[string]bool
	resume time.Time
	// retryAfter is that time, until it lasts (resend.go). New makes it the
	// least interval of Run (80% of it); only tests that call Once
	// themselves set it to zero.
	retryAfter time.Duration
	// confirmAge is that age. New makes it the quiet time of Run, and Run
	// sets it to its own; only tests that call Once themselves set it to
	// zero, where the look before is all that is asked (as before
	// ADR-034).
	confirmAge time.Duration
	// unconfirmed says the last look left changes of the directory for
	// the look that confirms them: Run looks again once they are old
	// enough (ripe) and the directory is quiet, not at the interval.
	unconfirmed bool
	// mismatched says the Control Plane answered a publication of the last
	// look that the head moved on meanwhile, and mismatchedOn which
	// revision it was made on ("" for none yet): Run looks again soon.
	mismatched   bool
	mismatchedOn string
	ripe         time.Time
	// alone, when it is not zero, is when a ripe change may go without
	// the rest of its scope (groupWait after a look first found it): a
	// time Run keeps to, whatever is saved meanwhile (ADR-034).
	alone time.Time
	// heads is, by scope, the head the last listing named ("" for none):
	// what Run waits on with an Awaiter.
	heads map[string]string
	// timing is how Run paces its looks. Tests shorten it.
	timing timing
	// looked, when set, is told of every look Run makes. Tests set it.
	looked func(error)
	// begun, when set, is told when each look begins (began). Tests set
	// it.
	begun func(time.Time)
	// glanced, when set, is told of every glance and may change what
	// it found. Tests set it.
	glanced func(*glimpse)
	// glanceLimit is how many entries of a scope's directory a glance
	// looks at (maxScanned). Tests make it small.
	glanceLimit int
	// wrote is, by the name of a scope's directory, the paths the last
	// look changed there (applied, placed or undid files); undone,
	// whether an application there failed (and was undone) or files it
	// placed could not all be written.
	// Run tells by them which changes after a look are its own.
	wrote  map[string]map[string]bool
	undone map[string]bool
	// probed is, by scope, the directory the file system was asked in
	// (its identity) and whether the scope is refused there (refuses): it
	// is asked once a directory, and said once. taken: nothing was asked,
	// for a directory stands at the name of the mark (markTaken).
	probed map[string]probedDir
	// crowded are the scopes whose changes are not sent for the
	// proposals not answered (publish): said once in the log.
	crowded map[string]bool
	// stalled is, by scope, the memory of a failure to write into its
	// directory: of applying a head (not a refusal by rule: that has its
	// own memory, l.Refused), of placing files of the revision, or of
	// writing them again, whatever the error and whatever the head. It ends
	// by time alone (retryAfter from the start of the look that failed).
	// While it lives nothing is written into that directory, nothing of
	// it is published, and its report says it failed (ADR-034).
	stalled map[string]stalledHead
	// following, when set, is called by Once when it holds the state
	// directory and has the heads, before it looks at a directory. Run
	// sets it.
	following func()
}

// statement is the SHA-256 of everything a judgement of a head rests on:
// all the head says, signature included, the key shown for it (none when
// key is nil), and the rules this build checks by. A refusal is remembered
// for a statement; when any of these is another, the head is judged anew.
func statement(h Revision, key ed25519.PublicKey) string {
	sum := sha256.New()
	for _, field := range []string{
		h.ID, strconv.FormatInt(h.Seq, 10), h.ParentID, h.GitCommit, h.ManifestHash, h.PolicyVersion, h.KeyID,
		string(h.Signature), string(key), configspec.PolicyVersion,
	} {
		fmt.Fprintf(sum, "%d:%s\n", len(field), field)
	}
	return hex.EncodeToString(sum.Sum(nil))
}

var uuidText = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// New prepares a Syncer. It needs git: gitexec.ErrNotInstalled says there
// is none, and the caller goes on without configuration. SyncDir is made
// if it is not there; it must be a directory and no link.
func New(o Options) (*Syncer, error) {
	if o.Source == nil || o.StateDir == "" || o.SyncDir == "" || !uuidText.MatchString(o.TenantID) {
		return nil, errors.New("configsync: a source, a state directory, a directory to apply to and a tenant are required")
	}
	if o.Logger == nil {
		o.Logger = slog.New(slog.DiscardHandler)
	}
	if o.Interval <= 0 {
		o.Interval = DefaultInterval
	}
	if o.Unpublished == nil {
		o.Unpublished = Unpublished{}
	}
	handed := map[string]bool{}
	for scopeID := range o.Unpublished {
		handed[scopeID] = true
	}
	git, err := gitexec.Find()
	if err != nil {
		return nil, err
	}
	git.OutputLimit = maxPackBytes
	sync, err := filepath.Abs(o.SyncDir)
	if err != nil {
		return nil, fmt.Errorf("configsync: the directory to apply to: %w", err)
	}
	state, err := filepath.Abs(o.StateDir)
	if err != nil {
		return nil, fmt.Errorf("configsync: the state directory: %w", err)
	}
	// The state directory holds the Worker's key and its record of what
	// it applied. A revision must have no way to write there, and the
	// record must not be a file of the directory it describes.
	if within(sync, state) || within(state, sync) {
		return nil, errors.New("configsync: the directory to apply to and the state directory must be apart")
	}
	o.SyncDir, o.StateDir = sync, state
	if err := realDir(o.SyncDir); err != nil {
		return nil, err
	}
	if err := keyfile.MakeDir(filepath.Join(o.StateDir, ledgerDir)); err != nil {
		return nil, err
	}
	// The commands a person runs find the directory by this.
	if err := writeJSON(filepath.Join(o.StateDir, ledgerDir, whereFile), where{SyncDir: o.SyncDir}); err != nil {
		return nil, err
	}
	return &Syncer{o: o, git: git, log: o.Logger, sent: map[string]Report{}, logged: map[string]failure{}, maxBundle: maxBundleBytes, now: time.Now, timing: defaultTiming, glanceLimit: maxScanned,
		ages: map[string]map[string]pathAge{}, confirmAge: defaultTiming.quiet, unsureAge: defaultTiming.unsure, groupWait: time.Duration(defaultTiming.deferMost) * defaultTiming.quiet,
		failed: o.Unpublished, handed: handed, stalled: map[string]stalledHead{}, probed: map[string]probedDir{}, crowded: map[string]bool{}, retryAfter: o.Interval * 4 / 5}, nil
}

// realDir makes dir if it is not there and requires it to be a directory
// itself, not a link to one.
// within reports whether dir is base or under it.
func within(dir, base string) bool {
	rel, err := filepath.Rel(base, dir)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func realDir(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("configsync: make %s: %w", dir, err)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return fmt.Errorf("configsync: %s: %w", dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("configsync: %s must be a directory and not a link", dir)
	}
	return nil
}

// Once asks for the heads and brings every scope's directory to its head.
// What goes wrong with one scope does not stop the others; the first such
// error is returned.
func (s *Syncer) Once(ctx context.Context) error {
	// A look that fails leaves nothing to confirm soon: the interval
	// tries again.
	s.unconfirmed, s.ripe, s.alone = false, time.Time{}, time.Time{}
	s.mismatched, s.mismatchedOn, s.resume = false, "", time.Time{}
	s.began = s.now()
	s.look = looks.Add(1)
	if s.begun != nil {
		s.begun(s.began)
	}
	s.wrote, s.undone = map[string]map[string]bool{}, map[string]bool{}
	// One process at a time: two that follow with the same record would
	// each undo and overwrite what the other is doing.
	unlock, err := lockDir(filepath.Join(s.o.StateDir, ledgerDir))
	if err != nil {
		return err
	}
	defer unlock()
	listing, err := s.o.Source.List(ctx)
	if err != nil {
		return err
	}
	s.heads = map[string]string{}
	for _, sc := range listing.Scopes {
		if sc.Head != nil {
			s.heads[sc.ID] = sc.Head.ID
		} else {
			s.heads[sc.ID] = ""
		}
	}
	if s.following != nil {
		s.following()
	}
	var first error
	seen := map[string]bool{}
	for _, sc := range listing.Scopes {
		name, known := kindDirs[sc.Kind]
		if !known || seen[sc.Kind] || !uuidText.MatchString(sc.ID) {
			// A kind this build does not know, a second scope of a
			// kind, or an id that is none: not followed.
			s.log.Warn("a scope is not followed")
			continue
		}
		seen[sc.Kind] = true
		if err := s.follow(ctx, sc, name, listing.Keys); err != nil && !contextErr(ctx, err) {
			cause := causeOf(err)
			s.log.Warn("a scope was not followed this time", "scope", sc.ID, "kind", sc.Kind, "errorClass", telemetry.Class(err), "cause", cause, "see", seeOf(cause))
			if first == nil {
				first = err
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	return first
}

// probedDir is what a run remembers of the question to the file system
// of a scope's directory (tree.probe): dir, the identity of the directory
// that was asked last, and whether it refused.
type probedDir struct {
	dir     string
	refused bool
	taken   bool
}

// question is the question of one look to the file system of the
// directory it holds open: whether it does what every move of the Worker
// rests on (tree.probe). The permission is that handle's, and this
// look's: no look acts on a yes an earlier look was given (Codex R9-H4:
// a yes was remembered by the directory's identity, another directory
// that came to have that identity was never asked, and the Worker went
// on applying where the status, which asked, said it could not).
//
// The question writes (a directory of its own, made and removed), so it
// is not put by a look that only reads and finds nothing to do: an idle
// Worker changes nothing in the user's directory. It is put
//
//   - at the first look of a run in a scope, and at the first look at a
//     directory that is another than the one asked last (begin): so that
//     a refusal is known and said though nothing is to be done there;
//   - in any other look before the first thing it does in the scope
//     (act): a recovery, a marking of the directory, an application, a
//     writing of files, a publication. Once in a look.
//
// A no is remembered while the directory asked is the one held (begin):
// a refused scope is left alone, the question included, until the
// directory is another or the Worker starts again. A refusal is said once
// in the log, when it is found; nothing in the directory, the record of
// the scope or a journal left there is touched. An error is no answer and
// no permission: at the first look the look fails, at a later one it does
// not act, and either asks again next time.
type question struct {
	s                 *Syncer
	sc                Scope
	name, dir, target string
	t                 tree
	at                string
	asked             bool
	out               error
}

// notAllowed is why a look does not act in a scope: its file system
// refused, or the name of its mark is taken (err is nil: the look ends
// there, and is no failure), or the file system could not be asked (err).
type notAllowed struct{ err error }

func (e *notAllowed) Error() string {
	if e.err == nil {
		return "configsync: the scope is refused (config status says why)"
	}
	return e.err.Error()
}
func (e *notAllowed) Unwrap() error { return e.err }

// unlessAllowed is how a look leaves a scope when err is, or holds, a
// notAllowed: with nothing for a refusal, with the error for a question
// that had no answer. ok is false for any other err.
func unlessAllowed(err error) (out error, ok bool) {
	var no *notAllowed
	switch {
	case !errors.As(err, &no):
		return nil, false
	case no.err == nil:
		return nil, true
	}
	// As it is: the log names its cause by that (causeOf).
	return no, true
}

// begin is the question of this look, put now where this run has not
// asked the directory the look holds (question).
func (s *Syncer) begin(sc Scope, name, dir, target string, root *os.Root) (*question, error) {
	q := &question{s: s, sc: sc, name: name, dir: dir, target: target, t: s.tree(sc.ID, root)}
	at, err := q.t.self()
	if err != nil {
		return nil, err
	}
	q.at = at
	was, ok := s.probed[sc.ID]
	taken, err := q.t.markTaken(sc.Kind)
	if err != nil {
		return nil, err
	}
	if taken {
		// Asked at every look: it ends when the user renames it.
		if !ok || was.dir != at || !was.taken {
			left := refusalIn(MarkIsDirectory, sc.ID, sc.Kind, dir, target, q.t)
			journalLeft, stagingLeft := left.Journal, left.Staged
			s.probed[sc.ID] = probedDir{dir: at, taken: true}
			s.log.Warn("a scope is not synced: a directory stands at the name of the Worker's mark (.aeos-dir), and the Worker does not move it; nothing is applied, published or removed there (see 'config status')",
				"scope", sc.ID, "dir", name, "code", MarkIsDirectory, "journalLeft", journalLeft, "stagingLeft", stagingLeft)
		}
		q.asked, q.out = true, &notAllowed{}
		return q, q.out
	}
	switch {
	case !ok || was.dir != at || was.taken:
		return q, q.act()
	case was.refused:
		q.asked, q.out = true, &notAllowed{}
		return q, q.out
	}
	return q, nil
}

// act is nil when the look may act in the scope: the file system of the
// directory it holds, asked in this look, does what the moves rest on.
// Otherwise a notAllowed.
func (q *question) act() error {
	if q.asked {
		return q.out
	}
	q.asked = true
	s := q.s
	switch err := q.t.probe(); {
	case err == nil:
		s.probed[q.sc.ID] = probedDir{dir: q.at}
	case refusalCode(err) != "":
		// The refusal is an error for the commands that return it. The log
		// is given none (ADR-024): the fixed code and what was left there,
		// read out of it here. Its text is what the status says.
		code := refusalCode(err)
		left := refusalIn(code, q.sc.ID, q.sc.Kind, q.dir, q.target, q.t)
		journalLeft, stagingLeft := left.Journal, left.Staged
		s.probed[q.sc.ID] = probedDir{dir: q.at, refused: true}
		s.log.Warn("a scope is not synced: the file system of its directory does not do what the Worker rests on (code says which); nothing is applied, published or removed there (see 'config status')",
			"scope", q.sc.ID, "dir", q.name, "code", code, "journalLeft", journalLeft, "stagingLeft", stagingLeft)
		q.out = &notAllowed{}
	default:
		// No answer is no permission: nothing is done in the scope
		// before its file system answered (Codex R9-H4).
		q.out = &notAllowed{err: fmt.Errorf("configsync: the file system of %s could not be asked whether it can be synced: %w", q.name, err)}
	}
	return q.out
}

// verify checks the head as a statement of the Control Plane: its form,
// that it does not go back, and the signature. It returns the hash of the
// manifest the signature covers.
func (s *Syncer) verify(head Revision, l ledger, keys map[string]ed25519.PublicKey) ([32]byte, error) {
	var hash [32]byte
	raw, err := hex.DecodeString(head.ManifestHash)
	if err != nil || len(raw) != len(hash) || hex.EncodeToString(raw) != head.ManifestHash {
		return hash, refuse("revision.malformed")
	}
	copy(hash[:], raw)
	// The scope and its kind are the ones of the record this Worker
	// keeps, which is where the files go: a head signed for the shared
	// scope is no head of the owner's own, whatever the answer says.
	record := configspec.Record{
		TenantID: s.o.TenantID, ScopeID: l.ScopeID, Kind: l.Kind, RevisionID: head.ID, Seq: head.Seq, ParentID: head.ParentID,
		GitCommit: head.GitCommit, ManifestHash: hash, PolicyVersion: head.PolicyVersion,
	}
	if !record.Valid() {
		return hash, refuse("revision.malformed")
	}
	// The line of a scope only grows. A head before the applied revision,
	// or another revision under its number, is an old statement shown
	// again or a line that was cut and regrown.
	switch {
	case head.Seq < l.Seq:
		return hash, refuse("revision.older_than_applied")
	case head.Seq == l.Seq && (head.ID != l.RevisionID || head.GitCommit != l.GitCommit):
		return hash, refuse("revision.replaced")
	}
	key, known := keys[head.KeyID]
	if !known || configspec.KeyID(key) != head.KeyID {
		return hash, refuse("signature.unknown_key")
	}
	if !configspec.Verify(key, record, head.Signature) {
		return hash, refuse("signature.invalid")
	}
	return hash, nil
}

// takenUp is recover, not begun where the journal could not be judged
// (judged; tree.ownJournal).
func takenUp(judged error, recover func() error) error {
	if judged != nil {
		return judged
	}
	return recover()
}

// follow brings the directory of one scope to its head and reports where
// it stands.
//
// While a failure to write here is remembered (stalled), every look
// reports the scope failed, as its state is at that look (failedAsItIs),
// whichever way the look leaves the scope: the tail reports, and every
// other way out, with an error, reports what the record says (stateOf).
// Either sends a report only when it is not the one that last arrived;
// one whose sending failed is not taken to have arrived (send).
func (s *Syncer) follow(ctx context.Context, sc Scope, name string, keys map[string]ed25519.PublicKey) (err error) {
	// What this look wrote into the directory, and whether an
	// application, or files it placed, failed: what it wrote then was
	// undone or is half of it.
	wrote, failed := map[string]bool{}, false
	// The record of the scope, once it was read; and whether this look
	// sent its report.
	var known *ledger
	reported := false
	defer func() {
		if len(wrote) > 0 {
			s.wrote[name] = wrote
			s.undone[name] = failed
		}
		// A look that leaves the scope before its report while a
		// failure is remembered reports the scope as it is: the report
		// of the look before may not have arrived.
		if st, ok := s.stalled[sc.ID]; ok && known != nil && err != nil && !reported && ctx.Err() == nil {
			err = errors.Join(err, s.send(ctx, s.stateOf(sc, *known, st, keys)))
		}
	}()
	dir := filepath.Join(s.o.StateDir, ledgerDir, sc.ID)
	if err := keyfile.MakeDir(dir); err != nil {
		return err
	}
	l, err := loadLedger(dir, sc.ID, sc.Kind)
	if err != nil {
		return err
	}
	target := filepath.Join(s.o.SyncDir, name)
	if err := realDir(target); err != nil {
		return err
	}
	root, err := openRoot(target)
	if err != nil {
		return fmt.Errorf("configsync: open %s: %w", target, err)
	}
	defer root.Close()
	if sc.Kind == "user" {
		// Before anything is done here, the question to the file system
		// included: it writes.
		if _, err := s.tree(sc.ID, root).mark(); err != nil {
			return err
		}
	}
	// A scope whose file system does not do what every move rests on is
	// refused before anything is written, in the directory or in its
	// record (owner decision 29, item 4): this look, and every one after
	// it in this directory, does nothing there and is no failure. A look
	// that was not refused here asks before the first thing it does
	// (question): allowed below.
	asks, err := s.begin(sc, name, dir, target, root)
	if out, no := unlessAllowed(err); no {
		return out
	} else if err != nil {
		return err
	}
	// allowed is asked before each thing this look does in the scope
	// (question.act: the file system is asked once in a look). stop says
	// the look ends here: with nothing where the file system refuses,
	// with the error where it gave no answer.
	allowed := func() (stop bool, err error) {
		out, no := unlessAllowed(asks.act())
		return no, out
	}
	// keep writes the record, asked for as anything else this look does: a
	// scope that is refused keeps what is stored of it as it is, the
	// counts for the status included (Codex R11-M3).
	//
	// What is remembered of a look is no more than the record has of it: ahead says that
	// a survey found more, and after a look that ends so what is remembered is what was
	// before it (Syncer.last). The next one would take for said what is nowhere written, and
	// with nothing remembered it would not know where a file went (M23-1).
	ahead, before := false, maps.Clone(s.last[sc.ID])
	defer func() {
		if ahead {
			s.last[sc.ID] = before
		}
	}()
	keep := func() (stop bool, err error) {
		if stop, err := allowed(); stop {
			return true, err
		}
		err = l.save(dir)
		ahead = ahead && err != nil
		return err != nil, err
	}
	// The journal is judged once for all this look does before it takes it
	// up: one that this Worker does not act on, or that could not be read,
	// ends the look below, before anything stored is written (Codex R15-H1:
	// it was read again there, and could be read then: the look went on
	// with the record of before).
	j, judged := s.tree(sc.ID, root).ownJournal(dir)
	if judged == nil && l.forward() {
		// A record a Worker of before wrote is written as this one's
		// before anything is done in the scope: whatever this Worker
		// leaves here from now on (a path that waits for the user, a
		// proposal not answered, a journal), a Worker of before finds
		// under a version it does not read, and leaves the scope alone
		// (ledgerVersion).
		if stop, err := keep(); stop {
			return err
		}
	}
	known = &l
	// stale ends the look of this scope at once when err says the record
	// must be read again (errStateReread) and this look could not: the
	// recovery ran from the disk, and could not read the record back into
	// l (errNotUndone.reread false), so l is what this look held from
	// before. Nothing of it is written after (no save, no survey that
	// saves) and nothing is reported from it (known: the deferred
	// report). The failure is remembered as a failed application of rev,
	// by reason, as any other (stall): the next look reads the record
	// again. Every other stop already read the record back into l
	// (takeUp): l is the disk's, and the failure is handled as any
	// failure is (reported from that record, remembered, the look goes
	// on); nothing derived from l before the error is used after it.
	stale := func(err error, rev, reason string) bool {
		var notUndone *errNotUndone
		if !errors.As(err, &notUndone) || notUndone.reread {
			return false
		}
		known, failed = nil, true
		if ctx.Err() == nil {
			s.stall(sc.ID, rev, reason)
		}
		return true
	}
	t := s.tree(sc.ID, root)
	t.modes, t.flushed, t.wrote = map[string]uint32{}, s.flushed, wrote
	t.kept = func(n int) {
		s.log.Warn("files that were saved while a revision was applied, and could not be put back, are kept in "+asideDir, "scope", sc.ID, "files", n)
	}
	r := repo{git: s.git, dir: filepath.Join(dir, repoDir)}
	if made, err := r.there(); err != nil {
		return err
	} else if !made {
		// Asked for as anything a look does, though it is the Worker's own
		// (Codex R16-M2).
		if stop, err := allowed(); stop {
			return err
		}
		if err := r.create(ctx); err != nil {
			return err
		}
	}
	// An application that did not end is undone before anything else:
	// once per retry time, as every write here (stalled). While a failure
	// to write is remembered, a journal left is not undone, and nothing
	// else is done here either.
	ended, wasRemembered := s.stalled[sc.ID]
	if wasRemembered && !s.began.Before(ended.until) {
		delete(s.stalled, sc.ID)
	}
	if _, waits := s.stalled[sc.ID]; waits {
		// (Codex R7-H1: also one of another directory.)
		if judged != nil || (j != nil && j.ToCommit != l.GitCommit) {
			return errors.Join(errUnfinished, judged)
		}
	} else if stop, err := takesUp(refusalIn("", sc.ID, sc.Kind, dir, target, t), allowed); stop {
		return err
	} else if err := takenUp(judged, func() error { return s.recover(ctx, dir, t, r, &l) }); err != nil {
		var notUndone *errNotUndone
		if errors.As(err, &notUndone) && !notUndone.reread {
			// The record was not read back: nothing is reported from l
			// (stale); the stall below is as for any failure of the
			// recovery.
			known = nil
		}
		if ctx.Err() == nil {
			if wasRemembered {
				// The same failure, tried again: remembered as it was.
				s.stall(sc.ID, ended.head, ended.reason)
			} else {
				// Left by a look this process does not remember (it was
				// started since).
				s.stall(sc.ID, unfinished(dir, sc, l), "apply.not_undone")
			}
		}
		return err
	}
	own := sc.Kind == "user"
	mark := ""
	if own {
		// Only the owner's own directory has a mark.
		if mark, err = t.mark(); err != nil {
			return err
		}
	}
	if own && (l.Dir == "" || mark != l.Dir) {
		// Not the directory the record is of: another path was given,
		// a volume is not mounted, the directory was made anew, or the
		// record is new. Nothing that is absent here was removed
		// (ADR-016, decision 11).
		if stop, err := allowed(); stop {
			return err
		}
		if l.RevisionID != "" {
			s.log.Warn("the directory is not the one the record of the scope is of; it is taken as a new one", "scope", sc.ID)
		}
		id, err := newMark()
		if err != nil {
			return err
		}
		if err := l.rebind(dir, id); err != nil {
			return err
		}
		if stop, err := keep(); stop {
			return err
		}
		if err := t.setMark(id); err != nil {
			return err
		}
		delete(s.ages, sc.ID)
		clear(t.last) // of the files that were there (R23-L1)
		before = nil
	}
	if own && !l.Surveyed {
		// The first look at this directory with a record of this form.
		// What is in it and is not the platform's was there before, and
		// is held: nothing says it is to be published (ADR-016,
		// decision 2). So is what cannot be read at a name of the
		// revision: it may be a directory of the user's (Codex R15-H4). And
		// so is a name that was listed and was gone when its turn came: the
		// survey of this same look does not end that hold (tree.unseen).
		found, _, _, unseen, err := t.walk()
		if err != nil {
			return err
		}
		t.unseen, l.Held = unseen, map[string]bool{}
		for p := range unseen {
			l.Held[p] = true
		}
		for p, now := range found {
			if _, platform := l.Files[p]; !platform || now == unsafe {
				l.Held[p] = true
			}
		}
		l.Surveyed = true
		if stop, err := keep(); stop {
			return err
		}
	}

	report := Report{ScopeID: sc.ID, AppliedRevisionID: l.RevisionID}
	// halfLeft says err is an application that was not undone though
	// the record was read back (errNotUndone.reread; stale ends the look
	// where it was not): the journal stays, and the directory holds part
	// of a revision the record does not name. leave then ends the look of
	// the scope: nothing found in that directory is written into the
	// record or published from it (a survey there would read the half of
	// the revision as this PC's changes), and the report is the record's,
	// failed as the caller made it. In the shared scope the drift is
	// counted and its count kept in the record, as a look does while a
	// failure is remembered (stateOf reports it): a count, which nothing
	// publishes or places from. The next look after the retry time takes
	// the journal up first.
	halfLeft := func(err error) bool {
		var notUndone *errNotUndone
		return errors.As(err, &notUndone) && notUndone.reread
	}
	leave := func() error {
		report.Drift, report.Pending, report.Unsynced, report.Conflicts = l.Drift, l.Pending, l.Unsynced, l.conflicts()
		if !own {
			if found, err := t.planFor(l, l.Files, l.Files, false, nil); err == nil && l.Drift != found.drift {
				l.Drift = found.drift
				if stop, err := keep(); stop {
					return err
				}
			}
			report.Drift = l.Drift
		}
		report.AppliedRevisionID = l.RevisionID
		reported = true
		return s.send(ctx, report)
	}
	// The head is what is applied when it names the same revision and
	// the same commit. The same revision with another commit is not: a
	// revision does not change, so somebody changed what is said of it.
	// A scope shown without a head when a revision of it is applied is
	// not followed further, and nothing is published on it.
	current := (sc.Head == nil && l.RevisionID == "") ||
		(sc.Head != nil && sc.Head.ID == l.RevisionID && sc.Head.GitCommit == l.GitCommit)
	if current && l.Refused != nil {
		// The head that was refused is no longer shown.
		l.Refused, l.Fetched = nil, nil
		if stop, err := keep(); stop {
			return err
		}
	}
	if st, waits := s.stalled[sc.ID]; waits {
		// Writing here failed a moment ago: nothing is written here again
		// before the time, whatever head is listed meanwhile (a failure of
		// the disk would fail for it too), and the scope stays failed, as
		// its state says (stateOf).
		s.failedAsItIs(&report, sc, l, st, keys)
	} else if head := sc.Head; !current && head != nil {
		if stop, err := allowed(); stop {
			return err
		}
		err := s.advance(ctx, dir, t, r, &l, *head, keys)
		switch {
		case err == nil:
			current = true
		case stale(err, head.ID, appliedRule(err)):
			return err
		case ctx.Err() != nil:
			return err
		default:
			failed = true
			s.applyFailed(&report, sc.ID, *head, err)
			if halfLeft(err) {
				return leave()
			}
		}
	}

	if !own {
		// No survey reads this directory: what each path that waits for
		// the user holds now is looked at here, for the status to say.
		if seen, err := t.seesWaiting(&l); err != nil {
			return err
		} else if seen {
			if stop, err := keep(); stop {
				return err
			}
		}
	}
	if own {
		// What was changed here. It is published when the directory
		// follows the head and the changes are what the look before
		// found: a file that is being written is not sent half way.
		//
		// Every survey begins the ages of what it is the first to find
		// (aged): another may follow in the same look.
		t.why = l.Why // of the look before, in this directory
		survey := func() (local, bool, error) {
			lc, changed, err := t.survey(&l)
			ahead = ahead || changed
			if err == nil {
				s.aged(sc.ID, lc)
			}
			// (One that failed told what it saw, saw and listed: it counts
			// neither for nor against the rest.)
			return lc, changed, err
		}
		lc, changed, err := survey()
		if err != nil {
			return err
		}
		if _, waits := s.stalled[sc.ID]; waits {
			// Nothing is written here before the time, and nothing is
			// published (the directory does not follow its revision).
			current = false
		} else if len(lc.missing) > 0 {
			// Files of the revision that were never put here.
			if stop, err := allowed(); stop {
				return err
			}
			if changed {
				// Where what waited by their names is now: written down before they
				// are filled, or a stop left the old word on the revision's file.
				if stop, err := keep(); stop {
					return err
				}
			}
			if err := s.place(ctx, dir, t, r, &l, lc.missing); err != nil {
				if stale(err, l.RevisionID, "apply.failed") {
					return err
				}
				failed = true
				if ctx.Err() != nil {
					return err
				}
				cause := causeOf(err)
				s.log.Warn("files of the revision could not be written", "scope", sc.ID, "errorClass", telemetry.Class(err), "cause", cause)
				s.writeFailed(&report, sc.ID, Revision{ID: l.RevisionID, Seq: l.Seq}, err)
				current = false
				if halfLeft(err) {
					return leave()
				}
			}
			if lc, _, err = survey(); err != nil {
				return err
			}
			changed = true
		}
		// Whether the changes are the ones of the look before does not
		// depend on the revision they are made on: a scope that moves
		// often does not keep this PC from publishing.
		//
		// When a part was published and became the revision followed,
		// what is left is asked once more in this look (again): a rest
		// that is ripe by then goes now, on that revision, and does not
		// wait a quiet time and a whole look for it (it was read again
		// after the part was sent, and is judged as any look judges it).
		// Once: a look publishes twice at most, and what ripens after
		// that is left to be confirmed, as before.
		left := [...]time.Time{s.ripe, s.alone}
		leftAny := s.unconfirmed
		for again := false; ; {
			// What may be published: the ripe changes, all of them or,
			// when the rest keeps changing, those alone (settled).
			sub := lc.only(s.settled(sc.ID, l, lc, current))
			said := statementOf(l.GitCommit, sub.changes)
			// Forgotten when something else may be sent, or nothing is left
			// to: not at its time, and not when nothing may be, for a moment.
			// A proposal sent before and not answered is left to be sent.
			if was := s.failed[sc.ID].said; (len(sub.changes) > 0 && was != "" && was != said) || (len(lc.changes) == 0 && !lc.moving && len(l.proposals()) == 0) {
				delete(s.failed, sc.ID)
			}
			// A proposal sent before and not answered is sent again,
			// whether or not anything changed here (publish).
			if _, again := s.toSettle(&l); !current || (len(sub.changes) == 0 && !again) {
				break
			}
			if s.began.Before(s.failed[sc.ID].until) {
				s.keptBack(sc.ID)
				break
			}
			if stop, err := allowed(); stop {
				return err
			}
			delete(s.handed, sc.ID)
			became, err := s.publish(ctx, dir, t, r, &l, sub, said, keys)
			rev := became.ID
			if rev == "" {
				rev = l.RevisionID
			}
			if stale(err, rev, appliedRule(err)) {
				return err
			}
			if errors.Is(err, errLostItsPlace) {
				s.sendAnew(sc.ID)
			} else if err != nil && became.ID == "" {
				// Not sent: the Control Plane could not be reached, or an
				// operation of this look ran out of its own time. Not
				// before the interval again. So it is when ctx is over: that
				// is the connection's, and the next one's Syncer is handed
				// this. When the Worker itself ends, nobody is.
				if len(sub.changes) == 0 {
					// The proposal before was sent, and nothing changed here
					// is ripe: that is no other change than was remembered.
					said = s.failed[sc.ID].said
				}
				s.sendLater(sc.ID, said)
			} else {
				delete(s.failed, sc.ID)
			}
			switch {
			case err == nil && became.ID != "":
				// The head is the revision the changes became: a wait on
				// the heads waits on it.
				s.heads[sc.ID] = became.ID
			case err == nil:
			case ctx.Err() != nil:
				return err
			case became.ID != "":
				// The revision the changes became was not applied.
				current, failed = false, true
				s.applyFailed(&report, sc.ID, became, err)
				if halfLeft(err) {
					return leave()
				}
			case errors.Is(err, errLostItsPlace):
				s.log.Warn("the control plane no longer holds the commit that was sent before; the changes are sent again", "scope", sc.ID)
			default:
				s.log.Warn("changes were not published this time", "scope", sc.ID, "errorClass", telemetry.Class(err))
			}
			sent := err == nil && became.ID != ""
			if lc, _, err = survey(); err != nil {
				return err
			}
			changed = true
			if sent && !again {
				// What this turn left to be confirmed is said anew by
				// the question that follows.
				again = true
				s.unconfirmed, s.ripe, s.alone = leftAny, left[0], left[1]
				continue
			}
			// What is left, and what changed while these were sent, keeps
			// or begins its age. What was not sent for a failure or a
			// refusal is what was found before, as old as it was: it
			// waits for the interval (settled leaves nothing of it to be
			// confirmed). What was left when these were sent was left to
			// be confirmed then, at the first time some of it may go.
			s.settled(sc.ID, l, lc, current)
			break
		}
		if changed {
			if stop, err := keep(); stop {
				return err
			}
		}
		// The bundle kept of a proposal is what is sent again while its
		// answer is not known. Once no proposal waits for one it has no
		// use, and does not stay (Codex §7 of the fourth review).
		if len(l.proposals()) == 0 && sentLeft(dir) {
			if stop, err := allowed(); stop {
				return err
			}
			_ = os.Remove(filepath.Join(dir, sentFile))
		}
		report.Drift, report.Pending, report.Unsynced = lc.drift, len(lc.changes), len(lc.unsynced)
		report.Conflicts = l.conflicts()
	} else if l.RevisionID != "" {
		// The shared scope is only received: the directory is brought to
		// the revision it follows. A file that went missing is written
		// again, and what was changed here is counted and left; not while
		// a failure to write here is remembered (stalled), and failing to
		// write them is such a failure, whatever the error (a pack fetched
		// again that is refused too). The report keeps the first failure
		// of the look: a head refused in it says more.
		report.Drift = l.Drift
		if _, waits := s.stalled[sc.ID]; waits {
			// Counted, not written; the record holds the count, which a
			// look that leaves before its report reports (stateOf).
			if found, err := t.planFor(l, l.Files, l.Files, false, nil); err == nil {
				report.Drift = found.drift
				if l.Drift != found.drift {
					l.Drift = found.drift
					if stop, err := keep(); stop {
						return err
					}
				}
			}
		} else if drift, err := s.settle(ctx, dir, t, r, &l, asks.act); err == nil {
			report.Drift = drift
			if l.Drift != drift {
				l.Drift = drift
				if stop, err := keep(); stop {
					return err
				}
			}
		} else if out, no := unlessAllowed(err); no {
			return out
		} else if stale(err, l.RevisionID, "apply.failed") {
			return err
		} else if ctx.Err() != nil {
			return err
		} else {
			failed = true
			cause := causeOf(err)
			s.log.Warn("files of the revision could not be written", "scope", sc.ID, "errorClass", telemetry.Class(err), "cause", cause)
			s.writeFailed(&report, sc.ID, Revision{ID: l.RevisionID, Seq: l.Seq}, err)
			if halfLeft(err) {
				return leave()
			}
		}
	}
	report.AppliedRevisionID = l.RevisionID
	reported = true
	return s.send(ctx, report)
}

// pathAge is what a look found at a changed path (the SHA-256 of its
// content, "" for a removal) and when a look first found that.
type pathAge struct {
	digest string
	since  time.Time
	size   int64 // of the content the look read
	// stamp is the stamp of the file as the look read it (stampOf). A look
	// that finds the same content in a file that is another, or has
	// another size or modification time, found content that is not known
	// to have stayed: the file was written again, and a writer passes
	// through the same content at every save (the empty file after its
	// truncation, the first part of what it writes). Its age begins again,
	// whatever a glance read in the file in between, and also when only a
	// glance saw it so (observed). Where the inode
	// change time alone is another (the mode, the owner, the links or an
	// attribute changed, or the file was written and its modification time
	// set back before anything saw it), the file is read again, by the
	// glance that sees it so
	// (observed) and by the look, and the same content keeps its age: the
	// age rests on what was read (Codex R11-M1).
	stamp fileStamp
	// look is the look that began the age (Syncer.look). A change is
	// ripe when the look before found the same: what a look asks once
	// more after it published a part (follow) is still that look, and
	// its own first reading of a change is not a look before it.
	look uint64
}

// looks counts the looks of the process: ages are kept from one Syncer
// to the next (Memory), so the number of a look is no Syncer's own.
var looks atomic.Uint64

// need is how old a change must be to be ripe: confirmAge for a removal,
// of which nothing can be half done, unsureAge for a file (ADR-037 C).
// How a file came to its path makes no difference: a file moved there
// cannot be told from one moved there and written on with its modification
// time set back (Codex R9-M3; until 2026-12-27 a file the glances had read
// where it was before went after confirmAge).
func (s *Syncer) need(a pathAge) time.Duration {
	if a.digest == "" {
		return s.confirmAge
	}
	return max(s.confirmAge, s.unsureAge)
}

// ripeAt is when the change a is ripe: when it has been what it is for the
// time it needs.
func (s *Syncer) ripeAt(a pathAge) time.Time { return a.since.Add(s.need(a)) }

// aloneAt is when the change at p may go without the rest of its scope:
// aloneAfter it was found, and not before the changes found with it (no
// later than the part of groupWait after the quiet time) are ripe: a
// removal saved with a file written in place goes with it, not 12 s
// before it. A change found again later (one that keeps changing) holds
// nothing up. It is never later than aloneAfter for the longest need.
func (s *Syncer) aloneAt(p string, ages map[string]pathAge) time.Time {
	a := ages[p]
	at := a.since.Add(s.aloneAfter(a))
	with := a.since.Add(s.groupWait - s.confirmAge)
	for q, b := range ages {
		if q != p && !b.since.After(with) {
			at = later(at, s.ripeAt(b))
		}
	}
	return at
}

// aloneAfter is how long after a look first found it a ripe change waits
// for the other changes of its scope: groupWait, or, for one that ripens
// later than that, as long after it ripens as groupWait leaves after the
// quiet time. The wait for ripeness and groupWait overlap.
func (s *Syncer) aloneAfter(a pathAge) time.Duration {
	return max(s.groupWait, s.need(a)+s.groupWait-s.confirmAge)
}

// verdict is what an observation of a glance says of a change a look
// found: it contradicts it, it is consistent with it, or the glance did
// not see the path (unknown: the looks decide, it neither forgets nor
// confirms).
type verdict int

const (
	unknown verdict = iota
	consistent
	contradicts
)

// other says whether what was found, with the stamp of the file where one was,
// is something else than the change a: for a file, other content, another
// file, or one written again (stamp); for a removal, anything but nothing, or
// a directory at the name.
func (a pathAge) other(found string, stamp fileStamp) bool {
	switch found {
	case absent, directory:
		return a.digest != absent
	case there:
		return a.digest == absent || stamp.written != a.stamp.written
	}
	return found != a.digest || stamp.written != a.stamp.written
}

// against says what g says of the change a at path p (view.at):
// something there for a removal, nothing there for a file, no ordinary
// file, or another size, contradicts it; what the glance does not know
// there is unknown.
func (a pathAge) against(g glimpse, p string) verdict {
	o, there := g.view.at(p)
	switch {
	case there == notKnown:
		return unknown
	case a.digest == "":
		if there == something {
			return contradicts
		}
		return consistent
	case there == something && o.regular && o.size == a.size:
		return consistent
	}
	return contradicts
}

// aged brings the ages of the changes of a scope up to what a survey read
// (lc), and returns them. The same survey told twice changes nothing. (What
// contradicts an age ended it when it was read, saw.)
func (s *Syncer) aged(scopeID string, lc local) map[string]pathAge {
	now := s.now()
	was := s.ages[scopeID]
	ages := make(map[string]pathAge, len(lc.changes))
	for p, digest := range lc.changes {
		a, known := was[p]
		stamp := lc.stamps[p]
		switch {
		case !known || a.digest != digest:
			ages[p] = pathAge{digest: digest, since: now, size: int64(len(lc.content[p])), stamp: stamp, look: s.look}
			continue
		case a.stamp.written == stamp.written:
			// The very file the look before read, with the same size and
			// modification time: nobody wrote it since, or somebody set
			// the time back, and then it holds the same content all the
			// same, read again (pathAge.stamp).
			a.stamp = stamp
		default:
			// Written again since the look before, or its times changed:
			// the same content found again is not known to be content that
			// stayed. Its age begins again.
			a.since, a.stamp, a.look = now, stamp, s.look
		}
		ages[p] = a
	}
	if len(ages) == 0 {
		delete(s.ages, scopeID)
	} else {
		s.ages[scopeID] = ages
	}
	delete(s.folded, scopeID)
	return ages
}

// tree is the directory root of a scope, as every look of the Worker takes it:
// what is seen there is told (saw).
func (s *Syncer) tree(scopeID string, root *os.Root) tree {
	if s.last[scopeID] == nil {
		if s.last == nil {
			s.last = map[string]map[string]sighting{}
		}
		s.last[scopeID] = map[string]sighting{}
	}
	return tree{root: root, fault: s.fault, observe: s.observe, last: s.last[scopeID],
		saw:    func(t tree, p, found string, stamp fileStamp) { s.saw(t, scopeID, p, found, stamp) },
		listed: func(t tree, dir string, entries []fs.DirEntry, err error) { s.listed(t, scopeID, dir, entries, err) }}
}

// listed is told what a walk found in the directory dir of a scope as it lists
// it (tree.listed), and tells for every path in it with an age what that says of
// the path (saw): that nothing is there, or something else than a file, or, where
// a file was removed, that one is there again. The rest the walk tells as it
// comes to each name. So a look that fails, wherever it does, ends the ages of
// what it saw otherwise, or saw gone, and of nothing else: what it did not come
// to nobody saw, and the look that follows compares it with what the last one
// read. (Before, a look that failed ended every age of the scope: with one file
// that cannot be looked at every other time, nothing went out.)
func (s *Syncer) listed(t tree, scopeID, dir string, entries []fs.DirEntry, err error) {
	gone := errors.Is(err, fs.ErrNotExist)
	hidden := errors.Is(err, syscall.ENOTDIR) || errors.Is(err, fs.ErrPermission) && dir != "."
	if len(s.ages[scopeID]) == 0 || err != nil && !gone && !hidden {
		return
	}
	in, above := slices.Collect(maps.Keys(s.ages[scopeID])), ""
	if dir != "." {
		in, above = s.folds(scopeID)[below+dir], dir+"/"
	}
	kinds := make(map[string]fs.FileMode, len(entries))
	for _, e := range entries {
		kinds[e.Name()] = e.Type()
	}
	for _, p := range in {
		a, ok := s.ages[scopeID][p]
		if !ok {
			continue // it ended since
		}
		name, _, deeper := strings.Cut(strings.TrimPrefix(p, above), "/")
		kind, has := kinds[name]
		switch {
		case hidden, has && kind&fs.ModeSymlink != 0, has && deeper && !kind.IsDir():
			s.saw(t, scopeID, p, unsafe, fileStamp{})
		case !has:
			s.saw(t, scopeID, p, absent, fileStamp{})
		case !deeper && kind.IsDir():
			s.saw(t, scopeID, p, directory, fileStamp{})
		case !deeper && a.digest == absent:
			s.saw(t, scopeID, p, there, fileStamp{})
		}
	}
}

// saw is told all that is seen at a path of a scope, whoever looked or read
// and whatever became of what it was for (tree.saw): found is what was at the
// path p, stamp the file's. A change that was found to be something else did
// not stay, and its age ends (pathAge.other). So does that of every file below
// a name that is seen to be no directory.
//
// A file can be read under another spelling of its name than the one its
// change has (a file system that takes the two for one, and a revision that
// has the former name). That is a reading of the file all the same, where
// the two names lead to the one file; and it is none of the path it was
// read at, where the directory has no such name: a removal of the former
// name stays one.
func (s *Syncer) saw(t tree, scopeID, p, found string, stamp fileStamp) {
	ages := s.ages[scopeID]
	if len(ages) == 0 {
		return
	}
	t.saw = nil // what is asked here is compared here
	if a, ok := ages[p]; ok && a.other(found, stamp) {
		if a.digest != absent {
			delete(ages, p)
		} else if how, err := t.spellings().of(p); err != nil || how != aliased {
			delete(ages, p)
		}
	}
	by := s.folds(scopeID)
	for _, q := range by[fold(p)] {
		a, ok := ages[q]
		if !ok || q == p || a.digest == absent {
			continue
		}
		// (Where that cannot be told, it is not known to have stayed.)
		info, err := t.lstat(q)
		at := sightOf(info)
		if err != nil || a.other(at.found, at.stamp) || stamp.id != "" && at.stamp.id == stamp.id && a.other(found, stamp) {
			delete(ages, q)
		}
	}
	if found != directory {
		for _, q := range by[below+p] {
			if a, ok := ages[q]; ok && a.digest != absent {
				delete(ages, q)
			}
		}
	}
	if stamp.id == "" {
		return
	}
	// Any other name of the file read (a hard link), as the look before
	// found it there (Codex R9-M3 in round 15).
	for _, q := range s.folds(scopeID)[byID+stamp.id] {
		if a, ok := ages[q]; ok && a.digest != absent && a.stamp.id == stamp.id && a.other(found, stamp) {
			delete(ages, q)
		}
	}
}

// byID begins the keys of folds that are of a file and not of a name, below
// those of a directory above the path: no name of the directory has either.
const (
	byID  = "\x00"
	below = "\x00/"
)

// folds are the paths of the ages of a scope by their name but for its case
// (fold), by the file that was read there (byID), and by every directory above
// them (below).
// Built when a reading first asks after the ages were last set (aged); an
// age that ended since is not in ages.
func (s *Syncer) folds(scopeID string) map[string][]string {
	if by := s.folded[scopeID]; by != nil {
		return by
	}
	by := make(map[string][]string, len(s.ages[scopeID]))
	for q, a := range s.ages[scopeID] {
		k := fold(q)
		by[k] = append(by[k], q)
		if a.stamp.id != "" {
			by[byID+a.stamp.id] = append(by[byID+a.stamp.id], q)
		}
		for _, dir := range levels(q) {
			by[below+dir] = append(by[below+dir], q)
		}
	}
	if s.folded == nil {
		s.folded = map[string]map[string][]string{}
	}
	s.folded[scopeID] = by
	return by
}

// settled records what a look found of the changes of a scope and
// returns the paths that may be published now (ADR-034, decision 2):
//   - a change is ripe when the look before found the same at its path,
//     it was first found at least confirmAge ago, and it was not
//     changing while it was read (a path that was is no change: it is
//     not sent). A look that asks again after it published a part is not
//     the look after itself: what it found first, or found written
//     again, is not ripe in it however long its publication took;
//   - when every change is ripe and nothing was changing, all of them;
//   - otherwise, once one ripe change has waited groupWait for the rest, a
//     part: the ripe changes, but for the additions the revision of the
//     part would leave out by the rules about a revision as a whole, by
//     the rule survey holds the revision of all of them to (fitting; the
//     rest may be what keeps it within them: a removal, a rename), and the
//     removals that would go without them. Another content of a file the
//     revision holds is never left out. A part that is empty is none;
//   - otherwise nothing.
//
// The alone time of a change left is when it has waited groupWait; a
// ripe addition that was left out of a part (waiting) has none, and no
// look is made for it alone: it goes with the rest, or in a part once the
// revision has room for it. (It is never all that is left: were it, all
// would be ripe, and all would go.)
//
// Changes that are not published now are left to be confirmed, and ripe
// says when the first of them may be: when the directory follows the
// head (current). When it does not, an application failed: nothing may be
// published, and the look that tries again is the one at the interval,
// not a prompt one that would only fail again.
func (s *Syncer) settled(scopeID string, l ledger, lc local, current bool) map[string]bool {
	now := s.now()
	ages := s.aged(scopeID, lc)
	ripe := map[string]bool{}
	for p, a := range ages {
		if a.look != s.look && !now.Before(s.ripeAt(a)) {
			ripe[p] = true
		}
	}
	if s.found == nil {
		s.found = map[string]bool{}
	}
	clear(s.found)
	for p := range ages {
		s.found[p] = true
	}
	moving := false
	for _, why := range lc.unsynced {
		if why == whyMoving {
			moving = true
		}
	}
	var out map[string]bool
	// waiting are ripe changes that did not fit without the rest: they go
	// with the rest, not alone, and no look is made for them alone.
	waiting := map[string]bool{}
	// alone are the ripe changes that have waited for the rest as long
	// as they wait (aloneAt): each by its own time, not once one of them
	// has.
	alone := map[string]bool{}
	for p := range ripe {
		if !now.Before(s.aloneAt(p, ages)) {
			alone[p] = true
		}
	}
	// What a change that goes alone waited for (aloneAt) goes with it
	// when it is ripe, though its own time to go alone is later: the
	// changes found with it are not split by one found later (M2).
	with := map[string]bool{}
	for p := range alone {
		upTo := ages[p].since.Add(s.groupWait - s.confirmAge)
		for q := range ripe {
			if !ages[q].since.After(upTo) {
				with[q] = true
			}
		}
	}
	for q := range with {
		alone[q] = true
	}
	switch {
	case len(ripe) == len(ages) && !moving:
		out = ripe
	case len(alone) > 0:
		holds := make(map[string]bool, len(l.Files)+len(alone))
		for p := range l.Files {
			holds[p] = true
		}
		for p := range alone {
			if lc.changes[p] == "" {
				delete(holds, p)
			} else {
				holds[p] = true
			}
		}
		part := make(map[string]string, len(alone))
		for p := range alone {
			part[p] = lc.changes[p]
		}
		left := fitting(holds, part, lc.needs, func(p string) bool {
			_, held := l.Files[p]
			return alone[p] && !held
		})
		out = map[string]bool{}
		for p := range alone {
			if left[p] != "" {
				waiting[p] = true
			} else {
				out[p] = true
			}
		}
		if len(out) == 0 {
			out = nil
		}
	}
	if !current || (len(ages) == len(out) && !moving) {
		return out
	}
	// The first time at which what is left may be published: all of it
	// once the last is ripe, or one of it alone once it has waited for
	// the rest. A file that was changing is read again a quiet time on.
	var next, all time.Time
	for p, a := range ages {
		if out[p] {
			continue
		}
		all = later(all, s.ripeAt(a))
		if !waiting[p] {
			alone := s.aloneAt(p, ages)
			if next.IsZero() || alone.Before(next) {
				next = alone
			}
		}
	}
	if moving {
		all = now.Add(s.confirmAge)
	}
	s.unconfirmed = true
	s.ripe = later(s.ripe, all)
	s.alone = earlier2(s.alone, next)
	return out
}

// earlier2 is the earlier of a and b, where zero is none.
func earlier2(a, b time.Time) time.Time {
	switch {
	case a.IsZero():
		return b
	case b.IsZero():
		return a
	}
	return earlier(a, b)
}

// observed is told every glance of the directories, with what it found
// changed in the owner's own scope since the glance before (by path; keys
// that are no path are ignored: what they stand for is in g.view). A
// change a look found keeps its age unless the glance contradicts it
// (against), whatever the glance before saw there: a look may have found
// it between the two, and the writer undone it before either. One the
// glance saw changed and is consistent with keeps it only when it is the
// very file the look read, with the modification time it had then (else it
// was written, or somebody set its time: whatever it holds now, and
// whatever its time is by the next look, what the look found is not known
// to have stayed: Codex R9-M3 in round 12), and when that file still holds what the look found, read as a look reads it, and did not
// change while it was read: its mode or an attribute alone changed. One whose
// path the glance does not know (view.at) keeps it, unread: the next
// looks read it again.
//
// So the age of a file rests on what the Worker read: the same content
// in a file it did not see written. What it does not see is content that
// came and went again between two readings with the modification time set
// back before either (ADR-037 C, what remains).
func (s *Syncer) observed(g glimpse, changed map[string]string) {
	for _, ages := range s.ages {
		for p, a := range ages {
			switch a.against(g, p) {
			case contradicts:
				delete(ages, p)
			case consistent:
				if _, ok := changed[p]; !ok {
					continue
				}
				o, _ := g.view.at(p)
				if a.digest != "" && o.stamp.written != a.stamp.written || !s.holds(p, a) {
					delete(ages, p)
				}
			}
		}
	}
}

// unwatched drops the ages of the files that are not, by the first glance
// g of a Run, exactly as the look that found them left them: nothing read
// them while nobody watched, however long that was.
func (s *Syncer) unwatched(g glimpse) {
	for _, ages := range s.ages {
		for p, a := range ages {
			if o, there := g.view.at(p); a.digest != "" && (there != something || o.stamp.all != a.stamp.all) {
				delete(ages, p)
			}
		}
	}
}

// holds says whether the file at p of the owner's directory is what a look
// found there, the change a: it holds the same, everything seen of it
// meanwhile is of the file that look read (pathAge.other), and it had the same
// size, mode and times before and after it was read. What cannot be opened or read, a link, something that is no
// ordinary file, or a file larger than one of a revision may be holds
// nothing.
func (s *Syncer) holds(p string, a pathAge) bool {
	top, err := openReal(nil, s.o.SyncDir)
	if err != nil {
		return false
	}
	defer top.Close()
	root, err := openReal(top, kindDirs["user"])
	if err != nil {
		return false
	}
	defer root.Close()
	stayed := true
	t := tree{root: root, saw: func(_ tree, at, found string, stamp fileStamp) {
		if at == p && a.other(found, stamp) {
			stayed = false
		}
	}}
	before := stamp(t, p)
	sum, _, err := t.measure(p)
	if s.fault != nil {
		// Tests change the file here, while it is read.
		_ = s.fault("hold", p)
	}
	return err == nil && sum != unsafe && sum == a.digest && before != "" && stamp(t, p) == before && stayed
}

// stamp is what the file system tells of the file at p without reading
// it, "none" when there is none and "" when it cannot tell.
func stamp(t tree, p string) string {
	info, err := t.lstat(p)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "none"
	case err != nil:
		return ""
	}
	return fmt.Sprintf("%v %d %d%s", info.Mode(), info.Size(), info.ModTime().UnixNano(), inode(info))
}

// errUnfinished is why a look leaves a scope alone whose application did
// not end and could not be undone: it is undone again at its time.
var errUnfinished = errors.New("configsync: an application that did not end waits to be undone")

// refusedByVerification says whether err is a refusal of a revision
// itself, by its verification (its signature, its manifest, its files):
// what advance remembers in l.Refused. Every other failure of an
// application, typed (apply.changed_meanwhile, apply.not_undone) or not,
// is a failure to write here: the scope's memory of it (stall) holds it.
// Each failure is held by exactly one of the two.
func refusedByVerification(err error) bool {
	rule := ruleOf(err)
	return rule != "" && !strings.HasPrefix(rule, "apply.")
}

// applyFailed reports that head could not be applied to the directory of
// scopeID, and remembers it: a refusal by verification is in l.Refused
// (advance), met again at every look; anything else in the scope's
// memory (stall). (A refusal in that memory would be renewed at every
// look, and the files of the revision followed would never be written
// again.) It is the one place for both applications: of a head a listing
// named, and of the revision a publication became. Only the Worker's own
// context ending is no failure; an operation that ran out of its own time
// is.
func (s *Syncer) applyFailed(report *Report, scopeID string, head Revision, err error) {
	s.fail(report, scopeID, head, err)
	if !refusedByVerification(err) {
		s.stall(scopeID, head.ID, appliedRule(err))
	}
}

// appliedRule is the rule a failed application of a revision is
// remembered by: the one err names, apply.failed for none.
func appliedRule(err error) string {
	if rule := ruleOf(err); rule != "" {
		return rule
	}
	return "apply.failed"
}

// writeFailed reports that files of the revision followed (rev) could not
// be written into the directory of scopeID, when they are placed or
// written again, and remembers it (stall), whatever the error: nothing
// else remembers it (no head is refused). It is reported as apply.failed
// whatever rule the error names (a pack of the revision refused when it
// was fetched again, say): the revision was judged when it was applied,
// and this is a failure to write it here, tried again at its time. The
// rule, or the class of the error, is in the log.
func (s *Syncer) writeFailed(report *Report, scopeID string, rev Revision, err error) {
	class := ruleOf(err)
	if class == "" {
		class = telemetry.Class(err)
	}
	s.failAs(report, scopeID, rev, "apply.failed", class, causeOf(err))
	s.stall(scopeID, rev.ID, "apply.failed")
}

// stall remembers that writing into the directory of scopeID failed, for
// the revision id, by the rule reason: until retryAfter from the start of
// this look.
func (s *Syncer) stall(scopeID, id, reason string) {
	s.stalled[scopeID] = stalledHead{head: id, reason: reason, until: s.began.Add(s.retryAfter)}
}

// stalledHead is the revision a failure to write was of, by which rule,
// and when the memory of it ends.
type stalledHead struct {
	head, reason string
	until        time.Time
}

// unfinished is the revision an application left unfinished in dir was
// of: the one its journal names; for a journal that names none (an older
// Worker wrote it), the head listed now; with no head, the revision
// applied.
func unfinished(dir string, sc Scope, l ledger) string {
	j, _ := loadJournal(dir)
	switch {
	case j != nil && j.ToRevision != "":
		return j.ToRevision
	case sc.Head != nil:
		return sc.Head.ID
	}
	return l.RevisionID
}

// refusedNow reports whether head is refused at this look: the record
// holds a refusal of everything it is judged from now (statement, with
// keys) and the refusal is within its retry time. advance then answers
// with it and does not judge the head again.
func (s *Syncer) refusedNow(l ledger, head Revision, keys map[string]ed25519.PublicKey) bool {
	r := l.Refused
	if r == nil || r.Statement != statement(head, keys[head.KeyID]) {
		return false
	}
	age := s.now().Sub(r.At)
	return age >= 0 && age < refusalRetry
}

// failedAsItIs makes report say, while st is remembered, what the state of
// the scope says at this look. A failure of applying the head listed now
// is the report whatever is said of that head now: the directory is
// between revisions, and that is what is to be acted on. (The head is not
// the revision applied then: a head that names the revision applied, with
// its commit or with another, is never applied, and a failure remembered
// of that revision is of writing its files again.) Else the head refused
// by verification when it is refused now (refusedNow, by the keys of the
// look); a refusal that no longer holds (what it was judged from changed,
// or it is older than its retry time) is not the report: the head was
// judged again, or will be. Else the failure remembered. (A failure found
// earlier in this look stays the report's: Report.failed.)
func (s *Syncer) failedAsItIs(report *Report, sc Scope, l ledger, st stalledHead, keys map[string]ed25519.PublicKey) {
	if h := sc.Head; h != nil {
		applied := h.ID == l.RevisionID
		ofTheHead := st.head == h.ID && !applied
		if !ofTheHead && !(applied && h.GitCommit == l.GitCommit) && s.refusedNow(l, *h, keys) {
			s.fail(report, sc.ID, *h, refuse(l.Refused.Reason))
			return
		}
	}
	report.failed(st.head, st.reason)
}

// stateOf is the report of a scope while st is remembered, of a look that
// leaves the scope before its report is made: what the record l says
// (the revision applied, the counts and conflicts it holds), failed as
// the state says (failedAsItIs).
func (s *Syncer) stateOf(sc Scope, l ledger, st stalledHead, keys map[string]ed25519.PublicKey) Report {
	r := Report{ScopeID: sc.ID, AppliedRevisionID: l.RevisionID, Drift: l.Drift, Pending: l.Pending, Unsynced: l.Unsynced, Conflicts: l.conflicts()}
	s.failedAsItIs(&r, sc, l, st, keys)
	return r
}

// send sends report unless it is the one that last arrived for its
// scope, and remembers it once it arrived. It is the one place a report
// of a scope is sent.
func (s *Syncer) send(ctx context.Context, report Report) error {
	if report.ScopeID == "" {
		return nil
	}
	if !report.Failed {
		// The failure is over: the same one, should it come back, is
		// logged again.
		delete(s.logged, report.ScopeID)
	}
	if report.Failed && report.FailedRevisionID == "" {
		// A failure that names no revision is no report the Control
		// Plane takes; not sent.
		s.log.Error("a failure names no revision; it is not reported", "scope", report.ScopeID, "reasonCode", report.Reason)
		return nil
	}
	if last, ok := s.sent[report.ScopeID]; ok && reflect.DeepEqual(last, report) {
		return nil
	}
	if err := s.o.Source.Report(ctx, report); err != nil {
		// It may have arrived all the same (the answer was lost): what
		// arrived is not known, and the next report is sent whatever it
		// is.
		delete(s.sent, report.ScopeID)
		return fmt.Errorf("configsync: report: %w", err)
	}
	s.sent[report.ScopeID] = report
	return nil
}

// failure is what the log said of a revision that was not applied: which
// revision, by which rule, and for a failure that is no judgement of the
// revision, of which class and which cause (causeOf).
type failure struct{ revision, rule, class, cause string }

// fail makes report say that head was not applied, and why, unless the
// report already says something of this scope failed in this look: the
// first failure is the report (a head refused says more than the files of
// the revision before it that could not be written). It is logged
// once, not at every look for as long as it lasts, and again when the
// cause becomes another: the runbook reads the cause from this line. What
// was logged is remembered here and not read from the last report that
// arrived: with the network down the report does not arrive, and the line
// would be written at every look.
func (s *Syncer) fail(report *Report, scopeID string, head Revision, err error) {
	rule, class := ruleOf(err), ""
	if rule == "" {
		// Not a judgement of the revision: the disk, git. It is
		// remembered (stalled) and tried again at its time.
		rule, class = "apply.failed", telemetry.Class(err)
	}
	s.failAs(report, scopeID, head, rule, class, causeOf(err))
}

// failAs is fail with the rule the report names, and the class and the
// cause the log names (class "" for a refusal, which the log names by its
// rule).
func (s *Syncer) failAs(report *Report, scopeID string, head Revision, rule, class, cause string) {
	if !report.failed(head.ID, rule) {
		return
	}
	now := failure{revision: head.ID, rule: rule, class: class, cause: cause}
	if s.logged[scopeID] == now {
		return
	}
	s.logged[scopeID] = now
	if class != "" {
		s.log.Warn("a revision was not applied", "scope", scopeID, "seq", head.Seq, "errorClass", class, "cause", cause)
	} else {
		s.log.Warn("a revision was refused", "scope", scopeID, "seq", head.Seq, "rule", rule)
	}
}

// failed makes r say that revision id failed, for reason, unless it
// already says something failed: the first failure of a look is its
// report. It says whether it did.
func (r *Report) failed(id, reason string) bool {
	if r.Failed {
		return false
	}
	r.Failed, r.FailedRevisionID, r.Reason = true, id, reason
	return true
}

// conflicts lists, for the report to the Control Plane, the conflicts of l
// by path, and, of the owner's own scope, the paths that wait for the user
// as that report can name them (reportable). What a person is shown is
// more: every path that waits (shown).
func (l ledger) conflicts() []Conflict {
	var waiting []Conflict
	if l.Kind == "user" {
		waiting = l.reportable()
	}
	if len(l.Conflicts) == 0 && len(waiting) == 0 {
		return nil
	}
	out := make([]Conflict, 0, len(l.Conflicts)+len(waiting))
	for p, c := range l.Conflicts {
		// Mine is what was read last. Where that is what the revision has and
		// the file cannot be read now, the contract has no way to say it: the
		// path is among those not sent (unsynced).
		if c.Mine != c.Theirs {
			out = append(out, Conflict{Path: p, Base: c.Base, Mine: c.Mine, Theirs: c.Theirs})
		}
	}
	out = append(out, waiting...)
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// errLostItsPlace is why a commit that was sent before is not published: the
// Control Plane does not find it. The changes go as another one (sendAnew).
var errLostItsPlace = errors.New("configsync: publish: the commit does not wait at the control plane any more")

// publish sends the changes of lc as a commit on the revision l follows
// and, when the Control Plane made it the next revision, follows that one
// like any other: fetched from the Control Plane and verified. said is
// the statement of the changes. An error that is a refusal names the
// revision the changes became, in failed.
func (s *Syncer) publish(ctx context.Context, dir string, t tree, r repo, l *ledger, lc local, said string, keys map[string]ed25519.PublicKey) (failed Revision, err error) {
	// A refusal of who sends (forbidden) is of this PC sending to the
	// scope at all, whatever the commit: while the directory holds the
	// same changes on the same revision (said, which no time is part of),
	// nothing is sent on either way below, and nothing is built to be
	// sent (ADR-016 decision 3, ADR-037 B 3). Other changes there try
	// again at once, and find out whether the owner may publish again (N3).
	if rp := l.RefusedProposal; rp != nil && rp.Rule == forbidden && s.heldBack(*rp, said) {
		return Revision{}, nil
	}
	// What was sent before and not answered is settled first: while the
	// head is the revision it was made on, the last of it is sent again,
	// as the same commit, whatever the directory holds now; nothing new
	// is made until an answer says what became of it (ADR-037 B).
	//
	// Not when a path it changes waits for the user since (Codex R4-H6):
	// the proposal stays written down (an earlier sending may have landed,
	// and the revision applied next tells: accepted), and it is not sent
	// again. What else was changed here goes as a proposal of its own,
	// which holds for that path what the revision has.
	//
	// And not when its date is fifty minutes ago, or the Control Plane does
	// not find it (goesAgain): it stays written down in the same way, and
	// what the directory holds then goes as another commit. A Control Plane
	// that fails on that one commit alone keeps this PC from publishing for
	// no longer (ADR-037 B 9). Once maxUnanswered were not answered, the last
	// is sent on.
	if last, again := s.toSettle(l); again && !maps.Equal(last.Changes, lc.changes) {
		if bundle, ok := sentBundle(dir, last.Commit); ok {
			return s.resend(ctx, dir, t, r, l, last, bundle, said, keys)
		}
	}
	if len(lc.changes) == 0 {
		return Revision{}, nil
	}
	if rp := l.RefusedProposal; rp != nil {
		if s.heldBack(*rp, said) {
			return Revision{}, nil
		}
		l.RefusedProposal = nil
	}
	// What a failure below leaves of l is what it was (M3): the
	// proposal is written down only once its bundle is kept.
	wasUnanswered, wasProposed := slices.Clone(l.Unanswered), l.Proposed
	// lost: no bundle of a proposal is kept to be sent again (a ledger of
	// an older Worker, which kept none, or the file went or cannot be
	// read). Only then does the limit stop a new proposal (below).
	lost := !keptBundle(dir)
	// What was sent before and not answered stays (ledger.Unanswered):
	// until a revision is applied, any of it may still be published.
	// The same changes sent again are the same commit, made at the same
	// time, and stay one proposal.
	if l.Proposed != nil {
		l.Unanswered, l.Proposed = append(l.Unanswered, *l.Proposed), nil
	}
	var at int64
	for _, p := range slices.Backward(l.Unanswered) {
		if maps.Equal(p.Changes, lc.changes) {
			if s.goesAgain(l, p) {
				at = p.At
			}
			break
		}
	}
	if at == 0 && lost && len(l.Unanswered) >= maxUnanswered {
		// Only the last proposal is ever sent again (above). When it
		// cannot be because it waits for the user (Codex R4-H6), or
		// because a later one replaced its bundle and was answered (a
		// refusal of what it holds), a new one is made: kept with its
		// bundle first, it is the last, sent again until an answer, and
		// nothing more is made meanwhile. One event, one proposal; the
		// limit does not stop it (Codex R5-M3, and its follow-up: the
		// ones before the last are never sent again, waiting or not).
		// What the limit stops is the case it was set for (ADR-037 B5):
		// no bundle is kept at all, so that every look would make
		// another. None is let go to make room: nothing
		// new is sent until one of them is known to be in the line of
		// the head or no longer able to be published (a revision
		// applied, an answer).
		if !s.crowded[l.ScopeID] {
			s.crowded[l.ScopeID] = true
			s.log.Warn("changes are not sent: proposals sent before were not answered", "scope", l.ScopeID, "proposals", len(l.Unanswered))
		}
		return Revision{}, nil
	}
	delete(s.crowded, l.ScopeID)
	// earlier says that the commit made was sent before, unanswered.
	earlier := false
	refuseAll := func(rule string) error {
		if earlier && rule == forbidden && l.Proposed != nil {
			// The Control Plane asks who sends before it looks at the
			// head: a sending refused so says nothing of an earlier one,
			// which may have landed (H6). It stays.
			l.Unanswered = append(l.Unanswered, *l.Proposed)
		}
		// A refused proposal is no part of what came before (sentFrom).
		// What is held back is the statement of the changes on their
		// revision, whichever rule refused them and on either way of
		// sending (heldBack): not the commit, which is another at every
		// second it is built again (Codex R4-M7, Claude R4-L1).
		l.RefusedProposal, l.Proposed = &refusedProposal{Statement: said, Rule: rule, At: s.now().UTC()}, nil
		s.log.Warn("changes were refused", "scope", l.ScopeID)
		return l.save(dir)
	}
	made, err := s.propose(ctx, dir, r, *l, lc, at)
	if errors.Is(err, gitexec.ErrOutputLimit) {
		// The pack alone is more than git is let to write here.
		err = refuse("publish.too_large")
	}
	if rule := ruleOf(err); rule != "" {
		return Revision{}, refuseAll(rule)
	}
	if err != nil {
		l.Unanswered, l.Proposed = wasUnanswered, wasProposed
		return Revision{}, err
	}
	// Written down before it is sent: the answer may not arrive, and the
	// commit may be the head all the same. Its bundle is kept first, to be
	// sent again while the answer is not known: where it cannot be, the
	// proposal is not written down, nothing is sent, and l is as it was
	// (M3).
	if err := keepSent(dir, made.bundle); err != nil {
		l.Unanswered, l.Proposed = wasUnanswered, wasProposed
		return Revision{}, fmt.Errorf("configsync: keep the proposal: %w", err)
	}
	earlier = slices.ContainsFunc(l.Unanswered, func(p proposed) bool { return p.Commit == made.commit })
	l.Unanswered = slices.DeleteFunc(l.Unanswered, func(p proposed) bool { return p.Commit == made.commit })
	l.Proposed = &proposed{Commit: made.commit, Changes: lc.changes, At: made.at}
	if err := l.save(dir); err != nil {
		return Revision{}, err
	}
	answer, err := s.offer(ctx, l, *l.Proposed, made.bundle)
	switch {
	case err != nil:
		return Revision{}, fmt.Errorf("configsync: publish: %w", err)
	case answer.Revision != nil:
		s.log.Info("changes were published", "scope", l.ScopeID, "seq", answer.Revision.Seq, "changes", len(lc.changes))
		return *answer.Revision, s.advance(ctx, dir, t, r, l, *answer.Revision, keys)
	case earlier && s.lostItsPlace(l, answer):
		// No refusal: it kept the date it had when it first came, so it can
		// be the one that has waited longest, and one upload between its own
		// and this is enough to have it forgotten.
		return Revision{}, errLostItsPlace
	case answer.ParentMismatch:
		// The scope moved on. The next look follows it and tries again:
		// soon (Run), not at the interval.
		// The head is not the revision it was made on. That may be
		// because this very commit, or one sent before and not answered
		// (Unanswered), became the head on an earlier sending: the
		// revision applied next tells (accepted), and then none of them
		// is kept. One that is not in its line is no part of what came
		// before (sentFrom).
		s.mismatched, s.mismatchedOn = true, l.RevisionID
		return Revision{}, l.save(dir)
	}
	// Refused. A file that is named and is one of the changes is left
	// out from now on, for as long as it holds this content; the rest is
	// sent again at the next look. Anything else is about the whole.
	named := 0
	for _, v := range answer.Violations {
		if sum := lc.changes[v.Path]; sum != "" {
			if l.RefusedFiles == nil {
				l.RefusedFiles = map[string]refusedFile{}
			}
			if _, already := l.RefusedFiles[v.Path]; !already && reasonText.MatchString(v.Rule) {
				l.RefusedFiles[v.Path] = refusedFile{SHA256: sum, Rule: v.Rule}
				named++
			}
		}
	}
	if named == 0 {
		rule := "publish.rejected"
		if len(answer.Violations) > 0 && reasonText.MatchString(answer.Violations[0].Rule) {
			rule = answer.Violations[0].Rule
		}
		return Revision{}, refuseAll(rule)
	}
	s.log.Warn("files were refused and are left out", "scope", l.ScopeID, "files", named)
	l.Proposed = nil
	return Revision{}, l.save(dir)
}

// forbidden is the rule of a refusal the Control Plane gives before it
// looks at the head or at the commit: the owner may not publish to the
// scope, or it is gone (internal/worker/config.go).
const forbidden = "publish.forbidden"

// heldBack says whether the refusal rp holds back the changes of the
// statement said (statementOf: the changes of the directory and the commit
// they are made on) now: it is of that statement, and within its retry
// time. It is the one identity of "the same refused changes", for every
// rule and on both ways of sending (publish, resend). Nothing that changes
// when the same changes are built again is part of it: a commit says when
// it was made, and one built a second later is another commit.
func (s *Syncer) heldBack(rp refusedProposal, said string) bool {
	age := s.now().Sub(rp.At)
	return rp.Statement == said && age >= 0 && age < refusalRetry
}

// keepSent keeps the bundle of a proposal (sentFile), durably. What stands
// at that name and is no file the Worker can replace (a directory) is
// moved aside first, not deleted (M3).
func keepSent(dir string, bundle []byte) error {
	at := filepath.Join(dir, sentFile)
	if info, err := os.Lstat(at); err == nil && !info.Mode().IsRegular() {
		if err := os.Rename(at, at+".aside-"+strconv.FormatInt(time.Now().UnixNano(), 10)); err != nil {
			return err
		}
	}
	return keyfile.Replace(at, bundle)
}

// sentLeft says whether a bundle kept of a proposal (sentFile) is there, as a
// file. One that cannot be looked at is not removed.
func sentLeft(dir string) bool {
	info, err := os.Lstat(filepath.Join(dir, sentFile))
	return err == nil && info.Mode().IsRegular()
}

// keptBundle says whether a bundle of a proposal is kept (sentFile) and
// can be read: the one of the newest proposal this Worker made.
func keptBundle(dir string) bool {
	raw, err := keyfile.Read(filepath.Join(dir, sentFile))
	if err != nil {
		return false
	}
	_, _, found := bytes.Cut(raw, []byte("\n\n"))
	return found
}

// sentBundle is the bundle kept of the proposal commit, when it is the one
// kept (sentFile).
func sentBundle(dir, commit string) ([]byte, bool) {
	raw, err := keyfile.Read(filepath.Join(dir, sentFile))
	if err != nil {
		return nil, false
	}
	header, _, found := bytes.Cut(raw, []byte("\n\n"))
	if !found {
		return nil, false
	}
	for _, line := range strings.Split(string(header), "\n") {
		if id, _, _ := strings.Cut(line, " "); id == commit {
			return raw, true
		}
	}
	return nil, false
}

// resend sends last, the proposal sent last and not answered, again as
// the same commit, while the head is the revision it was made on. An
// answer settles it: published (the head is that commit now), the head
// moved (the next look follows it, and tells by its line which proposal
// landed), or refused by what it holds. A refusal of who sends says
// nothing of an earlier sending, and nothing is dropped then; it is not
// sent again for a while (refusalRetry) while the directory holds the
// changes of the statement said (publish holds it back before it comes
// here: heldBack). With no answer, nothing new is sent: the next look
// sends it again.
func (s *Syncer) resend(ctx context.Context, dir string, t tree, r repo, l *ledger, last proposed, bundle []byte, said string, keys map[string]ed25519.PublicKey) (Revision, error) {
	answer, err := s.offer(ctx, l, last, bundle)
	switch {
	case err != nil:
		return Revision{}, fmt.Errorf("configsync: publish: %w", err)
	case answer.Revision != nil:
		s.log.Info("changes were published", "scope", l.ScopeID, "seq", answer.Revision.Seq, "changes", len(last.Changes))
		return *answer.Revision, s.advance(ctx, dir, t, r, l, *answer.Revision, keys)
	case s.lostItsPlace(l, answer):
		return Revision{}, errLostItsPlace // as in publish
	case answer.ParentMismatch:
		s.mismatched, s.mismatchedOn = true, l.RevisionID
		return Revision{}, l.save(dir)
	}
	for _, v := range answer.Violations {
		if v.Rule == forbidden {
			l.RefusedProposal = &refusedProposal{Statement: said, Rule: forbidden, At: s.now().UTC()}
			s.log.Warn("changes were refused", "scope", l.ScopeID)
			return Revision{}, l.save(dir)
		}
	}
	// Refused for what it holds: the Control Plane judges that only
	// after it found the head to be the commit's parent, and it judges
	// the same bytes by the same rules. No sending of this commit lands.
	if l.Proposed != nil && l.Proposed.Commit == last.Commit {
		l.Proposed = nil
	}
	l.Unanswered = slices.DeleteFunc(l.Unanswered, func(p proposed) bool { return p.Commit == last.Commit })
	s.log.Warn("changes sent before were refused", "scope", l.ScopeID)
	return Revision{}, l.save(dir)
}

// reasonText is what a rule of the Control Plane looks like. The rules of
// its secret scan are named by the scanner, with hyphens.
var reasonText = regexp.MustCompile(`^[a-z][a-z0-9_.-]{0,63}$`)

// advance applies head in place of the revision of l and makes l say so.
// A refusal of the revision itself is remembered in l, so that the same
// head is not fetched and judged again at every look; a failure to apply
// it is remembered by the caller (applyFailed: stalled), and tried again
// at its time.
func (s *Syncer) advance(ctx context.Context, dir string, t tree, r repo, l *ledger, head Revision, keys map[string]ed25519.PublicKey) error {
	said := statement(head, keys[head.KeyID])
	if s.refusedNow(*l, head, keys) {
		return refuse(l.Refused.Reason)
	}
	next, err := s.apply(ctx, dir, t, r, l, head, keys)
	if errors.Is(err, errStateReread) {
		// The run of the application stopped, and what it left was taken
		// up from the disk: l is the record as the disk has it now, and
		// next, made before, is not used. Whether head is applied is what
		// that record says (an error that came after the record was
		// written does not undo it: Codex R5-H4).
		if ruleOf(err) != "apply.not_undone" && l.RevisionID == head.ID && l.GitCommit == head.GitCommit {
			cause := causeOf(err)
			s.log.Warn("a revision was applied, and an error followed its record", "scope", l.ScopeID, "seq", head.Seq, "errorClass", telemetry.Class(err), "cause", cause)
			r.keepOnly(l.Pack)
			return nil
		}
		return err
	}
	if rule := ruleOf(err); refusedByVerification(err) {
		// What was fetched of it is not kept.
		switch {
		case l.RevisionID == "":
			r.keepOnly()
		case l.Pack != "":
			r.keepOnly(l.Pack)
		}
		l.Refused, l.Fetched = &refused{RevisionID: head.ID, Statement: said, Reason: rule, At: s.now().UTC()}, nil
		if saveErr := l.save(dir); saveErr != nil {
			return saveErr
		}
	}
	if err != nil {
		return err
	}
	*l = next
	return nil
}

func (s *Syncer) apply(ctx context.Context, dir string, t tree, r repo, l *ledger, head Revision, keys map[string]ed25519.PublicKey) (ledger, error) {
	hash, err := s.verify(head, *l, keys)
	if err != nil {
		return ledger{}, err
	}
	// The pack the revision is known to be in, if the repository still
	// has it there whole.
	pack := ""
	switch {
	case l.Fetched != nil && l.Fetched.GitCommit == head.GitCommit:
		pack = l.Fetched.Pack
	case l.GitCommit == head.GitCommit:
		pack = l.Pack
	}
	if pack != "" {
		if whole, err := r.whole(ctx, head.GitCommit, pack); err != nil {
			return ledger{}, err
		} else if !whole {
			pack = ""
		}
	}
	fetchedNow := pack == ""
	if fetchedNow {
		raw, err := s.o.Source.Fetch(ctx, l.ScopeID, head.GitCommit, maxPackBytes)
		if err != nil {
			return ledger{}, fmt.Errorf("configsync: fetch: %w", err)
		}
		if pack, err = r.ingest(ctx, raw); err != nil {
			return ledger{}, err
		}
		// Which pack holds the revision is written down at once: an
		// application that fails now is tried again without fetching.
		l.Fetched = &fetched{GitCommit: head.GitCommit, Pack: pack}
		if err := l.save(dir); err != nil {
			return ledger{}, err
		}
	}
	files, err := r.files(ctx, head.GitCommit, hash, head.PolicyVersion)
	if err != nil {
		return ledger{}, err
	}
	if fetchedNow {
		// The revision could be read, but perhaps only with what the
		// repository had before. It must be in its own pack whole: the
		// other packs are removed once it is applied.
		if whole, err := r.whole(ctx, head.GitCommit, pack); err != nil {
			return ledger{}, err
		} else if !whole {
			return ledger{}, refuse("pack.incomplete")
		}
	}
	next := l.carry()
	next.RevisionID, next.Seq, next.GitCommit, next.Pack = head.ID, head.Seq, head.GitCommit, pack
	next.Files = make(map[string]string, len(files))
	blobOf := map[string]string{} // SHA-256 to blob id, of the new revision
	for path, f := range files {
		next.Files[path] = f.sha256
		blobOf[f.sha256] = f.blob
	}
	own := l.Kind == "user"
	took, err := s.accepted(ctx, r, *l, head)
	if err != nil {
		return ledger{}, err
	}
	found, err := t.planFor(*l, sentFrom(*l, took), next.Files, own, l.Unplaced)
	if err != nil {
		return ledger{}, err
	}
	changes, merged := found.changes, map[string][]byte{}
	// A commit that was sent is of no use once the scope has moved: it is
	// in the line of head (took), or it can no longer be published (the
	// Control Plane takes a commit only on the head it was made on).
	next.Proposed, next.Unanswered = nil, nil
	if own {
		// What was changed here and there (ADR-016, decisions 6 and 7).
		// What is held stays held: a revision does not say what is here.
		// The look that follows ends it where it read the file (survey).
		// Its file may have another name by now: the revision's is put at none of them
		// (plan). What has it now the look says, in the save that also says what
		// that means for the files that are gone (goesOver; M21-1, review round 22).
		next.Held, next.Conflicts, next.Unplaced = map[string]bool{}, map[string]conflict{}, map[string]bool{}
		maps.Copy(next.Held, l.Held)
		// A file that cannot be put in place is not in the directory:
		// the next look at it says what became of it. (One that was
		// not placed before is written now, conflicts, or is blocked
		// again.)
		for p := range found.blocked {
			next.Unplaced[p] = true
		}
		for p := range found.stray {
			// A file that was here where the platform never put its
			// own, and the revision has none now: nobody asked for it
			// to be published. It may be what was removed elsewhere.
			if _, conflicting := l.Conflicts[p]; !conflicting {
				next.hold(p)
			}
		}
		// One that both sides changed again is judged below. Of the rest the
		// other side is what the revision has now, in the same record: the
		// look that follows, which ends one that is over (survey), may fail,
		// and a person decides by what the record says (Codex R16-H1).
		for p, c := range l.Conflicts {
			if found.blocked[p] && l.speaks(p) {
				next.hold(p) // no longer in conflict with a removal: the look says with what
				continue
			}
			c.Theirs = next.Files[p]
			next.Conflicts[p] = c
		}
		who := t.whoWaits(l)
		for _, b := range found.both {
			before, conflicting := l.Conflicts[b.path]
			mergeable := !conflicting && !b.respelled && !l.Held[b.path] && b.now != absent && b.was != absent && b.want != absent
			if _, sent := took.changes()[b.path]; sent {
				// What both started from is what this PC sent, which
				// the Worker does not hold as a revision's file: the
				// lines are not joined, both sides are kept as a
				// conflict (ADR-016 decision 7).
				mergeable = false
			}
			if mergeable {
				into, content, err := s.merge(ctx, dir, t, r, *l, b, blobOf[b.want], who)
				if err != nil {
					return ledger{}, err
				}
				switch {
				case into == "":
					mergeable = false
				case into == b.now:
					// What is here holds what the revision changed.
				default:
					changes = append(changes, change{Path: b.path, Before: b.now, After: into})
					if into != b.want {
						merged[into] = content
					}
				}
			}
			if !mergeable {
				c := conflict{Base: b.was, Mine: b.now, Theirs: b.want}
				if conflicting {
					// It began with what both sides started from then.
					c.Base = before.Base
				}
				next.Conflicts[b.path] = c
			}
		}
	}
	if err := s.change(ctx, dir, t, r, l, next, changes, blobOf, merged); err != nil {
		// A path that ended uncertain is marked in l already (change).
		return ledger{}, err
	}
	// The packs of other revisions are no longer needed.
	r.keepOnly(next.Pack)
	// The revision is the one followed from now on. A path that waits for
	// the user was left as it is, whatever the revision has for it: the
	// line says how many, and the status which (shown).
	s.log.Info("a revision was applied", "scope", l.ScopeID, "seq", head.Seq, "changes", len(changes),
		"conflicts", len(next.Conflicts), "uncertain", len(next.waiting()))
	return next, nil
}

// sentFrom is what the directory is judged against when it is to follow
// a revision (ADR-037 B): the files of the revision l follows, but, when
// a proposal this Worker sent and saw no answer to (l.Proposed or
// l.Unanswered: written down before it was sent) was taken (accepted: the
// revision to follow is it or was made on it), what it sent of each path
// it changed. That is what the
// directory held there when it was read, and what the revisions after it
// were made on: what is there now, if it is something else, was saved
// here since (the content of the revision before included, or a file made
// again that was sent as removed). It is a change of this PC, to send
// next, or, where a revision since changed the same path, a change of both
// (ADR-016 decision 7). A proposal that was not taken, or of which the
// Worker cannot tell, is no part of what came before: the revision l
// follows is.
func sentFrom(l ledger, taken *proposed) map[string]string {
	if taken == nil {
		return l.Files
	}
	base := make(map[string]string, len(l.Files))
	maps.Copy(base, l.Files)
	for p, sum := range taken.Changes {
		if sum == absent {
			delete(base, p)
		} else {
			base[p] = sum
		}
	}
	return base
}

// accepted returns the proposal of l (l.proposals) that is in the line of
// revisions head ends, nil for none: its commit is head's, or one of the
// commits head was made on, after the revision l follows. At most one can
// be: all were made on that revision, and the Control Plane takes one
// commit on a revision. That is told from the commits themselves (each
// names the one it was made on, and its id is the hash of what it says),
// not from what the files hold: a proposal the Control Plane refused
// never is; one whose answer was lost, or that met a head that had moved
// on after an earlier sending of it or another had landed, may be. The commits between are fetched when
// the repository does not have them: head.Seq - l.Seq - 1 of them at the
// most, and only while a proposal's answer is not known.
func (s *Syncer) accepted(ctx context.Context, r repo, l ledger, head Revision) (*proposed, error) {
	sent := l.proposals()
	if len(sent) == 0 {
		return nil, nil
	}
	which := func(commit string) *proposed {
		for i := range sent {
			if sent[i].Commit == commit {
				return &sent[i]
			}
		}
		return nil
	}
	if p := which(head.GitCommit); p != nil {
		return p, nil
	}
	at := head.GitCommit
	for seq := head.Seq; seq > l.Seq+1; seq-- {
		parent, err := s.parentOf(ctx, r, l.ScopeID, at)
		if err != nil {
			// Not known now: the application is tried again, and the
			// answer with it. A refusal of a commit under the head is no
			// refusal of the head.
			return nil, fmt.Errorf("configsync: read the revisions under the head: %v", err)
		}
		if p := which(parent); p != nil {
			return p, nil
		}
		if parent == "" || parent == l.GitCommit {
			return nil, nil
		}
		at = parent
	}
	return nil, nil
}

// parentOf returns the commit commit was made on ("" for none), fetching
// the revision of the scope it is when the repository does not have it.
func (s *Syncer) parentOf(ctx context.Context, r repo, scopeID, commit string) (string, error) {
	if !gitexec.IsObjectID(commit) {
		return "", errors.New("configsync: not a commit id")
	}
	if has, err := r.has(ctx, commit); err != nil {
		return "", err
	} else if !has {
		raw, err := s.o.Source.Fetch(ctx, scopeID, commit, maxPackBytes)
		if err != nil {
			return "", fmt.Errorf("configsync: fetch: %w", err)
		}
		if _, err := r.ingest(ctx, raw); err != nil {
			return "", err
		}
	}
	text, err := r.git.Run(ctx, r.view(), nil, "cat-file", "commit", commit)
	if err != nil {
		return "", err
	}
	head, _, _ := strings.Cut(string(text), "\n\n")
	for _, line := range strings.Split(head, "\n") {
		if id, ok := strings.CutPrefix(line, "parent "); ok {
			if !gitexec.IsObjectID(id) {
				return "", errors.New("configsync: a commit names no commit it was made on")
			}
			return id, nil
		}
	}
	return "", nil
}

// merge joins what the directory holds at b.path with what the revision
// to follow has for it (the blob theirs), from what the applied revision
// had. It returns the SHA-256 of the merged content and the content, or ""
// when the two do not merge. What the directory holds is written down
// first, so that the application can be undone.
func (s *Syncer) merge(ctx context.Context, dir string, t tree, r repo, l ledger, b both, theirs string, who waiting) (string, []byte, error) {
	mine, sum, stamp, err := t.readStamped(b.path)
	if err != nil {
		return "", nil, fmt.Errorf("configsync: read %s: %w", b.path, err)
	}
	// The seam: the file was read.
	if err := t.check("merge", b.path); err != nil {
		return "", nil, err
	}
	// What is joined goes out with what comes: not where another name of the
	// file waits, or nobody can tell (besides). The two sides are kept then.
	id, name, unasked := t.besides(b.path, nil, who)
	if sum != b.now || unasked == nil && id != stamp.id {
		return "", nil, refuse("apply.changed_meanwhile")
	}
	if name != "" || unasked != nil {
		return "", nil, nil
	}
	if !configspec.IsText(mine) {
		// Lines of something that is no text are not joined.
		return "", nil, nil
	}
	base, err := s.contents(ctx, ctx, r, l, map[string]bool{b.was: true})
	if err != nil {
		return "", nil, err
	}
	other, err := r.blobs(ctx, []string{theirs})
	if err != nil {
		return "", nil, err
	}
	if _, ok := base[b.was]; !ok {
		return "", nil, errors.New("configsync: the applied revision no longer has what a file was")
	}
	content, clean, err := r.merge(ctx, dir, mine, base[b.was], other[theirs])
	if err != nil {
		return "", nil, err
	}
	// A merged file is a file of a revision like any other.
	if !clean || len(content) > configspec.MaxFileBytes || len(configspec.CheckContent(content)) > 0 {
		return "", nil, nil
	}
	if err := keep(dir, b.now, mine); err != nil {
		return "", nil, err
	}
	return sha256Hex(content), content, nil
}

// change makes the changes and records next as applied: all of it, or
// none. The journal is on disk before the directory is touched, says what
// was done at each path before anybody else can undo it (ADR-037 A 6),
// and is gone only after the ledger is.
//
// The new content of a change is a file of the new revision, by blobOf,
// or what a merge made, in merged. A path that ended as owner decision 28
// says (the Worker's file was not there as it put it) makes the
// application fail as changed meanwhile, the rest undone: a *conflicted
// says which.
func (s *Syncer) change(ctx context.Context, dir string, t tree, r repo, l *ledger, next ledger, changes []change, blobOf map[string]string, merged map[string][]byte) error {
	if err := l.noneWaits("apply a revision", pathsOf(changes)...); err != nil {
		return err
	}
	from := *l
	var want []string
	for _, c := range changes {
		if _, made := merged[c.After]; c.After != "" && !made {
			want = append(want, blobOf[c.After])
		}
	}
	contents, err := r.blobs(ctx, want)
	if err != nil {
		return err
	}
	content := func(sum string) ([]byte, bool) {
		if data, made := merged[sum]; made {
			return data, true
		}
		data, ok := contents[blobOf[sum]]
		return data, ok
	}
	j := &journal{Version: journalVersion, FromCommit: from.GitCommit, ToCommit: next.GitCommit, ToRevision: next.RevisionID, Changes: changes}
	a := application{
		dir: dir, l: l, content: content,
		// The revision before is the one of the record as it is when the
		// undoing runs: read again from the disk (takeUp).
		undo:   func(p *placer) error { return s.undo(ctx, dir, p, r, *l) },
		record: func() error { return next.save(dir) },
	}
	err = t.apply(a, j)
	var notUndone *errNotUndone
	if errors.As(err, &notUndone) {
		// The journal and the staging directory stay: the first look
		// after the retry time (stalled) takes them up again before it
		// does anything else, and the looks before it leave the scope
		// alone.
		cause := causeOf(notUndone.err)
		s.log.Error("an application could not be undone", "scope", from.ScopeID, "errorClass", telemetry.Class(notUndone.err), "cause", cause, "see", seeOf(cause))
	}
	return err
}

// application is what placing one application needs of its caller.
type application struct {
	// dir is the directory of the scope's records; l, its record: what
	// ends uncertain is marked in it, and it is read again from the disk
	// whenever the journal is taken up (takeUp).
	dir string
	l   *ledger
	// content is the new content of the changes, by SHA-256.
	content func(sha256 string) ([]byte, bool)
	// undo undoes what p did (it gives p what the changes replaced).
	undo func(p *placer) error
	// record writes the record of the revision applied.
	record func() error
}

// errNotUndone: a run stopped, and what it left could not be taken up
// from the disk (err). The journal and the staging directory stay for the
// next look. It is the refusal apply.not_undone, and says, as every error
// of a run that stopped does, that the record is to be read again. reread
// says whether the record was read back into the caller's ledger before
// the recovery failed (takeUp got past reading it): where it was not, what
// the caller holds is from before the error.
type errNotUndone struct {
	err, cause error
	reread     bool
}

func (e *errNotUndone) Error() string {
	return "configsync: not undone: " + e.err.Error() + " (after: " + e.cause.Error() + ")"
}
func (e *errNotUndone) Unwrap() []error {
	return []error{refuse("apply.not_undone"), errStateReread}
}

// apply places the changes of the journal j (ADR-037 A): their content is
// staged, each change is made, the moves made are durable, the record of
// the revision is written (a.record), and the journal ends (conclude).
//
// That run goes on only while nothing fails. Once the head of the journal
// is written, any error (a call of the system that failed, a record or a
// flush of the log that failed, a refusal such as apply.changed_meanwhile,
// an error of the record or of the ending) ends it where it is: what it
// holds open is closed, and what it holds in memory of the journal and of
// the record is not used again. What was done is then taken up from the
// disk, exactly as a start does (stopped, takeUp): whether the revision is
// applied is what the record on the disk says, never what this run
// believed. The error returned says so (errStateReread).
func (t tree) apply(a application, j *journal) error {
	p, log, err := t.begun(a, j)
	if err != nil {
		return err
	}
	// What the run holds open (the staging directory, the journal's log)
	// is closed below, before what it left is taken up. It is closed also
	// when a panic passes through here: that ends the Worker, which
	// recovers none, but a test that ends a run so, as the death of the
	// process, goes on in the same process, where a run that died holds
	// nothing open. Closing again is nothing.
	defer p.close()
	defer log.close()
	err = t.forward(p, a, j.Changes)
	log.close()
	p.close()
	if err != nil {
		return t.stopped(a, err)
	}
	dropKept(a.dir)
	return nil
}

// begun is started for a run that keeps its journal to its ending: an
// application, files written again, a command. Where the beginning failed
// and the journal stays all the same (it told of a keeping), the run ends
// as any run does that met an error after the head of its journal was
// written: in the one recovery from the disk (stopped). So no such run
// comes back with a journal it left for somebody else without a word, or
// goes on with what it held of the record (the invariant of stopped; the
// application did so, files written again and the command did not).
//
// Nothing of the run is begun where the plan would move what nothing says
// the time of (dated).
func (t tree) begun(a application, j *journal) (*placer, *fileLog, error) {
	if err := t.dated(j.Changes); err != nil {
		return nil, nil, err
	}
	p, log, err := t.started(a.dir, j, a.l.marked())
	var stays *errJournalStays
	if errors.As(err, &stays) {
		return nil, nil, t.stopped(a, stays.err)
	}
	return p, log, err
}

// forward is the run of apply that nothing disturbs.
func (t tree) forward(p *placer, a application, changes []change) error {
	if err := p.stage(changes, a.content); err != nil {
		return err
	}
	if err := p.commit(changes); err != nil {
		return err
	}
	if err := t.check("record", ""); err != nil {
		return err
	}
	// What was moved stays moved, and the journal says so, before the
	// record says the revision is applied.
	if err := p.durable(changes); err != nil {
		return err
	}
	if err := a.record(); err != nil {
		return err
	}
	if err := t.check("recorded", ""); err != nil {
		return err
	}
	// The record on the disk is the revision's now, and a.l is not: the
	// ending is given none. (Nothing ended uncertain in a run that came
	// here; if anything did, the ending fails, and the journal is taken
	// up from the disk.)
	return t.conclude(p, a.dir, nil, nil, false)
}

// stopped is what follows a run that met the error cause after the head of
// its journal was written (ADR-037 A 6): the one recovery, from the disk
// (takeUp). It is the only thing done after such an error. The error it
// returns wraps errStateReread: a.l was read again, and nothing a caller
// derived from the record before the error may be written. It names
// cause's rule where what was done is undone or settled, and
// apply.not_undone where it is not (the journal and the staging directory
// stay for the next look).
func (t tree) stopped(a application, cause error) error {
	if err := t.takeUp(a); err != nil {
		var unread *errUnread
		return &errNotUndone{err: err, cause: cause, reread: !errors.As(err, &unread)}
	}
	return fmt.Errorf("%w (%w)", cause, errStateReread)
}

// errUnread: takeUp could not read the record of the scope: the caller's
// ledger is as it was.
type errUnread struct{ err error }

func (e *errUnread) Error() string { return e.err.Error() }
func (e *errUnread) Unwrap() error { return e.err }

// takeUp is the one recovery (ADR-037 A 6), run by a start and after any
// error of a run that keeps a journal: the record of the scope and the
// journal are read again from the disk, and nothing else decides. No
// journal: nothing is left to do. One of an application that ended (ended):
// its moves are settled and its saves go back. Any other is undone.
func (t tree) takeUp(a application) error {
	l, err := loadLedger(a.dir, a.l.ScopeID, a.l.Kind)
	if err != nil {
		return &errUnread{err}
	}
	*a.l = l
	// The journal is of one directory: another given at the same path
	// (another sync directory, a volume not mounted, the directory made
	// anew) holds nothing it tells of. Nothing of it is done here, and it
	// stays, until its directory is back (ownJournal; Codex R6-H1).
	j, err := t.ownJournal(a.dir)
	if err != nil {
		return err
	}
	if j == nil {
		// A staging directory left is of no application. (What a merge
		// wrote down and a stop left goes with the next journal's ending:
		// nothing is removed here that the look did not ask about first,
		// takesUp.)
		return t.keepLeft(a)
	}
	return t.recover(a, j, j.ended(l))
}

// ended says whether the journal is of an application that ended: the
// record l names its revision, or it is one of files written again (put). A command
// that makes files ones of their own (own) ended when the record says nothing of any of
// them that waits (undecided), and not before: else it is undone, as an application is.
// Each waited by a word of its own when the command began (desk.release refuses any other),
// and nothing else writes the record in between.
func (j *journal) ended(l ledger) bool {
	if j.Kind != "put" {
		return j.ToCommit == l.GitCommit
	}
	return !slices.ContainsFunc(j.Changes, func(c change) bool {
		return c.own() && l.undecided(c.Path)
	})
}

// keepLeft keeps whole a staging directory left where no journal is.
// The keeping is told in a journal of its own, of no change, as every
// keeping is (newPlacer), and ends as every journal does (conclude): the
// names are flushed before the journal goes, and where the flush fails
// the journal stays, and the next start flushes them. Kept with nothing
// written down, a failed flush left nothing to find the keeping by (Codex
// R5-M1 in the eighth review). Nothing is written where no staging
// directory is left.
func (t tree) keepLeft(a application) error {
	if _, err := t.lstat(tmpDir); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	j := &journal{Version: journalVersion, Kind: "put", FromCommit: a.l.GitCommit, ToCommit: a.l.GitCommit, ToRevision: a.l.RevisionID}
	p, log, err := t.started(a.dir, j, a.l.marked())
	if err != nil {
		return err
	}
	defer log.close()
	defer p.close()
	return t.conclude(p, a.dir, a.l, nil, false)
}

// errOtherDirectory: an application that did not end was made in another
// directory than the one the scope has now; it is left for that one.
var errOtherDirectory = errors.New("configsync: an application that did not end was made in another directory than the one given for this scope: nothing is done in this scope until that directory is back, or a person starts the scope anew: " + wayOut)

// started starts the log of the journal j under dir, writes its head, and
// begins placing (tree.begin); marked says whether the Worker marks the
// directory (tree.bind). Where it cannot begin, nothing of the
// journal stays, unless the beginning already kept something aside under
// it (a staging directory left before): the journal that tells of that
// stays then (*errJournalStays), and is taken up as after any stop.
func (t tree) started(dir string, j *journal, marked bool) (*placer, *fileLog, error) {
	gen, err := newGen()
	if err != nil {
		return nil, nil, err
	}
	j.Gen = gen
	if err := t.bind(j, marked); err != nil {
		return nil, nil, err
	}
	log, err := createLog(dir, gen)
	if err != nil {
		return nil, nil, errors.Join(err, removeJournal(dir))
	}
	if err := j.save(dir); err != nil {
		log.close()
		return nil, nil, errors.Join(err, removeJournal(dir))
	}
	log.nosync = log.nosync || t.unsynced
	p, err := t.begin(j, log)
	if err != nil {
		log.close()
		if len(j.Kept) > 0 {
			return nil, nil, &errJournalStays{err}
		}
		return nil, nil, errors.Join(err, removeJournal(dir))
	}
	return p, log, nil
}

// durable makes what the placer moved, and what its journal says of it,
// durable.
func (p *placer) durable(changes []change) error {
	if err := p.sync(); err != nil {
		return err
	}
	if p.t.unsynced {
		return nil
	}
	paths := make([]string, 0, len(changes))
	for _, c := range changes {
		paths = append(paths, c.Path)
	}
	return p.t.flushDirs(paths)
}

// undo undoes what the journal of p says the Worker did, from the
// revision of from where nothing of it is left to put back.
func (s *Syncer) undo(ctx context.Context, dir string, p *placer, r repo, from ledger) error {
	// Undoing must not be cut short by the caller giving up: what the
	// Worker reads of its own repository is read to the end. Asking the
	// Control Plane again, when the repository lost the revision, is
	// not: that waits for another, and the journal keeps the undoing
	// for the next look. The content is read only where it is needed.
	var old func(string) ([]byte, bool)
	var unread error
	p.old = func(sum string) ([]byte, bool) {
		if old == nil {
			old, unread = s.contentOf(context.WithoutCancel(ctx), ctx, dir, r, from, p.j.Changes)
		}
		return old(sum)
	}
	err := p.undo()
	if err != nil && unread != nil {
		// Why the content was not there to put back.
		return fmt.Errorf("%w (%w)", err, unread)
	}
	return err
}

// contentOf returns the content of what the changes replaced, by
// SHA-256: a file of the revision of l, or a file of the user's that a
// merge replaced and that was written down under dir before. The error says
// why some of it could not be had; what could be is returned beside it.
func (s *Syncer) contentOf(ctx, net context.Context, dir string, r repo, l ledger, changes []change) (func(string) ([]byte, bool), error) {
	need := map[string]bool{}
	contents := map[string][]byte{}
	var unread error
	for _, c := range changes {
		if c.Before == absent {
			continue
		}
		data, ok, err := keptContent(dir, c.Before)
		switch {
		case err != nil:
			unread = errors.Join(unread, err)
		case ok:
			contents[c.Before] = data
		default:
			need[c.Before] = true
		}
	}
	if len(need) > 0 {
		of, err := s.contents(ctx, net, r, l, need)
		unread = errors.Join(unread, err)
		for sum, data := range of {
			contents[sum] = data
		}
	}
	return func(sum string) ([]byte, bool) {
		data, ok := contents[sum]
		return data, ok
	}, unread
}

// ensureApplied makes sure the repository holds the revision of l, whole.
// It is fetched again if the repository lost it; net is the context of
// that, ctx of everything else.
func (s *Syncer) ensureApplied(ctx, net context.Context, r repo, l ledger) error {
	if l.GitCommit == "" {
		return errors.New("configsync: no revision is applied to read from")
	}
	if have, err := r.has(ctx, l.GitCommit); err != nil || have {
		return err
	}
	raw, err := s.o.Source.Fetch(net, l.ScopeID, l.GitCommit, maxPackBytes)
	if err != nil {
		return fmt.Errorf("configsync: fetch the applied revision again: %w", err)
	}
	pack, err := r.ingest(ctx, raw)
	if err != nil {
		return err
	}
	if whole, err := r.whole(ctx, l.GitCommit, pack); err != nil {
		return err
	} else if !whole {
		return errors.New("configsync: the applied revision was not sent whole")
	}
	return nil
}

// contents reads, from the revision of l, the files with the given
// SHA-256s. The revision is fetched again if the repository lost it; net
// is the context of that, ctx of everything else.
func (s *Syncer) contents(ctx, net context.Context, r repo, l ledger, need map[string]bool) (map[string][]byte, error) {
	if err := s.ensureApplied(ctx, net, r, l); err != nil {
		return nil, err
	}
	listing, err := r.git.Run(ctx, r.view(), nil, "ls-tree", "-r", "-z", l.GitCommit)
	if err != nil {
		return nil, err
	}
	blobOf := map[string]string{} // path to blob id
	for _, item := range splitNul(listing) {
		meta, path, found := cutTab(item)
		if fields := fieldsOf(meta); found && len(fields) == 3 && fields[1] == "blob" {
			blobOf[path] = fields[2]
		}
	}
	var ids []string
	sumOf := map[string]string{} // blob id to the SHA-256 the ledger has for it
	for path, sum := range l.Files {
		if id, ok := blobOf[path]; ok && need[sum] {
			ids = append(ids, id)
			sumOf[id] = sum
		}
	}
	raw, err := r.blobs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for id, data := range raw {
		// What is put back is what the ledger says was there, or
		// nothing.
		if sha256Hex(data) == sumOf[id] {
			out[sumOf[id]] = data
		}
	}
	return out, nil
}

// takesUp asks, before a look takes up what an application left, whether
// it may act (allowed), where something is left to take up (left, as a
// refusal would tell of it: a journal, a staging directory). Where
// neither is, the taking up does nothing in the directory, and nothing is
// asked.
func takesUp(left Unsupported, allowed func() (bool, error)) (stop bool, err error) {
	if !left.Journal && !left.Staged {
		return false, nil
	}
	return allowed()
}

// recover takes up what an application left (takeUp): the record of the
// scope is read again into l, and an application that did not end is
// undone, judging each path again from what is there (ADR-037 A 6): the
// journal says what the Worker did, not what it planned. A path that ends
// uncertain is marked in l before anything of the journal goes (mark).
func (s *Syncer) recover(ctx context.Context, dir string, t tree, r repo, l *ledger) error {
	return t.takeUp(application{
		dir: dir, l: l,
		undo: func(p *placer) error {
			s.log.Warn("an application did not end; undoing it", "scope", l.ScopeID)
			return s.undo(ctx, dir, p, r, *l)
		},
	})
}

// recover takes up the journal j after a stop (ADR-037 A 6): the moves a
// stop cut short are settled from what is at their two ends; an
// application that ended (its record was written) is left as it is, one
// that did not is undone. What ends uncertain is marked in the record
// before anything of the journal goes. Then the staging directory is
// emptied, and the journal goes.
func (t tree) recover(a application, j *journal, ended bool) error {
	log, err := openLog(a.dir)
	if err != nil {
		return err
	}
	log.nosync, log.as = log.nosync || t.unsynced, j.as
	defer log.close()
	p, err := t.resume(j, log)
	if err != nil {
		return err
	}
	defer p.close()
	left := p.settleAll()
	if p.broken != nil {
		u, unread := p.uncertainties()
		return errors.Join(left, unread, t.markUncertain(u, a.l, a.dir))
	}
	switch {
	case ended:
		// A save that came out when a file was put, and was to go back
		// in place when the stop came, goes back now, as it does while
		// the Worker runs (give): it is the user's latest (ADR-037 A
		// 1).
		// And a path that waited for its way is proven again (W4): the
		// wait ends when the directory the step knows is back, here as
		// in an undoing (again).
		for _, c := range j.Changes {
			st := j.Steps[c.Path]
			if st == nil {
				continue
			}
			var err error
			if st.Save != nil && !st.Uncertain {
				err = p.give(c.Path, st, nil, nil)
			}
			if err == nil && st.Unproven {
				err = p.again(c.Path, st)
			}
			if err != nil && ruleOf(err) != "apply.changed_meanwhile" {
				left = errors.Join(left, err)
			}
		}
	default:
		if a.undo == nil {
			// A command undoes nothing: the Worker that runs next does.
			left = errors.New("configsync: an application of the Worker did not end here; run the Worker first, then try again")
			break
		}
		// (A move settleAll could not judge is judged again there first:
		// what still cannot be is told by the undoing.)
		left = a.undo(p)
	}
	err = t.conclude(p, a.dir, a.l, left, true)
	var stays *errJournalStays
	switch {
	case errors.As(err, &stays) && !ended:
		return fmt.Errorf("configsync: undo the unfinished application: %w", stays.err)
	case err != nil:
		return err
	}
	dropKept(a.dir)
	return nil
}

// settle brings the directory to the revision of l without changing which
// revision that is: files that went missing are written again. It returns
// how many files differ because they were changed here. (A path that ends
// uncertain is marked in l.) Where there is something to write, act is
// asked first (question.act), and its error returned.
func (s *Syncer) settle(ctx context.Context, dir string, t tree, r repo, l *ledger, act func() error) (int, error) {
	found, err := t.planFor(*l, l.Files, l.Files, false, nil)
	if err != nil {
		return 0, err
	}
	if len(found.changes) == 0 {
		return found.drift, nil
	}
	if err := act(); err != nil {
		return found.drift, err
	}
	held, err := s.put(ctx, dir, t, r, l, found.changes)
	return found.drift + held, err
}

// place writes the files of the revision of l at paths, where nothing is:
// files of the owner's own scope that were never put in the directory. A
// path that ends uncertain is marked in l.
func (s *Syncer) place(ctx context.Context, dir string, t tree, r repo, l *ledger, paths []string) error {
	changes := make([]change, 0, len(paths))
	for _, p := range paths {
		if l.waits(p) {
			continue
		}
		if want := l.Files[p]; want != absent {
			changes = append(changes, change{Path: p, After: want})
		}
	}
	if len(changes) == 0 {
		return nil
	}
	_, err := s.put(ctx, dir, t, r, l, changes)
	return err
}

// put makes changes that each write a file of the revision of l where
// none is, through a journal of its own: a stop leaves each file written
// whole and the revision's, and the staging directory is emptied after it
// (recover). A path somebody put a file at meanwhile is left (it is
// theirs); one that ends uncertain is marked in l before the journal goes.
// It returns how many ended uncertain.
func (s *Syncer) put(ctx context.Context, dir string, t tree, r repo, l *ledger, changes []change) (int, error) {
	if err := l.noneWaits("write files of the revision", pathsOf(changes)...); err != nil {
		return 0, err
	}
	need := map[string]bool{}
	for _, c := range changes {
		need[c.After] = true
	}
	contents, err := s.contents(ctx, ctx, r, *l, need)
	if err != nil {
		return 0, err
	}
	content := func(sum string) ([]byte, bool) {
		data, ok := contents[sum]
		return data, ok
	}
	j := &journal{Version: journalVersion, Kind: "put", FromCommit: l.GitCommit, ToCommit: l.GitCommit, ToRevision: l.RevisionID, Changes: changes}
	p, log, err := t.begun(application{dir: dir, l: l}, j)
	if err != nil {
		return 0, err
	}
	// Also when a panic passes through (tree.apply).
	defer p.close()
	defer log.close()
	err = p.stage(changes, content)
	if err == nil {
		err = p.commitAll(changes, true)
		if ruleOf(err) == "apply.changed_meanwhile" {
			// Somebody put a file there meanwhile: it is theirs and is
			// left as it is (the next survey finds it, as any change made
			// here). The other files are written all the same.
			err = nil
		}
	}
	if err == nil {
		err = p.durable(changes)
	}
	written := 0
	for _, c := range changes {
		if st := j.Steps[c.Path]; err == nil && st != nil && st.Placed != nil && !st.Uncertain {
			written++
		}
	}
	if err == nil {
		// The journal goes only where nothing it tells of is left to do
		// (conclude).
		err = t.conclude(p, dir, l, nil, false)
	}
	log.close()
	p.close()
	if err != nil {
		// As every run that keeps a journal: an error ends it, and what
		// it left is taken up from the disk, with the record read again
		// (stopped).
		err = t.stopped(application{dir: dir, l: l}, err)
	}
	if written > 0 {
		s.log.Info("files that went missing were written again", "scope", l.ScopeID, "files", written)
	}
	held := 0
	for _, c := range changes {
		if l.waits(c.Path) {
			held++
		}
	}
	return held, err
}
