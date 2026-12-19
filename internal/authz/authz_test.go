package authz

import (
	"errors"
	"testing"
)

// The whole table, spelled out: a change to a grant must change this test.
func TestRolePolicy(t *testing.T) {
	want := map[Action]map[string]bool{
		ProjectRead:   {Owner: true, Admin: true, Member: true},
		ProjectCreate: {Owner: true, Admin: true, Member: false},
		ProjectUpdate: {Owner: true, Admin: true, Member: false},
		MemberManage:  {Owner: true, Admin: true, Member: false},
		OwnerManage:   {Owner: true, Admin: false, Member: false},
		WorkerEnroll:  {Owner: true, Admin: true, Member: true},
		WorkerManage:  {Owner: true, Admin: true, Member: false},

		ConfigRead:          {Owner: true, Admin: true, Member: true},
		ConfigPublishOwn:    {Owner: true, Admin: true, Member: true},
		ConfigPublishShared: {Owner: true, Admin: true, Member: false},
	}
	if len(want) != len(grants) {
		t.Fatalf("the test covers %d actions, the policy has %d", len(want), len(grants))
	}
	policy := RolePolicy{}
	for action, roles := range want {
		for role, allowed := range roles {
			if got := policy.Allow(role, action); got != allowed {
				t.Errorf("Allow(%q, %q) = %v, want %v", role, action, got, allowed)
			}
		}
	}
}

func TestDefaultIsDeny(t *testing.T) {
	policy := RolePolicy{}
	for _, role := range []string{"", "OWNER", "Owner", "root", "owner ", "admin,owner", "*"} {
		for action := range grants {
			if policy.Allow(role, action) {
				t.Errorf("unknown role %q is allowed %q", role, action)
			}
		}
	}
	for _, action := range []Action{"", "project.delete", "tenant.close", "*", "project.read "} {
		for _, role := range []string{Owner, Admin, Member} {
			if policy.Allow(role, action) {
				t.Errorf("role %q is allowed the unknown action %q", role, action)
			}
		}
	}
}

func TestCheck(t *testing.T) {
	if err := Check(RolePolicy{}, Owner, ProjectCreate); err != nil {
		t.Fatalf("owner creating a project: %v", err)
	}
	if err := Check(RolePolicy{}, Member, ProjectCreate); !errors.Is(err, ErrForbidden) {
		t.Fatalf("member creating a project: err = %v, want ErrForbidden", err)
	}
	if err := Check(nil, Owner, ProjectRead); !errors.Is(err, ErrForbidden) {
		t.Fatalf("no policy: err = %v, want ErrForbidden", err)
	}
}

func TestValidRole(t *testing.T) {
	for role, want := range map[string]bool{Owner: true, Admin: true, Member: true, "": false, "guest": false, "OWNER": false} {
		if got := ValidRole(role); got != want {
			t.Errorf("ValidRole(%q) = %v, want %v", role, got, want)
		}
	}
}
