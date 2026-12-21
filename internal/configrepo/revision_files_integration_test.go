//go:build integration

package configrepo

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

func TestRevisionFiles(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	org := f.org(alice, "team")
	bob := f.join(org, f.user("bob"), "member")
	own, shared := f.scopes(org)
	_, second, third := f.three(org, own.ID, newClient(t))
	for _, tc := range []struct {
		rev   Revision
		count int
	}{{second, 3}, {third, 2}} {
		files, err := f.svc.RevisionFiles(ctx, org, own.ID, tc.rev.ID)
		if err != nil || len(files) != tc.count {
			t.Fatalf("revision %d: %v, %d files", tc.rev.Seq, err, len(files))
		}
	}
	for _, tc := range []struct {
		caller tenant.Scope
		id     tenant.ID
	}{{bob, own.ID}, {alice, own.ID}, {org, shared.ID}} {
		if files, err := f.svc.RevisionFiles(ctx, tc.caller, tc.id, second.ID); !errors.Is(err, tenant.ErrNotFound) || files != nil {
			t.Fatalf("wrong scope: %v", err)
		}
	}
	c := newClient(t)
	c.revision(basic)
	rev := f.publish(org, shared.ID, c, nil)
	if _, err := f.svc.RevisionFiles(ctx, bob, shared.ID, rev.ID); err != nil {
		t.Fatal(err)
	}
}

// alterRevision changes one row of config_revisions as the owner of the
// table: the application cannot (TestRevisionsAreImmutableInTheDatabase).
func (f *fixture) alterRevision(sql string, args ...any) {
	f.t.Helper()
	f.asOwner([]string{"config_revisions"}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, sql, args...)
		if err == nil && tag.RowsAffected() != 1 {
			err = fmt.Errorf("%d rows changed", tag.RowsAffected())
		}
		return err
	})
}

// unverified asks for the files of a revision that must be refused by
// that check, and for nothing of it to be given.
func (f *fixture) unverified(name string, svc *Service, caller tenant.Scope, rev Revision, check string) {
	f.t.Helper()
	files, err := svc.RevisionFiles(ctx, caller, rev.ScopeID, rev.ID)
	if !errors.Is(err, ErrRevisionUnverified) || !strings.HasSuffix(err.Error(), ": "+check) || files != nil {
		f.t.Fatalf("%s: err = %v with %d files, want a refusal by the %s check", name, err, len(files), check)
	}
}

// The list is of a revision this control plane signed. A row whose
// signature does not verify is not read from the repository at all.
func TestRevisionFilesNeedTheSignature(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	_, second, third := f.three(alice, own.ID, newClient(t))

	// A control plane that never had the key the revision was signed with.
	keys, err := InitKeys(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	stranger, err := NewService(f.db.App, authz.RolePolicy{}, f.store, keys, nil)
	if err != nil {
		t.Fatal(err)
	}
	f.unverified("a key this control plane does not have", stranger, alice, second, "signature")

	// The row as it is but for one bit of its signature. Its commit and
	// its manifest hash are still those of the repository: nothing but
	// the signature says that the row is not the one that was made.
	forged := append([]byte(nil), second.Signature...)
	forged[0] ^= 1
	f.alterRevision(`UPDATE config_revisions SET signature = $1 WHERE id = $2`, forged, second.ID)
	f.unverified("another signature", f.svc, alice, second, "signature")

	// The revision next to it is read as before.
	if files, err := f.svc.RevisionFiles(ctx, alice, own.ID, third.ID); err != nil || len(files) != 2 {
		t.Fatalf("an untouched revision: %v, %d files", err, len(files))
	}
	// Each refusal is on record: the scope, the number and the check.
	want := fmt.Sprintf("config_scope:%s seq:2 check:signature", tenant.FormatID(own.ID))
	if got := f.audits(alice, "config.unverified"); len(got) != 2 || got[0] != want || got[1] != want {
		t.Fatalf("audit records: %q, want two of %q", got, want)
	}
}

// The list is read from the manifest the signature covers. A row that
// verifies, for a commit that holds another manifest, gives nothing.
func TestRevisionFilesNeedTheSignedManifest(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	_, second, third := f.three(alice, own.ID, newClient(t))

	// resign puts a changed row in the place of rev, signed by the real
	// key: what only somebody with the key and the table could do.
	resign := func(rev Revision) {
		t.Helper()
		record, err := rev.Record(KindUser)
		if err != nil {
			t.Fatal(err)
		}
		f.alterRevision(`UPDATE config_revisions SET manifest_hash = $1, policy_version = $2, signature = $3 WHERE id = $4`,
			record.ManifestHash[:], rev.PolicyVersion, f.signer.Sign(record), rev.ID)
		for _, stored := range f.revisions(alice, own.ID) {
			if stored.ID == rev.ID && (stored.ManifestHash != rev.ManifestHash || stored.PolicyVersion != rev.PolicyVersion || !f.svc.Verify(KindUser, stored)) {
				t.Fatalf("the changed row of revision %d does not verify: the test would stop at the signature", rev.Seq)
			}
		}
	}

	// The third revision's commit, said to hold the manifest of the second.
	other := third
	other.ManifestHash = second.ManifestHash
	resign(other)
	f.unverified("the manifest of another revision", f.svc, alice, third, "manifest_hash")

	// The second revision's own manifest, said to be written under rules
	// that it does not name.
	rules := second
	rules.PolicyVersion = second.PolicyVersion + "0"
	resign(rules)
	f.unverified("a manifest of other rules", f.svc, alice, second, "manifest_format")

	scope := tenant.FormatID(own.ID)
	want := []string{"config_scope:" + scope + " seq:3 check:manifest_hash", "config_scope:" + scope + " seq:2 check:manifest_format"}
	if got := f.audits(alice, "config.unverified"); len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("audit records: %q, want %q", got, want)
	}
}

// A member's own scope is the member's alone: the owner and an admin of
// the tenant do not read its files, and nobody of another tenant does.
func TestRevisionFilesOfAMembersOwnScope(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	org := f.org(alice, "team")
	bob := f.join(org, f.user("bob"), authz.Member)
	carol := f.join(org, f.user("carol"), authz.Admin)
	dave := f.join(org, f.user("dave"), authz.Member)
	own, _ := f.scopes(bob)
	c := newClient(t)
	c.revision(basic)
	rev := f.publish(bob, own.ID, c, nil)
	if files, err := f.svc.RevisionFiles(ctx, bob, own.ID, rev.ID); err != nil || len(files) != len(basic) {
		t.Fatalf("the member: %v, %d files", err, len(files))
	}
	elsewhere := f.org(f.user("erin"), "elsewhere")
	for name, caller := range map[string]tenant.Scope{
		"the owner of the tenant": org, "an admin": carol, "another member": dave, "the owner of another tenant": elsewhere,
	} {
		if files, err := f.svc.RevisionFiles(ctx, caller, own.ID, rev.ID); !errors.Is(err, tenant.ErrNotFound) || files != nil {
			t.Errorf("%s: err = %v with %d files, want not found", name, err, len(files))
		}
	}
	// Nobody who was refused is in the audit log for it: nothing was refused by a check.
	if got := f.audits(org, "config.unverified"); len(got) != 0 {
		t.Fatalf("audit records: %q", got)
	}
}
