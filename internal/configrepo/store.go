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
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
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
	// maxChecked is how many commits the store remembers to have checked.
	// One that was forgotten is checked once more when it is published.
	maxChecked = 4096
	// sweepEvery is how often what no longer waits is removed from every
	// scope, when uploads arrive at all.
	sweepEvery = 10 * time.Minute
	// unfinished is how old a directory of a request is when it may be one
	// that was left. No request lasts so long (rollbackTimeout), and one
	// that still holds it (room) is asked besides: the clock may be set.
	unfinished = 15 * time.Minute
	// maxRecord is more than any record the store writes has.
	maxRecord = 64 << 10
	// maxAhead is how far ahead of the clock the date of a waiting commit
	// may be. A clock that is put right by a second does not make a commit
	// that was uploaded just now one nobody knows.
	maxAhead = time.Minute
	// stagingLock is the file dirlock keeps in a staging directory where a
	// directory cannot be locked itself (Windows). Nothing reads it.
	stagingLock = "lock"
	headRef     = "refs/heads/main"
	stagedFile  = "staged.json"
	spoolFile   = "bundle"
	// strictObjects makes git refuse, not just mention, what it finds odd
	// in a tree or a commit. A file mode git would quietly read as 100644
	// is among these.
	strictObjects = "--strict=badFilemode=error,zeroPaddedFilemode=error,emptyName=error,fullPathname=error," +
		"hasDot=error,hasDotdot=error,hasDotgit=error,nullSha1=error,nulInCommit=error"
	// commitName is how the commit object itself (author, committer and
	// message) is named in a violation. No file can have this path.
	commitName = ".git/commit"
)

// discardWait is how long a publication that is done waits for the lock of
// staging, to remove the commit that waited. One that is left goes when its
// time is over. Tests shorten it.
var discardWait = 5 * time.Second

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
	// mu guards checked, lastSweep, trimmed, stuck and kept. It is the last lock to
	// be taken: under it nothing waits for another (own).
	mu sync.Mutex
	// checked is the waiting commits this process checked itself
	// (Checked). It is not written down: another process, or this one
	// after a restart, may check otherwise.
	checked   map[scopedCommit]outcome
	lastSweep time.Time
	// trimmed is how many commits the sweeps set aside for the limit, by
	// scope. The next upload, or the start, tells the log (logTrimmed).
	trimmed map[string]int
	// stuck is how many entries the last sweep of all scopes left though they
	// have to go, by scope. It is told as trimmed is, once for each such sweep: an
	// upload sweeps its own scope too, and says nothing.
	stuck map[string]int
	// kept is how often what waited could not be put back (undo), by scope.
	kept map[string]int
	// sweeping is the sweep of the scans' place an upload began.
	sweeping sync.WaitGroup
	// step is told where the store is with a waiting commit. Tests have
	// something happen at that moment.
	step func(step, path string)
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
	return storeOn(root, g, s, scans), nil
}

// storeOn is the store at root, with a scanner that was tried.
func storeOn(root string, g git, s scanner, scans scanPlace) *Store {
	store := &Store{root: root, git: g, scanner: s, scans: scans, now: time.Now, checks: make(chan struct{}, maxChecks), turnWait: CheckTimeout,
		packs: make(chan struct{}, maxPacks), checked: map[scopedCommit]outcome{}, trimmed: map[string]int{}, stuck: map[string]int{}, kept: map[string]int{}, step: func(string, string) {}}
	store.sweepAll()
	store.lastSweep = store.now()
	return store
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
	if err := rename(tmp, dir); err != nil {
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
	own, err := s.newRoom(k)
	if err != nil {
		return Staged{}, err
	}
	defer own.leave()

	// The whole bundle first, into a file of this upload. How long the
	// client takes to send it is then no part of the time git is given,
	// and nothing is asked of git before the pack has been looked at.
	spool, err := os.OpenFile(filepath.Join(own.work, spoolFile), os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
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
	done, err := s.takeTurn(ctx)
	if err != nil {
		return Staged{}, err
	}
	defer done()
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

	quarantine := view{gitDir: repo.gitDir, quarantine: filepath.Join(own.work, "objects")}
	if err := os.Mkdir(quarantine.quarantine, 0o700); err != nil {
		return Staged{}, fmt.Errorf("configrepo: prepare staging: %w", err)
	}
	pack := io.NewSectionReader(spool, packStart, maxBundleBytes)
	if err := s.take(ctx, quarantine, pack, func() (bool, error) {
		if _, err := pack.Seek(0, io.SeekStart); err != nil {
			return false, fmt.Errorf("configrepo: read the upload: %w", err)
		}
		raw, err := io.ReadAll(pack)
		if err != nil {
			return false, fmt.Errorf("configrepo: read the upload: %w", err)
		}
		return s.atFault(ctx, repo, raw, tip, head)
	}, "--max-input-size="+strconv.Itoa(maxBundleBytes)); err != nil {
		return Staged{}, err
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
	if err := s.keepWhatTheCommitAdds(ctx, repo, own.work, staged); err != nil {
		return Staged{}, err
	}
	return s.wait(ctx, k, own, staged)
}

// room is the directory of one request in staging, and the lock of it, which
// says that the request goes on.
type room struct {
	work string
	free func()
}

// newRoom makes one, after what no longer waits was cleared away.
func (s *Store) newRoom(k RepoKey) (*room, error) {
	staging, r := s.stagingDir(k), &room{free: func() {}}
	err := os.MkdirAll(staging, 0o700)
	if err == nil {
		s.sweepDue()
		s.sweep(staging)
		r.work, err = os.MkdirTemp(staging, incomingPrefix)
	}
	var free func()
	if err == nil {
		free, err = dirlock.Try(r.work, stagingLock)
	}
	if err == nil {
		r.free = sync.OnceFunc(free)
		s.step("room", r.work)
		// A sweep whose clock is ahead may have had the lock first. Then the
		// directory has another name by now.
		_, err = os.Lstat(r.work)
	}
	if err != nil {
		r.leave()
		return nil, fmt.Errorf("configrepo: prepare staging: %w", err)
	}
	return r, nil
}

// leave ends it, with what is still there. nil is none.
func (r *room) leave() {
	if r != nil && r.work != "" {
		r.free()
		_ = os.RemoveAll(r.work)
	}
}

// errStagingHeld is ErrBusy for an upload that had its turn and whose scope's
// staging directory somebody else kept locked. The caller says so in the log:
// the answer is the same as when too many are being checked.
var errStagingHeld = fmt.Errorf("%w: the lock of the staging directory is held", ErrBusy)

// own takes the lock of a staging directory (dirlock). Whatever gives a
// commit its place there, replaces it or takes it away looks and acts under
// it, in this process and in any other on the same store. ErrBusy: ctx ended
// before it was free. What is long, the removal of files, is not done under
// it.
//
// The order of the locks: the turn of a check (takeTurn), this one, mu. A
// transaction of the database, which holds the scope's lock there, never
// waits for this one, and nothing is asked of the database under it.
func (s *Store) own(ctx context.Context, staging string) (release func(), err error) {
	s.step("wait", staging)
	if ctx.Err() != nil {
		return nil, ErrBusy
	}
	release, err = dirlock.Lock(ctx, staging, stagingLock)
	if errors.Is(err, dirlock.ErrBusy) {
		return nil, errStagingHeld
	}
	if err != nil {
		return nil, fmt.Errorf("configrepo: lock staging: %w", err)
	}
	return release, nil
}

// rename and link are those of os. Tests have them refuse what a system refuses.
var rename, link = os.Rename, os.Link

// aside takes what stands under these names in staging away from them, whole,
// and returns where it is now: among what requests left unfinished, where
// nothing waits. The caller holds the lock (own), and removes it without.
func aside(staging string, names ...string) (dirs []string, err error) {
	for _, name := range names {
		to := filepath.Join(staging, incomingPrefix+rand.Text())
		from := filepath.Join(staging, name)
		if isObjectID(name) || strings.HasPrefix(name, incomingPrefix) {
			writable(from)
		}
		if failed := rename(from, to); failed != nil {
			err = errors.Join(err, failed)
		} else {
			dirs = append(dirs, to)
		}
	}
	return dirs, err
}

// remove removes what was put aside, and what is in it whatever its modes are.
// What cannot be removed now is dated back, so that the next sweep tries again,
// whatever date it had. Not a link: it is what is behind it that would get the
// date. left is how many are still there.
func remove(dirs ...string) (left int) {
	for _, dir := range dirs {
		if os.RemoveAll(dir) == nil {
			continue
		}
		if info, err := os.Lstat(dir); err == nil && info.IsDir() {
			madeWritable(dir)
			if os.RemoveAll(dir) == nil {
				continue
			}
			_ = os.Chtimes(dir, time.Unix(0, 0), time.Unix(0, 0))
		}
		left++
	}
	return left
}

// madeWritable gives the directories of what was put aside the mode this store makes
// its own with. No link leads it out of staging: that is where it is held.
func madeWritable(dir string) {
	staging, err := os.OpenRoot(filepath.Dir(dir))
	if err != nil {
		return
	}
	defer func() { _ = staging.Close() }()
	_ = fs.WalkDir(staging.FS(), filepath.Base(dir), func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			_ = staging.Chmod(path, 0o700)
		}
		return nil // what cannot be read is not removed either
	})
}

// wait keeps a commit that passed the checks waiting to be published. own
// holds the objects the commit adds, just checked.
//
// The same commit may stand there already, in any state. What was just checked and
// tried goes in (mend), and takes nothing away that a publication may need, at no
// moment: also when what is there is of no use. By another clock it may be good.
// But then it begins to wait, as one that is new, and there is one way to: that
// one counts (place).
//
// What is answered is what this check found, and since when it waits.
func (s *Store) wait(ctx context.Context, k RepoKey, own *room, staged Staged) (Staged, error) {
	// Git is asked before the lock is taken, and not under it.
	is, err := s.tried(ctx, view{gitDir: s.repoDir(k)}, own.work, staged)
	if err != nil {
		return Staged{}, errors.Join(errNotAsChecked, err)
	}
	return s.goesIn(ctx, k, own, staged, is)
}

// goesIn gives what own holds, which is what was tried, its place.
func (s *Store) goesIn(ctx context.Context, k RepoKey, own *room, staged Staged, is map[string]string) (Staged, error) {
	staging := s.stagingDir(k)
	final := filepath.Join(staging, staged.Commit)
	release, err := s.own(ctx, staging)
	if err != nil {
		return Staged{}, err
	}
	var gone []string
	defer func() {
		release()
		remove(gone...)
	}()

	there, err := s.stands(final, final)
	if err == nil && there && hasPlace(s.look(staging, staged.Commit)) { // it waits, and goes on to
		if err = s.mend(final, own, is); err == nil {
			err = s.renew(final, own, &staged)
		}
	} else if err == nil {
		gone, err = s.place(final, own, &staged, is, there)
	}
	if err != nil {
		return Staged{}, fmt.Errorf("configrepo: keep the staged commit: %w", err)
	}
	s.remember(k, staged)
	return staged, nil
}

var errNotAsChecked = errors.New("configrepo: it does not wait as it was checked")

// takes reports whether a publication takes the record at final, and whether
// that says what was found. Then staged has its date.
func (s *Store) takes(final string, staged *Staged) bool {
	there, err := s.look(filepath.Dir(final), staged.Commit)
	if err != nil || !there.waits || outcomeOf(there.record) != outcomeOf(*staged) {
		return false
	}
	staged.StagedAt = there.record.StagedAt
	return true
}

// renew leaves the objects at final where they are. A record that is good
// (takes) stays too, date and all. Any other is written over, by one rename:
// once more when the clock was set meanwhile.
func (s *Store) renew(final string, own *room, staged *Staged) error {
	for range 2 {
		if s.takes(final, staged) {
			return nil
		}
		staged.StagedAt = s.now().UTC().Truncate(time.Second)
		if err := writeRecord(own.work, *staged); err != nil {
			return err
		}
		s.step("place", own.work)
		if err := rewritten(final, own.work); err != nil {
			return err
		}
		s.step("placed", filepath.Dir(final))
	}
	if !s.takes(final, staged) {
		return errNotAsChecked
	}
	return nil
}

// place has a commit begin to wait at final, where nothing waits. there says that
// a directory is there, of no use: it stays, and gets what own holds (anew). Else
// what own holds gets the name. When this does not end well the commit does not
// wait: when it does not have every object and a good record at its place, or when
// what has to go for the limit does not go.
//
// For a moment, after a crash in it, or when it cannot be taken back either,
// there is one more than maxStaged until the next sweep or upload. Never two:
// that one goes first, or nothing is placed. gone is for the caller to remove,
// without the lock.
func (s *Store) place(final string, own *room, staged *Staged, is map[string]string, there bool) (gone []string, err error) {
	staging := filepath.Dir(final)
	s.step("list", staging)
	surplus, useless, err := s.beyondTheLimit(staging, staged.Commit, maxStaged)
	if err == nil {
		gone, err = makeRoom(staging, surplus, useless)
	}
	if err == nil {
		s.step("list", final)
		surplus, useless, err = s.beyondTheLimit(staging, staged.Commit, maxStaged-1)
	}
	if err != nil {
		return gone, err
	}
	goes := func(names ...string) error {
		dirs, err := aside(staging, names...)
		gone = append(gone, dirs...)
		return err
	}
	back := func() error { return goes(staged.Commit) }
	if there {
		back, err = s.anew(final, own, staged, is)
	} else {
		if _, none := os.Lstat(final); none == nil { // no directory: nothing waits in it
			err = goes(staged.Commit)
		}
		if err == nil {
			staged.StagedAt = s.now().UTC().Truncate(time.Second)
			err = writeRecord(own.work, *staged)
		}
		if err != nil {
			return gone, err
		}
		// Windows renames nothing in which a file is open, as the lock's is. No
		// sweep takes it: that needs the lock of staging.
		own.free()
		s.step("place", own.work)
		if err := rename(own.work, final); err != nil {
			return gone, err
		}
		s.step("placed", staging)
		if now, _ := contents(filepath.Join(final, "objects")); !maps.Equal(now, is) || !s.takes(final, staged) {
			err = errNotAsChecked
		}
	}
	if err == nil {
		dirs, failed := makeRoom(staging, surplus, useless)
		gone, err = append(gone, dirs...), failed
	}
	if err != nil {
		err = errors.Join(err, back())
	}
	return gone, err
}

// anew gives what is of no use at final the objects own holds, and a record of
// now. It stays at its place all the while. back gives it the record it had, by one
// rename, or none when there was none. The objects stay: they are whole.
func (s *Store) anew(final string, own *room, staged *Staged, is map[string]string) (back func() error, err error) {
	back = func() error { return nil }
	if err := s.mend(final, own, is); err != nil {
		return back, err
	}
	record, was := filepath.Join(final, stagedFile), filepath.Join(own.work, "was")
	info, err := os.Lstat(record)
	had := err == nil && info.Mode().IsRegular()
	if had && link(record, was) != nil { // not every file system can
		raw, err := readSmall(record)
		if err := errors.Join(err, os.WriteFile(was, raw, 0o600), os.Chtimes(was, info.ModTime(), info.ModTime())); err != nil {
			return back, err
		}
	}
	back = func() error {
		s.step("back", own.work)
		if had {
			return rename(was, record)
		}
		if info, err := os.Lstat(record); err != nil || !info.Mode().IsRegular() {
			return nil // the new one did not come
		}
		return os.Remove(record)
	}
	return back, s.renew(final, own, staged)
}

// makeRoom takes the surplus of beyondTheLimit away. An error: one that waits is
// still there, and so are those that are younger: none goes for an older one that
// cannot. What is of no use and cannot be moved stays, beside the eight: it would
// keep everybody out for good. No upload makes such a one, only what changes the
// store from outside, and while it waits it has one of the places.
func makeRoom(staging string, surplus []string, useless int) (gone []string, err error) {
	useless = min(useless, len(surplus))
	gone, _ = aside(staging, surplus[:useless]...)
	for _, name := range surplus[useless:] {
		dirs, err := aside(staging, name)
		if err != nil {
			return gone, err
		}
		gone = append(gone, dirs...)
	}
	return gone, nil
}

// hasPlace says of an answer of look whether what stands there has one of the
// eight places: a publication would take it, or it cannot be read, and may be
// such a one. Anything else is of no use, by the clock there is.
func hasPlace(there entry, unread error) bool {
	return unread != nil || there.waits && there.record.PolicyVersion == PolicyVersion
}

// stands reports whether a directory is at path, in the commit that waits at
// final or that itself. A link to one is not followed: nobody here makes one, and
// what is behind it is not this store's to change. It stays while a publication
// takes the record, that is an error.
func (s *Store) stands(final, path string) (bool, error) {
	info, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			err = nil
		}
		return false, err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		if there, err := s.look(filepath.Dir(final), filepath.Base(final)); err != nil || there.waits {
			return false, unreadableCommit(filepath.Base(final), errors.Join(err, errALink))
		}
	}
	return info.IsDir(), nil
}

var errALink = errors.New("configrepo: a link is in the place of a directory or a file")

// mend gives the commit that waits at final the objects own holds: is, what was
// tried, which nothing read later replaces. There is one order: the new files are
// put beside all that was there, each by one rename, the index last, under names
// nothing there has; they are looked at in their place; what was there is taken
// away; and all is looked at again. So whatever could be published can be at
// every step, wherever this ends, and what could not can be when it is done.
//
// When the new ones are not what was tried, everything goes back to where it was.
// Of what was there nothing is judged.
func (s *Store) mend(final string, own *room, is map[string]string) error {
	s.step("place", own.work)
	from, to := filepath.Join(own.work, "objects"), filepath.Join(final, "objects")
	if now, _ := contents(to); maps.Equal(now, is) {
		return nil
	}
	out := filepath.Join(own.work, "out")
	if err := os.Mkdir(out, 0o700); err != nil {
		return err
	}
	var done moves
	move := func(from, to string) error {
		s.step("mend", from)
		return done.move(from, to)
	}
	goes := func(path string) error { return move(path, filepath.Join(out, strconv.Itoa(len(done)))) }
	_ = os.Chmod(final, 0o700) // as they were made
	for _, dir := range []string{to, filepath.Join(to, "pack")} {
		there, err := s.stands(final, dir)
		if _, none := os.Lstat(dir); err == nil && !there && none == nil { // no directory: nothing in it is lost
			err = goes(dir)
		}
		if err == nil && !there { // it is moved there too, so that it can go back
			var made string
			if made, err = os.MkdirTemp(own.work, "dir"); err == nil {
				err = move(made, dir)
			}
		}
		if err == nil { // so it is a directory, and no link
			err = os.Chmod(dir, 0o700)
		}
		if err != nil {
			return s.undo(own, done, err)
		}
	}
	places := freeNames(is, to)
	want := map[string]string{}
	for _, name := range slices.SortedFunc(maps.Keys(places), indexLast) {
		want[places[name]] = is[name]
		if is[name] == "" { // a directory
			continue
		}
		if err := move(filepath.Join(from, name), filepath.Join(to, places[name])); err != nil {
			return s.undo(own, done, err)
		}
	}
	// Before anything goes, that they came is on the disk, where a directory can
	// be written to it.
	if d, err := os.Open(filepath.Join(to, "pack")); err == nil {
		_ = errors.Join(d.Sync(), d.Close())
		s.step("synced", to)
	}
	if !came(to, want) {
		return s.undo(own, done, errNotAsChecked)
	}
	var stuck error // what cannot go does not keep the rest from it, or each upload would add to them
	for _, dir := range []string{".", "pack"} {
		entries, err := os.ReadDir(filepath.Join(to, dir))
		stuck = errors.Join(stuck, err)
		for _, e := range entries {
			path := filepath.Join(to, dir, e.Name())
			if _, stays := want[filepath.Join(dir, e.Name())]; stays {
				continue
			}
			if e.IsDir() { // to be moved it has to be written to
				_ = os.Chmod(path, 0o700)
			}
			stuck = errors.Join(stuck, goes(path))
		}
	}
	s.step("mended", final)
	if now, _ := contents(to); maps.Equal(now, want) {
		return nil
	}
	if came(to, want) { // and something else is there: they can be published, and what went is not needed
		return errors.Join(errNotAsChecked, stuck)
	}
	return s.undo(own, done, errors.Join(errNotAsChecked, stuck))
}

// came reports whether every new file is at its place in to, and is what was
// tried. They are read there.
func came(to string, want map[string]string) bool {
	for name, is := range want {
		if now, err := sum(filepath.Join(to, name)); err != nil || now != is {
			return false
		}
	}
	return true
}

// moves are the renames that were done, in their order.
type moves []struct{ from, to string }

func (m *moves) move(from, to string) error {
	err := rename(from, to)
	if err == nil {
		*m = append(*m, struct{ from, to string }{from, to})
	}
	return err
}

// undo has everything back where it was, the last that was moved first: so what
// was there is back before the new ones go. When some of it does not go back, the
// log is told (kept): something of the old is missing, or something of the new is
// beside it. The old that did not go back (out) stays with the room, until the
// sweep finds its time over.
func (s *Store) undo(own *room, done moves, err error) error {
	var stuck error
	for _, m := range slices.Backward(done) {
		s.step("undo", m.to)
		stuck = errors.Join(stuck, rename(m.to, m.from))
	}
	if stuck != nil {
		s.mu.Lock()
		s.kept[filepath.Base(filepath.Dir(own.work))]++
		s.mu.Unlock()
	}
	if os.Remove(filepath.Join(own.work, "out")) != nil {
		own.free()
		own.work = ""
	}
	return errors.Join(err, stuck)
}

// freeNames gives each file that was tried its name in to. When one of the pack's
// is taken there they all get others: git finds a pack under any.
func freeNames(is map[string]string, to string) (places map[string]string) {
	places = map[string]string{}
	taken := false
	for name := range is {
		places[name] = name
		if filepath.Dir(name) == "pack" {
			_, none := os.Lstat(filepath.Join(to, name))
			taken = taken || none == nil
		}
	}
	if stem := filepath.Join("pack", "pack-"+rand.Text()); taken {
		for name := range places {
			if filepath.Dir(name) == "pack" {
				places[name] = stem + filepath.Ext(name)
			}
		}
	}
	return places
}

func indexLast(a, b string) int { return strings.Count(a, ".idx") - strings.Count(b, ".idx") }

// rewritten gives the commit at final the record that is in work. The objects
// beside it stay where they are. A directory that has its name gets another: no
// file takes that of a directory. An error: all is as it was.
func rewritten(final, work string) error {
	_ = os.Chmod(final, 0o700) // as it was made
	record := filepath.Join(final, stagedFile)
	was := record + "." + rand.Text()
	info, err := os.Lstat(record)
	directory := err == nil && info.IsDir()
	if directory {
		writable(record)
		if err := rename(record, was); err != nil {
			return err
		}
	}
	err = rename(filepath.Join(work, stagedFile), record)
	if err != nil && directory {
		err = errors.Join(err, rename(was, record))
	}
	return err
}

// tried publishes what was just checked to a directory that is removed again,
// after it read all of it as a check does. So any server can publish it. is
// names what was tried (contents). The repository may have the commit already,
// from a publication that was given up, and git would read it there: that what
// was tried is one whole pack with the commit in it is asked first.
func (s *Store) tried(ctx context.Context, repo view, work string, staged Staged) (is map[string]string, err error) {
	from, to := view{gitDir: repo.gitDir, quarantine: filepath.Join(work, "objects")}, repo
	if is, err = contents(from.quarantine); err != nil {
		return nil, err
	}
	if err := onePack(from.quarantine, is, staged.Commit); err != nil {
		return nil, err
	}
	if err := s.readWhole(ctx, from, staged.Commit); err != nil {
		return nil, err
	}
	to.quarantine = filepath.Join(work, "asked")
	if err := os.Mkdir(to.quarantine, 0o700); err != nil {
		return nil, err
	}
	err = s.carry(ctx, from, to, staged, "--local")
	return is, errors.Join(err, os.RemoveAll(to.quarantine))
}

var errNotOnePack = errors.New("configrepo: what was checked is not one whole pack with the commit in it")

// How the forms begin that onePack knows: a pack of version 2, and its index of
// version 2.
const packHead, indexHead = "PACK\x00\x00\x00\x02", "\xfftOc\x00\x00\x00\x02"

// onePack says whether what is in dir is one pack with the commit in it, as git
// wrote it, for names that are SHA-1. A pack and its index each end with the sum
// of all that is before it, and the index has the pack's just before its own.
// Where the index says that an object is (in 32 bits or 64) and a reverse index
// (.rev) beside it are not read. Any other form, of a git to come, is an error:
// for who uploads that is a fault of the server, and never a refusal.
//
// It finds damage. Who writes a pack anew, with its sums, is not found here.
func onePack(dir string, is map[string]string, commit string) error {
	files, heads := map[string][]byte{}, map[string]string{".pack": packHead, ".idx": indexHead}
	for name := range is {
		kind := filepath.Ext(name)
		if heads[kind] == "" {
			continue
		}
		raw, err := readUpTo(filepath.Join(dir, name), gitOutputLimit)
		if err != nil {
			return err
		}
		end := len(raw) - sha1.Size
		if files[kind] != nil || end < sha1.Size || !bytes.HasPrefix(raw, []byte(heads[kind])) || sha1.Sum(raw[:end]) != [sha1.Size]byte(raw[end:]) {
			return errNotOnePack
		}
		files[kind] = raw
	}
	id, err := hex.DecodeString(commit)
	if err != nil || len(files) != 2 {
		return errNotOnePack
	}
	pack, index := files[".pack"], files[".idx"]
	index, same := bytes.CutSuffix(index[:len(index)-sha1.Size], pack[len(pack)-sha1.Size:])
	const names = len(indexHead) + 256*4 // where they begin: after a table whose last number is how many there are
	if !same || len(index) < names {
		return errNotOnePack
	}
	end := names + sha1.Size*int(binary.BigEndian.Uint32(index[names-4:]))
	if end > len(index) || !bytes.Contains(index[names:end], id) {
		return errNotOnePack
	}
	return nil
}

// contents is what is under a directory of objects: every name in it, and the
// sum of what is there. An error: something is there that this process cannot
// read, or nothing, or a link, which is not followed.
func contents(dir string) (is map[string]string, err error) {
	is = map[string]string{}
	err = filepath.WalkDir(dir, func(path string, _ fs.DirEntry, err error) error {
		var name string
		if err == nil {
			name, err = filepath.Rel(dir, path)
		}
		if err == nil {
			is[name], err = sum(path)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return is, nil
}

// sum names what the file at path holds. A directory has none.
func sum(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil || info.IsDir() {
		return "", err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return "", errALink
	}
	raw, err := readUpTo(path, gitOutputLimit)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha1.Sum(raw)), nil
}

// writeRecord writes the record of a commit into the directory work. The
// file and the directory get its date: look compares them.
func writeRecord(work string, staged Staged) error {
	file, at := filepath.Join(work, stagedFile), staged.StagedAt
	encoded, err := json.Marshal(staged)
	return errors.Join(err, os.WriteFile(file, encoded, 0o600), os.Chtimes(file, at, at), os.Chtimes(work, at, at))
}

// unreadableCommit is the error for a waiting commit of which something is
// there and cannot be read.
func unreadableCommit(commit string, err error) error {
	return telemetry.WithCode(fmt.Errorf("configrepo: read the waiting commit %s: %w", commit, err), telemetry.CodeStoreUnreadable)
}

// scopedCommit names a commit that waits in a scope.
type scopedCommit struct {
	key    RepoKey
	commit string
}

// outcome is what a check found of a commit, and until when it is kept: the
// commit waits no longer than that.
type outcome struct {
	parent, manifestHash, policyVersion string
	until                               time.Time
}

func outcomeOf(st Staged) outcome {
	return outcome{parent: st.Parent, manifestHash: st.ManifestHash, policyVersion: st.PolicyVersion}
}

// remember notes that this process checked a commit and what it found, for as
// long as a commit waits, and no more than maxChecked of them: the one that
// ends first goes. One that is forgotten costs a check.
func (s *Store) remember(k RepoKey, st Staged) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	first, at := scopedCommit{}, time.Time{}
	for w, o := range s.checked {
		if !now.Before(o.until) {
			delete(s.checked, w)
		} else if at.IsZero() || o.until.Before(at) {
			first, at = w, o.until
		}
	}
	if len(s.checked) >= maxChecked {
		delete(s.checked, first)
	}
	o := outcomeOf(st)
	o.until = now.Add(StagingTTL)
	s.checked[scopedCommit{k, st.Commit}] = o
}

// Checked reports whether this process has checked the waiting commit st
// by all its rules and found it to be what its record says. A commit that
// an earlier process let wait, or another one on the same store, was
// checked by the rules and with the scanner of that one: it is not Checked
// before CheckAgain.
func (s *Store) Checked(k RepoKey, st Staged) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.checked[scopedCommit{k, st.Commit}]
	over := !s.now().Before(o.until)
	o.until = time.Time{}
	return ok && !over && o == outcomeOf(st)
}

// Restored is a commit Restore made. It does not wait under its name: it is
// in a directory of the request it was made for, which publishes it from
// there and removes it (Drop). So it is nobody else's, also when another
// request makes or uploads the very same commit.
type Restored struct {
	Staged
	*room
}

// Drop removes what Restore made. The zero value is nothing.
func (s *Store) Drop(made Restored) { made.leave() }

// PromoteRestored is Promote for a commit Restore made.
func (s *Store) PromoteRestored(ctx context.Context, k RepoKey, made Restored) error {
	return s.publishes(ctx, k, filepath.Join(made.work, "objects"), made.Staged)
}

// Restore makes a commit that holds what the commit target holds, built on
// head, and checks it by the rules every upload is checked by (ADR-017). The
// caller publishes it or not, and then calls Drop. head and target are commits of the
// repository of k: the caller has established that they are revisions of
// its scope. message is the commit's.
//
// The content was accepted once. It is checked again because the rules of
// then need not be the rules of now, nor the git of then the git of now:
// what they refuse today, at the door or in check, is a *RejectedError, and
// nothing is kept. A target that holds what head holds is
// ErrNothingToRestore.
func (s *Store) Restore(ctx context.Context, k RepoKey, head, target, message string) (Restored, error) {
	if !isObjectID(head) || !isObjectID(target) {
		return Restored{}, errors.New("configrepo: a rollback needs the commits of two revisions")
	}
	repo := view{gitDir: s.repoDir(k)}
	trees := make([]string, 0, 2)
	for _, commit := range []string{head, target} {
		if ok, err := s.isCommit(ctx, repo, commit); err != nil {
			return Restored{}, err
		} else if !ok {
			return Restored{}, telemetry.WithCode(fmt.Errorf("configrepo: the revision's commit %s is not in the repository", commit), telemetry.CodeCommitMissing)
		}
		out, err := s.git.run(ctx, repo, nil, "rev-parse", "--verify", "--quiet", commit+"^{tree}")
		if err != nil {
			return Restored{}, err
		}
		tree := strings.TrimSpace(string(out))
		if !isObjectID(tree) {
			return Restored{}, fmt.Errorf("configrepo: the commit %s names no tree", commit)
		}
		trees = append(trees, tree)
	}
	if trees[0] == trees[1] {
		return Restored{}, ErrNothingToRestore
	}

	own, err := s.newRoom(k)
	if err != nil {
		return Restored{}, err
	}
	keep := false
	defer func() {
		if !keep {
			own.leave()
		}
	}()

	// A check like any other: it takes a turn, and has the time of one.
	done, err := s.takeTurn(ctx)
	if err != nil {
		return Restored{}, err
	}
	defer done()
	ctx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()

	// The commit is written where an uploaded one would be unpacked: in a
	// quarantine of its own, beside the repository and not in it.
	quarantine := view{gitDir: repo.gitDir, quarantine: filepath.Join(own.work, "objects")}
	if err := os.Mkdir(quarantine.quarantine, 0o700); err != nil {
		return Restored{}, fmt.Errorf("configrepo: prepare staging: %w", err)
	}
	// First what the door does first: the objects of the tree go through
	// index-pack with strictObjects, as an uploaded pack does. git reads
	// the modes of a tree already tidied everywhere else, check included,
	// and a tree an older git let in would be restored (ADR-030).
	if err := s.checkLikeTheDoor(ctx, repo, own.work, target, trees[1]); err != nil {
		return Restored{}, err
	}
	at := s.now().Unix()
	raw := fmt.Sprintf("tree %s\nparent %s\nauthor %s %d +0000\ncommitter %s %d +0000\n\n%s\n",
		trees[1], head, restorer, at, restorer, at, message)
	out, err := s.git.run(ctx, quarantine, strings.NewReader(raw), "hash-object", "-t", "commit", "-w", "--stdin")
	if err != nil {
		return Restored{}, err
	}
	tip := strings.TrimSpace(string(out))
	if !isObjectID(tip) {
		return Restored{}, errors.New("configrepo: git did not name the commit it wrote")
	}
	staged, err := s.check(ctx, quarantine, tip, []string{head}, head)
	var refused *RejectedError
	if errors.As(err, &refused) && slices.Contains(refused.Rules(), "bundle.invalid") {
		// Nobody sent these objects: they are the repository's own. What
		// git could not read of them is a fault here, and not a content
		// that breaks the rules.
		return Restored{}, fmt.Errorf("configrepo: the repository does not hold the commit %s whole", target)
	}
	if err != nil {
		return Restored{}, err
	}
	// What it holds is the one object the commit adds, itself: its tree and
	// everything under it are the repository's already.
	keep = true
	return Restored{staged, own}, nil
}

// checkLikeTheDoor packs the tree of the commit target, as it is in the
// repository, and has index-pack read the pack with strictObjects in a
// directory of work that is removed after. What that refuses is a
// *RejectedError of the same rule an upload gets for it (bundle.invalid).
// That the repository cannot give the objects is not: it is a fault here.
func (s *Store) checkLikeTheDoor(ctx context.Context, repo view, work, target, tree string) error {
	pack, err := s.revision(ctx, repo, tree)
	if err != nil {
		return fmt.Errorf("configrepo: read the commit %s to check it again: %w", target, err)
	}
	scratch := filepath.Join(work, "door")
	if err := os.Mkdir(scratch, 0o700); err != nil {
		return fmt.Errorf("configrepo: prepare staging: %w", err)
	}
	defer os.RemoveAll(scratch)
	return s.take(ctx, view{gitDir: repo.gitDir, quarantine: scratch}, bytes.NewReader(pack), func() (bool, error) {
		return s.malformedTree(ctx, repo, tree)
	})
}

// takeTurn waits for a place among the checks that run at once, as long as
// a check may take and not longer: then it is ErrBusy. done gives the place
// back.
func (s *Store) takeTurn(ctx context.Context) (done func(), err error) {
	turn := time.NewTimer(s.turnWait)
	defer turn.Stop()
	select {
	case s.checks <- struct{}{}:
		return func() { <-s.checks }, nil
	case <-turn.C:
		return nil, ErrBusy
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// CheckAgain checks a waiting commit as that of an upload is, from the
// objects that wait, and returns it when it passed: then it is Checked. The
// commit is left as it is whatever comes out, and goes on waiting for the
// rest of its time. One that breaks the rules is a *RejectedError.
//
// Its id names all of it, and git works the id out again from what it is
// given when the commit is published (Promote): what is published is what
// was checked, whatever happens to the directory in between.
func (s *Store) CheckAgain(ctx context.Context, k RepoKey, commit string) (Staged, error) {
	// It can leave copies it cannot remove, as the check of an upload can,
	// and so it has them swept as that has.
	s.sweepDue()
	done, err := s.takeTurn(ctx)
	if err != nil {
		return Staged{}, err
	}
	defer done()
	st, err := s.Staged(k, commit)
	if err != nil {
		return Staged{}, err
	}
	if s.Checked(k, st) { // by a request that had the turn before
		return st, nil
	}
	ctx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()
	var parents []string
	if st.Parent != "" {
		parents = []string{st.Parent}
	}
	found, err := s.check(ctx, view{gitDir: s.repoDir(k), quarantine: s.stagedObjects(k, commit)}, commit, parents, st.Parent)
	var refused *RejectedError
	switch {
	case errors.As(err, &refused) && slices.ContainsFunc(refused.Rules(), func(rule string) bool { return strings.HasPrefix(rule, "bundle.") }),
		err == nil && outcomeOf(found) != outcomeOf(st): // no bundle was sent
		return Staged{}, fmt.Errorf("configrepo: the waiting commit %s is not what its record says", commit)
	case refused != nil:
		return Staged{}, err
	case err != nil:
		return Staged{}, s.fault(k, commit, err)
	}
	s.remember(k, found)
	return st, nil
}

// fault is what is said of a waiting commit that could not be read or carried
// over: that it cannot be read, or err. It waited when this began: when it was
// taken away since, that is err too and no refusal, and the next request is told
// that it does not wait. It notes and removes nothing: that is no proof that it
// is damaged. The next upload of it asks (wait). A call that was given up or ran
// out of time says that, whatever became of the commit.
func (s *Store) fault(k RepoKey, commit string, err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || telemetry.Class(err) == telemetry.CodeScanTimeout {
		return err
	}
	if _, now := s.Staged(k, commit); errors.Is(now, ErrUnknownCommit) {
		return err
	}
	if _, closed := contents(s.stagedObjects(k, commit)); closed != nil {
		return unreadableCommit(commit, closed)
	}
	return err
}

// incomingPrefix begins the name of a directory in staging in which nothing
// waits: a request's own, or what was taken away and is being removed.
const incomingPrefix = "incoming-"

// missing is what git's answer that v does not hold id is worth: nil, or why
// it cannot be told.
func missing(v view, id string, complained bool) error {
	err := readable(v)
	if complained {
		err = errors.New("git found something wrong with the repository")
	}
	if err != nil {
		return telemetry.WithCode(fmt.Errorf("configrepo: whether the repository holds %s cannot be told: %w", id, err), telemetry.CodeStoreUnreadable)
	}
	return nil
}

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
		return false, missing(v, id, complained)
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
// directory, a link) is not opened.
func openable(path string, kind fs.FileMode) error {
	if !kind.IsRegular() {
		return fmt.Errorf("%s is not a file", filepath.Base(path))
	}
	f, err := openFile(path)
	if err != nil {
		return err
	}
	return f.Close()
}

// errNotAFile means that something has the name of a file and is none.
var errNotAFile = errors.New("configrepo: not a file")

// openFile opens a file to read it. It does not wait, as opening a FIFO does
// for a writer, and asks what it opened, so that what took the file's place
// cannot hold the open either (the seventh review's B-M10).
func openFile(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err == nil && !info.Mode().IsRegular() {
		err = fmt.Errorf("%w: %s", errNotAFile, filepath.Base(path))
	}
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}

// readSmall reads a record.
func readSmall(path string) ([]byte, error) { return readUpTo(path, maxRecord) }

// readUpTo reads a file. What is longer than any of its kind is errNotAFile too.
func readUpTo(path string, limit int) ([]byte, error) {
	f, err := openFile(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if len(raw) > limit {
		err = errNotAFile
	}
	return raw, err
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
	kept := filepath.Join(work, "kept")
	if err := os.Mkdir(kept, 0o700); err != nil {
		return fmt.Errorf("configrepo: keep the staged commit: %w", err)
	}
	if err := s.carry(ctx, view{gitDir: repo.gitDir, quarantine: brought}, view{gitDir: repo.gitDir, quarantine: kept}, st); err != nil {
		return err
	}
	if err := os.RemoveAll(brought); err != nil {
		return fmt.Errorf("configrepo: keep the staged commit: %w", err)
	}
	if err := rename(kept, brought); err != nil {
		return fmt.Errorf("configrepo: keep the staged commit: %w", err)
	}
	return nil
}

// beyondTheLimit names what has to go from staging so that no more than limit are
// left beside the commit but, when there is one: first what is known to be of no
// use, then what has waited longest. Everything with a commit's name counts,
// whatever can be read of it. A directory that cannot be listed is an error:
// nobody knows how many wait. The caller holds the lock. useless is how many of
// all that count are of no use.
func (s *Store) beyondTheLimit(staging, but string, limit int) (names []string, useless int, err error) {
	entries, err := os.ReadDir(staging)
	if err != nil {
		return nil, 0, fmt.Errorf("configrepo: list staging: %w", err)
	}
	since, of := map[string]time.Time{}, map[string]int{}
	for _, e := range entries {
		if isObjectID(e.Name()) && e.Name() != but {
			there, err := s.look(staging, e.Name())
			since[e.Name()] = there.since
			if !hasPlace(there, err) {
				of[e.Name()] = 1
			}
		}
	}
	names = slices.SortedFunc(maps.Keys(since), func(a, b string) int {
		return cmp.Or(of[b]-of[a], since[a].Compare(since[b]), strings.Compare(a, b))
	})
	return names[:max(0, len(names)-limit)], len(of), nil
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

// readWhole reads every object of a commit that was checked, as check does. A
// publication does not read what the repository has too.
func (s *Store) readWhole(ctx context.Context, q view, commit string) error {
	objects, err := s.objects(ctx, q)
	if err != nil {
		return err
	}
	defer objects.end()
	raw, err := objects.read("commit", commit, maxCommitBytes)
	if err != nil {
		return err
	}
	tree, _, _ := commitLinks(raw)
	files, err := objects.files(tree, &violations{})
	if err != nil {
		return err
	}
	// The files at once: of a damaged one git can send less than it said, and
	// then wait for the next question.
	ids := map[string]bool{}
	for _, file := range files {
		ids[file.oid] = true
	}
	sorted := slices.Sorted(maps.Keys(ids))
	answers, err := s.git.run(ctx, q, strings.NewReader(strings.Join(sorted, "\n")+"\n"), "cat-file", "--batch")
	if err != nil {
		return unreadIfGit(err)
	}
	objects.end()
	objects.ask, objects.out, objects.over = io.Discard, bufio.NewReader(bytes.NewReader(answers)), ctx.Err
	for _, id := range sorted {
		if _, err := objects.read("blob", id, maxFileBytes); err != nil {
			return err
		}
	}
	return nil
}

type treeEntry struct {
	path string
	oid  string
}

// check applies the rules to the commit tip, whose objects are in the
// quarantine q.
func (s *Store) check(ctx context.Context, q view, tip string, prerequisites []string, head string) (Staged, error) {
	var v violations
	objects, err := s.objects(ctx, q)
	if err != nil {
		return Staged{}, err
	}
	defer objects.end()

	// The commit object.
	raw, err := objects.read("commit", tip, maxCommitBytes)
	if errors.Is(err, errLarger) {
		return Staged{}, rejected("commit.too_large")
	}
	if err != nil {
		return Staged{}, err
	}
	tree, parents, headersOK := commitLinks(raw)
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

	// The tree.
	entries, err := objects.files(tree, &v)
	if err != nil {
		return Staged{}, err
	}
	paths := make([]string, len(entries))
	for i, e := range entries {
		paths[i] = e.path
	}
	for _, path := range caseConflicts(paths) {
		v.add("path.case_conflict", path, 0)
	}

	// The content: read once, hashed, checked, and scanned.
	sources := make([]source, 0, len(entries)+1)
	total := 0
	for _, e := range entries {
		content, err := objects.read("blob", e.oid, maxFileBytes)
		if errors.Is(err, errLarger) {
			v.add("file.too_large", e.path, 0)
			continue
		}
		if err != nil {
			return Staged{}, err
		}
		if total += len(content); total > maxTotalBytes {
			return Staged{}, rejected("tree.too_large")
		}
		sources = append(sources, source{e.path, content})
	}
	objects.end()
	pathsOK := v.err() == nil
	checkContent(&v, commitName, raw)
	files := make(map[string][32]byte, len(entries))
	var manifestRaw []byte
	for _, src := range sources {
		checkContent(&v, src.path, src.content)
		if src.path == ManifestPath {
			manifestRaw = src.content
		} else {
			files[src.path] = sha256.Sum256(src.content)
		}
	}
	sources = append(sources, source{"", raw})

	// The manifest.
	if manifestRaw == nil {
		v.add("manifest.missing", ManifestPath, 0)
	} else {
		checkManifest(&v, manifestRaw, files)
	}

	// Secrets. Under the paths too only when every path passed: then each
	// is plain and stays inside the layout.
	laid, err := s.scans.make(ctx)
	if err != nil {
		return Staged{}, err
	}
	defer laid.remove()
	found, err := scanWhole(ctx, s.scanner, laid, sources, pathsOK)
	// A secret refuses the revision though another file was not scanned,
	// and says more: whoever sent it can do something about it.
	if err != nil && len(found) == 0 {
		return Staged{}, err
	}
	// The scans read by name. What they found counts only if the name was
	// the layout's all along.
	if err := laid.intact(); err != nil {
		return Staged{}, err
	}
	for _, h := range found {
		name := commitName
		if p := sources[h.source].path; p != "" {
			name = printable(p)
		}
		v.add("secret."+h.rule, name, h.line)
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

func sha256Sum(b []byte) []byte {
	sum := sha256.Sum256(b)
	return sum[:]
}

// take has git put a pack into the quarantine of v, and look at every object in
// it and at what it names (strictObjects). When git refuses it, and only then,
// atFault says whether the reason is in what it was given (sent.go): that is a
// *RejectedError. Any other failure is a fault here.
func (s *Store) take(ctx context.Context, v view, pack io.Reader, atFault func() (bool, error), limits ...string) error {
	_, err := s.git.run(ctx, v, pack, append(append([]string{"index-pack", "--stdin", "--fix-thin"}, limits...), strictObjects)...)
	var refused *gitError
	if !errors.As(err, &refused) || !refused.Refused() {
		return err
	}
	theirs, unknown := atFault()
	switch {
	case unknown != nil:
		return unknown
	case theirs:
		return rejected("bundle.invalid")
	default:
		return err
	}
}

// commitLinks reads the header of a commit object and returns its tree and
// its parents. Only the four headers every commit has are accepted: tree,
// parent, author and committer. A signature or any other header is
// refused, since nothing here would check what it says.
func commitLinks(raw []byte) (tree string, parents []string, ok bool) {
	head, _, found := bytes.Cut(raw, []byte("\n\n"))
	if !found {
		return "", nil, false
	}
	count := map[string]int{}
	for _, line := range strings.Split(string(head), "\n") {
		key, value, found := strings.Cut(line, " ")
		if !found {
			return "", nil, false
		}
		count[key]++
		switch key {
		case "tree":
			if !isObjectID(value) {
				return "", nil, false
			}
			tree = value
		case "parent":
			if !isObjectID(value) {
				return "", nil, false
			}
			parents = append(parents, value)
		case "author", "committer":
		default:
			return "", nil, false
		}
	}
	if count["tree"] != 1 || count["author"] != 1 || count["committer"] != 1 {
		return "", nil, false
	}
	return tree, parents, true
}

// objects reads objects from one git, one after the other, until end. An
// answer counts when it hashes to the id that was asked for: then it is whole,
// and it is what was sent. No other does, whatever git says or how it ends.
type objects struct {
	ask   io.Writer
	out   *bufio.Reader
	known map[string][]byte
	over  func() error // the time is, or nobody waits any more
	end   func()
}

// errLarger: the object is there, and has more bytes than were wanted.
var errLarger = errors.New("configrepo: the object is larger than was asked for")

func (s *Store) objects(ctx context.Context, q view) (*objects, error) {
	ctx, cancel := context.WithTimeout(ctx, s.git.exec.Timeout)
	cmd := s.git.command(ctx, q, "cat-file", "--batch")
	ask, failed := cmd.StdinPipe()
	out, err := cmd.StdoutPipe()
	if err = errors.Join(failed, err); err == nil {
		err = cmd.Start()
	}
	if err != nil {
		cancel()
		return nil, fmt.Errorf("configrepo: read the objects: %w", err)
	}
	return &objects{ask, bufio.NewReader(out), map[string][]byte{}, ctx.Err, func() {
		cancel()
		_ = cmd.Wait()
	}}, nil
}

// read returns the object id, which has to be of that kind. Of one that has
// more than most bytes nothing is kept: that is errLarger.
func (o *objects) read(kind, id string, most int) ([]byte, error) {
	name := id + " " + kind
	content, ok := o.known[name]
	if !ok {
		_, err := io.WriteString(o.ask, id+"\n")
		line, unread := o.out.ReadSlice('\n')
		var size int64
		if n, _ := fmt.Sscanf(string(line), name+" %d\n", &size); err != nil || unread != nil || n != 1 || size < 0 {
			return nil, o.noAnswer(id)
		}
		sum := sha1.New()
		fmt.Fprintf(sum, "%s %d\x00", kind, size)
		if size <= int64(most) {
			content = make([]byte, size)
			_, err = io.ReadFull(io.TeeReader(o.out, sum), content)
		} else {
			_, err = io.CopyN(sum, o.out, size)
		}
		if end, unread := o.out.ReadByte(); err != nil || unread != nil || end != '\n' || hex.EncodeToString(sum.Sum(nil)) != id {
			return nil, o.noAnswer(id)
		}
		o.known[name] = content
	}
	if content == nil {
		return nil, errLarger
	}
	return content, nil
}

func (o *objects) noAnswer(id string) error {
	if err := o.over(); err != nil {
		return fmt.Errorf("configrepo: read %s: %w", id, err)
	}
	return noAnswer("read " + id)
}

// noAnswer is the error for a git that did not give what it was asked for.
func noAnswer(what string) error {
	return telemetry.WithCode(fmt.Errorf("configrepo: %s: git gave no whole answer", what), telemetry.CodeStoreUnreadable)
}

// maxTreeBytes is more than the directories of a revision have together that
// keeps the rules for paths: each is on the way to a file, and an entry has 28
// bytes at most besides its name. One that is named again counts again.
const maxTreeBytes = (maxFiles + 1) * (maxPathBytes + maxDepth*28)

// files returns the files under the tree root, by path, and adds to v what
// breaks a rule for paths. A directory without a file in it does: it would
// otherwise be kept with a name no rule has seen.
func (o *objects) files(root string, v *violations) (files []treeEntry, err error) {
	left := maxTreeBytes
	var walk func(dir, id string) (used bool, err error)
	walk = func(dir, id string) (used bool, err error) {
		raw, err := o.read("tree", id, maxTreeBytes)
		if left -= len(raw); left < 0 || errors.Is(err, errLarger) {
			return false, rejected("tree.too_many_files")
		}
		if err != nil {
			return false, err
		}
		for len(raw) > 0 {
			mode, rest, _ := bytes.Cut(raw, []byte(" "))
			name, rest, _ := bytes.Cut(rest, []byte{0})
			bits, err := strconv.ParseUint(string(mode), 8, 32)
			if err != nil || len(rest) < sha1.Size {
				return false, rejected("bundle.invalid")
			}
			raw = rest[sha1.Size:]
			// No more of a name than shows that it is too long.
			path := dir + string(name[:min(len(name), maxPathBytes+1)])
			at, kind := hex.EncodeToString(rest[:sha1.Size]), bits&0o170000
			if kind == 0o040000 && strings.Count(path, "/") < maxDepth {
				within, err := walk(path+"/", at)
				if err != nil {
					return false, err
				}
				used = used || within
				continue
			}
			used = true
			if rule := checkPath(path); rule != "" {
				v.add(rule, path, 0)
			}
			switch {
			case kind == 0o040000: // no path in it is one a file may have
			case kind != 0o100000 || bits&0o100 != 0:
				v.add("tree.mode", path, 0)
			case len(files) > maxFiles:
				return false, rejected("tree.too_many_files")
			default:
				files = append(files, treeEntry{path, at})
			}
		}
		if !used && dir != "" {
			v.add("tree.empty", strings.TrimSuffix(dir, "/"), 0)
		}
		return used, nil
	}
	if _, err := walk("", root); err != nil {
		return nil, err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].path < files[j].path })
	return files, nil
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
	return s.revision(ctx, repo, commit)
}

// revision has git read all a commit holds, and nothing of its history.
func (s *Store) revision(ctx context.Context, repo view, commit string) ([]byte, error) {
	objects, err := s.git.run(ctx, repo, nil, "rev-list", "--objects", "--no-walk", commit)
	if err != nil {
		return nil, err
	}
	return s.git.run(ctx, repo, bytes.NewReader(objects), "pack-objects", "--stdout", "-q")
}

// Staged returns the commit of k that waits to be published. One that is not
// there, whose time is over or whose record is damaged is ErrUnknownCommit:
// what helps is to upload it again. One whose record cannot be read is not:
// it may be there, and that is a fault here.
func (s *Store) Staged(k RepoKey, commit string) (Staged, error) {
	if !isObjectID(commit) {
		return Staged{}, ErrUnknownCommit
	}
	there, err := s.look(s.stagingDir(k), commit)
	if err != nil {
		return Staged{}, err
	}
	if !there.waits {
		return Staged{}, ErrUnknownCommit
	}
	return there.record, nil
}

// entry is what stands under the name of a commit in a staging directory.
type entry struct {
	// waits: a publication would take its record. What does not wait is of
	// no use, and may be replaced.
	waits  bool
	record Staged
	// since is what it waits its turn by at the limit: the date of a record
	// that is good, or else the directory's, which it got when it was placed.
	since time.Time
	// last is the latest of its dates: the record's, that of the record's
	// file, and the directory's. When the record cannot be read it is the
	// later change time of the two, and nothing else: the dates may have come
	// with a copy. Nothing goes before an hour after it.
	last time.Time
}

// over reports whether an entry may be removed for its age.
func (e entry) over(now time.Time) bool {
	return !e.last.IsZero() && !now.Before(e.last.Add(StagingTTL))
}

// look says what stands under a name in staging. It is the one place that
// judges it (ADR-014, 6). An error: it may be a commit that waits, and
// cannot be read. Then only its dates are said.
//
// A record that is later than the directory and the file it is in was never
// true, and does not become it when the clock gets there. Or a copy of the
// store lost their dates: it has to be sent again.
func (s *Store) look(staging, name string) (entry, error) {
	now := s.now()
	later := func(at, than time.Time) bool { return at.After(than.Add(maxAhead)) }
	dates, changes := []time.Time{{}}, []time.Time{{}}
	dir := filepath.Join(staging, name)
	for _, path := range []string{filepath.Join(dir, stagedFile), dir} {
		if info, err := os.Lstat(path); err == nil {
			dates, changes = append(dates, info.ModTime()), append(changes, changeTime(info))
		}
	}
	e := entry{since: dates[len(dates)-1], last: slices.MaxFunc(dates, time.Time.Compare)}
	record, err := readRecord(staging, name)
	if err == nil {
		at := record.StagedAt
		e.record = record
		e.waits = !later(at, now) && !later(at, e.last) && now.Before(record.ExpiresAt())
		if e.waits {
			e.since = at
		}
		if at.After(e.last) {
			e.last = at
		}
		return e, nil
	}
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errDamagedRecord) {
		return e, nil
	}
	if e.last = slices.MaxFunc(changes, time.Time.Compare); e.over(now) {
		return e, nil
	}
	return e, unreadableCommit(name, err)
}

func (s *Store) stagedObjects(k RepoKey, commit string) string {
	return filepath.Join(s.stagingDir(k), commit, "objects")
}

// errDamagedRecord means the record of a waiting commit was read and is not
// one.
var errDamagedRecord = errors.New("configrepo: the record of the waiting commit is damaged")

// readRecord reads the record of the commit that waits in staging under its
// id. It does not ask whether its time is over. fs.ErrNotExist: there is
// none. errDamagedRecord: it is not a record of that commit. Any other error
// says nothing about the commit.
func readRecord(staging, commit string) (Staged, error) {
	raw, err := readSmall(filepath.Join(staging, commit, stagedFile))
	if err != nil && !errors.Is(err, errNotAFile) {
		return Staged{}, err
	}
	var st Staged
	if err != nil || json.Unmarshal(raw, &st) != nil || st.Commit != commit {
		return Staged{}, errDamagedRecord
	}
	return st, nil
}

// Promote copies the objects of a staged commit into the repository: the
// objects the commit reaches that its parent does not, and nothing else
// that came in the bundle. An object the repository holds already is not
// written a second time (--local leaves out what is found there): a commit
// that brings back files of an earlier revision, as a rollback does, adds
// little more than itself. It does not move the head.
//
// Nobody waits for it: the commit may be taken away meanwhile, for its time
// or for a ninth. Then git has either read all of it or fails, and nothing or
// everything of it gets into the repository.
func (s *Store) Promote(ctx context.Context, k RepoKey, st Staged) error {
	if err := s.publishes(ctx, k, s.stagedObjects(k, st.Commit), st); err != nil {
		return s.fault(k, st.Commit, err)
	}
	return nil
}

// publishes copies what the commit st adds from a directory of objects into
// the repository of k. That leaves out what the repository had: whether it still
// has it, and can read all that the commit holds, is found out then.
func (s *Store) publishes(ctx context.Context, k RepoKey, objects string, st Staged) error {
	repo := view{gitDir: s.repoDir(k)}
	if err := s.carry(ctx, view{gitDir: repo.gitDir, quarantine: objects}, repo, st, "--local"); err != nil {
		return err
	}
	s.step("carried", repo.gitDir)
	return s.readWhole(ctx, repo, st.Commit)
}

// carry has git read what the commit st adds in the view from and write it
// into another, and asks whether the commit is there then. Both a publication
// and the trial of one (tried) are this.
func (s *Store) carry(ctx context.Context, from, into view, st Staged, how ...string) error {
	revs := st.Commit + "\n"
	if st.Parent != "" {
		revs += "^" + st.Parent + "\n"
	}
	s.step("read", from.quarantine)
	pack, err := s.git.run(ctx, from, strings.NewReader(revs), append([]string{"pack-objects", "--revs", "--stdout", "-q"}, how...)...)
	if err != nil {
		return err
	}
	s.step("have", from.quarantine)
	// A pack says after its signature and version how many objects it
	// holds. None: the repository has them all, the commit included.
	if len(pack) < 12 {
		return errors.New("configrepo: git wrote no pack of the staged commit")
	}
	if binary.BigEndian.Uint32(pack[8:12]) > 0 {
		if _, err := s.git.run(ctx, into, bytes.NewReader(pack), "index-pack", "--stdin", strictObjects); err != nil {
			return err
		}
	}
	if ok, err := s.isCommit(ctx, into, st.Commit); err != nil {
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

// Discard forgets a waiting commit that was published. It asks nothing of its
// record.
func (s *Store) Discard(k RepoKey, commit string) {
	if !isObjectID(commit) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), discardWait)
	defer cancel()
	release, err := s.own(ctx, s.stagingDir(k))
	if err != nil {
		return
	}
	dirs, _ := aside(s.stagingDir(k), commit)
	release()
	remove(dirs...)
}

// sweep removes what no longer waits in one staging directory: commits
// past their time (look), those beyond the limit, and what requests left
// unfinished. It waits for nobody: a directory whose lock is not free is left
// for the next sweep. stuck is how many have to go and are still there: they
// cannot be moved or removed, or wait behind an older one that cannot.
func (s *Store) sweep(staging string) (stuck int) {
	release, err := dirlock.Try(staging, stagingLock)
	if err != nil {
		return 0
	}
	entries, _ := os.ReadDir(staging)
	now := s.now()
	var gone, over, held []string
	for _, e := range entries {
		switch {
		case e.Name() == stagingLock:
		case strings.HasPrefix(e.Name(), incomingPrefix):
			if info, err := e.Info(); err == nil && now.Sub(info.ModTime()).Abs() > unfinished {
				dirs, err := s.left(staging, e.Name())
				if gone = append(gone, dirs...); err != nil {
					held = append(held, e.Name())
				}
			}
		default:
			if there, _ := s.look(staging, e.Name()); there.over(now) {
				over = append(over, e.Name())
			}
		}
	}
	if len(over) > 0 {
		s.step("over", staging)
	}
	dirs, _ := aside(staging, over...)
	s.step("list", staging)
	surplus, useless, _ := s.beyondTheLimit(staging, "", maxStaged)
	more, _ := makeRoom(staging, surplus, useless)
	stay := map[string]bool{}
	for _, name := range slices.Concat(held, over, surplus) {
		if _, err := os.Lstat(filepath.Join(staging, name)); err == nil {
			stay[name] = true
		}
	}
	release()
	if len(more) > 0 {
		s.mu.Lock()
		s.trimmed[filepath.Base(staging)] += len(more)
		s.mu.Unlock()
	}
	return len(stay) + remove(slices.Concat(gone, dirs, more)...)
}

// left sets the directory of a request that does not go on aside. It has
// another name before its lock is free again, so that a request that takes the
// lock after that sees it (newRoom). One whose lock is not free, or cannot be
// asked for, stays. What is no directory is no request's, and is not asked: a
// link would be followed. An error: it stays, and not because somebody has it.
func (s *Store) left(staging, name string) (dirs []string, err error) {
	free := func() {}
	if info, err := os.Lstat(filepath.Join(staging, name)); err != nil || info.IsDir() {
		if free, err = dirlock.Try(filepath.Join(staging, name), stagingLock); errors.Is(err, dirlock.ErrBusy) {
			return nil, nil
		} else if err != nil {
			return nil, err
		}
	}
	dirs, err = aside(staging, name)
	free()
	s.step("left", filepath.Join(staging, name))
	// The lock is an open file in it there, this one's. Another's keeps it from
	// being renamed. Elsewhere the lock is what says that nobody has it.
	if err != nil && runtime.GOOS == "windows" {
		dirs, err = aside(staging, name)
	}
	return dirs, err
}

// sweepDue sweeps every scope when that was last done long enough ago. A
// scope nobody uploads to again is cleared by the uploads to the others. A
// clock that was set back does not make it wait until it has caught up.
func (s *Store) sweepDue() {
	s.mu.Lock()
	since := s.now().Sub(s.lastSweep)
	due := since >= sweepEvery || since < 0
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
			stuck := s.sweep(filepath.Join(s.root, "staging", t.Name(), sc.Name()))
			s.mu.Lock()
			if delete(s.stuck, sc.Name()); stuck > 0 {
				s.stuck[sc.Name()] = stuck
			}
			s.mu.Unlock()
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
