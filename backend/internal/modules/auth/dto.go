package auth

import (
	"github.com/google/uuid"

	"instantevent/internal/modules/rbac"
	"instantevent/internal/modules/users"
)

type RegisterRequest struct {
	FullName string `json:"full_name" validate:"required,notblank,max=120"`
	Email    string `json:"email" validate:"required,email,max=254"`
	Password string `json:"password" validate:"required,min=10,max=128"`
	Locale   string `json:"locale" validate:"required,oneof=en fr ar"`
	// InvitationToken skips email verification, because the token was received at this address.
	InvitationToken string `json:"invitation_token" validate:"omitempty,max=100"`
}

type RegisterResponse struct {
	// Status is "verification_required" or "active".
	Status string `json:"status"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email,max=254"`
	Password string `json:"password" validate:"required,max=128"`
}

type EmailRequest struct {
	Email string `json:"email" validate:"required,email,max=254"`
}

type TokenRequest struct {
	Token string `json:"token" validate:"required,max=100"`
}

type ResetPasswordRequest struct {
	Token    string `json:"token" validate:"required,max=100"`
	Password string `json:"password" validate:"required,min=10,max=128"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required,max=128"`
	NewPassword     string `json:"new_password" validate:"required,min=10,max=128"`
}

// Membership is one organization the user belongs to, with what they may do there.
type Membership struct {
	OrganizationID uuid.UUID         `json:"organization_id"`
	Name           string            `json:"name"`
	LogoURL        string            `json:"logo_url"`
	Status         string            `json:"status"`
	Role           rbac.RoleKey      `json:"role"`
	Permissions    []rbac.Permission `json:"permissions"`
}

type MeResponse struct {
	User          users.Response `json:"user"`
	Organizations []Membership   `json:"organizations"`
}
