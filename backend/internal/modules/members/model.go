// Package members manages who belongs to an organization, with which role, and invitations.
package members

import (
	"time"

	"github.com/google/uuid"
)

type Member struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	UserID         uuid.UUID
	RoleID         uuid.UUID
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (Member) TableName() string { return "organization_members" }

type Invitation struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	Email          string
	RoleID         uuid.UUID
	TokenHash      []byte
	InvitedBy      *uuid.UUID
	CreatedAt      time.Time
	ExpiresAt      time.Time
	AcceptedAt     *time.Time
	RevokedAt      *time.Time
}

func (Invitation) TableName() string { return "organization_invitations" }
