// Package configsync is how a Worker follows the configuration of its
// owner (ADR-015): it learns the newest revision of each scope from the
// Control Plane, fetches what the revision holds, checks the Control
// Plane's signature and the content against it, and applies it to a
// directory of its own. An application is whole or undone, and a file that
// was changed in the directory, or that the platform did not put there, is
// never touched.
package configsync

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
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
}

// Source is the Control Plane as the Worker's configuration needs it.
type Source interface {
	List(ctx context.Context) (Listing, error)
	// Fetch returns what the commit holds as a Git pack, at most limit
	// bytes of it.
	Fetch(ctx context.Context, scopeID, commit string, limit int) ([]byte, error)
	Report(ctx context.Context, r Report) error
}

// ErrUnavailable is returned by a Source when the Control Plane has no
// configuration store. It is not a fault: there is nothing to follow.
var ErrUnavailable = errors.New("configsync: the Control Plane has no configuration store")

// The scope kinds of the Control Plane and the directories they have here.
var kindDirs = map[string]string{"user": "personal", "tenant": "shared"}

const (
	// DefaultInterval is how often the Worker asks for the heads.
	DefaultInterval = 15 * time.Second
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
}

// Syncer follows the configuration for one Worker.
type Syncer struct {
	o    Options
	git  gitexec.Git
	log  *slog.Logger
	sent map[string]Report
	// fault is passed to the directory operations. Tests set it.
	fault func(step, path string) error
	// now is the clock. Tests set it.
	now func() time.Time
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
	return &Syncer{o: o, git: git, log: o.Logger, sent: map[string]Report{}, now: time.Now}, nil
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

// Run looks at the heads now and then every interval until ctx ends. A
// look that fails is logged and the next one tries again.
func (s *Syncer) Run(ctx context.Context) {
	busy := false
	for {
		err := s.Once(ctx)
		wait := s.o.Interval
		if busy && !errors.Is(err, ErrBusy) {
			busy = false
			s.log.Info("the other Worker process is gone; configuration is followed again")
		}
		switch {
		case ctx.Err() != nil:
			return
		case errors.Is(err, ErrBusy):
			// Said once, not at every look for as long as it lasts.
			if !busy {
				busy = true
				s.log.Warn("configuration is not followed while another Worker process follows with this state directory")
			}
		case errors.Is(err, ErrUnavailable):
			// Nothing to follow. Ask again, but rarely.
			s.log.Info("the Control Plane has no configuration store; configuration is not followed")
			wait *= 20
		case err != nil:
			s.log.Warn("configuration was not followed this time", "error", err.Error())
		}
		// 80% to 120%, so that many Workers do not ask at once.
		wait = time.Duration(float64(wait) * (0.8 + 0.4*rand.Float64()))
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

// Once asks for the heads and brings every scope's directory to its head.
// What goes wrong with one scope does not stop the others; the first such
// error is returned.
func (s *Syncer) Once(ctx context.Context) error {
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
	var first error
	seen := map[string]bool{}
	for _, sc := range listing.Scopes {
		name, known := kindDirs[sc.Kind]
		if !known || seen[sc.Kind] || !uuidText.MatchString(sc.ID) {
			// A kind this build does not know, a second scope of a
			// kind, or an id that is none: not followed.
			s.log.Warn("a scope is not followed", "kind", sc.Kind)
			continue
		}
		seen[sc.Kind] = true
		if err := s.follow(ctx, sc, name, listing.Keys); err != nil && !contextErr(ctx, err) {
			s.log.Warn("a scope was not followed this time", "scope", sc.ID, "kind", sc.Kind, "error", err.Error())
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

// verify checks the head as a statement of the Control Plane: its form,
// that it does not go back, and the signature. It returns the hash of the
// manifest the signature covers.
func (s *Syncer) verify(scopeID string, head Revision, l ledger, keys map[string]ed25519.PublicKey) ([32]byte, error) {
	var hash [32]byte
	raw, err := hex.DecodeString(head.ManifestHash)
	if err != nil || len(raw) != len(hash) || hex.EncodeToString(raw) != head.ManifestHash {
		return hash, refuse("revision.malformed")
	}
	copy(hash[:], raw)
	record := configspec.Record{
		TenantID: s.o.TenantID, ScopeID: scopeID, RevisionID: head.ID, Seq: head.Seq, ParentID: head.ParentID,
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

// follow brings the directory of one scope to its head and reports where
// it stands.
func (s *Syncer) follow(ctx context.Context, sc Scope, name string, keys map[string]ed25519.PublicKey) error {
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
	root, err := os.OpenRoot(target)
	if err != nil {
		return fmt.Errorf("configsync: open %s: %w", target, err)
	}
	defer root.Close()
	t := tree{root: root, fault: s.fault}
	r := repo{git: s.git, dir: filepath.Join(dir, repoDir)}
	if err := r.ensure(ctx); err != nil {
		return err
	}

	// An application that did not end is undone before anything else.
	if err := s.recover(ctx, dir, t, r, l); err != nil {
		return err
	}

	report := Report{ScopeID: sc.ID, AppliedRevisionID: l.RevisionID}
	// The head is what is applied when it names the same revision and
	// the same commit. The same revision with another commit is not: a
	// revision does not change, so somebody changed what is said of it.
	current := sc.Head == nil || (sc.Head.ID == l.RevisionID && sc.Head.GitCommit == l.GitCommit)
	if current && l.Refused != nil {
		// The head that was refused is no longer shown.
		l.Refused, l.Fetched = nil, nil
		if err := l.save(dir); err != nil {
			return err
		}
	}
	if head := sc.Head; !current {
		err := s.advance(ctx, dir, t, r, &l, *head, keys)
		rule := ruleOf(err)
		switch {
		case err == nil:
			report.AppliedRevisionID = l.RevisionID
		case contextErr(ctx, err):
			return err
		default:
			cause := ""
			if rule == "" {
				// Not a judgement of the revision: the disk, git.
				// It is tried again at the next look.
				rule, cause = "apply.failed", err.Error()
			}
			report.Failed, report.FailedRevisionID, report.Reason = true, head.ID, rule
			// Said once, not at every look for as long as it lasts.
			if last, ok := s.sent[sc.ID]; !ok || !last.Failed || last.FailedRevisionID != head.ID || last.Reason != rule {
				if cause != "" {
					s.log.Warn("a revision was not applied", "scope", sc.ID, "seq", head.Seq, "error", cause)
				} else {
					s.log.Warn("a revision was refused", "scope", sc.ID, "seq", head.Seq, "rule", rule)
				}
			}
		}
	}

	// Whatever happened above, the directory is brought to the revision
	// it follows: a file that went missing is written again, and what was
	// changed here is counted and left.
	if l.RevisionID != "" {
		drift, err := s.settle(ctx, t, r, l)
		if err != nil {
			return err
		}
		report.Drift = drift
	}
	if l.Drift != report.Drift {
		l.Drift = report.Drift
		if err := l.save(dir); err != nil {
			return err
		}
	}
	if last, ok := s.sent[sc.ID]; ok && last == report {
		return nil
	}
	if err := s.o.Source.Report(ctx, report); err != nil {
		return fmt.Errorf("configsync: report: %w", err)
	}
	s.sent[sc.ID] = report
	return nil
}

// advance applies head in place of the revision of l and makes l say so.
// A refusal of the revision itself is remembered in l, so that the same
// head is not fetched and judged again at every look; a failure to apply
// it is not, and is tried again.
func (s *Syncer) advance(ctx context.Context, dir string, t tree, r repo, l *ledger, head Revision, keys map[string]ed25519.PublicKey) error {
	said := statement(head, keys[head.KeyID])
	if r := l.Refused; r != nil && r.Statement == said {
		if age := s.now().Sub(r.At); age >= 0 && age < refusalRetry {
			return refuse(r.Reason)
		}
	}
	next, err := s.apply(ctx, dir, t, r, l, head, keys)
	if rule := ruleOf(err); rule != "" && !strings.HasPrefix(rule, "apply.") {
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
	hash, err := s.verify(l.ScopeID, head, *l, keys)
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
	next := ledger{
		Version: ledgerVersion, ScopeID: l.ScopeID, Kind: l.Kind,
		RevisionID: head.ID, Seq: head.Seq, GitCommit: head.GitCommit, Pack: pack,
		Files: make(map[string]string, len(files)),
	}
	blobOf := map[string]string{} // SHA-256 to blob id, of the new revision
	for path, f := range files {
		next.Files[path] = f.sha256
		blobOf[f.sha256] = f.blob
	}
	changes, _, err := t.plan(l.Files, next.Files)
	if err != nil {
		return ledger{}, err
	}
	if err := s.change(ctx, dir, t, r, *l, next, changes, blobOf); err != nil {
		return ledger{}, err
	}
	// The packs of other revisions are no longer needed.
	r.keepOnly(next.Pack)
	s.log.Info("a revision was applied", "scope", l.ScopeID, "seq", head.Seq, "changes", len(changes))
	return next, nil
}

// change makes the changes and records next as applied: all of it, or
// none. The journal is on disk before the directory is touched and gone
// only after the ledger is.
func (s *Syncer) change(ctx context.Context, dir string, t tree, r repo, from, next ledger, changes []change, blobOf map[string]string) error {
	var want []string
	for _, c := range changes {
		if c.After != "" {
			want = append(want, blobOf[c.After])
		}
	}
	contents, err := r.blobs(ctx, want)
	if err != nil {
		return err
	}
	content := func(sum string) ([]byte, bool) {
		data, ok := contents[blobOf[sum]]
		return data, ok
	}
	j := journal{Version: ledgerVersion, FromCommit: from.GitCommit, ToCommit: next.GitCommit, Changes: changes}
	if err := j.save(dir); err != nil {
		return err
	}
	fail := func(cause error, done []change) error {
		if undoErr := s.undo(ctx, t, r, from, done); undoErr != nil {
			// The journal stays: the next look tries to undo again
			// before it does anything else.
			s.log.Error("an application could not be undone", "scope", from.ScopeID, "error", undoErr.Error())
			return refuse("apply.not_undone")
		}
		if err := removeJournal(dir); err != nil {
			return err
		}
		return cause
	}
	if err := t.stage(changes, content); err != nil {
		return fail(err, nil)
	}
	done, err := t.commit(changes)
	if err != nil {
		return fail(err, changes[:done])
	}
	if err := t.check("record", ""); err != nil {
		return fail(err, changes)
	}
	if err := next.save(dir); err != nil {
		return fail(err, changes)
	}
	_ = t.root.RemoveAll(tmpDir)
	return removeJournal(dir)
}

// undo puts back what changes replaced, from the revision of from.
func (s *Syncer) undo(ctx context.Context, t tree, r repo, from ledger, changes []change) error {
	// Undoing must not be cut short by the caller giving up: what the
	// Worker reads of its own repository is read to the end. Asking the
	// Control Plane again, when the repository lost the revision, is
	// not: that waits for another, and the journal keeps the undoing
	// for the next look.
	old, err := s.contentOf(context.WithoutCancel(ctx), ctx, r, from, changes)
	if err != nil {
		return err
	}
	return t.undo(changes, old)
}

// contentOf returns the content the revision of l has for what the
// changes replaced, by SHA-256.
func (s *Syncer) contentOf(ctx, net context.Context, r repo, l ledger, changes []change) (func(string) ([]byte, bool), error) {
	need := map[string]bool{}
	for _, c := range changes {
		if c.Before != absent {
			need[c.Before] = true
		}
	}
	if len(need) == 0 {
		return func(string) ([]byte, bool) { return nil, false }, nil
	}
	contents, err := s.contents(ctx, net, r, l, need)
	if err != nil {
		return nil, err
	}
	return func(sum string) ([]byte, bool) {
		data, ok := contents[sum]
		return data, ok
	}, nil
}

// contents reads, from the revision of l, the files with the given
// SHA-256s. The revision is fetched again if the repository lost it; net
// is the context of that, ctx of everything else.
func (s *Syncer) contents(ctx, net context.Context, r repo, l ledger, need map[string]bool) (map[string][]byte, error) {
	if l.GitCommit == "" {
		return nil, errors.New("configsync: no revision is applied to read from")
	}
	if have, err := r.has(ctx, l.GitCommit); err != nil {
		return nil, err
	} else if !have {
		raw, err := s.o.Source.Fetch(net, l.ScopeID, l.GitCommit, maxPackBytes)
		if err != nil {
			return nil, fmt.Errorf("configsync: fetch the applied revision again: %w", err)
		}
		pack, err := r.ingest(ctx, raw)
		if err != nil {
			return nil, err
		}
		if whole, err := r.whole(ctx, l.GitCommit, pack); err != nil {
			return nil, err
		} else if !whole {
			return nil, errors.New("configsync: the applied revision was not sent whole")
		}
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

// recover undoes an application that did not end.
func (s *Syncer) recover(ctx context.Context, dir string, t tree, r repo, l ledger) error {
	j, err := loadJournal(dir)
	if err != nil || j == nil {
		return err
	}
	if j.ToCommit == l.GitCommit {
		// The ledger was written: the application ended and only the
		// journal was left behind.
		_ = t.root.RemoveAll(tmpDir)
		return removeJournal(dir)
	}
	s.log.Warn("an application did not end; undoing it", "scope", l.ScopeID)
	if err := s.undo(ctx, t, r, l, j.Changes); err != nil {
		return fmt.Errorf("configsync: undo the unfinished application: %w", err)
	}
	return removeJournal(dir)
}

// settle brings the directory to the revision of l without changing which
// revision that is: files that went missing are written again. It returns
// how many files differ because they were changed here.
func (s *Syncer) settle(ctx context.Context, t tree, r repo, l ledger) (int, error) {
	changes, drift, err := t.plan(l.Files, l.Files)
	if err != nil {
		return 0, err
	}
	if len(changes) == 0 {
		return drift, nil
	}
	need := map[string]bool{}
	for _, c := range changes {
		need[c.After] = true
	}
	contents, err := s.contents(ctx, ctx, r, l, need)
	if err != nil {
		return 0, err
	}
	content := func(sum string) ([]byte, bool) {
		data, ok := contents[sum]
		return data, ok
	}
	// Every change here writes a file that is not there. If it stops
	// half way, what was written stays: each file is whole and is the
	// revision's.
	if err := t.stage(changes, content); err != nil {
		_ = t.root.RemoveAll(tmpDir)
		return 0, err
	}
	_, err = t.commit(changes)
	_ = t.root.RemoveAll(tmpDir)
	if err != nil && ruleOf(err) == "" {
		return 0, err
	}
	s.log.Info("files that went missing were written again", "scope", l.ScopeID, "files", len(changes))
	return drift, nil
}
