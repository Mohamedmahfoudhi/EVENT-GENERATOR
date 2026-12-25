package bookings

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"instantevent/internal/platform/database"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) full(ctx context.Context) *gorm.DB {
	byID := func(db *gorm.DB) *gorm.DB { return db.Order("tickets.id") }
	return database.Conn(ctx, r.db).Preload("Tickets", byID).Preload("Tickets.Type").Preload("Tickets.CheckIn")
}

func (r *Repository) create(ctx context.Context, b *Booking) error {
	db := database.Conn(ctx, r.db)
	if err := db.Omit("Tickets").Create(b).Error; err != nil {
		return err
	}
	return db.Omit("Type", "CheckIn").Create(&b.Tickets).Error
}

func (r *Repository) byKey(ctx context.Context, eventID uuid.UUID, key string) (Booking, error) {
	var b Booking
	err := database.Conn(ctx, r.db).Where("event_id = ? AND idempotency_key = ?", eventID, key).Take(&b).Error
	return b, err
}

func (r *Repository) ByID(ctx context.Context, id uuid.UUID) (Booking, error) {
	var b Booking
	err := r.full(ctx).Where("id = ?", id).Take(&b).Error
	return b, err
}

func (r *Repository) byReference(ctx context.Context, reference string) (Booking, error) {
	var b Booking
	err := r.full(ctx).Where("reference = ?", reference).Take(&b).Error
	return b, err
}

type Filter struct {
	EventID      uuid.UUID
	Status       string
	TicketTypeID *uuid.UUID
	Search       string
	// Attendance keeps bookings with somebody who is "in", or still "out".
	Attendance    string
	Page, PerPage int
	after         *Booking
}

func (f Filter) scope(db *gorm.DB) *gorm.DB {
	db = db.Where("event_id = ?", f.EventID)
	if f.Status != "" {
		db = db.Where("status = ?", f.Status)
	}
	if f.TicketTypeID != nil {
		db = db.Where("id IN (SELECT booking_id FROM tickets WHERE ticket_type_id = ?)", *f.TicketTypeID)
	}
	if f.Search != "" {
		like := database.Contains(f.Search)
		db = db.Where(`(full_name ILIKE ? OR email ILIKE ? OR reference ILIKE ?
				OR id IN (SELECT booking_id FROM tickets WHERE event_id = ? AND holder_name ILIKE ?))`, like, like, like, f.EventID, like)
	}
	switch f.Attendance {
	case "in":
		db = db.Where("id IN (SELECT t.booking_id FROM tickets t JOIN check_ins c ON c.ticket_id = t.id WHERE t.event_id = ?)", f.EventID)
	case "out":
		db = db.Where(`id IN (SELECT t.booking_id FROM tickets t LEFT JOIN check_ins c ON c.ticket_id = t.id
				WHERE t.event_id = ? AND t.status = 'valid' AND c.ticket_id IS NULL)`, f.EventID)
	}
	return db
}

// batch returns the bookings that follow f.after, the newest first.
func (r *Repository) batch(ctx context.Context, f Filter, size int) ([]Booking, error) {
	db := r.full(ctx).Scopes(f.scope)
	if f.after != nil {
		db = db.Where("(created_at, id) < (?, ?)", f.after.CreatedAt, f.after.ID)
	}
	var list []Booking
	return list, db.Order("created_at DESC, id DESC").Limit(size).Find(&list).Error
}

func (r *Repository) list(ctx context.Context, f Filter) ([]Booking, int64, error) {
	var total int64
	if err := database.Conn(ctx, r.db).Model(&Booking{}).Scopes(f.scope).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []Booking
	err := r.full(ctx).Scopes(f.scope, database.Paginate(f.Page, f.PerPage)).Order("created_at DESC, id DESC").Find(&list).Error
	return list, total, err
}

// entered tells whether somebody already used a ticket of the booking. It waits for check-ins in progress,
// and later ones will see that the tickets are cancelled.
func (r *Repository) entered(ctx context.Context, bookingID uuid.UUID) (bool, error) {
	db := database.Conn(ctx, r.db)
	if err := db.Exec("SELECT 1 FROM tickets WHERE booking_id = ? ORDER BY id FOR UPDATE", bookingID).Error; err != nil {
		return false, err
	}
	var n int64
	err := db.Raw("SELECT count(*) FROM check_ins WHERE ticket_id IN (SELECT id FROM tickets WHERE booking_id = ?)", bookingID).Scan(&n).Error
	return n > 0, err
}

func (r *Repository) cancel(ctx context.Context, b Booking) error {
	db := database.Conn(ctx, r.db)
	if err := db.Model(&Booking{}).Where("id = ?", b.ID).Updates(map[string]any{
		"status": Cancelled, "cancelled_at": b.CancelledAt, "cancelled_by": b.CancelledBy}).Error; err != nil {
		return err
	}
	return db.Model(&Ticket{}).Where("booking_id = ?", b.ID).Update("status", TicketCancelled).Error
}
