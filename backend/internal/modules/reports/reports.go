// Package reports computes statistics from events, bookings and check-ins. It only reads.
package reports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"instantevent/internal/modules/events"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/i18n"
)

// organizationZone cuts the days of an organization. Events have their own time zone.
const organizationZone = "Africa/Tunis"

type Day struct {
	Day     string `json:"day"`
	Tickets int    `json:"tickets"`
}

type Hour struct {
	Hour     string `json:"hour"` // clock of the event, such as 2027-03-18T09:00
	Arrivals int    `json:"arrivals"`
}

type TypeStats struct {
	ID        uuid.UUID `json:"id"`
	Name      i18n.Text `json:"name"`
	Quantity  int       `json:"quantity"`
	Tickets   int       `json:"tickets"`
	CheckedIn int       `json:"checked_in"`
}

type EventStats struct {
	Bookings          int         `json:"bookings"`
	CancelledBookings int         `json:"cancelled_bookings"`
	Tickets           int         `json:"tickets"`
	CheckedIn         int         `json:"checked_in"`
	Capacity          *int        `json:"capacity"`
	Types             []TypeStats `json:"types" gorm:"-"`
	Daily             []Day       `json:"daily" gorm:"-"`
	Arrivals          []Hour      `json:"arrivals" gorm:"-"`
}

type EventLine struct {
	ID            uuid.UUID     `json:"id"`
	Title         i18n.Text     `json:"title"`
	DefaultLocale string        `json:"default_locale"`
	Status        events.Status `json:"status"`
	StartsAt      time.Time     `json:"starts_at"`
	TimeZone      string        `json:"time_zone"`
	Tickets       int           `json:"tickets"`
	CheckedIn     int           `json:"checked_in"`
}

type OrganizationStats struct {
	Events   int `json:"events"`
	Upcoming int `json:"upcoming"`
	Tickets  int `json:"tickets"`
	// Attendance is measured on events that are over: the others have not had their chance yet.
	PastTickets   int         `json:"past_tickets"`
	PastCheckedIn int         `json:"past_checked_in"`
	Daily         []Day       `json:"daily" gorm:"-"`
	Next          []EventLine `json:"next" gorm:"-"`
	Past          []EventLine `json:"past" gorm:"-"`
}

type PlanLine struct {
	ID            uuid.UUID `json:"id"`
	Name          i18n.Text `json:"name"`
	Organizations int       `json:"organizations"`
}

// PlatformStats covers every organization. "New" means during the period.
type PlatformStats struct {
	Organizations    int        `json:"organizations"`
	NewOrganizations int        `json:"new_organizations"`
	Users            int        `json:"users"`
	NewUsers         int        `json:"new_users"`
	Upcoming         int        `json:"upcoming"`
	Tickets          int        `json:"tickets"`
	PendingRequests  int        `json:"pending_requests"`
	Daily            []Day      `json:"daily" gorm:"-"`
	Plans            []PlanLine `json:"plans" gorm:"-"`
}

type Service struct {
	db  *gorm.DB
	now func() time.Time
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) Event(ctx context.Context, e events.Event, days int) (EventStats, error) {
	var out EventStats
	db := database.Conn(ctx, s.db)
	if err := db.Raw(`SELECT count(*) FILTER (WHERE status = 'confirmed') AS bookings,
		count(*) FILTER (WHERE status = 'cancelled') AS cancelled_bookings FROM bookings WHERE event_id = ?`, e.ID).Scan(&out).Error; err != nil {
		return out, err
	}
	// Scan clears the fields it does not read, so the others are set afterwards.
	out.Capacity, out.Types, out.Daily, out.Arrivals = e.Capacity, []TypeStats{}, []Day{}, []Hour{}
	if err := db.Raw(`SELECT k.id, k.name, k.quantity, count(t.id) AS tickets, count(c.ticket_id) AS checked_in
		FROM ticket_types k LEFT JOIN tickets t ON t.ticket_type_id = k.id AND t.status = 'valid'
		LEFT JOIN check_ins c ON c.ticket_id = t.id
		WHERE k.event_id = ? GROUP BY k.id ORDER BY k.created_at, k.id`, e.ID).Scan(&out.Types).Error; err != nil {
		return out, err
	}
	for _, t := range out.Types {
		out.Tickets += t.Tickets
		out.CheckedIn += t.CheckedIn
	}
	// After the event, the last days that matter are those before it.
	last := s.now()
	if e.EndsAt.Before(last) {
		last = e.EndsAt
	}
	if err := s.daily(db, &out.Daily, last, e.TimeZone, days, "t.event_id = ?", e.ID); err != nil {
		return out, err
	}
	err := db.Raw(`SELECT to_char(date_trunc('hour', c.created_at AT TIME ZONE ?), 'YYYY-MM-DD"T"HH24:00') AS hour, count(*) AS arrivals
		FROM check_ins c JOIN tickets t ON t.id = c.ticket_id WHERE t.event_id = ? AND t.status = 'valid'
		GROUP BY 1 ORDER BY 1`, e.TimeZone, e.ID).Scan(&out.Arrivals).Error
	return out, err
}

// daily counts valid tickets by day of booking, with a zero for the days without any.
func (s *Service) daily(db *gorm.DB, out *[]Day, last time.Time, zone string, days int, where string, args ...any) error {
	all := append([]any{last, zone, days - 1, last, zone, zone}, args...)
	return db.Raw(`SELECT to_char(d, 'YYYY-MM-DD') AS day, count(t.id) AS tickets
		FROM generate_series((?::timestamptz AT TIME ZONE ?)::date - ?::int, (?::timestamptz AT TIME ZONE ?)::date, interval '1 day') d
		LEFT JOIN tickets t ON t.status = 'valid' AND (t.created_at AT TIME ZONE ?)::date = d::date AND `+where+`
		GROUP BY d ORDER BY d`, all...).Scan(out).Error
}

// Organization covers the events that the member can access.
func (s *Service) Organization(ctx context.Context, a rbac.Access, days int) (OrganizationStats, error) {
	var out OrganizationStats
	scope, args := "SELECT id FROM events WHERE organization_id = ?", []any{a.OrganizationID}
	if !a.Can(rbac.EventsAll) {
		scope += " AND id IN (SELECT event_id FROM event_assignments WHERE member_id = ?)"
		args = append(args, a.MemberID)
	}
	db, now := database.Conn(ctx, s.db), s.now()
	with := func(first []any, rest ...any) []any {
		return append(append(append([]any{}, first...), args...), rest...)
	}
	if err := db.Raw(`SELECT count(DISTINCT e.id) AS events,
			count(DISTINCT e.id) FILTER (WHERE e.status IN ('published', 'closed') AND e.ends_at > ?) AS upcoming,
			count(t.id) AS tickets,
			count(t.id) FILTER (WHERE e.status = 'completed') AS past_tickets,
			count(c.ticket_id) FILTER (WHERE e.status = 'completed') AS past_checked_in
		FROM events e LEFT JOIN tickets t ON t.event_id = e.id AND t.status = 'valid' LEFT JOIN check_ins c ON c.ticket_id = t.id
		WHERE e.id IN (`+scope+`)`, with([]any{now})...).Scan(&out).Error; err != nil {
		return out, err
	}
	out.Daily, out.Next, out.Past = []Day{}, []EventLine{}, []EventLine{}
	if err := s.daily(db, &out.Daily, now, organizationZone, days, "t.event_id IN ("+scope+")", args...); err != nil {
		return out, err
	}
	lines := func(to *[]EventLine, filter, order string) error {
		return db.Raw(`SELECT e.id, e.status, e.starts_at, e.time_zone, e.default_locale,
				(SELECT jsonb_object_agg(locale, title) FROM event_translations WHERE event_id = e.id) AS title,
				(SELECT count(*) FROM tickets t WHERE t.event_id = e.id AND t.status = 'valid') AS tickets,
				(SELECT count(*) FROM tickets t JOIN check_ins c ON c.ticket_id = t.id WHERE t.event_id = e.id AND t.status = 'valid') AS checked_in
			FROM events e WHERE e.id IN (`+scope+`) AND `+filter+` ORDER BY `+order+` LIMIT 5`, with(nil, now)...).Scan(to).Error
	}
	if err := lines(&out.Next, "e.status IN ('published', 'closed') AND e.ends_at > ?", "e.starts_at, e.id"); err != nil {
		return out, err
	}
	return out, lines(&out.Past, "e.status = 'completed' AND e.starts_at <= ?", "e.starts_at DESC, e.id")
}

func (s *Service) Platform(ctx context.Context, days int) (PlatformStats, error) {
	var out PlatformStats
	db, now := database.Conn(ctx, s.db), s.now()
	since := now.AddDate(0, 0, -days)
	if err := db.Raw(`SELECT
			(SELECT count(*) FROM organizations) AS organizations,
			(SELECT count(*) FROM organizations WHERE created_at > ?) AS new_organizations,
			(SELECT count(*) FROM users) AS users,
			(SELECT count(*) FROM users WHERE created_at > ?) AS new_users,
			(SELECT count(*) FROM events WHERE status IN ('published', 'closed') AND ends_at > ?) AS upcoming,
			(SELECT count(*) FROM tickets WHERE status = 'valid') AS tickets,
			(SELECT count(*) FROM subscription_requests WHERE status = 'pending') AS pending_requests`, since, since, now).Scan(&out).Error; err != nil {
		return out, err
	}
	out.Daily, out.Plans = []Day{}, []PlanLine{}
	if err := s.daily(db, &out.Daily, now, organizationZone, days, "true"); err != nil {
		return out, err
	}
	// Organizations without a running subscription have the default plan.
	err := db.Raw(`SELECT p.id, p.name, count(o.id) AS organizations FROM subscription_plans p
		LEFT JOIN (SELECT o.id, coalesce(s.plan_id, (SELECT id FROM subscription_plans WHERE is_default)) AS plan_id FROM organizations o
			LEFT JOIN subscriptions s ON s.organization_id = o.id AND s.ended_at IS NULL AND (s.ends_at IS NULL OR s.ends_at > ?)) o ON o.plan_id = p.id
		GROUP BY p.id ORDER BY p.position, p.created_at, p.id`, now).Scan(&out.Plans).Error
	return out, err
}
