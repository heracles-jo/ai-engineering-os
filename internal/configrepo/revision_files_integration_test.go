//go:build integration

package configrepo

import (
	"errors"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"testing"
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
