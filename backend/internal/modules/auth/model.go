// Package auth handles registration, sessions and account recovery.
package auth

import (
	"time"

	"github.com/google/uuid"
)

type Session struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	TokenHash  []byte
	IP         string
	UserAgent  string
	CreatedAt  time.Time
	LastSeenAt time.Time
	ExpiresAt  time.Time
}

type tokenPurpose string

const (
	purposeVerify tokenPurpose = "email_verification"
	purposeReset  tokenPurpose = "password_reset"
)

type userToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Purpose   tokenPurpose
	TokenHash []byte
	CreatedAt time.Time
	ExpiresAt time.Time
	UsedAt    *time.Time
}

func (userToken) TableName() string { return "user_tokens" }
