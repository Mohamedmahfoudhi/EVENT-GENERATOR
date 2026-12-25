// Package subscriptions decides what each organization may use: plans, their limits and who has which plan.
// Plans are activated by a Super Admin. Nothing is charged here.
package subscriptions

import (
	"time"

	"github.com/google/uuid"

	"instantevent/internal/platform/i18n"
)

// Limits and features of a plan. An empty limit means there is none.
type Limits struct {
	MaxPublishedEvents *int `json:"max_published_events" validate:"omitempty,min=1,max=1000000"`
	MaxMembers         *int `json:"max_members" validate:"omitempty,min=1,max=1000000"`
	// MaxRegistrations counts the tickets of one event.
	MaxRegistrations *int `json:"max_registrations" validate:"omitempty,min=1,max=1000000"`
	MaxStorageMB     *int `json:"max_storage_mb" validate:"omitempty,min=1,max=1000000"`
	// CustomBranding removes the Instant Event line from event pages.
	CustomBranding bool `json:"custom_branding"`
	Analytics      bool `json:"analytics"`
}

type Plan struct {
	ID          uuid.UUID `json:"id"`
	Name        i18n.Text `json:"name"`
	Description i18n.Text `json:"description"`
	// PriceMillimes is the monthly price in thousandths of a dinar. Without it the price is on request.
	PriceMillimes *int64 `json:"price_millimes"`
	Limits        `gorm:"embedded"`
	Position      int `json:"position"`
	// Active plans are offered to organizations. The others can still be given by a Super Admin.
	Active    bool      `json:"active"`
	IsDefault bool      `json:"is_default"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

func (Plan) TableName() string { return "subscription_plans" }

type PlanInput struct {
	Name          i18n.Text `json:"name" validate:"required,min=1,loc=60"`
	Description   i18n.Text `json:"description" validate:"loc=300"`
	PriceMillimes *int64    `json:"price_millimes" validate:"omitempty,min=0,max=1000000000"`
	Limits
	Position  int  `json:"position" validate:"min=0,max=1000"`
	Active    bool `json:"active"`
	IsDefault bool `json:"is_default"`
}

type Subscription struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	PlanID         uuid.UUID
	EndsAt         *time.Time
	EndedAt        *time.Time
	Note           string
	ActivatedBy    *uuid.UUID
	CreatedAt      time.Time
}

const (
	Pending   = "pending"
	Accepted  = "accepted"
	Declined  = "declined"
	Withdrawn = "withdrawn"
)

type Request struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	PlanID         uuid.UUID
	Message        string
	Status         string
	RequestedBy    *uuid.UUID
	DecidedBy      *uuid.UUID
	DecidedAt      *time.Time
	CreatedAt      time.Time
}

func (Request) TableName() string { return "subscription_requests" }

// Usage is what the limits are compared with.
type Usage struct {
	PublishedEvents int `json:"published_events"`
	// Members includes the invitations that can still be accepted.
	Members int `json:"members"`
	// Registrations is the number of tickets of the fullest open event.
	Registrations int   `json:"registrations"`
	StorageBytes  int64 `json:"storage_bytes"`
}

type RequestResponse struct {
	ID        uuid.UUID `json:"id"`
	PlanID    uuid.UUID `json:"plan_id"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

// Overview is the subscription of an organization, with the plans it can ask for.
type Overview struct {
	Plan   Plan       `json:"plan"`
	Since  *time.Time `json:"since"`
	EndsAt *time.Time `json:"ends_at"`
	Usage  Usage      `json:"usage"`
	// Request is the change that waits for an answer.
	Request *RequestResponse `json:"request"`
	Offered []Plan           `json:"offered"`
}

type RequestInput struct {
	PlanID  uuid.UUID `json:"plan_id" validate:"required"`
	Message string    `json:"message" validate:"max=1000"`
}

type ActivationInput struct {
	PlanID uuid.UUID `json:"plan_id" validate:"required"`
	// EndsAt is when the organization goes back to the default plan. Empty means no end.
	EndsAt *time.Time `json:"ends_at"`
	// Note is only shown to Super Admins, for example a payment reference.
	Note string `json:"note" validate:"max=500"`
}

// HistoryLine is a past or current subscription, as Super Admins see it.
type HistoryLine struct {
	ID          uuid.UUID  `json:"id"`
	PlanName    i18n.Text  `json:"plan_name"`
	StartedAt   time.Time  `json:"started_at"`
	EndsAt      *time.Time `json:"ends_at"`
	EndedAt     *time.Time `json:"ended_at"`
	Note        string     `json:"note"`
	ActivatedBy string     `json:"activated_by"`
}

// PendingLine is a request in the list of Super Admins.
type PendingLine struct {
	ID               uuid.UUID `json:"id"`
	OrganizationID   uuid.UUID `json:"organization_id"`
	OrganizationName string    `json:"organization_name"`
	PlanID           uuid.UUID `json:"plan_id"`
	PlanName         i18n.Text `json:"plan_name"`
	Message          string    `json:"message"`
	RequestedBy      string    `json:"requested_by"`
	Email            string    `json:"email"`
	CreatedAt        time.Time `json:"created_at"`
}
