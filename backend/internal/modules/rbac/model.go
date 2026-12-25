// Package rbac defines roles and permissions and enforces them on organization routes.
package rbac

import (
	"slices"

	"github.com/google/uuid"
)

type RoleKey string

// Role keys, seeded by migration 000002.
const (
	OrganizationAdmin RoleKey = "organization_admin"
	EventManager      RoleKey = "event_manager"
	EventStaff        RoleKey = "event_staff"
)

type Permission string

const (
	OrganizationView   Permission = "organization.view"
	OrganizationUpdate Permission = "organization.update"
	MembersView        Permission = "members.view"
	MembersManage      Permission = "members.manage"
)

type Role struct {
	ID       uuid.UUID
	Key      RoleKey
	Position int
}

// Access is what one user may do in one organization.
type Access struct {
	OrganizationID uuid.UUID
	UserID         uuid.UUID
	MemberID       uuid.UUID
	Role           RoleKey
	Suspended      bool
	Permissions    []Permission
}

func (a Access) Can(p Permission) bool { return slices.Contains(a.Permissions, p) }
