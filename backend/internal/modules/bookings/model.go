// Package bookings takes reservations, issues tickets and lets people cancel. A booking is confirmed at
// once, because every ticket is free in this version.
package bookings

import (
	"time"

	"github.com/google/uuid"

	"instantevent/internal/modules/tickets"
)

const (
	Confirmed = "confirmed"
	Cancelled = "cancelled"

	TicketValid     = "valid"
	TicketCancelled = "cancelled"

	ByParticipant = "participant"
	ByOrganizer   = "organizer"
)

// Purposes of signed values, see security.Signer.
const (
	bookingLink   = "booking"
	TicketPurpose = "ticket"
)

type Booking struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	EventID        uuid.UUID
	Reference      string
	Status         string
	FullName       string
	Email          string
	Phone          string
	Locale         string
	IdempotencyKey string
	RequestHash    []byte
	CancelledAt    *time.Time
	CancelledBy    *string
	CreatedAt      time.Time
	UpdatedAt      time.Time

	Tickets []Ticket `gorm:"foreignKey:BookingID"`
}

type Ticket struct {
	ID           uuid.UUID
	BookingID    uuid.UUID
	EventID      uuid.UUID
	TicketTypeID uuid.UUID
	HolderName   string
	Status       string
	CreatedAt    time.Time

	Type    *tickets.Type `gorm:"foreignKey:TicketTypeID"`
	CheckIn *CheckIn      `gorm:"foreignKey:TicketID"`
}

// CheckIn records that a ticket entered. The checkin module writes it.
type CheckIn struct {
	TicketID    uuid.UUID `gorm:"primaryKey"`
	CheckedInBy *uuid.UUID
	CreatedAt   time.Time
}
