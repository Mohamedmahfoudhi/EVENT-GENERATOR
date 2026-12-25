// Package tickets manages the ticket types of an event: what can be booked, how many, and when.
package tickets

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"instantevent/internal/modules/events"
	"instantevent/internal/modules/subscriptions"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/i18n"
	"instantevent/internal/platform/security"
)

const Invitation = "invitation"

type Type struct {
	ID            uuid.UUID
	EventID       uuid.UUID
	Category      string
	Name          i18n.Text
	Description   i18n.Text
	PriceMillimes int64
	Quantity      int
	Reserved      int
	MaxPerBooking int
	SalesStartAt  *time.Time
	SalesEndAt    *time.Time
	AccessCode    string
	Active        bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (Type) TableName() string { return "ticket_types" }

type Status string

const (
	Available Status = "available"
	Upcoming  Status = "upcoming"
	Ended     Status = "ended"
	SoldOut   Status = "sold_out"
	Inactive  Status = "inactive"
)

// StatusAt tells whether the type can be booked. The booking transaction asks the same question.
func (t Type) StatusAt(now time.Time) Status {
	switch {
	case !t.Active:
		return Inactive
	case t.SalesEndAt != nil && !now.Before(*t.SalesEndAt):
		return Ended
	case t.Reserved >= t.Quantity:
		return SoldOut
	case t.SalesStartAt != nil && now.Before(*t.SalesStartAt):
		return Upcoming
	}
	return Available
}

// VisibleWith hides invitation tickets from people without the invitation link.
func (t Type) VisibleWith(invite string) bool {
	return t.Active && (t.Category != Invitation || security.Equal(invite, t.AccessCode))
}

type Input struct {
	Category      string     `json:"category" validate:"required,oneof=standard vip early_bird invitation"`
	Name          i18n.Text  `json:"name" validate:"required,min=1,loc=120"`
	Description   i18n.Text  `json:"description" validate:"loc=500"`
	Quantity      int        `json:"quantity" validate:"required,min=1,max=1000000"`
	MaxPerBooking int        `json:"max_per_booking" validate:"required,min=1,max=50"`
	SalesStartAt  *time.Time `json:"sales_start_at"`
	SalesEndAt    *time.Time `json:"sales_end_at"`
	Active        bool       `json:"active"`
}

type Response struct {
	ID            uuid.UUID  `json:"id"`
	Category      string     `json:"category"`
	Name          i18n.Text  `json:"name"`
	Description   i18n.Text  `json:"description"`
	PriceMillimes int64      `json:"price_millimes"`
	Quantity      int        `json:"quantity"`
	Reserved      int        `json:"reserved"`
	MaxPerBooking int        `json:"max_per_booking"`
	SalesStartAt  *time.Time `json:"sales_start_at"`
	SalesEndAt    *time.Time `json:"sales_end_at"`
	Active        bool       `json:"active"`
	Status        Status     `json:"status"`
	// InvitationURL opens the page with this ticket. Only invitation tickets have one.
	InvitationURL string `json:"invitation_url,omitempty"`
}

// Public is a ticket type on the event page. It never tells how many are left, only how many can be booked at once.
type Public struct {
	ID            uuid.UUID  `json:"id"`
	Category      string     `json:"category"`
	Name          i18n.Text  `json:"name"`
	Description   i18n.Text  `json:"description"`
	PriceMillimes int64      `json:"price_millimes"`
	Status        Status     `json:"status"`
	SalesStartAt  *time.Time `json:"sales_start_at"`
	SalesEndAt    *time.Time `json:"sales_end_at"`
	Max           int        `json:"max"`
}

var errUsed = httpx.Conflict("ticket_type_used", "Tickets of this type were already issued. Stop offering it instead.")

type Service struct {
	db     *gorm.DB
	events *events.Service
	plans  *subscriptions.Service
	now    func() time.Time
}

func NewService(db *gorm.DB, e *events.Service, p *subscriptions.Service) *Service {
	return &Service{db: db, events: e, plans: p, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) response(e events.Event, t Type) Response {
	out := Response{ID: t.ID, Category: t.Category, Name: t.Name, Description: t.Description, PriceMillimes: t.PriceMillimes,
		Quantity: t.Quantity, Reserved: t.Reserved, MaxPerBooking: t.MaxPerBooking, SalesStartAt: t.SalesStartAt,
		SalesEndAt: t.SalesEndAt, Active: t.Active, Status: t.StatusAt(s.now())}
	if t.Category == Invitation {
		out.InvitationURL = s.events.PublicURL(e, "invite", t.AccessCode)
	}
	return out
}

// ForEvent lists the types of an event in the order they were created.
func (s *Service) ForEvent(ctx context.Context, eventID uuid.UUID) ([]Type, error) {
	var list []Type
	return list, database.Conn(ctx, s.db).Where("event_id = ?", eventID).Order("created_at, id").Find(&list).Error
}

// Public lists what a visitor may see.
func (s *Service) Public(ctx context.Context, e events.Event, invite string) ([]Public, error) {
	list, err := s.ForEvent(ctx, e.ID)
	if err != nil {
		return nil, err
	}
	left, limited, err := s.PlacesLeft(ctx, e)
	if err != nil {
		return nil, err
	}
	out := []Public{}
	for _, t := range list {
		if !t.VisibleWith(invite) {
			continue
		}
		p := Public{ID: t.ID, Category: t.Category, Name: t.Name, Description: t.Description, PriceMillimes: t.PriceMillimes,
			Status: t.StatusAt(s.now()), SalesStartAt: t.SalesStartAt, SalesEndAt: t.SalesEndAt,
			Max: min(t.MaxPerBooking, t.Quantity-t.Reserved)}
		if limited {
			p.Max = min(p.Max, left)
		}
		if p.Max <= 0 && (p.Status == Available || p.Status == Upcoming) {
			p.Status = SoldOut
		}
		if p.Status != Available {
			p.Max = 0
		}
		out = append(out, p)
	}
	return out, nil
}

// PlacesLeft is the smallest of what the event and the plan of its organization still allow.
func (s *Service) PlacesLeft(ctx context.Context, e events.Event) (left int, limited bool, err error) {
	left, limited = e.SeatsLeft()
	plan, err := s.plans.Current(ctx, e.OrganizationID)
	if err != nil || plan.MaxRegistrations == nil {
		return left, limited, err
	}
	allowed := max(0, *plan.MaxRegistrations-e.SeatsReserved)
	if limited {
		allowed = min(allowed, left)
	}
	return allowed, true, nil
}

// Save creates a type when id is nil, or replaces it.
func (s *Service) Save(ctx context.Context, eventID uuid.UUID, id *uuid.UUID, in Input) (Response, error) {
	name := in.Name.Clean()
	if len(name) == 0 {
		return Response{}, httpx.Invalid(httpx.FieldError{Field: "name", Code: "required"})
	}
	if in.SalesStartAt != nil && in.SalesEndAt != nil && !in.SalesEndAt.After(*in.SalesStartAt) {
		return Response{}, httpx.Invalid(httpx.FieldError{Field: "sales_end_at", Code: "gtfield"})
	}
	t := Type{ID: database.NewID(), EventID: eventID}
	action := "ticket_type.created"
	if id != nil {
		action = "ticket_type.updated"
	}
	e, err := s.events.Change(ctx, eventID, action, func(ctx context.Context, _ events.Event) error {
		db := database.Conn(ctx, s.db)
		if id != nil {
			t = Type{} // GORM also searches for the ID it finds here
			if err := db.Where("id = ? AND event_id = ?", *id, eventID).Take(&t).Error; err != nil {
				return notFound(err)
			}
			if in.Quantity < t.Reserved {
				return httpx.Invalid(httpx.FieldError{Field: "quantity", Code: "below_reserved"})
			}
		}
		if in.Category == Invitation && t.AccessCode == "" {
			code, _, err := security.NewToken()
			if err != nil {
				return err
			}
			t.AccessCode = code[:16]
		}
		t.Category, t.Name, t.Description, t.Quantity = in.Category, name, in.Description.Clean(), in.Quantity
		t.MaxPerBooking, t.SalesStartAt, t.SalesEndAt, t.Active = in.MaxPerBooking, in.SalesStartAt, in.SalesEndAt, in.Active
		return db.Save(&t).Error
	})
	return s.response(e, t), err
}

func (s *Service) Delete(ctx context.Context, eventID, id uuid.UUID) error {
	_, err := s.events.Change(ctx, eventID, "ticket_type.deleted", func(ctx context.Context, _ events.Event) error {
		db := database.Conn(ctx, s.db)
		var issued int64
		if err := db.Table("tickets").Where("ticket_type_id = ?", id).Count(&issued).Error; err != nil {
			return err
		}
		if issued > 0 {
			return errUsed
		}
		res := db.Where("id = ? AND event_id = ?", id, eventID).Delete(&Type{})
		if res.Error == nil && res.RowsAffected == 0 {
			return httpx.ErrNotFound
		}
		return res.Error
	})
	return err
}

// AddReserved changes the stock of a type. The caller holds the lock of the event.
func (s *Service) AddReserved(ctx context.Context, id uuid.UUID, n int) error {
	return database.Conn(ctx, s.db).Exec("UPDATE ticket_types SET reserved = reserved + ? WHERE id = ?", n, id).Error
}

func notFound(err error) error {
	if errors.Is(err, database.ErrNotFound) {
		return httpx.ErrNotFound
	}
	return err
}
