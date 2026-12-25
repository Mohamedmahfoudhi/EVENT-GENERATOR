// Package checkin lets staff admit participants with the QR code of their ticket, or by name.
package checkin

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"instantevent/internal/modules/audit"
	"instantevent/internal/modules/bookings"
	"instantevent/internal/modules/events"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/i18n"
	"instantevent/internal/platform/identity"
	"instantevent/internal/platform/security"
)

type Result string

// Results of a scan. Each one is a normal answer that staff must see, not an error.
const (
	Accepted   Result = "accepted"
	Already    Result = "already"
	Cancelled  Result = "cancelled"
	WrongEvent Result = "wrong_event"
	Unknown    Result = "unknown"
)

type Request struct {
	// Code is the content of a QR code. Without it, TicketID names a ticket found by its holder.
	Code     string     `json:"code" validate:"max=300"`
	TicketID *uuid.UUID `json:"ticket_id"`
}

type Ticket struct {
	ID          uuid.UUID  `json:"id"`
	HolderName  string     `json:"holder_name"`
	TypeName    i18n.Text  `json:"type_name"`
	Category    string     `json:"category"`
	Status      string     `json:"status"`
	Reference   string     `json:"reference"`
	CheckedInAt *time.Time `json:"checked_in_at"`
}

type ScanResponse struct {
	Result Result `json:"result"`
	// Ticket is empty when the code is unknown or belongs to another event.
	Ticket *Ticket `json:"ticket"`
}

type Progress struct {
	Expected  int `json:"expected"`
	CheckedIn int `json:"checked_in"`
}

var (
	errNotRunning = httpx.Conflict("checkin_closed", "Check-in works for published events that are not cancelled.")
	errEmpty      = httpx.BadRequest("code_required", "Send a code or a ticket ID.")
)

type Service struct {
	db     *gorm.DB
	tx     *database.TxManager
	audit  *audit.Recorder
	signer *security.Signer
}

func NewService(db *gorm.DB, tx *database.TxManager, a *audit.Recorder, s *security.Signer) *Service {
	return &Service{db: db, tx: tx, audit: a, signer: s}
}

const selectTicket = `SELECT t.id, t.holder_name, k.name AS type_name, k.category, t.status, b.reference, c.created_at AS checked_in_at
	FROM tickets t JOIN ticket_types k ON k.id = t.ticket_type_id JOIN bookings b ON b.id = t.booking_id
	LEFT JOIN check_ins c ON c.ticket_id = t.id WHERE t.event_id = ? `

// Scan admits a ticket once. When two devices scan it at the same moment, the primary key of
// check_ins lets exactly one of them succeed.
func (s *Service) Scan(ctx context.Context, e events.Event, in Request) (ScanResponse, error) {
	if e.Status == events.Draft || e.Status == events.Cancelled {
		return ScanResponse{}, errNotRunning
	}
	var id uuid.UUID
	switch {
	case in.Code != "":
		var ok bool
		if id, ok = s.signer.OpenCode(bookings.TicketPurpose, in.Code); !ok {
			return ScanResponse{Result: Unknown}, nil
		}
	case in.TicketID != nil:
		id = *in.TicketID
	default:
		return ScanResponse{}, errEmpty
	}
	var out ScanResponse
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		db := database.Conn(ctx, s.db)
		var t bookings.Ticket
		// The lock makes a cancellation at the same moment wait, or be seen.
		err := db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).Take(&t).Error
		if errors.Is(err, database.ErrNotFound) {
			out.Result = Unknown
			return nil
		}
		if err != nil {
			return err
		}
		if t.EventID != e.ID {
			// Do not tell which one: it may belong to another organization.
			out.Result = WrongEvent
			return nil
		}
		if t.Status != bookings.TicketValid {
			out.Result = Cancelled
		} else {
			user, _ := identity.PrincipalFrom(ctx)
			res := db.Clauses(clause.OnConflict{DoNothing: true}).
				Create(&bookings.CheckIn{TicketID: t.ID, CheckedInBy: &user.UserID, CreatedAt: time.Now().UTC()})
			if res.Error != nil {
				return res.Error
			}
			if out.Result = Accepted; res.RowsAffected == 0 {
				out.Result = Already
			}
		}
		return db.Raw(selectTicket+"AND t.id = ?", e.ID, t.ID).Scan(&out.Ticket).Error
	})
	return out, err
}

// Undo corrects a mistake at the entrance. It is recorded.
func (s *Service) Undo(ctx context.Context, e events.Event, ticketID uuid.UUID) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		res := database.Conn(ctx, s.db).Exec(`DELETE FROM check_ins WHERE ticket_id IN
			(SELECT id FROM tickets WHERE id = ? AND event_id = ?)`, ticketID, e.ID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return httpx.ErrNotFound
		}
		return s.audit.Record(ctx, audit.Entry{OrganizationID: e.OrganizationID, Action: "check_in.undone", TargetType: "ticket", TargetID: ticketID})
	})
}

// Search finds tickets by the name of a person, the email or the reference of the booking.
func (s *Service) Search(ctx context.Context, eventID uuid.UUID, q string) ([]Ticket, error) {
	out := []Ticket{}
	if q == "" {
		return out, nil
	}
	like := database.Contains(q)
	err := database.Conn(ctx, s.db).Raw(selectTicket+`AND t.status = 'valid'
		AND (t.holder_name ILIKE ? OR b.full_name ILIKE ? OR b.email ILIKE ? OR b.reference ILIKE ?)
		ORDER BY t.holder_name, t.id LIMIT 20`, eventID, like, like, like, like).Scan(&out).Error
	return out, err
}

func (s *Service) Progress(ctx context.Context, eventID uuid.UUID) (Progress, error) {
	var out Progress
	err := database.Conn(ctx, s.db).Raw(`SELECT count(*) AS expected, count(c.ticket_id) AS checked_in
		FROM tickets t LEFT JOIN check_ins c ON c.ticket_id = t.id WHERE t.event_id = ? AND t.status = 'valid'`, eventID).Scan(&out).Error
	return out, err
}
