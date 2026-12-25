package members

import (
	"time"

	"github.com/google/uuid"

	"instantevent/internal/modules/rbac"
)

type MemberResponse struct {
	ID       uuid.UUID    `json:"id"`
	UserID   uuid.UUID    `json:"user_id"`
	FullName string       `json:"full_name"`
	Email    string       `json:"email"`
	Role     rbac.RoleKey `json:"role"`
	JoinedAt time.Time    `json:"joined_at"`
}

type ChangeRoleRequest struct {
	Role rbac.RoleKey `json:"role" validate:"required,oneof=organization_admin event_manager event_staff"`
}

type InviteRequest struct {
	Email string       `json:"email" validate:"required,email,max=254"`
	Role  rbac.RoleKey `json:"role" validate:"required,oneof=organization_admin event_manager event_staff"`
}

type InvitationResponse struct {
	ID        uuid.UUID    `json:"id"`
	Email     string       `json:"email"`
	Role      rbac.RoleKey `json:"role"`
	CreatedAt time.Time    `json:"created_at"`
	ExpiresAt time.Time    `json:"expires_at"`
	Expired   bool         `json:"expired"`
}

type InvitationTokenRequest struct {
	Token string `json:"token" validate:"required,max=100"`
}

// InvitationPreview is shown to whoever holds the token, before signing in.
type InvitationPreview struct {
	OrganizationName string       `json:"organization_name"`
	Email            string       `json:"email"`
	Role             rbac.RoleKey `json:"role"`
	ExpiresAt        time.Time    `json:"expires_at"`
}

type AcceptResponse struct {
	OrganizationID uuid.UUID `json:"organization_id"`
}
