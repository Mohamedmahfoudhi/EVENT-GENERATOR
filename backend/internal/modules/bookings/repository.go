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
	return database.Conn(ctx, r.db).Preload("Tickets", byID).Preload("Tickets.Type")
}

func (r *Repository) create(ctx context.Context, b *Booking) error {
	db := database.Conn(ctx, r.db)
	if err := db.Omit("Tickets").Create(b).Error; err != nil {
		return err
	}
	return db.Omit("Type").Create(&b.Tickets).Error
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
	EventID       uuid.UUID
	Status        string
	TicketTypeID  *uuid.UUID
	Search        string
	Page, PerPage int
}

func (r *Repository) list(ctx context.Context, f Filter) ([]Booking, int64, error) {
	scope := func(db *gorm.DB) *gorm.DB {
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
		return db
	}
	var total int64
	if err := database.Conn(ctx, r.db).Model(&Booking{}).Scopes(scope).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []Booking
	err := r.full(ctx).Scopes(scope, database.Paginate(f.Page, f.PerPage)).Order("created_at DESC, id DESC").Find(&list).Error
	return list, total, err
}

func (r *Repository) cancel(ctx context.Context, b Booking) error {
	db := database.Conn(ctx, r.db)
	if err := db.Model(&Booking{}).Where("id = ?", b.ID).Updates(map[string]any{
		"status": Cancelled, "cancelled_at": b.CancelledAt, "cancelled_by": b.CancelledBy}).Error; err != nil {
		return err
	}
	return db.Model(&Ticket{}).Where("booking_id = ?", b.ID).Update("status", TicketCancelled).Error
}
