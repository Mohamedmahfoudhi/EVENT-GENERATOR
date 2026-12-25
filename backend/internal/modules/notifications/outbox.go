package notifications

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"instantevent/internal/platform/database"
	"instantevent/internal/platform/mailer"
)

const (
	BookingConfirmed Template = "booking_confirmed"
	BookingCancelled Template = "booking_cancelled"
	EventReminder    Template = "event_reminder"
	EventCancelled   Template = "event_cancelled"
)

const TaskDeliver = "notifications:deliver"

// Notification is an email about a booking that must not be lost. It is written in the transaction of the
// change it announces, and delivered by the worker afterwards. A booking gets each kind once.
type Notification struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	BookingID      uuid.UUID
	Kind           Template
	Status         string
	Attempts       int
	NextAttemptAt  time.Time
	SentAt         *time.Time
	LastError      string
	CreatedAt      time.Time
}

// retries is the wait after each failure. After the last one the notification is marked as failed.
var retries = []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour, 6 * time.Hour, 12 * time.Hour}

type Outbox struct {
	db    *gorm.DB
	nudge func(ctx context.Context) error
}

// NewOutbox takes a function that wakes the worker up. Delivery also runs every minute without it.
func NewOutbox(db *gorm.DB, nudge func(ctx context.Context) error) *Outbox {
	return &Outbox{db: db, nudge: nudge}
}

// NudgeWorker queues a delivery. A lost one does not matter, so it is not retried.
func NudgeWorker(c *asynq.Client) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		_, err := c.EnqueueContext(ctx, asynq.NewTask(TaskDeliver, nil), asynq.MaxRetry(0), asynq.Timeout(5*time.Minute))
		return err
	}
}

// Add joins the transaction of the caller.
func (o *Outbox) Add(ctx context.Context, n Notification) error {
	n.ID, n.Status, n.NextAttemptAt = database.NewID(), "pending", time.Now().UTC()
	return database.Conn(ctx, o.db).Clauses(clause.OnConflict{DoNothing: true}).Create(&n).Error
}

// Again plans a notification that was already sent.
func (o *Outbox) Again(ctx context.Context, bookingID uuid.UUID, kind Template) error {
	return database.Conn(ctx, o.db).Exec(`UPDATE notifications SET status = 'pending', attempts = 0, next_attempt_at = now()
		WHERE booking_id = ? AND kind = ?`, bookingID, kind).Error
}

// AddForEvent plans an email for every confirmed booking of an event. It joins the transaction of the caller.
func (o *Outbox) AddForEvent(ctx context.Context, eventID uuid.UUID, kind Template) (int64, error) {
	res := database.Conn(ctx, o.db).Exec(`INSERT INTO notifications (organization_id, booking_id, kind)
		SELECT organization_id, id, ? FROM bookings WHERE event_id = ? AND status = 'confirmed'
		ON CONFLICT (booking_id, kind) DO NOTHING`, kind, eventID)
	return res.RowsAffected, res.Error
}

// AddReminders plans a reminder for the events that start between two moments, except for bookings made less
// than lead before the start.
func (o *Outbox) AddReminders(ctx context.Context, from, to time.Time, lead time.Duration) (int64, error) {
	res := database.Conn(ctx, o.db).Exec(`INSERT INTO notifications (organization_id, booking_id, kind)
		SELECT b.organization_id, b.id, ? FROM bookings b JOIN events e ON e.id = b.event_id
		WHERE e.status IN ('published', 'closed') AND e.starts_at > ? AND e.starts_at <= ?
			AND b.status = 'confirmed' AND b.created_at < e.starts_at - ? * interval '1 second'
		ON CONFLICT (booking_id, kind) DO NOTHING`, EventReminder, from, to, int(lead.Seconds()))
	return res.RowsAffected, res.Error
}

// Nudge asks for a delivery now. Call it after the commit.
func (o *Outbox) Nudge(ctx context.Context) {
	if o.nudge == nil {
		return
	}
	if err := o.nudge(context.WithoutCancel(ctx)); err != nil {
		slog.WarnContext(ctx, "delivery will wait for the next minute", "error", err)
	}
}

// Composer writes the email of a notification. It returns false when the email no longer makes sense.
type Composer interface {
	Compose(ctx context.Context, n Notification) (Email, bool, error)
}

type Deliverer struct {
	db       *gorm.DB
	tx       *database.TxManager
	composer Composer
	renderer *Renderer
	mailer   mailer.Mailer
}

func NewDeliverer(db *gorm.DB, c Composer, r *Renderer, m mailer.Mailer) *Deliverer {
	return &Deliverer{db: db, tx: database.NewTxManager(db), composer: c, renderer: r, mailer: m}
}

// Run sends everything that is due and returns how many emails left. Several workers can run at the same
// time: each one skips the rows that another one holds.
func (d *Deliverer) Run(ctx context.Context) (int, error) {
	sent := 0
	for ctx.Err() == nil {
		found, ok, err := d.next(ctx)
		if err != nil || !found {
			return sent, err
		}
		if ok {
			sent++
		}
	}
	return sent, ctx.Err()
}

func (d *Deliverer) next(ctx context.Context) (found, sent bool, err error) {
	err = d.tx.WithinTx(ctx, func(ctx context.Context) error {
		db := database.Conn(ctx, d.db)
		var n Notification
		err := db.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("status = 'pending' AND next_attempt_at <= now()").Order("next_attempt_at").Take(&n).Error
		if errors.Is(err, database.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		values := map[string]any{"attempts": n.Attempts + 1}
		sent, err = d.send(ctx, n)
		switch now := time.Now().UTC(); {
		case err != nil && n.Attempts >= len(retries):
			values["status"], values["last_error"] = "failed", err.Error()
			slog.ErrorContext(ctx, "notification given up", "id", n.ID, "kind", n.Kind, "error", err)
		case err != nil:
			values["next_attempt_at"], values["last_error"] = now.Add(retries[n.Attempts]), err.Error()
			slog.WarnContext(ctx, "notification will be retried", "id", n.ID, "kind", n.Kind, "error", err)
		case sent:
			values["status"], values["sent_at"], values["last_error"] = "sent", now, ""
		default:
			values["status"] = "skipped"
		}
		return db.Model(&Notification{}).Where("id = ?", n.ID).Updates(values).Error
	})
	return found, sent, err
}

func (d *Deliverer) send(ctx context.Context, n Notification) (bool, error) {
	mail, wanted, err := d.composer.Compose(ctx, n)
	if err != nil {
		return false, fmt.Errorf("compose: %w", err)
	}
	if !wanted {
		return false, nil
	}
	msg, err := d.renderer.Render(mail)
	if err != nil {
		return false, err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := d.mailer.Send(ctx, msg); err != nil {
		return false, err
	}
	return true, nil
}
