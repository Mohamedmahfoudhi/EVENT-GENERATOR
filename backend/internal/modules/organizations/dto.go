package organizations

import (
	"time"

	"github.com/google/uuid"

	"instantevent/internal/modules/files"
)

type CreateRequest struct {
	Name string `json:"name" validate:"required,notblank,min=2,max=160"`
	Type string `json:"type" validate:"required,oneof=company public_administration association training_center event_organizer"`
}

// ProfileRequest replaces the whole profile. Empty optional fields are cleared.
type ProfileRequest struct {
	Name        string `json:"name" validate:"required,notblank,min=2,max=160"`
	Type        string `json:"type" validate:"required,oneof=company public_administration association training_center event_organizer"`
	Description string `json:"description" validate:"max=2000"`
	Email       string `json:"email" validate:"omitempty,email,max=254"`
	Phone       string `json:"phone" validate:"omitempty,phone"`
	Website     string `json:"website" validate:"omitempty,http_url,max=300"`
	AddressLine string `json:"address_line" validate:"max=200"`
	City        string `json:"city" validate:"max=100"`
	PostalCode  string `json:"postal_code" validate:"max=12"`
	Country     string `json:"country" validate:"required,iso3166_1_alpha2"`
}

type Response struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Description string    `json:"description"`
	Email       string    `json:"email"`
	Phone       string    `json:"phone"`
	Website     string    `json:"website"`
	AddressLine string    `json:"address_line"`
	City        string    `json:"city"`
	PostalCode  string    `json:"postal_code"`
	Country     string    `json:"country"`
	LogoURL     string    `json:"logo_url"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func NewResponse(o Organization) Response {
	return Response{
		ID: o.ID, Name: o.Name, Type: o.Type, Description: o.Description, Email: o.Email, Phone: o.Phone,
		Website: o.Website, AddressLine: o.AddressLine, City: o.City, PostalCode: o.PostalCode,
		Country: o.Country, LogoURL: files.URL(o.LogoKey), Status: o.Status, CreatedAt: o.CreatedAt,
	}
}
