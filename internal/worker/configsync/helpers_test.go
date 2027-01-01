package configsync

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/configspec/spectest"
	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
)

// plane is the Control Plane as a Worker sees it, in memory: scopes with
// heads, signed by the author's key, and the packs of their commits.
type plane struct {
	t      *testing.T
	author *spectest.Author
	tenant string
	scopes []*Scope
	keys   map[string]ed25519.PublicKey
	packs  map[string][]byte
	// unpacked are the commits a Worker sent whose pack nobody has asked
	// for yet: most are never fetched.
	unpacked map[string]bool
	// What the Worker asked for and said.
	fetched []string
	reports []Report
	// made are the revisions of all scopes, the oldest first.
	made []*Revision
	// Errors to answer with, when set.
	listErr, fetchErr, reportErr error
	// ackLost, when set, is answered to a report the plane took: it
	// arrived, and the answer did not.
	ackLost error
	// refusedReports are the reports the plane did not take as the
	// Control Plane would not (WorkerState.validate).
	refusedReports []Report
	// fetchHangs makes a fetch wait until its caller gives up.
	fetchHangs bool
	revisions  int
	// What the Worker sent to be published, and what to answer instead
	// of publishing it, when set.
	published  []sent
	publishErr error
	// attempts counts the bundles sent, taken or not.
	attempts int
	// onAttempt, when set, runs when a bundle arrives, taken or not.
	onAttempt func()
	answer    *Published
	// loseAnswer makes a publication happen and its answer not arrive.
	loseAnswer bool
	// delay, when set and true for a bundle, keeps the bundle in delayed
	// and answers with an error: the sending is cut off before the
	// Control Plane took it, and it may still arrive (land).
	delay   func(bundle []byte) bool
	delayed []sent
	// origin is the plane this one is another seat at: see peer.
	origin *plane
	// onPublish, when set, runs when a publication arrives, before it is
	// judged.
	onPublish func()
	// receive, when set, judges a bundle made on the commit head before
	// it is taken: what it returns, if anything, is the answer.
	receive func(head string, bundle []byte) *Published
}

// sent is one commit a Worker sent to be published.
type sent struct {
	scopeID, parentID, commit string
	bundle                    []byte
}

// Publish takes a bundle as the Control Plane does, as far as a Worker
// can tell: the commit is on the head or it is not taken, and what is
// taken becomes the head. The rules are the Control Plane's and are
// tested there; a test that needs a refusal sets answer.
func (p *plane) Publish(_ context.Context, scopeID, parentID string, bundle []byte) (Published, error) {
	p.t.Helper()
	p.attempts++
	if p.onAttempt != nil {
		p.onAttempt()
	}
	if p.publishErr != nil {
		return Published{}, p.publishErr
	}
	if p.delay != nil && p.delay(bundle) {
		p.delayed = append(p.delayed, sent{scopeID: scopeID, parentID: parentID, bundle: bundle})
		return Published{}, errors.New("the time ran out before the answer")
	}
	if p.onPublish != nil {
		p.onPublish()
	}
	header, _, found := bytes.Cut(bundle, []byte("\n\n"))
	if !found {
		p.t.Fatal("a bundle without a header was sent")
	}
	lines := strings.Split(string(header), "\n")
	commit, _, _ := strings.Cut(lines[len(lines)-1], " ")
	p.published = append(p.published, sent{scopeID: scopeID, parentID: parentID, commit: commit, bundle: bundle})
	if p.answer != nil {
		return *p.answer, nil
	}
	var sc *Scope
	for _, known := range p.scopes {
		if known.ID == scopeID {
			sc = known
		}
	}
	if sc == nil || sc.Kind != "user" {
		return Published{}, errors.New("permission denied")
	}
	head := ""
	if sc.Head != nil {
		head = sc.Head.ID
	}
	if head != parentID {
		return Published{ParentMismatch: true}, nil
	}
	if p.receive != nil {
		on := ""
		if sc.Head != nil {
			on = sc.Head.GitCommit
		}
		if refused := p.receive(on, bundle); refused != nil {
			return *refused, nil
		}
	}
	file := filepath.Join(p.t.TempDir(), "sent.bundle")
	if err := os.WriteFile(file, bundle, 0o600); err != nil {
		p.t.Fatal(err)
	}
	p.author.Git(nil, "bundle", "unbundle", file)
	p.author.Git(nil, "fsck", "--strict", "--no-dangling", commit)
	manifest := p.author.Git(nil, "cat-file", "blob", commit+":"+configspec.ManifestPath)
	// What git printed lost its last newline; a manifest ends with one.
	p.unpacked[commit] = true
	rev := p.signed(sc, commit, sha256Sum(manifest+"\n"))
	if p.loseAnswer {
		return Published{}, errors.New("the connection broke before the answer")
	}
	return Published{Revision: rev}, nil
}

func (p *plane) List(context.Context) (Listing, error) {
	if p.listErr != nil {
		return Listing{}, p.listErr
	}
	out := Listing{Keys: p.keys}
	for _, sc := range p.scopes {
		out.Scopes = append(out.Scopes, *sc)
	}
	return out, nil
}

func (p *plane) Fetch(ctx context.Context, scopeID, commit string, limit int) ([]byte, error) {
	p.fetched = append(p.fetched, commit)
	if p.fetchHangs {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if p.fetchErr != nil {
		return nil, p.fetchErr
	}
	if p.unpacked[commit] && p.packs[commit] == nil {
		p.packs[commit] = p.author.Pack(commit)
	}
	pack, ok := p.packs[commit]
	if !ok {
		return nil, errors.New("no such revision")
	}
	if len(pack) > limit {
		return nil, errors.New("too large")
	}
	return pack, nil
}

func (p *plane) Report(_ context.Context, r Report) error {
	if p.reportErr != nil {
		return p.reportErr
	}
	if err := validReport(r); err != nil {
		p.refusedReports = append(p.refusedReports, r)
		p.t.Errorf("a report the Control Plane does not take (%v): %+v", err, r)
		return err
	}
	p.reports = append(p.reports, r)
	return p.ackLost
}

// configrepo.MaxDrift and MaxConflicts (the Worker does not import the
// server's packages).
const (
	maxDrift     = 100000
	maxConflicts = 50
)

// validReport is what the Control Plane holds a report of a scope to,
// judged on what the Worker sends of it (worker's configSource.Report:
// each count at most maxDrift, the conflicts counted whole and listed by
// their first maxConflicts): the gateway's ids, UUIDs or none, and
// configrepo's WorkerState.validate: a failed revision and a reason
// exactly when it failed, the reason a rule id; counts in range; no more
// conflicts listed than there are; each a path a revision can hold, in
// order of path, its hashes SHA-256 in hex or none, mine not theirs.
func validReport(r Report) error {
	uuid := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	rule := regexp.MustCompile(`^[a-z][a-z0-9_.]{0,63}$`)
	sum := regexp.MustCompile(`^([0-9a-f]{64})?$`)
	// What is sent.
	drift, pending, unsynced := min(r.Drift, maxDrift), min(r.Pending, maxDrift), min(r.Unsynced, maxDrift)
	count, listed := min(len(r.Conflicts), maxDrift), r.Conflicts[:min(len(r.Conflicts), maxConflicts)]
	switch {
	case !uuid.MatchString(r.ScopeID):
		return errors.New("scope_id is no UUID")
	case r.AppliedRevisionID != "" && !uuid.MatchString(r.AppliedRevisionID),
		r.FailedRevisionID != "" && !uuid.MatchString(r.FailedRevisionID):
		return errors.New("a revision id is no UUID")
	case r.Failed != (r.FailedRevisionID != ""):
		return errors.New("failedRevisionId is set exactly when the status is failed")
	case r.Failed != (r.Reason != ""):
		return errors.New("reasonCode is set exactly when the status is failed")
	case r.Failed && !rule.MatchString(r.Reason):
		return errors.New("reasonCode is no rule id")
	case drift < 0 || pending < 0 || unsynced < 0:
		return errors.New("a count is out of range")
	case len(listed) > maxConflicts || len(listed) > count:
		return errors.New("conflicts lists more than there are or than a state holds")
	}
	for i, c := range listed {
		switch {
		case configspec.CheckPath(c.Path) != "" || c.Path == configspec.ManifestPath:
			return errors.New("a conflict names a path no revision can hold")
		case i > 0 && listed[i-1].Path >= c.Path:
			return errors.New("conflicts must be sorted by path, each path once")
		case !sum.MatchString(c.Base) || !sum.MatchString(c.Mine) || !sum.MatchString(c.Theirs):
			return errors.New("a hash of a conflict is no SHA-256 in hex")
		case c.Mine == c.Theirs:
			return errors.New("a conflict names a file that is the same on both sides")
		}
	}
	return nil
}

// head makes commit, of the author's repository, the next revision of sc.
func (p *plane) head(sc *Scope, commit string, manifestHash [32]byte) *Revision {
	p.t.Helper()
	p.packs[commit] = p.author.Pack(commit)
	return p.signed(sc, commit, manifestHash)
}

// signed makes commit the next revision of sc, signed.
func (p *plane) signed(sc *Scope, commit string, manifestHash [32]byte) *Revision {
	p.t.Helper()
	first := p
	if p.origin != nil {
		first = p.origin
	}
	first.revisions++
	rev := &Revision{
		ID: spectest.ID('r', first.revisions), Seq: 1, GitCommit: commit,
		ManifestHash: hex.EncodeToString(manifestHash[:]), PolicyVersion: configspec.PolicyVersion, KeyID: p.author.KeyID,
	}
	if sc.Head != nil {
		rev.Seq, rev.ParentID = sc.Head.Seq+1, sc.Head.ID
	}
	rev.Signature = p.author.Sign(p.record(sc, *rev))
	sc.Head = rev
	first.made = append(first.made, rev)
	return rev
}

func (p *plane) record(sc *Scope, rev Revision) configspec.Record {
	var hash [32]byte
	raw, _ := hex.DecodeString(rev.ManifestHash)
	copy(hash[:], raw)
	return configspec.Record{
		TenantID: p.tenant, ScopeID: sc.ID, Kind: sc.Kind, RevisionID: rev.ID, Seq: rev.Seq, ParentID: rev.ParentID,
		GitCommit: rev.GitCommit, ManifestHash: hash, PolicyVersion: rev.PolicyVersion,
	}
}

// publish makes files the next revision of sc.
func (p *plane) publish(sc *Scope, files map[string]string) *Revision {
	p.t.Helper()
	parent := ""
	if sc.Head != nil {
		parent = sc.Head.GitCommit
	}
	commit, pack, hash := p.commit(parent, files)
	p.packs[commit] = pack
	return p.signed(sc, commit, hash)
}

// revisions are the commits the planes of this process made, by what each is
// made of: its parent, and the hash of its manifest, which names every file
// with the hash of its content. The cells of a test publish the same few
// revisions, each on a Control Plane of its own; making one starts three git
// processes, and starting processes is what this package waits for most.
var revisions sync.Map // string to *revision

type revision struct {
	making sync.Mutex
	commit string // "" as long as it is not made
	pack   []byte
}

// commit returns the commit that the author's Commit makes of files on
// parent (the files and the manifest that describes them: the same tree),
// with its pack and the hash of its manifest. It is made once for the whole
// process (revisions); the author's repository gets the pack of one made
// before, when it is next used (Owe). One git command writes
// the files, the trees and the commit (git fast-import), where Commit
// starts one for each file and each directory: a revision of as many
// files as one may hold then took twenty seconds to make, in which the
// test asked nothing of the Worker, and starting a process is what the
// tests of this package wait for most (they start them one at a time).
func (p *plane) commit(parent string, files map[string]string) (string, []byte, [32]byte) {
	p.t.Helper()
	contents := make(map[string][]byte, len(files)+1)
	for name, content := range files {
		contents[name] = []byte(content)
	}
	raw, hash := configspec.BuildManifest(contents)
	known, _ := revisions.LoadOrStore(parent+" "+hex.EncodeToString(hash[:]), &revision{})
	rev := known.(*revision)
	rev.making.Lock()
	defer rev.making.Unlock()
	if rev.commit != "" {
		p.author.Owe(rev.pack)
		return rev.commit, rev.pack, hash
	}
	contents[configspec.ManifestPath] = raw
	names := make([]string, 0, len(contents))
	for name := range contents {
		names = append(names, name)
	}
	sort.Strings(names)
	var in bytes.Buffer
	in.WriteString("commit refs/aeos-test/made\nmark :1\n")
	in.WriteString("committer author <author@example.invalid> " + strconv.FormatInt(time.Now().Unix(), 10) + " +0000\n")
	in.WriteString("data 9\nrevision\n")
	if parent != "" {
		in.WriteString("from " + parent + "\n")
	}
	in.WriteString("deleteall\n")
	for _, name := range names {
		if strings.HasPrefix(name, `"`) || strings.Contains(name, "\n") {
			// A name git reads only in quotes: the author's Commit
			// does not write one either.
			p.t.Fatalf("the test's Control Plane does not write a file named %q", name)
		}
		in.WriteString("M 100644 inline " + name + "\ndata " + strconv.Itoa(len(contents[name])) + "\n")
		in.Write(contents[name])
		in.WriteString("\n")
	}
	marks := filepath.Join(p.t.TempDir(), "marks")
	// --force: the name the commits are made under is one for all, and
	// a commit need not follow the one made before it.
	p.author.Git(in.Bytes(), "-c", "fastimport.unpackLimit=0", "fast-import", "--quiet", "--force", "--export-marks="+marks)
	made, err := os.ReadFile(marks)
	commit, found := strings.CutPrefix(strings.TrimSpace(string(made)), ":1 ")
	if err != nil || !found {
		p.t.Fatalf("git fast-import told no commit: %q, %v", made, err)
	}
	rev.commit, rev.pack = commit, p.author.Pack(commit)
	return rev.commit, rev.pack, hash
}

// resign signs the head of sc again after a test changed it.
func (p *plane) resign(sc *Scope) {
	sc.Head.Signature = p.author.Sign(p.record(sc, *sc.Head))
}

type env struct {
	t        *testing.T
	plane    *plane
	syncer   *Syncer
	stateDir string
	syncDir  string
	personal *Scope
	shared   *Scope
}

func newEnv(t *testing.T) *env {
	t.Helper()
	author := spectest.NewAuthor(t)
	p := &plane{
		t: t, author: author, tenant: spectest.ID('t', 1),
		keys:  map[string]ed25519.PublicKey{author.KeyID: author.Public()},
		packs: map[string][]byte{}, unpacked: map[string]bool{},
	}
	e := &env{
		t: t, plane: p, stateDir: t.TempDir(), syncDir: filepath.Join(t.TempDir(), "sync"),
		personal: &Scope{ID: spectest.ID('s', 1), Kind: "user"},
		shared:   &Scope{ID: spectest.ID('s', 2), Kind: "tenant"},
	}
	p.scopes = []*Scope{e.shared, e.personal}
	e.unflushed()
	e.syncer = e.newSyncer()
	e.repositories()
	return e
}

// emptyRepository is a repository as the Worker makes one for a scope
// (repo.create), made once for this process, without the examples of hooks
// git puts in it.
var emptyRepository = sync.OnceValues(func() (fstest.MapFS, error) {
	git, err := gitexec.Find()
	if err != nil {
		return nil, err
	}
	in, err := os.MkdirTemp("", "aeos-empty-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(in)
	r := repo{git: git, dir: filepath.Join(in, repoDir)}
	if err := r.create(context.Background()); err != nil {
		return nil, err
	}
	out, from := fstest.MapFS{}, os.DirFS(r.dir)
	return out, fs.WalkDir(from, ".", func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case p == "hooks":
			return fs.SkipDir
		case d.IsDir():
			out[p] = &fstest.MapFile{Mode: fs.ModeDir | 0o755}
			return nil
		}
		data, err := fs.ReadFile(from, p)
		out[p] = &fstest.MapFile{Data: data, Mode: 0o644}
		return err
	})
})

// repositories gives each scope of e the empty repository its first look
// would start a git to make. (TestTheWorkersRepository takes it away, and the
// Worker makes its own.)
func (e *env) repositories() {
	e.t.Helper()
	from, err := emptyRepository()
	if err != nil {
		e.t.Fatal(err)
	}
	for _, records := range e.recordDirs()[1:] {
		to := filepath.Join(records, repoDir)
		if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
			e.t.Fatal(err)
		}
		if err := os.CopyFS(to, from); err != nil {
			e.t.Fatal(err)
		}
	}
}

// recordDirs are the directories of e's records: the one of the Worker's
// own, and one for each of its two scopes.
func (e *env) recordDirs() []string {
	at := filepath.Join(e.stateDir, ledgerDir)
	return []string{at, filepath.Join(at, e.personal.ID), filepath.Join(at, e.shared.ID)}
}

// flushedDirs are the directories whose content e's Worker flushes: those of
// its records, and those of its scopes.
func (e *env) flushedDirs() []string {
	return append(e.recordDirs(), e.path("personal"), e.path("shared"))
}

// unflushed leaves out the flush to the disk of what e's Worker writes
// (unsyncedDirs): of its records (the journal, its log, the record of a scope,
// and their names) and of the scopes (their files and directories). No test
// here stops the machine, so none can see what a flush does; each one costs
// the test, and every other test of the package, the time the drive takes (on
// macOS a flush of its whole cache). What a test does see of a flush is there
// as before: the log's flushes are told (Syncer.flushed) and can fail
// (logSyncFaults), and those of a scope are made step by step of the seam
// (flushdir, flushed), whether or not the drive is asked.
//
// All of them are made for real where a test runs the Worker as it runs
// (start: Run, with the product's own waits) and where one makes the flush of
// the names fail (failFlush): flushes says so.
func (e *env) unflushed() {
	dirs := e.flushedDirs()
	for _, d := range dirs {
		unsyncedDirs.Store(d, true)
	}
	e.t.Cleanup(func() {
		for _, d := range dirs {
			unsyncedDirs.Delete(d)
		}
	})
}

// flushes makes e's Worker flush its records as the Worker does.
func (e *env) flushes() {
	for _, d := range e.flushedDirs() {
		unsyncedDirs.Delete(d)
	}
}

// peer returns another PC of the same owner: directories of its own, the
// same Control Plane. What it asked, said and sent is counted apart.
func (e *env) peer() *env {
	e.t.Helper()
	p := &plane{
		t: e.t, author: e.plane.author, tenant: e.plane.tenant, scopes: e.plane.scopes,
		keys: e.plane.keys, packs: e.plane.packs, unpacked: e.plane.unpacked, origin: e.plane,
	}
	other := &env{
		t: e.t, plane: p, stateDir: e.t.TempDir(), syncDir: filepath.Join(e.t.TempDir(), "sync"),
		personal: e.personal, shared: e.shared,
	}
	other.unflushed()
	other.syncer = other.newSyncer()
	other.repositories()
	return other
}

// looks looks n times: a change is published at the second look that
// finds it.
func (e *env) looks(n int) {
	e.t.Helper()
	for range n {
		e.mustOnce()
	}
}

// newSyncer returns a Syncer on the same directories, as after a restart.
func (e *env) newSyncer() *Syncer {
	e.t.Helper()
	s, err := New(Options{StateDir: e.stateDir, SyncDir: e.syncDir, TenantID: e.plane.tenant, Source: e.plane})
	if err != nil {
		e.t.Fatal(err)
	}
	// These tests look by calling Once: two looks in a row confirm a
	// change, as before ADR-034. Run sets its own quiet time.
	s.confirmAge, s.unsureAge, s.retryAfter = 0, 0, 0
	s.margin = 0 // else each file made in a test is new to the record after a start (TestDecision44TheMargin)
	return s
}

// once looks once and returns the error of the look.
func (e *env) once() error {
	e.t.Helper()
	return e.syncer.Once(context.Background())
}

func (e *env) mustOnce() {
	e.t.Helper()
	if err := e.once(); err != nil {
		e.t.Fatalf("look: %v", err)
	}
}

// applied demands that the newest look put the head of sc here. One that could not (git gave no answer in time) ends
// without an error and says so in its report: what a test does next would fail for another reason, or pass for none.
func (e *env) applied(sc *Scope) {
	e.t.Helper()
	if got := e.last(sc); got.Failed || got.AppliedRevisionID != sc.Head.ID {
		e.t.Fatalf("the test cannot begin: the look did not apply the revision %s: %+v", sc.Head.ID, got)
	}
}

// reason looks once and returns the rule the newest report of sc names: a
// refused revision is no error of the look, it is what the look found.
func (e *env) reason(sc *Scope) string {
	e.t.Helper()
	e.mustOnce()
	return e.last(sc).Reason
}

func (e *env) path(rel string) string { return filepath.Join(e.syncDir, filepath.FromSlash(rel)) }

// writeAnew writes a file again so that its times say so. Linux gives them by
// a clock that goes on in steps: the same content, written twice in one step,
// is a file nobody wrote in between.
func (e *env) writeAnew(rel, content string) {
	e.t.Helper()
	was, err := os.Stat(e.path(rel))
	if err != nil {
		e.t.Fatal(err)
	}
	for range 1000 {
		e.write(rel, content)
		now, err := os.Stat(e.path(rel))
		if err != nil {
			e.t.Fatal(err)
		}
		if !now.ModTime().Equal(was.ModTime()) {
			return
		}
		time.Sleep(time.Millisecond)
	}
	e.t.Fatalf("%s: a thousand writings, and still the time of the first", rel)
}

func (e *env) write(rel, content string) {
	e.t.Helper()
	if err := os.MkdirAll(filepath.Dir(e.path(rel)), 0o755); err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(e.path(rel), []byte(content), 0o644); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) remove(rel string) {
	e.t.Helper()
	if err := os.Remove(e.path(rel)); err != nil {
		e.t.Fatal(err)
	}
}

// tookAway says of a name under a directory of a scope, or under the one above
// it, that it is where the Worker keeps what left a path without another
// taking its place, or something in it (asideDir+"/removed", asideDir+"/withdrawn": owner
// decision 31). Such a file is none the Worker could not place: the tests of
// d31_kept_test.go say what is there, and those of what a directory holds after
// something was done leave it out. A save a test looks for and does not find
// is lost to it, also where it is there.
func tookAway(rel string) bool {
	in := "/" + filepath.ToSlash(rel) + "/"
	return strings.Contains(in, "/"+asideDir+"/removed"+"/") || strings.Contains(in, "/"+asideDir+"/withdrawn"+"/")
}

// keptElse says whether the kept directory of the scope's directory dir holds
// anything but what the Worker took away (tookAway).
func keptElse(dir string) bool {
	entries, _ := os.ReadDir(filepath.Join(dir, asideDir))
	for _, d := range entries {
		if !tookAway(asideDir + "/" + d.Name()) {
			return true
		}
	}
	return false
}

// listing returns every file under the directory configuration is applied
// to, by path, with its content, but for what the Worker took away (tookAway).
// A link is listed as "-> target".
func (e *env) listing() map[string]string {
	e.t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(e.syncDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(e.syncDir, path)
		rel = filepath.ToSlash(rel)
		switch {
		case tookAway(rel):
		case d.Type()&fs.ModeSymlink != 0:
			target, _ := os.Readlink(path)
			out[rel] = "-> " + target
		case d.IsDir():
		case rel == "personal/"+markFile:
			// The Worker's mark of the directory, not a file of it.
		default:
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			out[rel] = string(raw)
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		e.t.Fatal(err)
	}
	return out
}

// dirs returns every directory under the directory configuration is
// applied to, but for what the Worker took away (tookAway).
func (e *env) dirs() []string {
	e.t.Helper()
	var out []string
	_ = filepath.WalkDir(e.syncDir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() && path != e.syncDir {
			if d.Name() == asideDir && !keptElse(filepath.Dir(path)) {
				return fs.SkipDir
			}
			if rel, _ := filepath.Rel(e.syncDir, path); !tookAway(rel) {
				out = append(out, filepath.ToSlash(rel))
			}
		}
		return nil
	})
	sort.Strings(out)
	return out
}

func (e *env) wantFiles(want map[string]string) {
	e.t.Helper()
	got := e.listing()
	var problems []string
	for path, content := range want {
		if g, ok := got[path]; !ok {
			problems = append(problems, "missing "+path)
		} else if g != content {
			problems = append(problems, path+" holds "+quote(g)+", want "+quote(content))
		}
	}
	for path := range got {
		if _, ok := want[path]; !ok {
			problems = append(problems, "unexpected "+path)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		e.t.Fatalf("the directory is not as expected:\n  %s", strings.Join(problems, "\n  "))
	}
}

// wantFilesButStaging is wantFiles, the staging directories aside: what a
// Worker stopped in the middle of an application took out of its place is
// there until it starts again (ADR-037 A 6).
func (e *env) wantFilesButStaging(want map[string]string) {
	e.t.Helper()
	got := e.listing()
	for path := range got {
		for _, dir := range kindDirs {
			if strings.HasPrefix(path, dir+"/"+tmpDir+"/") {
				want[path] = got[path]
			}
		}
	}
	e.wantFiles(want)
}

// wantFilesButKept is wantFiles, the kept directories aside (keptFiles
// says what they hold).
func (e *env) wantFilesButKept(want map[string]string) {
	e.t.Helper()
	all := map[string]string{}
	for k, v := range want {
		all[k] = v
	}
	for path, content := range e.listing() {
		for _, dir := range kindDirs {
			if strings.HasPrefix(path, dir+"/"+asideDir+"/") {
				all[path] = content
			}
		}
	}
	e.wantFiles(all)
}

func quote(s string) string {
	if len(s) > 40 {
		s = s[:40] + "..."
	}
	return `"` + s + `"`
}

// last returns the newest report of a scope.
func (e *env) last(sc *Scope) Report {
	e.t.Helper()
	for i := len(e.plane.reports) - 1; i >= 0; i-- {
		if e.plane.reports[i].ScopeID == sc.ID {
			return e.plane.reports[i]
		}
	}
	e.t.Fatalf("no report of scope %s", sc.Kind)
	return Report{}
}

func (e *env) wantReport(sc *Scope, want Report) {
	e.t.Helper()
	want.ScopeID = sc.ID
	if got := e.last(sc); !reflect.DeepEqual(got, want) {
		e.t.Fatalf("report of the %s scope:\n got  %+v\n want %+v", sc.Kind, got, want)
	}
}

func (e *env) ledger(sc *Scope) ledger {
	e.t.Helper()
	l, err := loadLedger(filepath.Join(e.stateDir, ledgerDir, sc.ID), sc.ID, sc.Kind)
	if err != nil {
		e.t.Fatal(err)
	}
	return l
}

func sha256Sum(s string) [32]byte {
	var out [32]byte
	raw, _ := hex.DecodeString(sha256Hex([]byte(s)))
	copy(out[:], raw)
	return out
}

// forged writes a record that a test made up as a look would that has just surveyed. (save leaves the record the date it
// had: of a made-up one that would be from before what the test did to the files.) That survey is one of after what the test
// did: where a clock goes by steps two of them lie between, as at a real one (starts), and else what was made in the step
// of the date would be asked about.
func (l ledger) forged(dir string) error {
	time.Sleep(2 * clockStep)
	return l.write(dir, func(now time.Time) time.Time {
		workers.Store(dir, now)
		return now
	})
}

// workers are the dates of records, by the directory of each, that count as given by a Worker when it wrote the record,
// though the record was made before: no test can have the clock of a file system go wrong.
var workers sync.Map
