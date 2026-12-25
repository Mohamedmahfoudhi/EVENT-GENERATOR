package users

import (
	"time"

	"github.com/google/uuid"
)

type Response struct {
	ID           uuid.UUID  `json:"id"`
	Email        string     `json:"email"`
	FullName     string     `json:"full_name"`
	Locale       string     `json:"locale"`
	Status       string     `json:"status"`
	IsSuperAdmin bool       `json:"is_super_admin"`
	LastLoginAt  *time.Time `json:"last_login_at"`
	CreatedAt    time.Time  `json:"created_at"`
}

func NewResponse(u User) Response {
	return Response{u.ID, u.Email, u.FullName, u.Locale, u.Status, u.IsSuperAdmin, u.LastLoginAt, u.CreatedAt}
}

type UpdateProfileRequest struct {
	FullName string `json:"full_name" validate:"required,notblank,max=120"`
	Locale   string `json:"locale" validate:"required,oneof=en fr ar"`
}
