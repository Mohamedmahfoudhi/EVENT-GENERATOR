// Package organizations manages the tenants of the platform.
package organizations

import (
	"time"

	"github.com/google/uuid"
)

const (
	StatusActive    = "active"
	StatusSuspended = "suspended"
)

type Organization struct {
	ID          uuid.UUID
	Name        string
	Type        string
	Description string
	Email       string
	Phone       string
	Website     string
	AddressLine string
	City        string
	PostalCode  string
	Country     string
	LogoKey     string
	Status      string
	CreatedBy   *uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// LogoURL returns the public path of a stored logo, or an empty string.
func LogoURL(key string) string {
	if key == "" {
		return ""
	}
	return "/api/v1/files/" + key
}
