package app_test

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"instantevent/internal/modules/bookings"
	"instantevent/internal/modules/checkin"
	"instantevent/internal/modules/events"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/modules/reports"
	"instantevent/internal/platform/security"
)

func (c *client) scan(ev events.Response, body obj) checkin.ScanResponse {
	c.e.t.Helper()
	return decode[checkin.ScanResponse](c.e.t, c.want(200, "", "POST", path(ev)+"/check-ins", body))
}

func code(ticketID uuid.UUID) string {
	return security.NewSigner(appSecret).Code(bookings.TicketPurpose, ticketID)
}

func (c *client) ticketsOf(b bookings.CreatedResponse) []bookings.ParticipantTicket {
	c.e.t.Helper()
	return decode[bookings.ParticipantResponse](c.e.t, c.own("GET", "", b)).Tickets
}

func TestCheckIn(t *testing.T) {
	e := newEnv(t)
	admin, visitor := e.user("admin@example.tn"), e.anonymous()
	org := admin.createOrg("Org")
	ev, other := admin.publish(org, "Forum"), admin.publish(org, "Other")
	seat, foreign := admin.createType(ev, ticketType("Seat", 10)), admin.createType(other, ticketType("Seat", 10))
	staff := e.join(admin, org, "staff@example.tn", rbac.EventStaff)
	admin.want(200, "", "PUT", path(ev)+"/assignments", obj{"member_ids": []string{admin.memberID(org, "staff@example.tn")}})

	b := visitor.mustBook(ev, booking(seat.ID, 2))
	own := visitor.ticketsOf(b)
	elsewhere := visitor.ticketsOf(visitor.mustBook(other, booking(foreign.ID, 1)))

	// Eight devices scan the same ticket at once: one person enters.
	results := make([]checkin.Result, 8)
	var wg sync.WaitGroup
	for i := range results {
		wg.Go(func() { results[i] = staff.scan(ev, obj{"code": code(own[0].ID)}).Result })
	}
	wg.Wait()
	accepted := 0
	for _, r := range results {
		if r == checkin.Accepted {
			accepted++
		} else if r != checkin.Already {
			t.Errorf("unexpected result %q", r)
		}
	}
	if accepted != 1 {
		t.Fatalf("%d people entered with one ticket", accepted)
	}

	for name, c := range map[string]struct {
		body obj
		want checkin.Result
	}{
		"forged":            {obj{"code": code(own[1].ID)[:23] + strings.Repeat("A", 22)}, checkin.Unknown},
		"not ours":          {obj{"code": "https://example.tn"}, checkin.Unknown},
		"deleted":           {obj{"code": code(uuid.New())}, checkin.Unknown},
		"of another event":  {obj{"code": code(elsewhere[0].ID)}, checkin.WrongEvent},
		"ID, another event": {obj{"ticket_id": elsewhere[0].ID}, checkin.WrongEvent},
	} {
		if got := staff.scan(ev, c.body); got.Result != c.want || got.Ticket != nil {
			t.Errorf("%s: got %q, ticket %v", name, got.Result, got.Ticket)
		}
	}
	staff.want(400, "code_required", "POST", path(ev)+"/check-ins", obj{})

	// Without the QR code, the person is found by name. No contact details are shown to staff.
	r := staff.want(200, "", "GET", path(ev)+"/check-ins/search?q=amira", nil)
	if found := decode[[]checkin.Ticket](t, r); len(found) != 2 || strings.Contains(string(r.body), "example.tn") {
		t.Errorf("search: %s", r.body)
	}
	if got := staff.scan(ev, obj{"ticket_id": own[1].ID}); got.Result != checkin.Accepted || got.Ticket.HolderName != "Amira Ben Salah" || got.Ticket.CheckedInAt == nil {
		t.Errorf("by name: %+v", got)
	}
	if p := decode[checkin.Progress](t, staff.want(200, "", "GET", path(ev)+"/check-ins", nil)); p.Expected != 2 || p.CheckedIn != 2 {
		t.Errorf("progress: %+v", p)
	}

	// A booking that was used cannot be cancelled, until a manager corrects the check-in.
	if r := visitor.own("POST", "/cancel", b); r.code() != "booking_used" {
		t.Errorf("cancelled a used booking: %d %s", r.status, r.body)
	}
	for _, k := range own {
		undo := path(ev) + "/check-ins/" + k.ID.String()
		staff.want(403, "forbidden", "DELETE", undo, nil)
		admin.want(404, "not_found", "DELETE", path(other)+"/check-ins/"+k.ID.String(), nil)
		admin.want(204, "", "DELETE", undo, nil)
		admin.want(404, "not_found", "DELETE", undo, nil)
	}
	if r := visitor.own("POST", "/cancel", b); r.status != 200 {
		t.Errorf("cancel: %d %s", r.status, r.body)
	}
	if got := staff.scan(ev, obj{"code": code(own[0].ID)}); got.Result != checkin.Cancelled {
		t.Errorf("cancelled ticket: %q", got.Result)
	}

	draft := admin.createEvent(org, "Draft")
	admin.want(409, "checkin_closed", "POST", path(draft)+"/check-ins", obj{"code": "x"})
}

// A cancellation and a check-in of the same ticket at the same moment must not both succeed.
func TestCheckInAgainstCancellation(t *testing.T) {
	e := newEnv(t)
	admin, visitor := e.user("admin@example.tn"), e.anonymous()
	ev := admin.publish(admin.createOrg("Org"), "Forum")
	seat := admin.createType(ev, ticketType("Seat", 100))
	for range 15 {
		b := visitor.mustBook(ev, booking(seat.ID, 1))
		id := visitor.ticketsOf(b)[0].ID
		var result checkin.Result
		var cancelled response
		var wg sync.WaitGroup
		wg.Go(func() { result = admin.scan(ev, obj{"code": code(id)}).Result })
		wg.Go(func() { cancelled = visitor.own("POST", "/cancel", b) })
		wg.Wait()
		entered := result == checkin.Accepted
		if entered == (cancelled.status == 200) || (!entered && result != checkin.Cancelled) {
			t.Fatalf("check-in %q and cancellation %d %s", result, cancelled.status, cancelled.body)
		}
	}
}

func TestExport(t *testing.T) {
	e := newEnv(t)
	admin, visitor := e.user("admin@example.tn"), e.anonymous()
	ev := admin.publish(admin.createOrg("Org"), "Forum")
	seat := admin.createType(ev, ticketType("Seat", 1000))
	in := booking(seat.ID, 2)
	in["items"].([]obj)[0]["names"] = []string{"=1+1", "Sami"}
	b := visitor.mustBook(ev, in)
	admin.scan(ev, obj{"code": code(visitor.ticketsOf(b)[0].ID)})
	// More bookings than one page of the export reads, some at the same instant.
	e.db.Exec(`INSERT INTO bookings (organization_id, event_id, reference, full_name, email, locale, idempotency_key, request_hash, created_at)
		SELECT organization_id, id, 'T' || g, 'Person ' || g, 'p@example.tn', 'fr', 'key-' || g, '', now() - (g / 10) * interval '1 minute'
		FROM events, generate_series(1, 1100) g WHERE id = ?`, ev.ID)
	e.db.Exec(`INSERT INTO tickets (booking_id, event_id, ticket_type_id, holder_name) SELECT id, event_id, ?, full_name FROM bookings WHERE reference LIKE 'T%'
		AND email = 'p@example.tn'`, seat.ID)

	sheet := func(query string) string {
		r := admin.want(200, "", "GET", path(ev)+"/bookings/export?locale=fr"+query, nil)
		if !strings.Contains(r.header.Get("Content-Disposition"), ev.Slug+".xlsx") {
			t.Errorf("headers: %v", r.header)
		}
		z, err := zip.NewReader(bytes.NewReader(r.body), int64(len(r.body)))
		if err != nil {
			t.Fatal(err)
		}
		f, err := z.Open("xl/worksheets/sheet1.xml")
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(f)
		return string(body)
	}
	all := sheet("")
	if n := strings.Count(all, "<row>"); n != 1103 {
		t.Errorf("%d rows, want 1103", n)
	}
	for _, want := range []string{"Référence", ">=1+1<", "Confirmée", ">Person 1<", ">Person 1100<"} {
		if !strings.Contains(all, want) {
			t.Errorf("%q is missing", want)
		}
	}
	if n := strings.Count(sheet("&attendance=in"), "<row>"); n != 3 {
		t.Errorf("%d rows with an entry, want 3", n)
	}
	if n := strings.Count(sheet("&q=nobody"), "<row>"); n != 1 {
		t.Errorf("%d rows for nobody, want the titles only", n)
	}
}

func TestStatistics(t *testing.T) {
	e := newEnv(t)
	admin, visitor := e.user("admin@example.tn"), e.anonymous()
	org := admin.createOrg("Org")
	ev, hidden := admin.publish(org, "Forum"), admin.publish(org, "Hidden")
	if r := admin.want(200, "", "GET", path(hidden)+"/statistics", nil); strings.Contains(string(r.body), "null,") && !strings.Contains(string(r.body), `"types":[]`) {
		t.Errorf("empty lists must be lists: %s", r.body)
	}
	if r := admin.setCapacity(ev, 200); r.status != 200 {
		t.Fatal(string(r.body))
	}
	seat, vip := admin.createType(ev, ticketType("Seat", 10)), admin.createType(ev, ticketType("VIP", 5))
	first := visitor.mustBook(ev, booking(seat.ID, 3))
	visitor.mustBook(ev, booking(vip.ID, 1))
	visitor.own("POST", "/cancel", visitor.mustBook(ev, booking(seat.ID, 2)))
	visitor.mustBook(hidden, booking(admin.createType(hidden, ticketType("Seat", 10)).ID, 1))
	admin.scan(ev, obj{"code": code(visitor.ticketsOf(first)[0].ID)})

	s := decode[reports.EventStats](t, admin.want(200, "", "GET", path(ev)+"/statistics?days=7", nil))
	if s.Capacity == nil || *s.Capacity != 200 || s.Bookings != 2 || s.CancelledBookings != 1 || s.Tickets != 4 || s.CheckedIn != 1 || len(s.Daily) != 7 || s.Daily[6].Tickets != 4 ||
		s.Daily[0].Tickets != 0 || len(s.Types) != 2 || s.Types[0].Tickets != 3 || s.Types[1].CheckedIn != 0 || len(s.Arrivals) != 1 || s.Arrivals[0].Arrivals != 1 {
		t.Errorf("event: %+v", s)
	}

	// The event ends: it moves from the upcoming ones to the past.
	o := decode[reports.OrganizationStats](t, admin.want(200, "", "GET", org+"/statistics", nil))
	if o.Events != 2 || o.Upcoming != 2 || o.Tickets != 5 || o.PastTickets != 0 || len(o.Daily) != 30 || o.Daily[29].Tickets != 5 || len(o.Next) != 2 || o.Next[0].Title[o.Next[0].DefaultLocale] == "" {
		t.Errorf("organization: %+v", o)
	}
	e.db.Exec("UPDATE events SET status = 'completed', starts_at = now() - interval '3 hours', ends_at = now() - interval '1 hour' WHERE id = ?", ev.ID)
	manager := e.join(admin, org, "manager@example.tn", rbac.EventManager)
	if o = decode[reports.OrganizationStats](t, manager.want(200, "", "GET", org+"/statistics", nil)); o.Events != 0 || o.Tickets != 0 || len(o.Next) != 0 || o.Daily[29].Tickets != 0 {
		t.Errorf("a manager without events sees: %+v", o)
	}
	admin.want(200, "", "PUT", path(hidden)+"/assignments", obj{"member_ids": []string{admin.memberID(org, "manager@example.tn")}})
	if o = decode[reports.OrganizationStats](t, manager.want(200, "", "GET", org+"/statistics", nil)); o.Events != 1 || o.Tickets != 1 {
		t.Errorf("a manager sees more than the assigned event: %+v", o)
	}
	if o = decode[reports.OrganizationStats](t, admin.want(200, "", "GET", org+"/statistics", nil)); o.Upcoming != 1 || o.PastTickets != 4 || o.PastCheckedIn != 1 || len(o.Past) != 1 {
		t.Errorf("after the event: %+v", o)
	}
}

func TestReminders(t *testing.T) {
	e := newEnv(t)
	admin, visitor := e.user("admin@example.tn"), e.anonymous()
	org := admin.createOrg("Org")
	soon, far, off := admin.publish(org, "Soon"), admin.publish(org, "Far"), admin.publish(org, "Off")
	for _, ev := range []events.Response{soon, far, off} {
		seat := admin.createType(ev, ticketType("Seat", 10))
		visitor.mustBook(ev, booking(seat.ID, 1))
		visitor.own("POST", "/cancel", visitor.mustBook(ev, booking(seat.ID, 1)))
	}
	admin.want(200, "", "PATCH", path(off)+"/status", obj{"status": "cancelled"})
	e.db.Exec("UPDATE bookings SET created_at = now() - interval '5 days'")
	visitor.mustBook(soon, booking(decode[[]obj](t, admin.want(200, "", "GET", path(soon)+"/ticket-types", nil))[0]["id"].(string), 1)) // too late for a reminder
	e.db.Exec("UPDATE events SET starts_at = ?, ends_at = ? WHERE id IN (?, ?)", time.Now().Add(20*time.Hour), time.Now().Add(30*time.Hour), soon.ID, off.ID)
	for i, want := range []int64{1, 0} {
		if n, err := e.bookings.PlanReminders(context.Background()); err != nil || n != want {
			t.Errorf("run %d: %d reminders, %v", i, n, err)
		}
	}
}
