// Package configrepo is the versioned store of configuration (POL-008,
// ADR-014): one bare Git repository per scope, the checks a revision must
// pass before it gets there, and the signature of the control plane on
// what it accepted.
//
// A client makes a commit and uploads it as a Git bundle. The bundle is
// unpacked in a quarantine directory, outside the repository, and checked
// there: the shape of its objects, its paths, its content, secrets, and
// its manifest. What fails is deleted and never reaches the repository.
// What passes waits to be published (service.go).
package configrepo

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

const (
	// StagingTTL is how long a commit that passed the checks waits to be
	// published.
	StagingTTL = time.Hour
	// CheckTimeout is how long the checks of one upload may take, counted
	// from when the whole bundle has arrived.
	CheckTimeout = 2 * time.Minute
	// maxChecks is how many uploads are checked at once. The others wait.
	maxChecks = 4
	// maxStaged is how many commits of one scope wait at once. One more
	// and the one that has waited longest is forgotten.
	maxStaged = 8
	// sweepEvery is how often what no longer waits is removed from every
	// scope, when uploads arrive at all.
	sweepEvery = 10 * time.Minute
	headRef    = "refs/heads/main"
	stagedFile = "staged.json"
	spoolFile  = "bundle"
	// strictObjects makes git refuse, not just mention, what it finds odd
	// in a tree or a commit. A file mode git would quietly read as 100644
	// is among these.
	strictObjects = "--strict=badFilemode=error,zeroPaddedFilemode=error,emptyName=error,fullPathname=error," +
		"hasDot=error,hasDotdot=error,hasDotgit=error,nullSha1=error,nulInCommit=error"
	// commitName is how the commit object itself (author, committer and
	// message) is named in a violation. No file can have this path.
	commitName = ".git/commit"
)

var (
	// ErrParentMismatch means the commit was not built on the head of
	// its scope.
	ErrParentMismatch = errors.New("configrepo: the commit is not built on the head of the scope")
	// ErrUnknownCommit means no commit with that id passed the checks
	// and is waiting to be published.
	ErrUnknownCommit = errors.New("configrepo: no such commit is waiting to be published")
	// ErrIncomplete means the bundle could not be read to its end: the
	// upload was cut short. It says nothing about the content.
	ErrIncomplete = errors.New("configrepo: the bundle did not arrive whole")
	// ErrTooLarge means the bundle is larger than the limit.
	ErrTooLarge = errors.New("configrepo: the bundle is larger than the limit")
	// ErrBusy means the upload waited for its turn to be checked and did
	// not get one. It says nothing about the content.
	ErrBusy = errors.New("configrepo: too many uploads are being checked")
	// ErrNothingToRestore means the revision to restore holds what the
	// head of its scope holds.
	ErrNothingToRestore = errors.New("configrepo: the scope already holds that content")
)

// restorer is the author of the commits the control plane makes itself:
// those of a rollback (ADR-017). Every other commit is made by a client.
const restorer = "aeos-control-plane <control-plane@aeos.invalid>"

// RepoKey names the repository of one scope.
type RepoKey struct {
	TenantID tenant.ID
	ScopeID  tenant.ID
}

// Staged is a commit that passed the checks and waits to be published.
type Staged struct {
	Commit        string    `json:"commit"`
	Parent        string    `json:"parent"`
	ManifestHash  string    `json:"manifestHash"`
	PolicyVersion string    `json:"policyVersion"`
	Files         int       `json:"files"`
	StagedAt      time.Time `json:"stagedAt"`
}

// ExpiresAt is when the commit stops waiting.
func (s Staged) ExpiresAt() time.Time { return s.StagedAt.Add(StagingTTL) }

// Store keeps the repositories and the commits that wait to be published.
type Store struct {
	root    string
	git     git
	scanner scanner
	scans   scanPlace
	now     func() time.Time
	// checks holds a place for each upload being checked, and turnWait
	// is how long an upload waits for one.
	checks   chan struct{}
	turnWait time.Duration
	// packs holds a place for each pack being made for a Worker.
	packs chan struct{}
	// mu guards the names commits wait under and lastSweep.
	mu        sync.Mutex
	lastSweep time.Time
	// sweeping is the sweep of the scans' place an upload began.
	sweeping sync.WaitGroup
}

// Open prepares the store under root, which must exist. It needs git and
// gitleaks, and it checks that git is not older than MinGitVersion and
// that the secret scan works before it returns: a store whose git does not
// see what strictObjects names, or whose scan finds nothing, would accept
// what it must refuse.
func Open(ctx context.Context, root string) (*Store, error) {
	// git and gitleaks are run from directories of their own: the root is
	// made absolute before anything is set up under it or named to either.
	root, err := absRoot(root)
	if err != nil {
		return nil, err
	}
	g, err := findGit()
	if err != nil {
		return nil, err
	}
	if err := g.checkVersion(ctx); err != nil {
		return nil, err
	}
	if err := prepareRoot(root); err != nil {
		return nil, err
	}
	leaks, err := findGitleaks(filepath.Join(root, "scanner"))
	if err != nil {
		return nil, err
	}
	return open(ctx, root, g, leaks)
}

// errOtherReading says a relative root is read as one directory one way
// and as another the other way: the signer the server loaded by the same
// text (LoadSigner) and the store would not be of the same installation.
var errOtherReading = errors.New("configrepo: the store's directory is read differently from this working directory than its text says (a link is on the way); give it as an absolute path")

// errRootAppeared says the root was not there when Open first looked and
// was there when it looked again: it is not used under a path that was
// never compared.
var errRootAppeared = errors.New("configrepo: the store's directory appeared while it was being opened; try again")

// statRoot reads the root as written, once, before it is compared. Tests
// put their own reader here, to have the directory appear at that moment;
// nothing else sets it.
var statRoot = os.Stat

// absRoot returns the root as the store keeps it. An absolute root is
// returned as given. A relative one is made absolute with filepath.Abs,
// which folds ".." in the text on the logical working directory, and that
// is used only when it names the same directory as the two other ways the
// text is read: by the system as written, and by the system once the text
// is cleaned (filepath.Join cleans it: that is how LoadSigner reads the
// same argument). From a working directory reached through a link, or
// with a link on the way, "../store", "link/../store" and "../link2/../
// store" each make some two of the three differ: then the store is refused
// before anything is made. A path the system reads nothing at, or cannot
// read, is refused here with the refusal prepareRoot gives for the root
// as written (keyfile.CheckDir: missing, not a directory, unreadable):
// Open does not go on to look again, so no path that was not compared
// reaches what makes directories.
func absRoot(root string) (string, error) {
	if filepath.IsAbs(root) {
		return root, nil
	}
	given, err := statRoot(root)
	if err != nil {
		if err := keyfile.CheckDir(root); err != nil {
			return "", err
		}
		return "", errRootAppeared
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("configrepo: the store's directory: %w", err)
	}
	folded, err := os.Stat(abs)
	if err != nil {
		return "", unreadable("as its text folds", err)
	}
	if !os.SameFile(given, folded) {
		return "", errOtherReading
	}
	cleaned, err := os.Stat(filepath.Clean(root))
	if err != nil {
		return "", unreadable("as its text is cleaned", err)
	}
	if !os.SameFile(given, cleaned) {
		return "", errOtherReading
	}
	return abs, nil
}

// unreadable says the root could not be read the given way, with what the
// system said and not the path it said it of: the path is the folded or
// cleaned form of the caller's own text, and the refusal names the way
// instead.
func unreadable(how string, err error) error {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	return fmt.Errorf("configrepo: the store's directory could not be read %s: %w", how, err)
}

func prepareRoot(root string) error {
	if err := keyfile.CheckDir(root); err != nil {
		return err
	}
	for _, dir := range []string{"repos", "staging", "scanner"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o700); err != nil {
			return fmt.Errorf("configrepo: prepare %s: %w", dir, err)
		}
	}
	return nil
}

func open(ctx context.Context, root string, g git, s scanner) (*Store, error) {
	scans, err := newScanPlace(os.TempDir(), filepath.Join(root, "scanner"))
	if err != nil {
		return nil, err
	}
	// What a killed server left may be what fills the space.
	scans.sweep(ctx)
	if err := selfTest(ctx, s, scans); err != nil {
		return nil, err
	}
	store := &Store{root: root, git: g, scanner: s, scans: scans, now: time.Now, checks: make(chan struct{}, maxChecks), turnWait: CheckTimeout,
		packs: make(chan struct{}, maxPacks)}
	store.sweepAll()
	store.lastSweep = store.now()
	return store, nil
}

func (s *Store) repoDir(k RepoKey) string {
	return filepath.Join(s.root, "repos", tenant.FormatID(k.TenantID), tenant.FormatID(k.ScopeID)+".git")
}

func (s *Store) stagingDir(k RepoKey) string {
	return filepath.Join(s.root, "staging", tenant.FormatID(k.TenantID), tenant.FormatID(k.ScopeID))
}

// ensureRepo creates the bare repository of k when it is not there.
func (s *Store) ensureRepo(ctx context.Context, k RepoKey) error {
	if k.TenantID == (tenant.ID{}) || k.ScopeID == (tenant.ID{}) {
		return errors.New("configrepo: a repository needs a tenant and a scope")
	}
	dir := s.repoDir(k)
	if _, err := os.Stat(filepath.Join(dir, "HEAD")); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return fmt.Errorf("configrepo: create the repository: %w", err)
	}
	// Made beside its place and moved there complete, so a repository is
	// never seen half made.
	tmp, err := os.MkdirTemp(filepath.Dir(dir), newRepoPrefix)
	if err != nil {
		return fmt.Errorf("configrepo: create the repository: %w", err)
	}
	defer os.RemoveAll(tmp)
	if _, err := s.git.run(ctx, view{}, nil, "init", "--bare", "--quiet", tmp); err != nil {
		return err
	}
	if _, err := s.git.run(ctx, view{gitDir: tmp}, nil, "symbolic-ref", "HEAD", headRef); err != nil {
		return err
	}
	if err := os.Rename(tmp, dir); err != nil {
		if _, statErr := os.Stat(filepath.Join(dir, "HEAD")); statErr == nil {
			return nil // someone else made it first
		}
		return fmt.Errorf("configrepo: create the repository: %w", err)
	}
	return nil
}

// Receive unpacks a bundle in quarantine and checks the one commit it
// carries. head is the commit of the scope's head revision ("" when the
// scope has none): the commit must be built on it. A commit that breaks a
// rule is a *RejectedError and nothing of it is kept.
func (s *Store) Receive(ctx context.Context, k RepoKey, head string, bundle io.Reader) (Staged, error) {
	if head != "" && !isObjectID(head) {
		return Staged{}, errors.New("configrepo: the head is not a commit id")
	}
	if err := s.ensureRepo(ctx, k); err != nil {
		return Staged{}, err
	}
	repo := view{gitDir: s.repoDir(k)}
	if head != "" {
		if ok, err := s.isCommit(ctx, repo, head); err != nil {
			return Staged{}, err
		} else if !ok {
			return Staged{}, telemetry.WithCode(fmt.Errorf("configrepo: the head %s is not in the repository", head), telemetry.CodeHeadMissing)
		}
	}
	staging := s.stagingDir(k)
	if err := os.MkdirAll(staging, 0o700); err != nil {
		return Staged{}, fmt.Errorf("configrepo: prepare staging: %w", err)
	}
	s.sweepDue()
	s.sweep(staging)
	tmp, err := os.MkdirTemp(staging, incomingPrefix)
	if err != nil {
		return Staged{}, fmt.Errorf("configrepo: prepare staging: %w", err)
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.RemoveAll(tmp)
		}
	}()

	// The whole bundle first, into a file of this upload. How long the
	// client takes to send it is then no part of the time git is given,
	// and nothing is asked of git before the pack has been looked at.
	spool, err := os.OpenFile(filepath.Join(tmp, spoolFile), os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return Staged{}, fmt.Errorf("configrepo: keep the upload: %w", err)
	}
	defer spool.Close()
	limited := &limitedReader{r: bundle, left: maxBundleBytes}
	_, err = io.Copy(spool, limited)
	switch {
	case errors.Is(err, ErrTooLarge):
		// Some of the rest is read, so that a client still sending gets
		// the answer instead of a closed connection.
		_, _ = io.CopyN(io.Discard, bundle, 1<<20)
		return Staged{}, ErrTooLarge
	case limited.failed != nil:
		return Staged{}, fmt.Errorf("%w: %w", ErrIncomplete, limited.failed)
	case err != nil:
		return Staged{}, fmt.Errorf("configrepo: keep the upload: %w", err)
	}

	// From here on the work is the server's, and only so much of it is
	// done at once. An upload waits for its turn as long as a check may
	// take, not longer: the answer has a deadline too.
	turn := time.NewTimer(s.turnWait)
	defer turn.Stop()
	select {
	case s.checks <- struct{}{}:
		defer func() { <-s.checks }()
	case <-turn.C:
		return Staged{}, ErrBusy
	case <-ctx.Done():
		return Staged{}, ctx.Err()
	}
	ctx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()

	if _, err := spool.Seek(0, io.SeekStart); err != nil {
		return Staged{}, fmt.Errorf("configrepo: read the upload: %w", err)
	}
	in := bufio.NewReaderSize(spool, 64<<10)
	header, ok := readBundleHeader(in)
	if !ok {
		return Staged{}, rejected("bundle.invalid")
	}
	if len(header.tips) != 1 || len(header.prerequisites) > 1 {
		return Staged{}, rejected("bundle.history")
	}
	tip := header.tips[0]
	position, err := spool.Seek(0, io.SeekCurrent)
	if err != nil {
		return Staged{}, fmt.Errorf("configrepo: read the upload: %w", err)
	}
	packStart := position - int64(in.Buffered())
	if rule := inspectPack(in); rule != "" {
		return Staged{}, rejected(rule)
	}
	if _, err := spool.Seek(packStart, io.SeekStart); err != nil {
		return Staged{}, fmt.Errorf("configrepo: read the upload: %w", err)
	}

	quarantine := view{gitDir: repo.gitDir, quarantine: filepath.Join(tmp, "objects")}
	if err := os.Mkdir(quarantine.quarantine, 0o700); err != nil {
		return Staged{}, fmt.Errorf("configrepo: prepare staging: %w", err)
	}
	if _, err := s.git.run(ctx, quarantine, spool, "index-pack", "--stdin", "--fix-thin", strictObjects,
		"--max-input-size="+strconv.Itoa(maxBundleBytes)); err != nil {
		// A pack git cannot read, or one that is not what the header
		// said, is the client's.
		return Staged{}, clientFault(ctx, err, "bundle.invalid")
	}
	// The tip must be a commit itself. git reads a tag as the commit it
	// names wherever a commit is asked for, and the tag would then be
	// kept with nothing having looked at it.
	if ok, err := s.isCommit(ctx, quarantine, tip); err != nil {
		return Staged{}, err
	} else if !ok {
		return Staged{}, rejected("bundle.invalid")
	}

	staged, err := s.check(ctx, quarantine, tip, header.prerequisites, head)
	if err != nil {
		return Staged{}, err
	}
	_ = spool.Close()
	if err := os.Remove(spool.Name()); err != nil {
		return Staged{}, fmt.Errorf("configrepo: keep the staged commit: %w", err)
	}
	if err := s.keepWhatTheCommitAdds(ctx, repo, tmp, staged); err != nil {
		return Staged{}, err
	}
	staged, keep, err = s.wait(k, tmp, staged)
	return staged, err
}

// wait keeps a commit that passed the checks waiting to be published. work
// is the directory that holds the objects the commit adds; moved says
// whether it is now the commit's place and no longer the caller's to remove.
func (s *Store) wait(k RepoKey, work string, staged Staged) (_ Staged, moved bool, err error) {
	staging, tmp, tip := s.stagingDir(k), work, staged.Commit
	staged.StagedAt = s.now().UTC().Truncate(time.Second)
	encoded, err := json.Marshal(staged)
	if err != nil {
		return Staged{}, false, fmt.Errorf("configrepo: record the staged commit: %w", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, stagedFile), encoded, 0o600); err != nil {
		return Staged{}, false, fmt.Errorf("configrepo: record the staged commit: %w", err)
	}
	final := filepath.Join(staging, tip)
	// One upload at a time takes a name, so that two of the same commit
	// do not remove each other's.
	s.mu.Lock()
	defer s.mu.Unlock()
	// The same commit uploaded again: the one that waits stays, so that a
	// publication reading it is not disturbed.
	if waiting, err := s.Staged(k, tip); err == nil {
		return waiting, false, nil
	}
	_ = os.RemoveAll(final) // an expired or broken one
	if err := os.Rename(tmp, final); err != nil {
		return Staged{}, false, fmt.Errorf("configrepo: keep the staged commit: %w", err)
	}
	s.forgetTheOldest(staging, tip)
	return staged, true, nil
}

// Restore makes a commit that holds what the commit target holds, built on
// head, checks it by the rules every upload is checked by and keeps it
// waiting to be published (ADR-017). head and target are commits of the
// repository of k: the caller has established that they are revisions of
// its scope. message is the commit's.
//
// The content was accepted once. It is checked again because the rules of
// then need not be the rules of now, nor the git of then the git of now:
// what they refuse today, at the door or in check, is a *RejectedError, and
// nothing is kept. A target that holds what head holds is
// ErrNothingToRestore.
func (s *Store) Restore(ctx context.Context, k RepoKey, head, target, message string) (Staged, error) {
	if !isObjectID(head) || !isObjectID(target) {
		return Staged{}, errors.New("configrepo: a rollback needs the commits of two revisions")
	}
	repo := view{gitDir: s.repoDir(k)}
	trees := make([]string, 0, 2)
	for _, commit := range []string{head, target} {
		if ok, err := s.isCommit(ctx, repo, commit); err != nil {
			return Staged{}, err
		} else if !ok {
			return Staged{}, telemetry.WithCode(fmt.Errorf("configrepo: the revision's commit %s is not in the repository", commit), telemetry.CodeCommitMissing)
		}
		out, err := s.git.run(ctx, repo, nil, "rev-parse", "--verify", "--quiet", commit+"^{tree}")
		if err != nil {
			return Staged{}, err
		}
		tree := strings.TrimSpace(string(out))
		if !isObjectID(tree) {
			return Staged{}, fmt.Errorf("configrepo: the commit %s names no tree", commit)
		}
		trees = append(trees, tree)
	}
	if trees[0] == trees[1] {
		return Staged{}, ErrNothingToRestore
	}

	staging := s.stagingDir(k)
	if err := os.MkdirAll(staging, 0o700); err != nil {
		return Staged{}, fmt.Errorf("configrepo: prepare staging: %w", err)
	}
	s.sweepDue()
	s.sweep(staging)
	tmp, err := os.MkdirTemp(staging, incomingPrefix)
	if err != nil {
		return Staged{}, fmt.Errorf("configrepo: prepare staging: %w", err)
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.RemoveAll(tmp)
		}
	}()

	// A check like any other: it takes a turn, and has the time of one.
	turn := time.NewTimer(s.turnWait)
	defer turn.Stop()
	select {
	case s.checks <- struct{}{}:
		defer func() { <-s.checks }()
	case <-turn.C:
		return Staged{}, ErrBusy
	case <-ctx.Done():
		return Staged{}, ctx.Err()
	}
	ctx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()

	// The commit is written where an uploaded one would be unpacked: in a
	// quarantine of its own, beside the repository and not in it.
	quarantine := view{gitDir: repo.gitDir, quarantine: filepath.Join(tmp, "objects")}
	if err := os.Mkdir(quarantine.quarantine, 0o700); err != nil {
		return Staged{}, fmt.Errorf("configrepo: prepare staging: %w", err)
	}
	// First what the door does first: the objects of the tree go through
	// index-pack with strictObjects, as an uploaded pack does. git reads
	// the modes of a tree already tidied everywhere else, check included,
	// and a tree an older git let in would be restored (ADR-030).
	if err := s.checkLikeTheDoor(ctx, repo, tmp, target, trees[1]); err != nil {
		return Staged{}, err
	}
	at := s.now().Unix()
	raw := fmt.Sprintf("tree %s\nparent %s\nauthor %s %d +0000\ncommitter %s %d +0000\n\n%s\n",
		trees[1], head, restorer, at, restorer, at, message)
	out, err := s.git.run(ctx, quarantine, strings.NewReader(raw), "hash-object", "-t", "commit", "-w", "--stdin")
	if err != nil {
		return Staged{}, err
	}
	tip := strings.TrimSpace(string(out))
	if !isObjectID(tip) {
		return Staged{}, errors.New("configrepo: git did not name the commit it wrote")
	}
	staged, err := s.check(ctx, quarantine, tip, []string{head}, head)
	var refused *RejectedError
	if errors.As(err, &refused) && slices.Contains(refused.Rules(), "bundle.invalid") {
		// Nobody sent these objects: they are the repository's own. What
		// git could not read of them is a fault here, and not a content
		// that breaks the rules.
		return Staged{}, fmt.Errorf("configrepo: the repository does not hold the commit %s whole", target)
	}
	if err != nil {
		return Staged{}, err
	}
	// What waits is the one object the commit adds, itself: its tree and
	// everything under it are the repository's already.
	staged, keep, err = s.wait(k, tmp, staged)
	return staged, err
}

// checkLikeTheDoor packs the tree of the commit target, as it is in the
// repository, and has index-pack read the pack with strictObjects in a
// directory of work that is removed after. What that refuses is a
// *RejectedError of the same rule an upload gets for it (bundle.invalid).
// That the repository cannot give the objects is not: it is a fault here.
func (s *Store) checkLikeTheDoor(ctx context.Context, repo view, work, target, tree string) error {
	objects, err := s.git.run(ctx, repo, nil, "rev-list", "--objects", "--no-walk", tree)
	if err != nil {
		return fmt.Errorf("configrepo: read the commit %s to check it again: %w", target, err)
	}
	pack, err := s.git.run(ctx, repo, bytes.NewReader(objects), "pack-objects", "--stdout", "-q")
	if err != nil {
		return fmt.Errorf("configrepo: read the commit %s to check it again: %w", target, err)
	}
	scratch := filepath.Join(work, "door")
	if err := os.Mkdir(scratch, 0o700); err != nil {
		return fmt.Errorf("configrepo: prepare staging: %w", err)
	}
	defer os.RemoveAll(scratch)
	if _, err := s.git.run(ctx, view{gitDir: repo.gitDir, quarantine: scratch}, bytes.NewReader(pack),
		"index-pack", "--stdin", strictObjects); err != nil {
		return clientFault(ctx, err, "bundle.invalid")
	}
	return nil
}

const incomingPrefix = "incoming-"

// isCommit reports whether id names a commit object in v: the object
// itself, not a tag that leads to one.
//
// "No" is an answer only when it was found out: git ran, ended well, said
// the object is missing and complained of nothing, and every pack is there
// with its index and can be opened by this process. git ends well and
// answers "missing" for an object whose file it may not open and for one in
// a pack it found damaged (it says so on its standard error only), and for
// one in a pack it may not open or whose index is gone (it says nothing).
// None of these is "no", and a git that failed is not either. They are
// errors with a cause of their own for the log
// (telemetry.CodeStoreUnreadable), so that a repository that cannot be
// read is not taken for one that lost a commit (ADR-024).
func (s *Store) isCommit(ctx context.Context, v view, id string) (bool, error) {
	if !fullObjectID.MatchString(id) {
		return false, nil
	}
	// A scope without a repository holds nothing, and that is known: the
	// directory above it was read and has no such entry. (A directory that
	// cannot be looked into is another error, and git fails on it below.)
	if _, err := os.Lstat(v.gitDir); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	// --batch-check ends well whether the object is there or not, and
	// says which. The id is a whole object id: nothing in it is read as a
	// revision or as a second line.
	out, complained, err := s.git.exec.RunHeeding(ctx, v.of(), strings.NewReader(id+"\n"), "cat-file", "--batch-check=%(objecttype)")
	var failed *gitError
	switch {
	case errors.As(err, &failed):
		return false, telemetry.WithCode(err, telemetry.CodeStoreUnreadable)
	case err != nil:
		return false, err
	}
	switch answer := strings.TrimSpace(string(out)); answer {
	case "commit":
		return true, nil
	case id + " missing":
		if complained {
			return false, telemetry.WithCode(fmt.Errorf("configrepo: whether the repository holds %s cannot be told: git found something wrong with the repository", id), telemetry.CodeStoreUnreadable)
		}
		if err := readable(v); err != nil {
			return false, telemetry.WithCode(fmt.Errorf("configrepo: whether the repository holds %s cannot be told: %w", id, err), telemetry.CodeStoreUnreadable)
		}
		return false, nil
	case "tree", "blob", "tag": // another kind of object
		return false, nil
	default:
		// Nothing, or what git does not answer: neither the object nor its
		// absence (the seventh review's B-L12).
		return false, telemetry.WithCode(fmt.Errorf("configrepo: whether the repository holds %s cannot be told: git gave no answer it gives", id), telemetry.CodeStoreUnreadable)
	}
}

var fullObjectID = regexp.MustCompile(`^[0-9a-f]{40}$`)

// openable reports whether the file at path, of the type its directory
// gives, is a file this process can open. What is not a file (a FIFO, a
// directory, a link) is not opened: opening a FIFO waits for a writer. It
// is opened without waiting and asked again, so that what took its place
// since cannot hold the open either (the seventh review's B-M10).
func openable(path string, kind fs.FileMode) error {
	if !kind.IsRegular() {
		return fmt.Errorf("%s is not a file", filepath.Base(path))
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil {
		return err
	} else if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a file", filepath.Base(path))
	}
	return nil
}

// readable reports whether the packs of v are what git reads them as: each
// is a pack and its index, both there, and this process can open both. git
// says nothing of a pack it may not open, of a pack whose index is not
// there, or of an index whose pack is not, and answers as if the objects in
// it did not exist. (Of a loose object's file, or a directory, that it may
// not open git complains, and isCommit heeds that.)
//
// git gives a pack its name before it gives the index its: one that is
// asked while another upload's pack arrives may find the pack alone and
// answer that the repository cannot be read. The next asking finds both.
func readable(v view) error {
	dirs := []string{filepath.Join(v.gitDir, "objects")}
	if v.quarantine != "" {
		dirs = append(dirs, v.quarantine)
	}
	for _, dir := range dirs {
		entries, err := os.ReadDir(filepath.Join(dir, "pack"))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		packs, indexes := map[string]bool{}, map[string]bool{}
		for _, e := range entries {
			if name, ok := strings.CutSuffix(e.Name(), ".pack"); ok {
				packs[name] = true
			} else if name, ok := strings.CutSuffix(e.Name(), ".idx"); ok {
				indexes[name] = true
			} else {
				continue
			}
			if err := openable(filepath.Join(dir, "pack", e.Name()), e.Type()); err != nil {
				return err
			}
		}
		for name := range packs {
			if !indexes[name] {
				return fmt.Errorf("the pack %s has no index", name)
			}
		}
		for name := range indexes {
			if !packs[name] {
				return fmt.Errorf("the index %s has no pack", name)
			}
		}
	}
	return nil
}

// keepWhatTheCommitAdds replaces what the bundle brought with the objects
// the checked commit reaches and its parent does not. What else was in the
// bundle, and what git copied from the repository to complete a thin pack,
// is dropped: what waits is never larger than the revision.
func (s *Store) keepWhatTheCommitAdds(ctx context.Context, repo view, work string, st Staged) error {
	brought := filepath.Join(work, "objects")
	revs := st.Commit + "\n"
	if st.Parent != "" {
		revs += "^" + st.Parent + "\n"
	}
	pack, err := s.git.run(ctx, view{gitDir: repo.gitDir, quarantine: brought}, strings.NewReader(revs),
		"pack-objects", "--revs", "--stdout", "-q")
	if err != nil {
		return err
	}
	kept := filepath.Join(work, "kept")
	if err := os.Mkdir(kept, 0o700); err != nil {
		return fmt.Errorf("configrepo: keep the staged commit: %w", err)
	}
	if _, err := s.git.run(ctx, view{gitDir: repo.gitDir, quarantine: kept}, bytes.NewReader(pack),
		"index-pack", "--stdin", strictObjects); err != nil {
		return err
	}
	if err := os.RemoveAll(brought); err != nil {
		return fmt.Errorf("configrepo: keep the staged commit: %w", err)
	}
	if err := os.Rename(kept, brought); err != nil {
		return fmt.Errorf("configrepo: keep the staged commit: %w", err)
	}
	return nil
}

// forgetTheOldest keeps at most maxStaged commits waiting in one scope.
// The caller holds mu. The commit just added is never the one to go.
func (s *Store) forgetTheOldest(staging, added string) {
	entries, err := os.ReadDir(staging)
	if err != nil {
		return
	}
	type waiting struct {
		name string
		at   time.Time
	}
	var all []waiting
	for _, e := range entries {
		if !isObjectID(e.Name()) || e.Name() == added {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(staging, e.Name(), stagedFile))
		var st Staged
		if err != nil || json.Unmarshal(raw, &st) != nil {
			continue // the sweep removes it
		}
		all = append(all, waiting{e.Name(), st.StagedAt})
	}
	sort.Slice(all, func(i, j int) bool {
		if !all[i].at.Equal(all[j].at) {
			return all[i].at.Before(all[j].at)
		}
		return all[i].name < all[j].name
	})
	for len(all) > maxStaged-1 {
		_ = os.RemoveAll(filepath.Join(staging, all[0].name))
		all = all[1:]
	}
}

// limitedReader reads up to a limit. When there is more it fails with
// ErrTooLarge, and it remembers when reading itself failed.
type limitedReader struct {
	r      io.Reader
	left   int
	failed error
}

func (l *limitedReader) Read(p []byte) (int, error) {
	if l.left <= 0 {
		// Is there more? One byte tells.
		var one [1]byte
		if n, _ := l.r.Read(one[:]); n > 0 {
			return 0, ErrTooLarge
		}
		return 0, io.EOF
	}
	if len(p) > l.left {
		p = p[:l.left]
	}
	n, err := l.r.Read(p)
	l.left -= n
	if err != nil && err != io.EOF {
		l.failed = err
	}
	return n, err
}

type bundleHeader struct {
	prerequisites []string
	tips          []string
}

// readBundleHeader reads the header of a Git bundle (version 2, or 3 with
// SHA-1 objects and no filter) and leaves r at the pack.
func readBundleHeader(r *bufio.Reader) (bundleHeader, bool) {
	var h bundleHeader
	line, ok := headerLine(r)
	if !ok || (line != "# v2 git bundle" && line != "# v3 git bundle") {
		return h, false
	}
	v3 := line == "# v3 git bundle"
	for range 16 {
		line, ok := headerLine(r)
		switch {
		case !ok:
			return h, false
		case line == "":
			return h, true
		case v3 && line == "@object-format=sha1":
		case line[0] == '-':
			id, _, _ := strings.Cut(line[1:], " ")
			if !isObjectID(id) {
				return h, false
			}
			h.prerequisites = append(h.prerequisites, id)
		default:
			id, ref, found := strings.Cut(line, " ")
			if !isObjectID(id) || !found || ref == "" {
				return h, false
			}
			h.tips = append(h.tips, id)
		}
	}
	return h, false
}

func headerLine(r *bufio.Reader) (string, bool) {
	line, err := r.ReadSlice('\n')
	if err != nil {
		return "", false
	}
	return string(line[:len(line)-1]), true
}

type treeEntry struct {
	path string
	oid  string
	size int
}

// check applies the rules to the commit tip, whose objects are in the
// quarantine q.
func (s *Store) check(ctx context.Context, q view, tip string, prerequisites []string, head string) (Staged, error) {
	var v violations

	// The commit object.
	raw, err := s.git.run(ctx, q, nil, "cat-file", "commit", tip)
	if errors.Is(err, errOutputLimit) {
		return Staged{}, rejected("commit.too_large")
	}
	if err != nil {
		return Staged{}, clientFault(ctx, err, "bundle.invalid")
	}
	if len(raw) > maxCommitBytes {
		return Staged{}, rejected("commit.too_large")
	}
	parents, headersOK := commitParents(raw)
	if !headersOK {
		return Staged{}, rejected("commit.header")
	}
	if len(parents) > 1 {
		return Staged{}, rejected("commit.parents")
	}
	// The bundle carries this one commit: what it is built on is named as
	// the prerequisite, not sent along.
	if strings.Join(parents, " ") != strings.Join(prerequisites, " ") {
		return Staged{}, rejected("bundle.history")
	}
	parent := strings.Join(parents, "")
	if parent != head {
		return Staged{}, ErrParentMismatch
	}
	checkContent(&v, commitName, raw)

	// The tree.
	// Directories are listed too (-t): one without a file in it would
	// otherwise be kept with a name no rule has seen.
	listing, err := s.git.run(ctx, q, nil, "ls-tree", "-r", "-t", "-z", "-l", "--full-tree", tip)
	if errors.Is(err, errOutputLimit) {
		return Staged{}, rejected("tree.too_many_files")
	}
	if err != nil {
		return Staged{}, clientFault(ctx, err, "bundle.invalid")
	}
	var entries []treeEntry
	var manifest *treeEntry
	var directories []string
	inUse := map[string]bool{}
	total, pathsOK := 0, true
	for _, item := range bytes.Split(listing, []byte{0}) {
		if len(item) == 0 {
			continue
		}
		meta, path, found := strings.Cut(string(item), "\t")
		fields := strings.Fields(meta)
		if !found || len(fields) != 4 {
			return Staged{}, rejected("bundle.invalid")
		}
		if fields[0] == "040000" && fields[1] == "tree" {
			if len(directories) >= (maxFiles+1)*maxDepth {
				return Staged{}, rejected("tree.too_many_files")
			}
			directories = append(directories, path)
			continue
		}
		if len(entries) >= maxFiles+1 {
			return Staged{}, rejected("tree.too_many_files")
		}
		for dir := parentOf(path); dir != "" && !inUse[dir]; dir = parentOf(dir) {
			inUse[dir] = true
		}
		if rule := checkPath(path); rule != "" {
			v.add(rule, path, 0)
			pathsOK = false
		}
		if fields[0] != "100644" || fields[1] != "blob" {
			v.add("tree.mode", path, 0)
			pathsOK = false
			continue
		}
		size, err := strconv.Atoi(fields[3])
		if err != nil || size < 0 {
			return Staged{}, rejected("bundle.invalid")
		}
		if size > maxFileBytes {
			v.add("file.too_large", path, 0)
			pathsOK = false
			continue
		}
		total += size
		entries = append(entries, treeEntry{path: path, oid: fields[2], size: size})
	}
	if total > maxTotalBytes {
		return Staged{}, rejected("tree.too_large")
	}
	// Every directory is on the way to a file, so its name is part of a
	// path the rules above have seen.
	for _, dir := range directories {
		if !inUse[dir] {
			v.add("tree.empty", dir, 0)
			pathsOK = false
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].path < entries[j].path })
	paths := make([]string, len(entries))
	for i, e := range entries {
		paths[i] = e.path
	}
	for _, path := range caseConflicts(paths) {
		v.add("path.case_conflict", path, 0)
		pathsOK = false
	}
	for i := range entries {
		if entries[i].path == ManifestPath {
			manifest = &entries[i]
		}
	}

	// The content: read once, hashed, checked, and laid out for the scan.
	contents, err := s.readBlobs(ctx, q, entries)
	if err != nil {
		return Staged{}, clientFault(ctx, err, "bundle.invalid")
	}
	laid, err := s.scans.make(ctx)
	if err != nil {
		return Staged{}, err
	}
	defer laid.remove()
	const neutral, real = "scan-neutral", "scan-paths"
	if err := layScanDir(laid.root, neutral, 0o700); err != nil {
		return Staged{}, scanLayout(inTemp, err)
	}
	files := make(map[string][32]byte, len(entries))
	names := map[string]string{neutralName(len(entries)): commitName}
	if err := layScanFile(laid.root, filepath.Join(neutral, neutralName(len(entries))), raw, 0o600); err != nil {
		return Staged{}, scanLayout(inTemp, err)
	}
	var manifestRaw []byte
	for i, e := range entries {
		content := contents[i]
		checkContent(&v, e.path, content)
		if e.path == ManifestPath {
			manifestRaw = content
		} else {
			files[e.path] = sha256.Sum256(content)
		}
		names[neutralName(i)] = e.path
		if err := layScanFile(laid.root, filepath.Join(neutral, neutralName(i)), content, 0o600); err != nil {
			return Staged{}, scanLayout(inTemp, err)
		}
		// Under its own name too, for the rules that look at names. Only
		// when every path passed: then each is plain and inside real.
		if pathsOK {
			target := filepath.Join(real, filepath.FromSlash(e.path))
			if err := layScanDir(laid.root, filepath.Dir(target), 0o700); err != nil {
				return Staged{}, scanLayout(inTemp, err)
			}
			if err := layScanFile(laid.root, target, content, 0o600); err != nil {
				return Staged{}, scanLayout(inTemp, err)
			}
		}
	}

	// The manifest.
	if manifest == nil {
		v.add("manifest.missing", ManifestPath, 0)
	} else {
		checkManifest(&v, manifestRaw, files)
	}

	// Secrets. Twice: under neutral names, where no rule about names can
	// excuse a file, and under the real names, for the rules that only
	// fire on certain names.
	seen := map[Violation]bool{}
	report := func(found []finding, name func(string) string) {
		for _, f := range found {
			hit := Violation{Rule: "secret." + f.Rule, Path: printable(name(f.File)), Line: f.Line}
			if !seen[hit] {
				seen[hit] = true
				v.add(hit.Rule, hit.Path, hit.Line)
			}
		}
	}
	scanStep("laid out", laid.dir)
	found, err := s.scanner.scan(ctx, filepath.Join(laid.dir, neutral))
	if err != nil {
		return Staged{}, err
	}
	report(found, func(file string) string { return names[file] })
	if pathsOK && len(entries) > 0 {
		if found, err = s.scanner.scan(ctx, filepath.Join(laid.dir, real)); err != nil {
			return Staged{}, err
		}
		report(found, func(file string) string { return file })
	}
	// Both scans read by name. What they found counts only if the name was
	// the layout's all along.
	scanStep("scanned", laid.dir)
	if err := laid.intact(); err != nil {
		return Staged{}, err
	}

	if err := v.err(); err != nil {
		return Staged{}, err
	}
	return Staged{
		Commit: tip, Parent: parent,
		ManifestHash:  hex.EncodeToString(sha256Sum(manifestRaw)),
		PolicyVersion: PolicyVersion,
		Files:         len(entries) - 1,
	}, nil
}

// parentOf returns the directory of a path in a tree, "" at the top.
func parentOf(path string) string {
	i := strings.LastIndexByte(path, '/')
	if i < 0 {
		return ""
	}
	return path[:i]
}

func sha256Sum(b []byte) []byte {
	sum := sha256.Sum256(b)
	return sum[:]
}

func neutralName(i int) string { return fmt.Sprintf("%06d.txt", i) }

// clientFault turns a git failure on the client's objects into a
// rejection. A cancelled request and a git that could not run stay errors.
func clientFault(ctx context.Context, err error, rule string) error {
	var failed *gitError
	if ctx.Err() == nil && errors.As(err, &failed) {
		return rejected(rule)
	}
	return err
}

// commitParents reads the header of a commit object and returns its
// parents. Only the four headers every commit has are accepted: tree,
// parent, author and committer. A signature or any other header is
// refused, since nothing here would check what it says.
func commitParents(raw []byte) (parents []string, ok bool) {
	head, _, found := bytes.Cut(raw, []byte("\n\n"))
	if !found {
		return nil, false
	}
	count := map[string]int{}
	for _, line := range strings.Split(string(head), "\n") {
		key, value, found := strings.Cut(line, " ")
		if !found {
			return nil, false
		}
		count[key]++
		switch key {
		case "tree":
			if !isObjectID(value) {
				return nil, false
			}
		case "parent":
			if !isObjectID(value) {
				return nil, false
			}
			parents = append(parents, value)
		case "author", "committer":
		default:
			return nil, false
		}
	}
	if count["tree"] != 1 || count["author"] != 1 || count["committer"] != 1 {
		return nil, false
	}
	return parents, true
}

// readBlobs returns the content of each entry, in order.
func (s *Store) readBlobs(ctx context.Context, q view, entries []treeEntry) ([][]byte, error) {
	if len(entries) == 0 {
		return nil, nil
	}
	var request bytes.Buffer
	for _, e := range entries {
		request.WriteString(e.oid + "\n")
	}
	out, err := s.git.run(ctx, q, &request, "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	contents := make([][]byte, len(entries))
	for i, e := range entries {
		line, rest, found := bytes.Cut(out, []byte("\n"))
		want := fmt.Sprintf("%s blob %d", e.oid, e.size)
		if !found || string(line) != want || len(rest) < e.size+1 || rest[e.size] != '\n' {
			return nil, &gitError{Command: "cat-file", Err: errors.New("unexpected answer"), Stderr: "an object is not what the tree said"}
		}
		contents[i] = rest[:e.size]
		out = rest[e.size+1:]
	}
	return contents, nil
}

// maxPacks is how many packs are made at once. Each is held in memory
// whole, and none is larger than the limit on git's output.
const maxPacks = 4

// Pack returns what a commit of the repository holds as a Git pack: the
// commit, its directories and its files, and nothing of its history. It is
// what a Worker needs to apply the revision (ADR-015). The caller has
// established that the commit is a revision of k.
func (s *Store) Pack(ctx context.Context, k RepoKey, commit string) ([]byte, error) {
	if !isObjectID(commit) {
		return nil, ErrUnknownCommit
	}
	select {
	case s.packs <- struct{}{}:
		defer func() { <-s.packs }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	repo := view{gitDir: s.repoDir(k)}
	if ok, err := s.isCommit(ctx, repo, commit); err != nil {
		return nil, err
	} else if !ok {
		return nil, ErrUnknownCommit
	}
	objects, err := s.git.run(ctx, repo, nil, "rev-list", "--objects", "--no-walk", commit)
	if err != nil {
		return nil, err
	}
	return s.git.run(ctx, repo, bytes.NewReader(objects), "pack-objects", "--stdout", "-q")
}

// Staged returns the commit of k that waits to be published.
func (s *Store) Staged(k RepoKey, commit string) (Staged, error) {
	if !isObjectID(commit) {
		return Staged{}, ErrUnknownCommit
	}
	raw, err := os.ReadFile(filepath.Join(s.stagingDir(k), commit, stagedFile))
	if err != nil {
		return Staged{}, ErrUnknownCommit
	}
	var st Staged
	if err := json.Unmarshal(raw, &st); err != nil || st.Commit != commit || !s.now().Before(st.ExpiresAt()) {
		return Staged{}, ErrUnknownCommit
	}
	return st, nil
}

// Promote copies the objects of a staged commit into the repository: the
// objects the commit reaches that its parent does not, and nothing else
// that came in the bundle. An object the repository holds already is not
// written a second time (--local leaves out what is found there): a commit
// that brings back files of an earlier revision, as a rollback does, adds
// little more than itself. It does not move the head.
func (s *Store) Promote(ctx context.Context, k RepoKey, st Staged) error {
	repo := view{gitDir: s.repoDir(k)}
	q := view{gitDir: repo.gitDir, quarantine: filepath.Join(s.stagingDir(k), st.Commit, "objects")}
	revs := st.Commit + "\n"
	if st.Parent != "" {
		revs += "^" + st.Parent + "\n"
	}
	pack, err := s.git.run(ctx, q, strings.NewReader(revs), "pack-objects", "--revs", "--local", "--stdout", "-q")
	if err != nil {
		return err
	}
	// A pack says after its signature and version how many objects it
	// holds. None: the repository has them all, the commit included.
	if len(pack) < 12 {
		return errors.New("configrepo: git wrote no pack of the staged commit")
	}
	if binary.BigEndian.Uint32(pack[8:12]) > 0 {
		if _, err := s.git.run(ctx, repo, bytes.NewReader(pack), "index-pack", "--stdin", strictObjects); err != nil {
			return err
		}
	}
	if ok, err := s.isCommit(ctx, repo, st.Commit); err != nil {
		return err
	} else if !ok {
		return fmt.Errorf("configrepo: the commit %s did not reach the repository", st.Commit)
	}
	return nil
}

// SetHead makes the repository's branch point at commit ("" for a scope
// without revisions). The database decides what the head is; this makes
// the repository say the same.
func (s *Store) SetHead(ctx context.Context, k RepoKey, commit string) error {
	if err := s.ensureRepo(ctx, k); err != nil {
		return err
	}
	repo := view{gitDir: s.repoDir(k)}
	out, err := s.git.run(ctx, repo, nil, "for-each-ref", "--format=%(objectname)", headRef)
	if err != nil {
		return err
	}
	current := strings.TrimSpace(string(out))
	switch {
	case current == commit:
		return nil
	case commit == "":
		_, err = s.git.run(ctx, repo, nil, "update-ref", "-d", headRef)
	default:
		_, err = s.git.run(ctx, repo, nil, "update-ref", headRef, commit)
	}
	return err
}

// Head returns the commit the repository's branch points at, "" when the
// repository has none or does not exist.
func (s *Store) Head(ctx context.Context, k RepoKey) (string, error) {
	if _, err := os.Stat(filepath.Join(s.repoDir(k), "HEAD")); err != nil {
		return "", nil
	}
	out, err := s.git.run(ctx, view{gitDir: s.repoDir(k)}, nil, "for-each-ref", "--format=%(objectname)", headRef)
	return strings.TrimSpace(string(out)), err
}

// Discard forgets a staged commit.
func (s *Store) Discard(k RepoKey, commit string) {
	if isObjectID(commit) {
		_ = os.RemoveAll(filepath.Join(s.stagingDir(k), commit))
	}
}

// sweep removes what no longer waits in one staging directory: commits
// past their time and uploads that were left unfinished.
func (s *Store) sweep(staging string) {
	entries, err := os.ReadDir(staging)
	if err != nil {
		return
	}
	now := s.now()
	for _, e := range entries {
		path := filepath.Join(staging, e.Name())
		if strings.HasPrefix(e.Name(), incomingPrefix) {
			// An upload in progress is younger than any request lasts.
			if info, err := e.Info(); err == nil && now.Sub(info.ModTime()) > 15*time.Minute {
				_ = os.RemoveAll(path)
			}
			continue
		}
		raw, err := os.ReadFile(filepath.Join(path, stagedFile))
		var st Staged
		if err != nil || json.Unmarshal(raw, &st) != nil || !now.Before(st.ExpiresAt()) {
			_ = os.RemoveAll(path)
		}
	}
}

// sweepDue sweeps every scope when that was last done long enough ago. A
// scope nobody uploads to again is cleared by the uploads to the others.
func (s *Store) sweepDue() {
	s.mu.Lock()
	due := s.now().Sub(s.lastSweep) >= sweepEvery
	if due {
		s.lastSweep = s.now()
	}
	s.mu.Unlock()
	if due {
		// The upload that is due does not wait for the removal of what a
		// killed server laid out, nor for the locks of what is in use.
		s.sweeping.Go(func() { s.scans.sweep(context.Background()) })
		s.sweepAll()
	}
}

// sweepAll clears staging and the repositories that were not finished.
func (s *Store) sweepAll() {
	tenants, _ := os.ReadDir(filepath.Join(s.root, "staging"))
	for _, t := range tenants {
		scopes, _ := os.ReadDir(filepath.Join(s.root, "staging", t.Name()))
		for _, sc := range scopes {
			s.sweep(filepath.Join(s.root, "staging", t.Name(), sc.Name()))
		}
	}
	// Repositories that were being made when the server stopped.
	now := s.now()
	tenants, _ = os.ReadDir(filepath.Join(s.root, "repos"))
	for _, t := range tenants {
		repos, _ := os.ReadDir(filepath.Join(s.root, "repos", t.Name()))
		for _, r := range repos {
			if !strings.HasPrefix(r.Name(), newRepoPrefix) {
				continue
			}
			if info, err := r.Info(); err == nil && now.Sub(info.ModTime()) > 15*time.Minute {
				_ = os.RemoveAll(filepath.Join(s.root, "repos", t.Name(), r.Name()))
			}
		}
	}
}

const newRepoPrefix = ".new-"
