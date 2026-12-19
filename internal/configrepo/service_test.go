package configrepo

import (
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// Row security already hides another member's scope. The rule here does not
// lean on that: asked about a scope that is someone else's, it says no.
func TestCanPublish(t *testing.T) {
	me, other := tenant.ID{1}, tenant.ID{2}
	withRoles := &Service{policy: authz.RolePolicy{}}
	for name, tt := range map[string]struct {
		svc   *Service
		role  string
		scope Scope
		want  bool
	}{
		"a member, their own scope":        {withRoles, authz.Member, Scope{Kind: KindUser, OwnerUserID: me}, true},
		"a member, another's scope":        {withRoles, authz.Member, Scope{Kind: KindUser, OwnerUserID: other}, false},
		"an owner, another's scope":        {withRoles, authz.Owner, Scope{Kind: KindUser, OwnerUserID: other}, false},
		"an admin, another's scope":        {withRoles, authz.Admin, Scope{Kind: KindUser, OwnerUserID: other}, false},
		"a scope of nobody":                {withRoles, authz.Owner, Scope{Kind: KindUser}, false},
		"a member, the shared scope":       {withRoles, authz.Member, Scope{Kind: KindTenant}, false},
		"an admin, the shared scope":       {withRoles, authz.Admin, Scope{Kind: KindTenant}, true},
		"an owner, the shared scope":       {withRoles, authz.Owner, Scope{Kind: KindTenant}, true},
		"a role that is not one":           {withRoles, "guest", Scope{Kind: KindUser, OwnerUserID: me}, false},
		"no role":                          {withRoles, "", Scope{Kind: KindTenant}, false},
		"a kind that is not one":           {withRoles, authz.Owner, Scope{Kind: "project", OwnerUserID: me}, false},
		"no policy, their own scope":       {&Service{}, authz.Owner, Scope{Kind: KindUser, OwnerUserID: me}, false},
		"no policy, the shared scope":      {&Service{}, authz.Owner, Scope{Kind: KindTenant}, false},
		"a shared scope with an owner set": {withRoles, authz.Member, Scope{Kind: KindTenant, OwnerUserID: me}, false},
	} {
		if got := tt.svc.canPublish(tt.role, tt.scope, me); got != tt.want {
			t.Errorf("%s: canPublish = %v, want %v", name, got, tt.want)
		}
	}
}
