package bookings

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"instantevent/internal/modules/audit"
	"instantevent/internal/modules/events"
	"instantevent/internal/modules/notifications"
	"instantevent/internal/modules/tickets"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/ratelimit"
	"instantevent/internal/platform/security"
)

var (
	errClosed      = httpx.Conflict("registrations_closed", "Registrations are closed for this event.")
	errEventFull   = httpx.Conflict("event_full", "There are not enough places left at this event.")
	errSoldOut     = httpx.Conflict("sold_out", "There are not enough tickets left.")
	errSales       = httpx.Conflict("sales_closed", "This ticket cannot be booked at the moment.")
	errReused      = httpx.Conflict("idempotency_conflict", "This key was already used for a different request.")
	errCancelled   = httpx.Conflict("booking_cancelled", "This booking is cancelled.")
	errStarted     = httpx.Conflict("event_started", "The event has started, so this booking cannot be cancelled any more.")
	errUsed        = httpx.Conflict("booking_used", "Somebody already entered with a ticket of this booking.")
	errNoKey       = httpx.BadRequest("idempotency_key_required", "Send an Idempotency-Key header of 16 to 64 characters.")
	errUnknownType = httpx.BadRequest("unknown_ticket_type", "This ticket does not exist.")
)

// byEmail protects people whose address somebody else types again and again: every booking sends an email.
var byEmail = ratelimit.Rule{Name: "booking-email", Limit: 20, Window: time.Hour}

// alreadyDone stops a transaction because the same request succeeded before.
type alreadyDone struct{ booking Booking }

func (alreadyDone) Error() string { return "the booking already exists" }

type Deps struct {
	Repo    *Repository
	Events  *events.Service
	Tickets *tickets.Service
	Outbox  *notifications.Outbox
	Tx      *database.TxManager
	Audit   *audit.Recorder
	Signer  *security.Signer
	Limiter *ratelimit.Limiter
}

type Service struct {
	Deps
	now func() time.Time
}

func NewService(d Deps) *Service {
	return &Service{Deps: d, now: func() time.Time { return time.Now().UTC() }}
}

// Create books tickets. Every booking of an event waits for the lock of that event, so stock and seats are
// checked and changed without any race. The constraints of the database are the second barrier.
func (s *Service) Create(ctx context.Context, slug, idempotencyKey string, in CreateRequest) (Booking, error) {
	if len(idempotencyKey) < 16 || len(idempotencyKey) > 64 {
		return Booking{}, errNoKey
	}
	found, err := s.Events.FindPublic(ctx, slug, in.Key)
	if err != nil {
		return Booking{}, err
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return Booking{}, err
	}
	hash := sha256.Sum256(raw)
	b := Booking{OrganizationID: found.OrganizationID, EventID: found.ID, Status: Confirmed, FullName: strings.TrimSpace(in.FullName),
		Email: strings.ToLower(strings.TrimSpace(in.Email)), Phone: strings.TrimSpace(in.Phone), Locale: in.Locale,
		IdempotencyKey: idempotencyKey, RequestHash: hash[:]}
	// Bookings go on when Redis is down.
	if ok, retry, err := s.Limiter.Allow(ctx, byEmail, b.Email); err != nil {
		slog.ErrorContext(ctx, "rate limiter unavailable", "error", err)
	} else if !ok {
		return Booking{}, httpx.TooManyRequests(retry)
	}

	for attempt := 0; ; attempt++ {
		b.ID, b.Reference, b.Tickets = database.NewID(), newReference(), nil
		err = s.Tx.WithinTx(ctx, func(ctx context.Context) error { return s.book(ctx, &b, in) })
		if !database.IsUniqueViolation(err, "bookings_reference_key") || attempt == 3 {
			break
		}
	}
	var done alreadyDone
	if errors.As(err, &done) {
		return done.booking, nil
	}
	if err != nil {
		return Booking{}, err
	}
	s.Outbox.Nudge(ctx)
	return b, nil
}

func (s *Service) book(ctx context.Context, b *Booking, in CreateRequest) error {
	e, err := s.Events.Lock(ctx, b.EventID)
	if err != nil {
		return err
	}
	// Now that no other booking of this event can run, a repeated request sees the first one.
	previous, err := s.Repo.byKey(ctx, b.EventID, b.IdempotencyKey)
	if err == nil {
		if !slices.Equal(previous.RequestHash, b.RequestHash) {
			return errReused
		}
		return alreadyDone{previous}
	}
	if !errors.Is(err, database.ErrNotFound) {
		return err
	}
	now := s.now()
	if e.Status != events.Published || !now.Before(e.EndsAt) {
		return errClosed
	}
	types, err := s.Tickets.ForEvent(ctx, e.ID)
	if err != nil {
		return err
	}
	total := 0
	seen := map[uuid.UUID]bool{}
	for i, item := range in.Items {
		index := slices.IndexFunc(types, func(t tickets.Type) bool { return t.ID == item.TicketTypeID })
		if index < 0 || !types[index].VisibleWith(in.Invite) || seen[item.TicketTypeID] {
			return errUnknownType
		}
		seen[item.TicketTypeID] = true
		t := types[index]
		switch status := t.StatusAt(now); {
		case status == tickets.SoldOut || item.Quantity > t.Quantity-t.Reserved:
			return errSoldOut
		case status != tickets.Available:
			return errSales
		case item.Quantity > t.MaxPerBooking:
			return httpx.Invalid(httpx.FieldError{Field: "items[" + strconv.Itoa(i) + "].quantity", Code: "max_per_booking"})
		}
		for n := range item.Quantity {
			holder := b.FullName
			if n < len(item.Names) && strings.TrimSpace(item.Names[n]) != "" {
				holder = strings.TrimSpace(item.Names[n])
			}
			b.Tickets = append(b.Tickets, Ticket{ID: database.NewID(), BookingID: b.ID, EventID: e.ID, TicketTypeID: t.ID,
				HolderName: holder, Status: TicketValid})
		}
		if err := s.Tickets.AddReserved(ctx, t.ID, item.Quantity); err != nil {
			return err
		}
		total += item.Quantity
	}
	left, limited, err := s.Tickets.PlacesLeft(ctx, e)
	if err != nil {
		return err
	}
	if limited && total > left {
		return errEventFull
	}
	if err := s.Events.AddSeats(ctx, e.ID, total); err != nil {
		return err
	}
	if err := s.Repo.create(ctx, b); err != nil {
		return err
	}
	return s.Outbox.Add(ctx, notifications.Notification{OrganizationID: b.OrganizationID, BookingID: b.ID, Kind: notifications.BookingConfirmed})
}

// Cancel gives the places back. Cancelling twice is not an error for the person who asks.
func (s *Service) Cancel(ctx context.Context, eventID, id uuid.UUID, by string) (Booking, error) {
	var out Booking
	err := s.Tx.WithinTx(ctx, func(ctx context.Context) error {
		e, err := s.Events.Lock(ctx, eventID)
		if err != nil {
			return err
		}
		b, err := s.Repo.ByID(ctx, id)
		if err != nil || b.EventID != eventID {
			return notFound(err)
		}
		if out = b; b.Status == Cancelled {
			return nil
		}
		now := s.now()
		if by == ByParticipant && !now.Before(e.StartsAt) || !now.Before(e.EndsAt) {
			return errStarted
		}
		if used, err := s.Repo.entered(ctx, b.ID); err != nil {
			return err
		} else if used {
			return errUsed
		}
		perType := map[uuid.UUID]int{}
		for _, t := range b.Tickets {
			perType[t.TicketTypeID]++
		}
		for id, n := range perType {
			if err := s.Tickets.AddReserved(ctx, id, -n); err != nil {
				return err
			}
		}
		if err := s.Events.AddSeats(ctx, eventID, -len(b.Tickets)); err != nil {
			return err
		}
		b.CancelledAt, b.CancelledBy = &now, &by
		if err := s.Repo.cancel(ctx, b); err != nil {
			return err
		}
		if err := s.Outbox.Add(ctx, notifications.Notification{OrganizationID: b.OrganizationID, BookingID: b.ID,
			Kind: notifications.BookingCancelled}); err != nil {
			return err
		}
		if err := s.Audit.Record(ctx, audit.Entry{OrganizationID: b.OrganizationID, Action: "booking.cancelled", TargetType: "booking",
			TargetID: b.ID, Metadata: map[string]any{"by": by}}); err != nil {
			return err
		}
		out, err = s.Repo.ByID(ctx, id)
		return err
	})
	if err == nil {
		s.Outbox.Nudge(ctx)
	}
	return out, err
}

// EventCancelled tells every participant. It runs in the transaction that cancels the event.
func (s *Service) EventCancelled(ctx context.Context, eventID uuid.UUID) error {
	_, err := s.Outbox.AddForEvent(ctx, eventID, notifications.EventCancelled)
	return err
}

// reminderLead is how long before the start people are reminded.
const reminderLead = 24 * time.Hour

// PlanReminders writes the reminders of the events that start soon. The people who registered in the last
// day just received their tickets, so they get none.
func (s *Service) PlanReminders(ctx context.Context) (int64, error) {
	now := s.now()
	return s.Outbox.AddReminders(ctx, now, now.Add(reminderLead), reminderLead)
}

// Resend sends the confirmation again, to the address of the booking only.
func (s *Service) Resend(ctx context.Context, eventID, id uuid.UUID) error {
	b, err := s.Repo.ByID(ctx, id)
	if err != nil || b.EventID != eventID {
		return notFound(err)
	}
	if b.Status == Cancelled {
		return errCancelled
	}
	if err := s.Outbox.Again(ctx, b.ID, notifications.BookingConfirmed); err != nil {
		return err
	}
	s.Outbox.Nudge(ctx)
	return nil
}

// Find opens a booking with the token of its link.
func (s *Service) Find(ctx context.Context, reference, token string) (Booking, error) {
	b, err := s.Repo.byReference(ctx, strings.ToUpper(reference))
	if err != nil {
		return b, notFound(err)
	}
	if !s.Signer.Check(bookingLink, b.ID, token) {
		return Booking{}, httpx.ErrNotFound
	}
	return b, nil
}

func (s *Service) created(b Booking) CreatedResponse {
	return CreatedResponse{Reference: b.Reference, Token: s.Signer.Token(bookingLink, b.ID)}
}

func (s *Service) forParticipant(ctx context.Context, b Booking) (ParticipantResponse, error) {
	e, err := s.Events.ByID(ctx, b.EventID)
	if err != nil {
		return ParticipantResponse{}, err
	}
	summary, organizer, err := s.Events.Summary(ctx, e)
	if err != nil {
		return ParticipantResponse{}, err
	}
	usable := b.Status == Confirmed && e.Status != events.Cancelled
	out := ParticipantResponse{Reference: b.Reference, Status: b.Status, FullName: b.FullName, Email: b.Email, Event: summary,
		Organizer: organizer, Tickets: []ParticipantTicket{}, CanCancel: usable && s.now().Before(e.StartsAt)}
	if usable && e.VenueType != events.InPerson {
		out.OnlineURL = e.OnlineURL
	}
	for _, t := range b.Tickets {
		p := ParticipantTicket{TicketResponse: newTicket(t)}
		if usable && t.Status == TicketValid {
			png, err := qrPNG(s.Signer.Code(TicketPurpose, t.ID))
			if err != nil {
				return out, err
			}
			p.QR = dataURL(png)
		}
		out.Tickets = append(out.Tickets, p)
	}
	return out, nil
}

// References avoid characters that look or sound alike.
const referenceAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func newReference() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b) // never fails, see crypto/rand
	for i := range b {
		b[i] = referenceAlphabet[b[i]%32]
	}
	return string(b)
}

func notFound(err error) error {
	if err == nil || errors.Is(err, database.ErrNotFound) {
		return httpx.ErrNotFound
	}
	return err
}
