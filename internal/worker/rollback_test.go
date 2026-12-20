package worker

import (
	"context"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// WorkerRevisions lists the history of a scope as the store does: the
// newest first, a page at a time.
func (c *configStore) WorkerRevisions(_ context.Context, p configrepo.WorkerPeer, scopeID, after tenant.ID, limit int) ([]configrepo.Revision, tenant.ID, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.peers[p] = true
	known := false
	for _, sc := range c.scopes {
		known = known || sc.ID == scopeID
	}
	if !known {
		return nil, tenant.ID{}, tenant.ErrNotFound
	}
	all := c.history[scopeID]
	var out []configrepo.Revision
	started := after == (tenant.ID{})
	for i := len(all) - 1; i >= 0; i-- {
		if !started {
			started = all[i].ID == after
			continue
		}
		if len(out) == limit {
			return out, out[len(out)-1].ID, nil
		}
		out = append(out, all[i])
	}
	return out, tenant.ID{}, nil
}

// WorkerRollback makes the next revision of the owner's own scope as the
// store does, as far as a Worker can tell: a commit of the tree of the
// revision asked for, on the head, signed. The rules the commit is checked
// against are the store's and are tested there.
func (c *configStore) WorkerRollback(_ context.Context, p configrepo.WorkerPeer, scopeID, parent tenant.ID, seq int64) (configrepo.Revision, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.peers[p] = true
	c.rollbacks++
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
		if sc.Head == nil || sc.Head.ID != parent {
			return configrepo.Revision{}, configrepo.ErrParentMismatch
		}
		var target *configrepo.Revision
		for j := range c.history[sc.ID] {
			if c.history[sc.ID][j].Seq == seq {
				target = &c.history[sc.ID][j]
			}
		}
		if target == nil {
			return configrepo.Revision{}, configrepo.ErrUnknownRevision
		}
		tree := c.author.Git(nil, "rev-parse", target.GitCommit+"^{tree}")
		if tree == c.author.Git(nil, "rev-parse", sc.Head.GitCommit+"^{tree}") {
			return configrepo.Revision{}, configrepo.ErrNothingToRestore
		}
		commit := c.author.Git(nil, "-c", "user.name=control-plane", "-c", "user.email=control-plane@example.invalid",
			"commit-tree", "-m", "configuration restored", "-p", sc.Head.GitCommit, tree)
		var hash [32]byte
		if raw, err := hex.DecodeString(target.ManifestHash); err != nil || copy(hash[:], raw) != len(hash) {
			c.t.Errorf("the manifest hash of revision %d: %q", seq, target.ManifestHash)
		}
		c.n++
		rev := configrepo.Revision{
			ID: tenant.ID{0xb2, 15: byte(c.n)}, TenantID: testTenant, ScopeID: sc.ID, Seq: sc.Head.Seq + 1, ParentID: sc.Head.ID,
			GitCommit: commit, ManifestHash: target.ManifestHash, PolicyVersion: configspec.PolicyVersion, KeyID: c.author.KeyID, RestoresSeq: seq,
		}
		rev.Signature = c.author.Sign(configspec.Record{
			TenantID: tenant.FormatID(testTenant), ScopeID: tenant.FormatID(sc.ID), Kind: sc.Kind, RevisionID: tenant.FormatID(rev.ID),
			Seq: rev.Seq, ParentID: tenant.FormatID(rev.ParentID), GitCommit: commit, ManifestHash: hash, PolicyVersion: rev.PolicyVersion,
		})
		c.packs[commit] = c.author.Pack(commit)
		c.keep(sc, &rev)
		return rev, nil
	}
	return configrepo.Revision{}, tenant.ErrNotFound
}

func (c *configStore) asked() (rollbacks, publications int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.rollbacks, len(c.publications)
}

// AT-008, ADR-017: a rollback asked for on one PC, with its Worker's
// certificate and over the real gateway, reaches every PC of the owner as
// the next revision: files added since are removed, files removed since
// come back. The PC it was asked on is changed by its Worker, like the
// other, and not by the command.
func TestARollbackReachesEveryPC(t *testing.T) {
	store := newConfigStore(t)
	p := startConfigPlane(t, store)
	store.publish(configrepo.KindUser, map[string]string{"notes.md": "v1\n", "old.md": "only in the first\n"})
	store.publish(configrepo.KindUser, map[string]string{"notes.md": "v2\n", "old.md": "only in the first\n", "added.md": "since the second\n"})
	third := store.publish(configrepo.KindUser, map[string]string{"notes.md": "v3\n", "added.md": "since the second\n"})
	shared := store.publish(configrepo.KindTenant, map[string]string{"team.md": "v1\n"})

	laptop, desktop := filepath.Join(t.TempDir(), "sync"), filepath.Join(t.TempDir(), "sync")
	laptopState, desktopState := p.enroll(), p.enroll()
	// As in TestRunPublishesWhatWasChanged: a certificate may ask forty
	// times in ten seconds, and the commands ask with the laptop's.
	follow := func(dir string) func(*RunOptions) {
		return func(o *RunOptions) { o.SyncDir, o.SyncInterval = dir, 400*time.Millisecond }
	}
	first := start(t, laptopState, follow(laptop))
	second := start(t, desktopState, follow(desktop))
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("the laptop's Worker:\n%s\nthe desktop's Worker:\n%s", first.logs, second.logs)
		}
	})
	applied := func(id tenant.ID, by int) func() bool {
		return func() bool {
			return store.saidBy(func(st configrepo.WorkerState) bool {
				return st.AppliedRevisionID == id && st.Status == configrepo.StateApplied
			}) == by
		}
	}
	waitFor(t, "both Workers to report the third revision", applied(third.ID, 2))
	waitFor(t, "both Workers to report the shared revision", applied(shared.ID, 2))

	// The history, as the laptop is told it.
	history, err := ReadConfigHistory(ctx, laptopState, false, 2)
	if err != nil {
		t.Fatal(err)
	}
	if history.Kind != "user" || len(history.Revisions) != 2 || !history.More ||
		history.Revisions[0].Seq != 3 || history.Revisions[0].ID != tenant.FormatID(third.ID) || history.Revisions[0].RestoresSeq != 0 ||
		history.Revisions[1].Seq != 2 || !history.Revisions[0].CreatedAt.Equal(third.CreatedAt) || history.Revisions[0].CreatedAt.Location() != time.UTC {
		t.Fatalf("the newest two: %+v (the third was made at %s)", history, third.CreatedAt)
	}

	res, err := RollbackConfig(ctx, laptopState, 1)
	if err != nil {
		t.Fatal(err)
	}
	if res.Revision == nil || res.Revision.Seq != 4 || res.Revision.RestoresSeq != 1 || res.HeadMoved || res.NothingToRestore || len(res.Violations) != 0 {
		t.Fatalf("the rollback: %+v", res)
	}
	for name, dir := range map[string]string{"the laptop": laptop, "the desktop": desktop} {
		waitFor(t, name+" to get the first revision's file back", holds(dir, "personal/notes.md", "v1\n"))
		waitFor(t, name+" to get the removed file back", holds(dir, "personal/old.md", "only in the first\n"))
		waitFor(t, name+" to lose the file added since", gone(dir, "personal/added.md"))
		if !holds(dir, "shared/team.md", "v1\n")() {
			t.Fatalf("%s: the shared scope was touched by a rollback of the personal one", name)
		}
	}
	store.mu.Lock()
	head := *store.scopes[0].Head
	store.mu.Unlock()
	if head.Seq != 4 || head.RestoresSeq != 1 || tenant.FormatID(head.ID) != res.Revision.ID {
		t.Fatalf("the head: %+v", head)
	}
	waitFor(t, "both Workers to report the restored revision", applied(head.ID, 2))
	// What a Worker applied is not a change of its PC: nothing is published back.
	time.Sleep(time.Second)
	if rollbacks, publications := store.asked(); rollbacks != 1 || publications != 0 {
		t.Fatalf("%d rollbacks, %d publications", rollbacks, publications)
	}

	history, err = ReadConfigHistory(ctx, desktopState, false, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(history.Revisions) != 4 || history.More || history.Revisions[0].Seq != 4 || history.Revisions[0].RestoresSeq != 1 ||
		history.Revisions[3].Seq != 1 || history.Revisions[3].RestoresSeq != 0 {
		t.Fatalf("the history after: %+v", history)
	}
	// The shared scope has a history of its own, and is read, not rolled back.
	history, err = ReadConfigHistory(ctx, desktopState, true, 20)
	if err != nil || history.Kind != "tenant" || len(history.Revisions) != 1 || history.Revisions[0].ID != tenant.FormatID(shared.ID) {
		t.Fatalf("the shared history: %+v, %v", history, err)
	}

	// The desktop is off, and two files are changed there. A rollback
	// asked for on the laptop changes one of them and removes the other:
	// the desktop keeps its own of both and says so, as with any revision
	// (ADR-016; ADR-017, decision 7).
	second.stop()
	if err := os.WriteFile(filepath.Join(desktop, "personal", "notes.md"), []byte("edited on the desktop\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(desktop, "personal", "old.md"), []byte("kept on the desktop\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err = RollbackConfig(ctx, laptopState, 3)
	if err != nil || res.Revision == nil || res.Revision.Seq != 5 || res.Revision.RestoresSeq != 3 {
		t.Fatalf("the second rollback: %+v, %v", res, err)
	}
	waitFor(t, "the laptop to follow", holds(laptop, "personal/notes.md", "v3\n"))
	waitFor(t, "the laptop to lose the file again", gone(laptop, "personal/old.md"))
	second = start(t, desktopState, follow(desktop))
	waitFor(t, "the desktop to report the two conflicts", func() bool {
		return store.said(func(st configrepo.WorkerState) bool {
			if st.ConflictCount != 2 || len(st.Conflicts) != 2 {
				return false
			}
			paths := []string{st.Conflicts[0].Path, st.Conflicts[1].Path}
			slices.Sort(paths)
			return paths[0] == "notes.md" && paths[1] == "old.md"
		})
	})
	if !holds(desktop, "personal/notes.md", "edited on the desktop\n")() || !holds(laptop, "personal/notes.md", "v3\n")() {
		t.Fatal("a file changed on a PC was replaced by a rollback, or reached the other PC")
	}
	if !holds(desktop, "personal/old.md", "kept on the desktop\n")() || !gone(laptop, "personal/old.md")() {
		t.Fatal("a file changed on a PC was removed by a rollback, or came back on the other PC")
	}
	// What the rollback does to files nobody changed there is done.
	waitFor(t, "the desktop to get the file the rollback brings back", holds(desktop, "personal/added.md", "since the second\n"))
	if _, publications := store.asked(); publications != 0 {
		t.Fatalf("a file in conflict was published: %d publications", publications)
	}
	first.stop()
	second.stop()
}

// What the commands say when a rollback makes nothing.
func TestRollbackAnswers(t *testing.T) {
	store := newConfigStore(t)
	p := startConfigPlane(t, store)
	state := p.enroll()

	// Without a number, nothing is asked: not even whether the PC is enrolled.
	for _, seq := range []int64{0, -1} {
		if _, err := RollbackConfig(ctx, filepath.Join(t.TempDir(), "nowhere"), seq); !errors.Is(err, ErrNoSuchRevision) {
			t.Errorf("revision %d: %v", seq, err)
		}
	}
	if _, err := RollbackConfig(ctx, filepath.Join(t.TempDir(), "nowhere"), 1); !errors.Is(err, ErrNotEnrolled) {
		t.Errorf("a PC that is not enrolled: %v", err)
	}
	if _, err := ReadConfigHistory(ctx, filepath.Join(t.TempDir(), "nowhere"), false, 20); !errors.Is(err, ErrNotEnrolled) {
		t.Errorf("the history on a PC that is not enrolled: %v", err)
	}
	for _, limit := range []int{0, -1, 101} {
		if _, err := ReadConfigHistory(ctx, state, false, limit); err == nil {
			t.Errorf("a history of %d revisions was asked for", limit)
		}
	}

	// A scope without a revision.
	if _, err := RollbackConfig(ctx, state, 1); !errors.Is(err, ErrNoRevisions) {
		t.Fatalf("with no revision: %v", err)
	}
	if h, err := ReadConfigHistory(ctx, state, false, 20); err != nil || len(h.Revisions) != 0 || h.More {
		t.Fatalf("the history of no revision: %+v, %v", h, err)
	}
	// A Control Plane that lists no scope of the kind: there is no history
	// to show, which is not a failure.
	store.mu.Lock()
	both := store.scopes
	store.scopes = both[:1]
	store.mu.Unlock()
	if h, err := ReadConfigHistory(ctx, state, true, 20); err != nil || h.Kind != "tenant" || len(h.Revisions) != 0 || h.More {
		t.Fatalf("the history of a scope that is not listed: %+v, %v", h, err)
	}
	store.mu.Lock()
	store.scopes = both
	store.mu.Unlock()

	store.publish(configrepo.KindUser, map[string]string{"notes.md": "v1\n"})
	store.publish(configrepo.KindUser, map[string]string{"notes.md": "v2\n"})
	store.publish(configrepo.KindUser, map[string]string{"notes.md": "v1\n"})
	// What the head's number answers is not asked of the store.
	if _, err := RollbackConfig(ctx, state, 4); !errors.Is(err, ErrNoSuchRevision) {
		t.Fatalf("a number past the head: %v", err)
	}
	if res, err := RollbackConfig(ctx, state, 3); err != nil || !res.NothingToRestore || res.Revision != nil {
		t.Fatalf("the head itself: %+v, %v", res, err)
	}
	if rollbacks, _ := store.asked(); rollbacks != 0 {
		t.Fatalf("the store was asked %d times for what the head's number answers", rollbacks)
	}
	// An older revision with the files of the head: the store says so.
	if res, err := RollbackConfig(ctx, state, 1); err != nil || !res.NothingToRestore || res.Revision != nil {
		t.Fatalf("a revision with the files of the head: %+v, %v", res, err)
	}
	if rollbacks, _ := store.asked(); rollbacks != 1 {
		t.Fatalf("the store was asked %d times", rollbacks)
	}

	// What the store refuses.
	refuse := func(err error) { store.mu.Lock(); store.refuse = err; store.mu.Unlock() }
	refuse(configrepo.ErrParentMismatch)
	if res, err := RollbackConfig(ctx, state, 2); err != nil || !res.HeadMoved || res.Revision != nil {
		t.Fatalf("a head that moved: %+v, %v", res, err)
	}
	refuse(&configrepo.RejectedError{Violations: []configrepo.Violation{{Rule: "secret.generic", Path: "notes.md", Line: 3}, {Rule: "tree.too_many_files"}}})
	res, err := RollbackConfig(ctx, state, 2)
	if err != nil || res.Revision != nil || len(res.Violations) != 2 || res.Violations[0].Rule != "secret.generic" || res.Violations[0].Path != "notes.md" ||
		res.Violations[1].Rule != "tree.too_many_files" {
		t.Fatalf("a revision the rules refuse: %+v, %v", res, err)
	}
	refuse(configrepo.ErrUnknownRevision)
	if _, err := RollbackConfig(ctx, state, 2); !errors.Is(err, ErrNoSuchRevision) {
		t.Fatalf("a revision the store does not have: %v", err)
	}
	refuse(authz.ErrForbidden)
	if res, err := RollbackConfig(ctx, state, 2); err == nil || res.Revision != nil || errors.Is(err, ErrRefused) {
		t.Fatalf("a rollback that is not allowed: %+v, %v", res, err)
	}
	refuse(nil)
	store.mu.Lock()
	revisions := len(store.history[store.scopes[0].ID])
	store.mu.Unlock()
	if revisions != 3 {
		t.Fatalf("%d revisions after rollbacks that made nothing", revisions)
	}

	// A certificate the Control Plane no longer accepts.
	p.reg.set(func(f *fakeRegistry) { f.verifyErr = rejected("it is revoked") })
	if _, err := RollbackConfig(ctx, state, 2); !errors.Is(err, ErrRefused) {
		t.Fatalf("with a revoked certificate: %v", err)
	}
	if _, err := ReadConfigHistory(ctx, state, false, 20); !errors.Is(err, ErrRefused) {
		t.Fatalf("the history with a revoked certificate: %v", err)
	}
	if rollbacks, _ := store.asked(); rollbacks != 5 {
		t.Fatalf("the store was asked %d times; a refused certificate reached it", rollbacks)
	}

	// A Control Plane that keeps no configuration.
	bare := startPlane(t)
	bareState := bare.enroll()
	if _, err := RollbackConfig(ctx, bareState, 1); !errors.Is(err, ErrNoConfiguration) {
		t.Fatalf("without a store: %v", err)
	}
	if _, err := ReadConfigHistory(ctx, bareState, true, 20); !errors.Is(err, ErrNoConfiguration) {
		t.Fatalf("the history without a store: %v", err)
	}
}
