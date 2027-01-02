package worker

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/configspec/spectest"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/worker/configsync"
)

// configStore is the Control Plane's configuration store as the gateway
// sees it: two scopes whose revisions are real commits with real
// signatures. It records who asked and what the Workers said.
type configStore struct {
	t      *testing.T
	author *spectest.Author

	mu      sync.Mutex
	scopes  []configrepo.Scope
	packs   map[string][]byte
	n       int
	lists   int
	fetches []string
	peers   map[configrepo.WorkerPeer]bool
	states  []configrepo.WorkerState
	// by is the certificate each state came with, in the same order.
	by [][32]byte
	// publications are the commits Workers sent that became revisions, and
	// received all they sent.
	publications []string
	received     []string
	// refuse, when set, is what a publication or a rollback is answered
	// with.
	refuse error
	// during, when set, is told how far a publication is: "asked", "received"
	// or "published". An error is its answer.
	during func(is string) error
	// history holds every revision of a scope, the oldest first, and
	// rollbacks how often a rollback was asked for.
	history   map[tenant.ID][]configrepo.Revision
	rollbacks int
	// moved is closed, and made anew, each time a scope gets a head:
	// what the Workers that wait in WorkerAwait are woken by. awaits
	// counts those calls.
	moved  chan struct{}
	awaits int
}

// keep makes rev the head of sc and a part of its history.
func (c *configStore) keep(sc *configrepo.Scope, rev *configrepo.Revision) {
	rev.CreatedAt = time.Date(2026, 12, 20, 9, c.n, 0, 0, time.UTC)
	sc.Head = rev
	c.history[sc.ID] = append(c.history[sc.ID], *rev)
	if c.moved != nil {
		close(c.moved)
	}
	c.moved = make(chan struct{})
}

// awaitLimit is how long the store holds a WorkerAwait, as the Control
// Plane does (ADR-034), only shorter.
const awaitLimit = 2 * time.Second

// WorkerAwait answers as the Control Plane's store does: at once when a
// head is not what the Worker saw, and otherwise when one moves or the
// wait is over.
func (c *configStore) WorkerAwait(ctx context.Context, p configrepo.WorkerPeer, seen map[tenant.ID]tenant.ID) (bool, error) {
	limit := time.NewTimer(awaitLimit)
	defer limit.Stop()
	c.mu.Lock()
	c.awaits++
	c.peers[p] = true
	c.mu.Unlock()
	for {
		c.mu.Lock()
		differ := len(seen) != len(c.scopes)
		for _, sc := range c.scopes {
			var head tenant.ID
			if sc.Head != nil {
				head = sc.Head.ID
			}
			if id, ok := seen[sc.ID]; !ok || id != head {
				differ = true
			}
		}
		if c.moved == nil {
			c.moved = make(chan struct{})
		}
		moved := c.moved
		c.mu.Unlock()
		if differ {
			return true, nil
		}
		select {
		case <-moved:
		case <-limit.C:
			return false, nil
		case <-ctx.Done():
			return false, ctx.Err()
		}
	}
}

func newConfigStore(t *testing.T) *configStore {
	return &configStore{
		t: t, author: spectest.NewAuthor(t), packs: map[string][]byte{}, peers: map[configrepo.WorkerPeer]bool{},
		history: map[tenant.ID][]configrepo.Revision{},
		scopes: []configrepo.Scope{
			{ID: tenant.ID{0xa1, 15: 1}, Kind: configrepo.KindUser},
			{ID: tenant.ID{0xa1, 15: 2}, Kind: configrepo.KindTenant},
		},
	}
}

// publish makes files the next revision of the scope of kind.
func (c *configStore) publish(kind string, files map[string]string) configrepo.Revision {
	c.t.Helper()
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := range c.scopes {
		sc := &c.scopes[i]
		if sc.Kind != kind {
			continue
		}
		parent, rev := "", configrepo.Revision{TenantID: testTenant, ScopeID: sc.ID, Seq: 1, PolicyVersion: configspec.PolicyVersion, KeyID: c.author.KeyID}
		if sc.Head != nil {
			parent, rev.Seq, rev.ParentID = sc.Head.GitCommit, sc.Head.Seq+1, sc.Head.ID
		}
		c.n++
		rev.ID = tenant.ID{0xb2, 15: byte(c.n)}
		commit, hash := c.author.Commit(parent, files)
		rev.GitCommit, rev.ManifestHash = commit, hex.EncodeToString(hash[:])
		rev.Signature = c.author.Sign(configspec.Record{
			TenantID: tenant.FormatID(testTenant), ScopeID: tenant.FormatID(sc.ID), Kind: sc.Kind, RevisionID: tenant.FormatID(rev.ID),
			Seq: rev.Seq, ParentID: tenant.FormatID(rev.ParentID), GitCommit: commit, ManifestHash: hash, PolicyVersion: rev.PolicyVersion,
		})
		c.packs[commit] = c.author.Pack(commit)
		c.keep(sc, &rev)
		return rev
	}
	c.t.Fatalf("no scope of kind %s", kind)
	return configrepo.Revision{}
}

func (c *configStore) WorkerScopes(_ context.Context, p configrepo.WorkerPeer) ([]configrepo.Scope, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lists++
	c.peers[p] = true
	out := make([]configrepo.Scope, len(c.scopes))
	for i, sc := range c.scopes {
		out[i] = sc
		if sc.Head != nil {
			head := *sc.Head
			out[i].Head = &head
		}
	}
	return out, nil
}

func (c *configStore) SigningKeys() map[string]ed25519.PublicKey {
	return map[string]ed25519.PublicKey{c.author.KeyID: c.author.Public()}
}

func (c *configStore) WorkerPack(_ context.Context, p configrepo.WorkerPeer, _ tenant.ID, commit string) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.fetches = append(c.fetches, commit)
	c.peers[p] = true
	pack, ok := c.packs[commit]
	if !ok {
		return nil, configrepo.ErrUnknownCommit
	}
	return pack, nil
}

// WorkerPublish takes a bundle as the store does, as far as a Worker can
// tell: on the head of the owner's own scope, or not at all. The rules a
// commit is checked against are the store's and are tested there.
func (c *configStore) WorkerPublish(_ context.Context, p configrepo.WorkerPeer, scopeID, parent tenant.ID, bundle io.Reader) (configrepo.Revision, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.peers[p] = true
	during := func(is string) error {
		if c.during == nil {
			return nil
		}
		return c.during(is)
	}
	if err := during("asked"); err != nil {
		return configrepo.Revision{}, err
	}
	raw, err := io.ReadAll(bundle)
	if err != nil {
		return configrepo.Revision{}, err
	}
	header, _, _ := bytes.Cut(raw, []byte("\n\n"))
	lines := strings.Split(string(header), "\n")
	commit, _, _ := strings.Cut(lines[len(lines)-1], " ")
	c.received = append(c.received, commit)
	if err := during("received"); err != nil {
		return configrepo.Revision{}, err
	}
	if c.refuse != nil {
		return configrepo.Revision{}, c.refuse
	}
	for i := range c.scopes {
		sc := &c.scopes[i]
		if sc.ID != scopeID {
			continue
		}
		if sc.Kind != configrepo.KindUser {
			return configrepo.Revision{}, authz.ErrForbidden
		}
		rev := configrepo.Revision{TenantID: testTenant, ScopeID: sc.ID, Seq: 1, PolicyVersion: configspec.PolicyVersion, KeyID: c.author.KeyID}
		var head tenant.ID
		if sc.Head != nil {
			head, rev.Seq, rev.ParentID = sc.Head.ID, sc.Head.Seq+1, sc.Head.ID
		}
		if head != parent {
			return configrepo.Revision{}, configrepo.ErrParentMismatch
		}
		file := filepath.Join(c.t.TempDir(), "sent.bundle")
		if err := os.WriteFile(file, raw, 0o600); err != nil {
			return configrepo.Revision{}, err
		}
		c.author.Git(nil, "bundle", "unbundle", file)
		c.author.Git(nil, "fsck", "--strict", "--no-dangling", commit)
		manifest := c.author.Git(nil, "cat-file", "blob", commit+":"+configspec.ManifestPath)
		hash := sha256.Sum256([]byte(manifest + "\n"))
		c.n++
		rev.ID = tenant.ID{0xb2, 15: byte(c.n)}
		rev.GitCommit, rev.ManifestHash = commit, hex.EncodeToString(hash[:])
		rev.Signature = c.author.Sign(configspec.Record{
			TenantID: tenant.FormatID(testTenant), ScopeID: tenant.FormatID(sc.ID), Kind: sc.Kind, RevisionID: tenant.FormatID(rev.ID),
			Seq: rev.Seq, ParentID: tenant.FormatID(rev.ParentID), GitCommit: commit, ManifestHash: hash, PolicyVersion: rev.PolicyVersion,
		})
		c.packs[commit] = c.author.Pack(commit)
		c.publications = append(c.publications, commit)
		c.keep(sc, &rev)
		return rev, during("published")
	}
	return configrepo.Revision{}, authz.ErrForbidden
}

func (c *configStore) ReportWorker(_ context.Context, p configrepo.WorkerPeer, st configrepo.WorkerState) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.peers[p] = true
	c.states, c.by = append(c.states, st), append(c.by, p.Fingerprint)
	return nil
}

// saidBy returns how many Workers, told apart by their certificates,
// reported a state that matches.
func (c *configStore) saidBy(match func(configrepo.WorkerState) bool) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	who := map[[32]byte]bool{}
	for i, st := range c.states {
		if match(st) {
			who[c.by[i]] = true
		}
	}
	return len(who)
}

// said reports whether a Worker reported st, the newest report first.
func (c *configStore) said(match func(configrepo.WorkerState) bool) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := len(c.states) - 1; i >= 0; i-- {
		if match(c.states[i]) {
			return true
		}
	}
	return false
}

func (c *configStore) counts() (lists, fetches, reports int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lists, len(c.fetches), len(c.states)
}

func holds(dir, rel, content string) func() bool {
	return func() bool {
		raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		return err == nil && string(raw) == content
	}
}

func gone(dir, rel string) func() bool {
	return func() bool {
		_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel)))
		return errors.Is(err, os.ErrNotExist)
	}
}

func followOptions(syncDir string) func(*RunOptions) {
	return func(o *RunOptions) { o.SyncDir, o.SyncInterval = syncDir, 30*time.Millisecond }
}

// AT-008: two Workers of one member, each with its own directory, come to
// the same revision, over the real gateway with their own certificates.
func TestRunFollowsConfiguration(t *testing.T) {
	store := newConfigStore(t)
	p := startConfigPlane(t, store)
	mine := store.publish(configrepo.KindUser, map[string]string{"claude/settings.json": "{\"a\":1}\n", "notes.md": "v1\n"})
	ours := store.publish(configrepo.KindTenant, map[string]string{"team.md": "v1\n"})

	laptop, desktop := filepath.Join(t.TempDir(), "sync"), filepath.Join(t.TempDir(), "sync")
	first := start(t, p.enroll(), followOptions(laptop))
	second := start(t, p.enroll(), followOptions(desktop))
	for name, dir := range map[string]string{"the laptop": laptop, "the desktop": desktop} {
		waitFor(t, name+" to apply the personal scope", holds(dir, "personal/claude/settings.json", "{\"a\":1}\n"))
		waitFor(t, name+" to apply the rest of it", holds(dir, "personal/notes.md", "v1\n"))
		waitFor(t, name+" to apply the shared scope", holds(dir, "shared/team.md", "v1\n"))
	}
	// Each of the two Workers reports for itself.
	applied := func(rev configrepo.Revision) func() bool {
		return func() bool {
			return store.saidBy(func(st configrepo.WorkerState) bool {
				return st.ScopeID == rev.ScopeID && st.AppliedRevisionID == rev.ID && st.Status == configrepo.StateApplied && st.WorkerID == testWorker
			}) == 2
		}
	}
	waitFor(t, "both reports of the personal scope", applied(mine))
	waitFor(t, "both reports of the shared scope", applied(ours))

	// A new revision reaches both: one file changed, one removed, one new.
	next := store.publish(configrepo.KindUser, map[string]string{"claude/settings.json": "{\"a\":2}\n", "agents/review.md": "new\n"})
	for name, dir := range map[string]string{"the laptop": laptop, "the desktop": desktop} {
		waitFor(t, name+" to change a file", holds(dir, "personal/claude/settings.json", "{\"a\":2}\n"))
		waitFor(t, name+" to write a new file", holds(dir, "personal/agents/review.md", "new\n"))
		waitFor(t, name+" to remove a file", gone(dir, "personal/notes.md"))
	}
	waitFor(t, "a report of the new revision", applied(next))
	first.stillRunning()
	second.stillRunning()

	// The gateway named each caller by its certificate: the tenant and
	// Worker of the registry, and two fingerprints for two Workers.
	store.mu.Lock()
	fingerprints := map[[32]byte]bool{}
	for peer := range store.peers {
		if peer.TenantID != testTenant || peer.WorkerID != testWorker {
			t.Errorf("the store was asked as %+v", peer)
		}
		fingerprints[peer.Fingerprint] = true
	}
	store.mu.Unlock()
	if len(fingerprints) != 2 {
		t.Errorf("the store saw %d certificates for two Workers", len(fingerprints))
	}
	// A file of the shared scope changed on one PC stays changed there
	// and is counted; it is published nowhere and the other PC is not
	// touched by it.
	if err := os.WriteFile(filepath.Join(laptop, "shared", "team.md"), []byte("edited on the laptop\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	changed := func(st configrepo.WorkerState) bool { return st.ScopeID == ours.ScopeID && st.DriftCount == 1 }
	waitFor(t, "the changed file to be reported", func() bool { return store.saidBy(changed) == 1 })
	last := store.publish(configrepo.KindUser, map[string]string{"claude/settings.json": "{\"a\":3}\n", "agents/review.md": "newer\n"})
	waitFor(t, "the desktop to follow", holds(desktop, "personal/agents/review.md", "newer\n"))
	waitFor(t, "the laptop to follow", holds(laptop, "personal/claude/settings.json", "{\"a\":3}\n"))
	waitFor(t, "both reports of the last revision", applied(last))
	if n := store.saidBy(changed); n != 1 {
		t.Fatalf("%d Workers reported a changed file; one has one", n)
	}
	if !holds(laptop, "shared/team.md", "edited on the laptop\n")() || !holds(desktop, "shared/team.md", "v1\n")() {
		t.Fatal("the file changed on the laptop was replaced, or reached the desktop")
	}
	store.mu.Lock()
	sent := len(store.publications)
	store.mu.Unlock()
	if sent != 0 {
		t.Fatalf("%d publications with nothing changed in the personal scope", sent)
	}

	// A Worker that is stopped stops following.
	first.stop()
	second.stop()
	lists, _, _ := store.counts()
	store.publish(configrepo.KindUser, map[string]string{"claude/settings.json": "{\"a\":4}\n"})
	time.Sleep(200 * time.Millisecond)
	if after, _, _ := store.counts(); after != lists {
		t.Fatalf("a stopped Worker asked %d more times", after-lists)
	}
	if !holds(desktop, "personal/claude/settings.json", "{\"a\":3}\n")() {
		t.Fatal("a stopped Worker applied a revision")
	}
}

// Each new follower must see the same edit twice at least two seconds
// apart. Keep both the gateway lease and the Worker's silence timer beyond
// the script's failure deadlines. Neither test needs a heartbeat. Only
// the explicit stop in the reconnect test should interrupt a follower.
func followWithoutHeartbeats(dir string, interval time.Duration) func(*RunOptions) {
	return func(o *RunOptions) {
		beforeHeartbeats(o)
		o.SyncDir, o.SyncInterval = dir, interval
	}
}

// AT-008: what is changed on one PC reaches the other through the real
// gateway; a PC that was off while the same file changed elsewhere keeps
// its own, says so, and publishes it once its owner chose it.
func TestRunPublishesWhatWasChanged(t *testing.T) {
	store := newConfigStore(t)
	p := startConfigPlaneWithLease(t, store, 2*time.Minute)
	base := store.publish(configrepo.KindUser, map[string]string{"notes.md": "v1\n", "gone.md": "v1\n"})
	laptop, desktop := filepath.Join(t.TempDir(), "sync"), filepath.Join(t.TempDir(), "sync")
	laptopState, desktopState := p.enroll(), p.enroll()
	// The gateway takes forty calls in ten seconds from a certificate. A
	// Worker looks every eight seconds; one that looks as often as the
	// other tests make it would be refused for most of this test.
	followOptions := func(dir string) func(*RunOptions) {
		return followWithoutHeartbeats(dir, 400*time.Millisecond)
	}
	first := start(t, laptopState, followOptions(laptop))
	second := start(t, desktopState, followOptions(desktop))
	// What the Workers said, when this fails: a wait that runs out says
	// only what did not happen.
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("the laptop's Worker:\n%s\nthe desktop's Worker:\n%s", first.logs, second.logs)
			for name, at := range map[string][2]string{"the laptop": {laptop, laptopState}, "the desktop": {desktop, desktopState}} {
				notes, err := os.ReadFile(filepath.Join(at[0], "personal", "notes.md"))
				status, statusErr := configsync.ReadStatus(at[1])
				t.Logf("%s: notes.md %q (%v); status %+v (%v)", name, notes, err, status, statusErr)
			}
		}
	})
	// Both have applied the first revision and said so. A file that
	// appears says less: the Worker is still putting the others there,
	// and what is written into the directory at that moment is lost to
	// it (ADR-015, limit 8; ADR-016, limit 19).
	waitFor(t, "both Workers to report the first revision", func() bool {
		return store.saidBy(func(st configrepo.WorkerState) bool {
			return st.ScopeID == base.ScopeID && st.AppliedRevisionID == base.ID && st.Status == configrepo.StateApplied
		}) == 2
	})
	for name, dir := range map[string]string{"the laptop": laptop, "the desktop": desktop} {
		if !holds(dir, "personal/gone.md", "v1\n")() {
			t.Fatalf("%s reported the first revision without its files", name)
		}
	}
	write := func(dir, rel, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(rel)), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	published := func() int {
		store.mu.Lock()
		defer store.mu.Unlock()
		return len(store.publications)
	}

	// Changed, added and removed on the laptop: the desktop follows. A
	// bundle larger than one message of a Worker goes in pieces.
	large := strings.Repeat("a line of a larger file\n", 6000)
	write(laptop, "personal/notes.md", "edited on the laptop\n")
	write(laptop, "personal/large.md", large)
	if err := os.Remove(filepath.Join(laptop, "personal", "gone.md")); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the desktop to get the change", holds(desktop, "personal/notes.md", "edited on the laptop\n"))
	waitFor(t, "the desktop to get the new file", holds(desktop, "personal/large.md", large))
	waitFor(t, "the desktop to lose the removed file", gone(desktop, "personal/gone.md"))
	if n := published(); n != 1 {
		t.Fatalf("%d publications for one set of changes", n)
	}

	// The desktop is off; the same line is changed on both.
	second.stop()
	write(desktop, "personal/notes.md", "edited on the desktop\n")
	write(laptop, "personal/notes.md", "edited on the laptop again\n")
	waitFor(t, "the laptop to publish", func() bool { return published() == 2 })
	second = start(t, desktopState, followOptions(desktop))
	conflict := func(st configrepo.WorkerState) bool {
		return st.ConflictCount == 1 && len(st.Conflicts) == 1 && st.Conflicts[0].Path == "notes.md" &&
			st.Conflicts[0].Mine != "" && st.Conflicts[0].Theirs != "" && st.Conflicts[0].Base != ""
	}
	waitFor(t, "the desktop to report the conflict", func() bool { return store.said(conflict) })
	if !holds(desktop, "personal/notes.md", "edited on the desktop\n")() || !holds(laptop, "personal/notes.md", "edited on the laptop again\n")() {
		t.Fatal("a file in conflict was replaced")
	}
	if n := published(); n != 2 {
		t.Fatalf("a file in conflict was published: %d publications", n)
	}

	// Its owner keeps the desktop's: it is published, and the conflict is
	// reported as over. The command runs while the Worker does.
	if err := configsync.Resolve(ctx, desktopState, "notes.md", true); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the laptop to get the desktop's file", holds(laptop, "personal/notes.md", "edited on the desktop\n"))
	waitFor(t, "the conflict to be reported as over", func() bool {
		store.mu.Lock()
		defer store.mu.Unlock()
		for i := len(store.states) - 1; i >= 0; i-- {
			if st := store.states[i]; st.ScopeID == store.scopes[0].ID && st.ConflictCount > 0 {
				return false
			} else if st.ScopeID == store.scopes[0].ID && store.scopes[0].Head != nil && st.AppliedRevisionID == store.scopes[0].Head.ID {
				return true
			}
		}
		return false
	})
	first.stop()
	second.stop()
}

// A Worker whose certificate is no longer accepted stops following with
// its stream: it applies nothing that is published after.
func TestRunStopsFollowingWhenRevoked(t *testing.T) {
	store := newConfigStore(t)
	p := startConfigPlane(t, store)
	store.publish(configrepo.KindUser, map[string]string{"notes.md": "v1\n"})
	dir := filepath.Join(t.TempDir(), "sync")
	r := start(t, p.enroll(), followOptions(dir))
	waitFor(t, "the first revision", holds(dir, "personal/notes.md", "v1\n"))
	p.reg.set(func(f *fakeRegistry) { f.verifyErr = rejected("it is revoked") })
	if err := r.wait(); !errors.Is(err, ErrRefused) {
		t.Fatalf("Run after revocation: %v", err)
	}
	lists, fetches, _ := store.counts()
	store.publish(configrepo.KindUser, map[string]string{"notes.md": "v2\n"})
	time.Sleep(200 * time.Millisecond)
	if after, fetched, _ := store.counts(); after != lists || fetched != fetches {
		t.Fatal("the store was asked for a Worker whose certificate is refused")
	}
	if !holds(dir, "personal/notes.md", "v1\n")() {
		t.Fatal("a revoked Worker applied a revision")
	}
}

// Following survives a connection that breaks: the next stream follows on
// from the record.
func TestRunFollowsAgainAfterReconnecting(t *testing.T) {
	store := newConfigStore(t)
	p := startConfigPlaneWithLease(t, store, 2*time.Minute)
	base := store.publish(configrepo.KindUser, map[string]string{"notes.md": "v1\n"})
	dir := filepath.Join(t.TempDir(), "sync")
	r := start(t, p.enroll(), followWithoutHeartbeats(dir, 30*time.Millisecond))
	waitFor(t, "the first revision", holds(dir, "personal/notes.md", "v1\n"))
	// The first file may appear before its revision is recorded.
	waitForLogged(t, r, "the first revision reported", func() bool {
		return store.said(func(st configrepo.WorkerState) bool {
			return st.AppliedRevisionID == base.ID && st.Status == configrepo.StateApplied
		})
	})
	p.stop()
	waitFor(t, "the Worker to notice", func() bool { return strings.Count(r.logs.String(), "connecting again") >= 1 })
	store.publish(configrepo.KindUser, map[string]string{"notes.md": "v2\n"})
	p.serveSame()
	waitFor(t, "the revision published meanwhile", holds(dir, "personal/notes.md", "v2\n"))
	_, fetches, _ := store.counts()
	if fetches != 2 {
		t.Errorf("fetched %d times for two revisions", fetches)
	}
	r.stop()
}

// untilSent is how long a test waits for a file written in its place to be sent:
// twelve seconds until it counts as whole (ADR-037 C 1), and more on a slow machine.
const untilSent = 45 * time.Second

// Changes that could not be published are the same commit on the next stream.
func TestRunSendsTheSameCommitAfterReconnecting(t *testing.T) {
	store := newConfigStore(t)
	p := startConfigPlaneWithLease(t, store, 2*time.Minute)
	base := store.publish(configrepo.KindUser, map[string]string{"notes.md": "v1\n"})
	dir := filepath.Join(t.TempDir(), "sync")
	r := start(t, p.enroll(), followWithoutHeartbeats(dir, 400*time.Millisecond))
	waitForLogged(t, r, "the first revision reported", func() bool {
		return store.said(func(st configrepo.WorkerState) bool {
			return st.AppliedRevisionID == base.ID && st.Status == configrepo.StateApplied
		})
	})
	received := func() []string {
		store.mu.Lock()
		defer store.mu.Unlock()
		return slices.Clone(store.received)
	}
	fails := func(err error) {
		store.mu.Lock()
		defer store.mu.Unlock()
		store.refuse = err
	}
	fails(errors.New("the store cannot be read"))
	if err := os.WriteFile(filepath.Join(dir, "personal", "notes.md"), []byte("v2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	waitLong(t, r, untilSent, "a publication that fails", func() bool { return len(received()) > 0 })
	first := time.Now()
	p.stop()
	waitForLogged(t, r, "the Worker to notice", func() bool { return strings.Count(r.logs.String(), "connecting again") >= 1 })
	n := len(received())
	time.Sleep(time.Until(first.Add(1100 * time.Millisecond))) // a commit made now has another date
	p.serveSame()
	waitLong(t, r, untilSent, "another try", func() bool { return len(received()) > n })
	fails(nil)
	waitLong(t, r, untilSent, "its publication", func() bool {
		store.mu.Lock()
		defer store.mu.Unlock()
		return len(store.publications) > 0
	})
	if sent := slices.Compact(received()); len(sent) != 1 || store.publications[0] != sent[0] {
		t.Errorf("sent %v, published %v", sent, store.publications)
	}
	r.stop()
}

// The gateway goes in each of the first publications: when it is asked, when it has
// the commit, or when that is published and the answer is under way. The Worker
// sends the same commit on each new stream, until one is published, and nothing
// again that was. What is changed next is published too.
func TestRunSendsTheSameCommitWhenItIsCutOff(t *testing.T) {
	for _, at := range []string{"asked", "received", "published"} {
		t.Run(at, func(t *testing.T) {
			t.Parallel()
			store := newConfigStore(t)
			p := startConfigPlaneWithLease(t, store, 2*time.Minute)
			base := store.publish(configrepo.KindUser, map[string]string{"notes.md": "v1\n"})
			dir := filepath.Join(t.TempDir(), "sync")
			r := start(t, p.enroll(), followWithoutHeartbeats(dir, 400*time.Millisecond))
			waitForLogged(t, r, "the first revision reported", func() bool {
				return store.said(func(st configrepo.WorkerState) bool {
					return st.AppliedRevisionID == base.ID && st.Status == configrepo.StateApplied
				})
			})
			const times = 4
			var cut []time.Time // under store.mu
			store.mu.Lock()
			store.during = func(is string) error {
				if is != at || len(cut) == times {
					return nil
				}
				cut = append(cut, time.Now())
				p.stop()
				return errors.New("the gateway is gone")
			}
			store.mu.Unlock()
			cuts := func() []time.Time {
				store.mu.Lock()
				defer store.mu.Unlock()
				return slices.Clone(cut)
			}
			published := func() []string {
				store.mu.Lock()
				defer store.mu.Unlock()
				return slices.Clone(store.publications)
			}
			change := func(to string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dir, "personal", "notes.md"), []byte(to), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			change("v2\n")
			want := times
			if at == "published" {
				want = 1 // and it is at the head
			}
			for n := range want {
				waitLong(t, r, untilSent, fmt.Sprintf("publication %d", n+1), func() bool { return len(cuts()) > n })
				waitForLogged(t, r, "the Worker to notice", func() bool { return strings.Count(r.logs.String(), "connecting again") > n })
				time.Sleep(time.Until(cuts()[n].Add(1100 * time.Millisecond))) // a commit made now has another date
				p.serveSame()
			}
			waitLong(t, r, untilSent, "its publication", func() bool { return len(published()) == 1 })
			first := published()[0]
			if at == "published" {
				waitForLogged(t, r, "its own revision reported", func() bool {
					return store.said(func(st configrepo.WorkerState) bool {
						return st.AppliedRevisionID != base.ID && st.Status == configrepo.StateApplied
					})
				})
			}
			store.mu.Lock()
			sent := slices.Compact(slices.Clone(store.received))
			made, err := strconv.ParseInt(store.author.Git(nil, "show", "-s", "--format=%ct", first), 10, 64)
			store.during = nil
			store.mu.Unlock()
			if len(sent) != 1 || sent[0] != first {
				t.Errorf("sent %v, published %s", sent, first)
			}
			if late := time.Unix(made, 0).Sub(cuts()[0]); err != nil || late > 0 {
				t.Errorf("it was made %s after the first try: %v", late, err)
			}
			change("v3\n")
			waitLong(t, r, untilSent, "the next publication", func() bool { return len(published()) == 2 })
			r.stop()
		})
	}
}

// The gateway goes in two publications, one after the other, and is back at once.
// Everything else is as in the product, but for the heartbeats, and for the interval:
// it is eight seconds, and the numbers here are of that. The next try comes
// when the wait after the last one is over, 6.4 seconds after it. An interval that
// began with a look on the new stream would end 9.2 seconds after it at the soonest,
// and without a wait it would come after three. A PC that is slow makes one gap
// longer, so the shortest counts.
func TestRunTriesAgainWhenTheWaitIsOver(t *testing.T) {
	t.Parallel()
	store := newConfigStore(t)
	p := startConfigPlaneWithLease(t, store, 2*time.Minute)
	store.publish(configrepo.KindUser, map[string]string{"notes.md": "v1\n"})
	dir := filepath.Join(t.TempDir(), "sync")
	r := start(t, p.enroll(), func(o *RunOptions) {
		followWithoutHeartbeats(dir, 8*time.Second)(o)
		o.MinBackoff, o.MaxBackoff = 0, 0
	})
	waitForLogged(t, r, "the first revision", holds(dir, "personal/notes.md", "v1\n"))
	var tries []time.Time // under store.mu
	store.mu.Lock()
	store.during = func(is string) error {
		if is != "asked" {
			return nil
		}
		if tries = append(tries, time.Now()); len(tries) > 2 {
			return nil
		}
		p.stop()
		p.serveSame()
		return errors.New("the gateway is gone")
	}
	store.mu.Unlock()
	if err := os.WriteFile(filepath.Join(dir, "personal", "notes.md"), []byte("v2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(time.Minute); ; time.Sleep(5 * time.Millisecond) {
		store.mu.Lock()
		at, published := slices.Clone(tries), len(store.publications)
		store.mu.Unlock()
		if published == 0 && time.Now().Before(end) {
			continue
		}
		if published != 1 || len(at) != 3 {
			t.Fatalf("published %d times, tried at %v; the Worker's log:\n%s", published, at, r.logs)
		}
		one, two := at[1].Sub(at[0]), at[2].Sub(at[1])
		t.Logf("the next try came after %s, and then after %s", one, two)
		if least := min(one, two); least < 4*time.Second || least > 9*time.Second {
			t.Errorf("the next try came after %s, and then after %s", one, two)
		}
		break
	}
	r.stop()
}

// roomStore is a configStore before which the store of a Control Plane stands: a
// commit waits there, among those of others, until it is published.
type roomStore struct {
	*configStore
	room *configrepo.Store
	key  configrepo.RepoKey
	// away is why nothing is published, once the commit is there; it is asked for
	// each upload.
	away func(commit string) error
	// found is what the store then said of each commit.
	found []error
}

func (r *roomStore) WorkerPublish(ctx context.Context, p configrepo.WorkerPeer, scopeID, parent tenant.ID, bundle io.Reader) (configrepo.Revision, error) {
	raw, err := io.ReadAll(bundle)
	if err != nil {
		return configrepo.Revision{}, err
	}
	staged, err := r.room.Receive(ctx, r.key, "", bytes.NewReader(raw))
	if err == nil {
		err = r.away(staged.Commit)
	}
	if err != nil {
		return configrepo.Revision{}, err
	}
	_, err = r.room.Staged(r.key, staged.Commit)
	r.mu.Lock()
	r.found = append(r.found, err)
	r.mu.Unlock()
	if err != nil {
		return configrepo.Revision{}, err
	}
	return r.configStore.WorkerPublish(ctx, p, scopeID, parent, bytes.NewReader(raw))
}

// A commit that was sent before has waited longer than seven that came since. One
// more comes between its own upload and its publication, and the store forgets it.
// The Worker hears NotFound of the gateway, sends the changes at the next look as
// another commit, and that is published. When there is no such scope instead, it is
// told so once more, and sends nothing for the hour of a refusal.
func TestRunSendsAnewWhatLostItsPlace(t *testing.T) {
	if _, err := exec.LookPath("gitleaks"); err != nil {
		t.Skip("gitleaks is not installed")
	}
	for name, gone := range map[string]bool{"one more upload comes": false, "the scope is gone": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			room, err := configrepo.Open(context.Background(), t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			store := &roomStore{configStore: newConfigStore(t), room: room, key: configrepo.RepoKey{TenantID: tenant.ID{1}, ScopeID: tenant.ID{2}}}
			comes := func(n int) {
				commit, _ := store.author.Commit("", map[string]string{"theirs.md": fmt.Sprintf("%d\n", n)})
				bundle := append([]byte("# v2 git bundle\n"+commit+" refs/heads/main\n\n"), store.author.Pack(commit)...)
				if _, err := room.Receive(context.Background(), store.key, "", bytes.NewReader(bundle)); err != nil {
					t.Errorf("another upload: %v", err)
				}
			}
			var sent []string // under store.mu
			over := false
			store.away = func(commit string) error {
				store.mu.Lock()
				defer store.mu.Unlock()
				sent = append(sent, commit)
				switch {
				case !over:
					return errors.New("the database is away")
				case gone:
					return tenant.ErrNotFound
				case len(store.found) == 0:
					comes(8)
				}
				return nil
			}
			commits := func() []string {
				store.mu.Lock()
				defer store.mu.Unlock()
				return slices.Clone(sent)
			}
			p := startConfigPlaneWithLease(t, store, 2*time.Minute)
			dir := filepath.Join(t.TempDir(), "sync")
			r := start(t, p.enroll(), followWithoutHeartbeats(dir, 400*time.Millisecond))
			// Each try runs gitleaks: long on a busy machine. How long is not asked here.
			const long = 90 * time.Second
			waitLong(t, r, long, "its first looks", func() bool {
				lists, _, _ := store.counts()
				return lists > 1
			})
			if err := os.WriteFile(filepath.Join(dir, "personal", "notes.md"), []byte("mine\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			waitLong(t, r, long, "a publication that fails", func() bool { return len(commits()) > 0 })
			time.Sleep(1100 * time.Millisecond) // what comes now is younger, and another commit has another date
			for n := range 7 {
				comes(n + 1)
			}
			store.mu.Lock()
			over = true
			before := len(sent)
			store.mu.Unlock()

			if gone {
				waitLong(t, r, long, "the refusal", func() bool { return strings.Contains(r.logs.String(), "changes were refused") })
				time.Sleep(5 * time.Second) // two looks: the quiet time is longer than the interval here
				if got := commits(); len(got) != before+2 || got[before] != got[0] || got[before+1] == got[0] {
					t.Errorf("sent %v; %d of them in the fault", got, before)
				}
				r.stop()
				return
			}
			waitLong(t, r, long, "its publication", func() bool {
				store.mu.Lock()
				defer store.mu.Unlock()
				return len(store.publications) == 1
			})
			got := commits()
			store.mu.Lock()
			defer store.mu.Unlock()
			if len(got) != before+2 || got[before] != got[0] || got[before+1] == got[0] || store.publications[0] != got[before+1] {
				t.Errorf("sent %v; %d of them in the fault; published %v", got, before, store.publications)
			}
			if len(store.found) != 2 || !errors.Is(store.found[0], configrepo.ErrUnknownCommit) || store.found[1] != nil {
				t.Errorf("the store said %v", store.found)
			}
			if logs := r.logs.String(); strings.Contains(logs, "changes were refused") || strings.Contains(logs, `"errorClass":"internal"`) ||
				!strings.Contains(logs, "no longer holds the commit that was sent before") {
				t.Errorf("it was taken for a refusal, or for a fault of the PC:\n%s", logs)
			}
		})
	}
}

// While what a Worker sent was not answered, it is enrolled at another Control Plane.
// One that holds the same scopes (here both stand on one store; it can be a copy) is
// offered the changes at once, not after the wait that the first one's failures made,
// and as the commit that the first one was sent: it is a commit on the head it has.
// One that holds other scopes is offered nothing of what the first one was sent.
func TestRunStartsAnewAtAnotherControlPlane(t *testing.T) {
	t.Run("it failed", func(t *testing.T) { startsAnew(t, false, false) })
	t.Run("it was cut off", func(t *testing.T) { startsAnew(t, true, false) })
	t.Run("it failed, and the other has other scopes", func(t *testing.T) { startsAnew(t, false, true) })
}

func startsAnew(t *testing.T, cut, otherScopes bool) {
	t.Parallel()
	const interval = 24 * time.Second // the wait after a failure is 19 seconds
	store := newConfigStore(t)
	there := store
	if otherScopes {
		there = newConfigStore(t)
		there.scopes = []configrepo.Scope{{ID: tenant.ID{0xa1, 15: 7}, Kind: configrepo.KindUser}}
		there.publish(configrepo.KindUser, map[string]string{"notes.md": "v0\n"})
	}
	p, other := startConfigPlaneWithLease(t, store, 2*time.Minute), startConfigPlaneWithLease(t, there, 2*time.Minute)
	base := store.publish(configrepo.KindUser, map[string]string{"notes.md": "v1\n"})
	dir, state := filepath.Join(t.TempDir(), "sync"), p.enroll()
	r := start(t, state, followWithoutHeartbeats(dir, interval))
	waitForLogged(t, r, "the first revision reported", func() bool {
		return store.said(func(st configrepo.WorkerState) bool {
			return st.AppliedRevisionID == base.ID && st.Status == configrepo.StateApplied
		})
	})
	receivedBy := func(store *configStore) []string {
		store.mu.Lock()
		defer store.mu.Unlock()
		return slices.Clone(store.received)
	}
	var moved time.Time
	moves := func() {
		first := time.Now()
		if _, err := Enroll(ctx, EnrollOptions{StateDir: state, Server: other.addr, ServerPin: other.pin, Code: testCode, KeyStorage: StorageFile, Replace: true}); err != nil {
			t.Error(err)
		}
		time.Sleep(time.Until(first.Add(1100 * time.Millisecond))) // a commit made now has another date
		moved = time.Now()
	}
	store.mu.Lock()
	store.refuse = errors.New("the store cannot be read")
	if once := new(sync.Once); cut {
		store.during = func(is string) error {
			if is == "received" {
				once.Do(func() { moves(); p.stop() })
			}
			return nil
		}
	}
	store.mu.Unlock()
	if err := os.WriteFile(filepath.Join(dir, "personal", "notes.md"), []byte("v2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	waitLong(t, r, 2*untilSent, "a publication that fails", func() bool { return len(receivedBy(store)) > 0 })
	first := receivedBy(store)[0]
	n := 1
	if !cut {
		moves()
		n = len(receivedBy(store))
		p.stop()
	}
	if otherScopes {
		// The two hold other contents of notes.md: which one is meant the user says.
		waitLong(t, r, 2*untilSent, "the other's revision", func() bool {
			return there.said(func(st configrepo.WorkerState) bool { return st.ConflictCount == 1 })
		})
		if sent := receivedBy(there); slices.Contains(sent, first) || len(receivedBy(store)) != n {
			t.Errorf("sent there %v, first %s", sent, first)
		}
		if !holds(dir, "personal/notes.md", "v2\n")() {
			t.Error("the PC's own file is not as it was")
		}
		r.stop()
		return
	}
	waitLong(t, r, untilSent, "another try", func() bool { return len(receivedBy(store)) > n })
	after := time.Since(moved)
	if t.Logf("another try %s after the move", after); after > interval/2 {
		t.Errorf("another try came %s after the move", after)
	}
	if sent := slices.Compact(receivedBy(store)); len(sent) != 1 {
		t.Errorf("sent %v", sent)
	}
	r.stop()
}

// Without --sync-dir nothing is asked; with it but without a store, git,
// or a usable directory the Worker says so and stays connected.
func TestRunWithoutConfiguration(t *testing.T) {
	t.Run("no directory given", func(t *testing.T) {
		store := newConfigStore(t)
		p := startConfigPlane(t, store)
		store.publish(configrepo.KindUser, map[string]string{"notes.md": "v1\n"})
		r := start(t, p.enroll(), nil)
		waitFor(t, "three heartbeats", func() bool { _, _, beats, _ := p.reg.counts(); return beats >= 3 })
		if lists, _, _ := store.counts(); lists != 0 {
			t.Fatal("a Worker that follows nothing asked for configuration")
		}
		r.stop()
		if strings.Contains(r.logs.String(), "configuration") {
			t.Fatalf("a Worker that was given no directory spoke of configuration:\n%s", r.logs)
		}
	})
	t.Run("a Control Plane with no store", func(t *testing.T) {
		p := startPlane(t)
		dir := filepath.Join(t.TempDir(), "sync")
		r := start(t, p.enroll(), followOptions(dir))
		waitFor(t, "the Worker to say so", func() bool { return strings.Contains(r.logs.String(), "has no configuration store") })
		_, _, beats, _ := p.reg.counts()
		waitFor(t, "more heartbeats", func() bool { _, _, now, _ := p.reg.counts(); return now >= beats+2 })
		r.stillRunning()
		r.stop()
	})
	t.Run("a directory that is a link", func(t *testing.T) {
		store := newConfigStore(t)
		p := startConfigPlane(t, store)
		store.publish(configrepo.KindUser, map[string]string{"notes.md": "v1\n"})
		real, link := t.TempDir(), filepath.Join(t.TempDir(), "link")
		if err := os.Symlink(real, link); err != nil {
			t.Skip("no symbolic links here")
		}
		r := start(t, p.enroll(), followOptions(link))
		waitFor(t, "the Worker to say so", func() bool { return strings.Contains(r.logs.String(), "configuration is not followed") })
		_, _, beats, _ := p.reg.counts()
		waitFor(t, "more heartbeats", func() bool { _, _, now, _ := p.reg.counts(); return now >= beats+2 })
		if entries, err := os.ReadDir(real); err != nil || len(entries) != 0 {
			t.Fatalf("something was written behind the link: %v, %v", entries, err)
		}
		r.stop()
	})
	t.Run("no git", func(t *testing.T) {
		store := newConfigStore(t)
		p := startConfigPlane(t, store)
		store.publish(configrepo.KindUser, map[string]string{"notes.md": "v1\n"})
		state := p.enroll()
		dir := filepath.Join(t.TempDir(), "sync")
		t.Setenv("PATH", t.TempDir())
		r := start(t, state, followOptions(dir))
		waitFor(t, "the Worker to say so", func() bool { return strings.Contains(r.logs.String(), "git is not installed") })
		_, _, beats, _ := p.reg.counts()
		waitFor(t, "more heartbeats", func() bool { _, _, now, _ := p.reg.counts(); return now >= beats+2 })
		if lists, _, _ := store.counts(); lists != 0 {
			t.Fatal("a Worker without git asked for configuration")
		}
		r.stillRunning()
		r.stop()
	})
}

// The record of what was applied is readable without the Control Plane.
func TestConfigurationStatus(t *testing.T) {
	store := newConfigStore(t)
	p := startConfigPlane(t, store)
	store.publish(configrepo.KindUser, map[string]string{"a.md": "a\n", "b.md": "b\n"})
	state, dir := p.enroll(), filepath.Join(t.TempDir(), "sync")
	if got, err := configsync.ReadStatus(state); err != nil || len(got) != 0 {
		t.Fatalf("before anything was followed: %v, %v", got, err)
	}
	r := start(t, state, followOptions(dir))
	waitFor(t, "the revision", holds(dir, "personal/b.md", "b\n"))
	waitFor(t, "the record", func() bool {
		got, err := configsync.ReadStatus(state)
		// The shared scope has no revision, so there is no record of it.
		return err == nil && len(got) == 1 && got[0].Name == "personal" && got[0].Seq == 1 && got[0].Files == 2 && got[0].Drift == 0
	})
	r.stop()
	// The log names no file and holds nothing of a file.
	if logs := r.logs.String(); strings.Contains(logs, "a.md") || !strings.Contains(logs, "a revision was applied") {
		t.Errorf("the log:\n%s", logs)
	}
}
