//go:build integration

package configrepo

import (
	"bytes"
	"errors"
	"slices"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
)

// The repository lost an object that the next revision holds too. It is not
// published: there is no revision, the head is where it was, and nobody is said
// to have sent something bad. What waits goes on waiting, and the same request
// is answered anew when the object is back.
func TestWhatTheRepositoryLostIsNotPublished(t *testing.T) {
	for _, how := range []string{"by the console", "by a Worker", "a rollback"} {
		t.Run(how, func(t *testing.T) {
			f := setup(t)
			alice := f.user("alice")
			own, _ := f.scopes(alice)
			c, key := newClient(t), RepoKey{TenantID: alice.TenantID, ScopeID: own.ID}
			files := map[string]string{"sub/a.md": "kept\n", "b.md": "first\n"}
			c.revision(files)
			first := f.publish(alice, own.ID, c, nil)
			files["b.md"] = "second\n"
			c.revision(files)
			head := f.publish(alice, own.ID, c, &first)
			lost := c.git("rev-parse", first.GitCommit+":sub/a.md")
			back := func() {}
			lose := func() { back = f.store.loses(t, key, lost) }

			waits, do := "", func() (Revision, bool, error) { panic("no request") }
			switch how {
			case "a rollback":
				in := RollbackInput{ScopeID: own.ID, ExpectedParent: head.ID, TargetID: first.ID}
				m := rollbackMutation(in)
				do = func() (Revision, bool, error) { return f.svc.Rollback(ctx, alice, m, in) }
			default:
				files["b.md"] = "third\n"
				c.revision(files)
				bundle := c.bundle(head.GitCommit)
				staged, err := f.upload(alice, own.ID, c, &head)
				if err != nil {
					t.Fatal(err)
				}
				waits = staged.Commit
				in := PublishInput{ScopeID: own.ID, ExpectedParent: head.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit}
				m, peer := mutation(in), f.worker(alice, "pc")
				do = func() (Revision, bool, error) { return f.svc.Publish(ctx, alice, m, in) }
				if how == "by a Worker" {
					do = func() (Revision, bool, error) {
						rev, err := f.svc.WorkerPublish(ctx, peer, own.ID, head.ID, bytes.NewReader(bundle))
						return rev, false, err
					}
				}
			}
			had := f.revisions(alice, own.ID)
			refused := f.audits(alice, "config.rejected")
			published := append(f.audits(alice, "config.published"), f.audits(alice, "config.rolled_back")...)
			if how == "a rollback" {
				f.atItsPublication(lose) // its commit is made, and is not in the repository yet
			} else {
				lose()
			}
			for n := range 2 {
				_, replayed, err := do()
				if err == nil || replayed || violationsOf(err) != nil || errors.Is(err, ErrUnknownCommit) {
					t.Errorf("answered %v, %v", replayed, err)
				}
				// The second rollback does not come as far as the publication:
				// it cannot make its commit.
				if class := telemetry.Class(err); class != telemetry.CodeStoreUnreadable && (how != "a rollback" || n == 0) {
					t.Errorf("answered %q: %v", class, err)
				}
				if is := f.revisions(alice, own.ID); len(is) != len(had) || is[0].ID != had[0].ID {
					t.Errorf("there are %d revisions, and there were %d", len(is), len(had))
				}
				if scope, _ := f.scopes(alice); scope.Head == nil || scope.Head.ID != head.ID {
					t.Errorf("the head is %+v", scope.Head)
				}
				if at, err := f.store.Head(ctx, key); err != nil || at != head.GitCommit {
					t.Errorf("the branch is at %s, %v", at, err)
				}
				if is := f.audits(alice, "config.rejected"); !slices.Equal(is, refused) {
					t.Errorf("audited as refused: %q", is)
				}
				if is := append(f.audits(alice, "config.published"), f.audits(alice, "config.rolled_back")...); !slices.Equal(is, published) {
					t.Errorf("audited as published: %q", is)
				}
				if waits != "" {
					if _, err := f.store.Staged(key, waits); err != nil {
						t.Errorf("it does not wait any more: %v", err)
					}
				}
			}
			back()
			rev, replayed, err := do()
			if err != nil || replayed || rev.ParentID != head.ID || waits != "" && rev.GitCommit != waits {
				t.Fatalf("the object is back: %+v, %v, %v", rev, replayed, err)
			}
			if how != "by a Worker" {
				if again, replayed, err := do(); err != nil || !replayed || again.ID != rev.ID {
					t.Errorf("the same request again: %+v, %v, %v", again, replayed, err)
				}
			}
			if _, err := f.store.Pack(ctx, key, rev.GitCommit); err != nil {
				t.Errorf("a Worker does not get it: %v", err)
			}
		})
	}
}
