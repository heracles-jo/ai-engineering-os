// Package authz decides what a role may do inside a tenant.
//
// Row security (ADR-006) answers "is this user a member of this tenant".
// This package answers the next question, "may a member with this role do
// this". The decision is a fixed table in Go behind the Policy interface;
// ADR-012 records why it is not a policy engine yet and when it becomes one.
//
// The default is deny: an unknown role or an unknown action is refused.
package authz

import "errors"

// ErrForbidden means the caller's role does not allow the action.
var ErrForbidden = errors.New("authz: the role does not allow this action")

// Roles of a membership, as stored in memberships.role.
const (
	Owner  = "owner"
	Admin  = "admin"
	Member = "member"
)

// Action is something a member does in a tenant.
type Action string

const (
	// ProjectRead lists and reads projects.
	ProjectRead Action = "project.read"
	// ProjectCreate creates a project.
	ProjectCreate Action = "project.create"
	// ProjectUpdate changes a project.
	ProjectUpdate Action = "project.update"
	// MemberManage changes the role of, or removes, a member who is not an
	// owner and is not becoming one.
	MemberManage Action = "member.manage"
	// OwnerManage grants or takes away the owner role, or removes an owner.
	OwnerManage Action = "owner.manage"
	// WorkerEnroll enrolls a Worker of one's own, and lists and revokes
	// one's own Workers.
	WorkerEnroll Action = "worker.enroll"
	// WorkerManage lists and revokes any Worker of the tenant.
	WorkerManage Action = "worker.manage"
	// ConfigRead lists the configuration scopes one can reach and their
	// revisions. Which scopes those are is row security's answer, not this
	// table's: the tenant's shared scope and one's own.
	ConfigRead Action = "config.read"
	// ConfigPublishOwn uploads and publishes revisions of one's own scope.
	ConfigPublishOwn Action = "config.publish.own"
	// ConfigPublishShared uploads and publishes revisions of the tenant's
	// shared scope.
	ConfigPublishShared Action = "config.publish.shared"
)

// Policy decides whether a role may perform an action.
type Policy interface {
	Allow(role string, action Action) bool
}

// RolePolicy is the fixed role table.
type RolePolicy struct{}

var grants = map[Action][]string{
	ProjectRead:   {Owner, Admin, Member},
	ProjectCreate: {Owner, Admin},
	ProjectUpdate: {Owner, Admin},
	MemberManage:  {Owner, Admin},
	OwnerManage:   {Owner},
	WorkerEnroll:  {Owner, Admin, Member},
	WorkerManage:  {Owner, Admin},

	ConfigRead:          {Owner, Admin, Member},
	ConfigPublishOwn:    {Owner, Admin, Member},
	ConfigPublishShared: {Owner, Admin},
}

// Allow reports whether role may perform action.
func (RolePolicy) Allow(role string, action Action) bool {
	for _, allowed := range grants[action] {
		if role == allowed {
			return true
		}
	}
	return false
}

// Check returns ErrForbidden unless p allows the action. A nil policy
// allows nothing.
func Check(p Policy, role string, action Action) error {
	if p == nil || !p.Allow(role, action) {
		return ErrForbidden
	}
	return nil
}

// ValidRole reports whether role is a role a membership can have.
func ValidRole(role string) bool {
	return role == Owner || role == Admin || role == Member
}
