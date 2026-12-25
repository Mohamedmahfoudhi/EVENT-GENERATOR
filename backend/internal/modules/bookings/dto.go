package bookings

import (
	"encoding/base64"
	"fmt"
	"time"

	"github.com/google/uuid"
	"rsc.io/qr"

	"instantevent/internal/modules/events"
	"instantevent/internal/platform/i18n"
)

type CreateRequest struct {
	Items    []Item `json:"items" validate:"required,min=1,max=10,dive"`
	FullName string `json:"full_name" validate:"required,notblank,max=120"`
	Email    string `json:"email" validate:"required,email,max=254"`
	Phone    string `json:"phone" validate:"omitempty,phone"`
	Locale   string `json:"locale" validate:"required,oneof=en fr ar"`
	// Key opens a private event, Invite an invitation ticket.
	Key    string `json:"key" validate:"max=64"`
	Invite string `json:"invite" validate:"max=64"`
}

type Item struct {
	TicketTypeID uuid.UUID `json:"ticket_type_id" validate:"required"`
	Quantity     int       `json:"quantity" validate:"required,min=1,max=50"`
	// Names of the people, in order. A missing name is replaced by the one of the contact.
	Names []string `json:"names" validate:"max=50,dive,max=120"`
}

// CreatedResponse opens the booking page: /booking/{reference}?token={token}.
type CreatedResponse struct {
	Reference string `json:"reference"`
	Token     string `json:"token"`
}

type TicketResponse struct {
	ID         uuid.UUID `json:"id"`
	HolderName string    `json:"holder_name"`
	TypeID     uuid.UUID `json:"type_id"`
	TypeName   i18n.Text `json:"type_name"`
	Category   string    `json:"category"`
	Status     string    `json:"status"`
	// CheckedInAt is the time of entry.
	CheckedInAt *time.Time `json:"checked_in_at"`
}

func newTicket(t Ticket) TicketResponse {
	out := TicketResponse{ID: t.ID, HolderName: t.HolderName, TypeID: t.TicketTypeID, Status: t.Status}
	if t.Type != nil {
		out.TypeName, out.Category = t.Type.Name, t.Type.Category
	}
	if t.CheckIn != nil {
		out.CheckedInAt = &t.CheckIn.CreatedAt
	}
	return out
}

// Response is a booking for the organizer.
type Response struct {
	ID          uuid.UUID        `json:"id"`
	Reference   string           `json:"reference"`
	Status      string           `json:"status"`
	FullName    string           `json:"full_name"`
	Email       string           `json:"email"`
	Phone       string           `json:"phone"`
	Tickets     []TicketResponse `json:"tickets"`
	CancelledAt *time.Time       `json:"cancelled_at"`
	CancelledBy *string          `json:"cancelled_by"`
	CreatedAt   time.Time        `json:"created_at"`
}

func newResponse(b Booking) Response {
	out := Response{ID: b.ID, Reference: b.Reference, Status: b.Status, FullName: b.FullName, Email: b.Email, Phone: b.Phone,
		Tickets: []TicketResponse{}, CancelledAt: b.CancelledAt, CancelledBy: b.CancelledBy, CreatedAt: b.CreatedAt}
	for _, t := range b.Tickets {
		out.Tickets = append(out.Tickets, newTicket(t))
	}
	return out
}

type ParticipantTicket struct {
	TicketResponse
	// QR is a PNG as a data URL. It is empty when the ticket cannot be used.
	QR string `json:"qr"`
}

// ParticipantResponse is what the person who booked sees.
type ParticipantResponse struct {
	Reference string                   `json:"reference"`
	Status    string                   `json:"status"`
	FullName  string                   `json:"full_name"`
	Email     string                   `json:"email"`
	Event     events.PublicSummary     `json:"event"`
	Organizer events.OrganizerResponse `json:"organizer"`
	// OnlineURL is only given for a confirmed booking.
	OnlineURL string              `json:"online_url"`
	Tickets   []ParticipantTicket `json:"tickets"`
	CanCancel bool                `json:"can_cancel"`
}

// qrPNG draws a code. Level M still reads with 15% of the picture damaged.
func qrPNG(text string) ([]byte, error) {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return nil, fmt.Errorf("draw QR code: %w", err)
	}
	return code.PNG(), nil
}

func dataURL(png []byte) string {
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
}
