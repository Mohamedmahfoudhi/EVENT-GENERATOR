package app_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"instantevent/internal/modules/bookings"
	"instantevent/internal/modules/events"
	"instantevent/internal/modules/notifications"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/modules/tickets"
	"instantevent/internal/modules/website"
	"instantevent/internal/platform/mailer"
)

func ticketType(name string, quantity int) obj {
	return obj{"category": "standard", "name": obj{"en": name}, "quantity": quantity, "max_per_booking": 5, "active": true}
}

func (c *client) createType(ev events.Response, in obj) tickets.Response {
	c.e.t.Helper()
	return decode[tickets.Response](c.e.t, c.want(201, "", "POST", path(ev)+"/ticket-types", in))
}

func booking(typeID any, quantity int) obj {
	return obj{"items": []obj{{"ticket_type_id": typeID, "quantity": quantity}}, "full_name": "Amira Ben Salah",
		"email": "Amira@Example.tn", "locale": "fr"}
}

func (c *client) book(ev events.Response, key string, in obj) response {
	c.e.t.Helper()
	req := c.request("POST", "/public/events/"+ev.Slug+"/bookings", in)
	req.Header.Set("Idempotency-Key", key)
	return c.send(req)
}

func (c *client) mustBook(ev events.Response, in obj) bookings.CreatedResponse {
	c.e.t.Helper()
	r := c.book(ev, uuid.NewString(), in)
	if r.status != 201 {
		c.e.t.Fatalf("booking refused: %d %s", r.status, r.body)
	}
	return decode[bookings.CreatedResponse](c.e.t, r)
}

func (c *client) refuse(status int, code string, ev events.Response, in obj) {
	c.e.t.Helper()
	if r := c.book(ev, uuid.NewString(), in); r.status != status || r.code() != code {
		c.e.t.Fatalf("got %d %q, want %d %q: %s", r.status, r.code(), status, code, r.body)
	}
}

func (c *client) own(method, suffix string, b bookings.CreatedResponse) response {
	c.e.t.Helper()
	req := c.request(method, "/public/bookings/"+b.Reference+suffix, nil)
	req.Header.Set("Booking-Token", b.Token)
	return c.send(req)
}

func (c *client) setCapacity(ev events.Response, capacity int) response {
	c.e.t.Helper()
	in := eventDetails("Forum")
	in["capacity"] = capacity
	return c.do("PUT", path(ev), in)
}

func (e *env) count(query string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.db.Raw(query, args...).Scan(&n).Error; err != nil {
		e.t.Fatal(err)
	}
	return n
}

func TestBookingFromStartToCancellation(t *testing.T) {
	e := newEnv(t)
	admin := e.user("admin@example.tn")
	ev := admin.publish(admin.createOrg("Org"), "Forum")
	seat := admin.createType(ev, ticketType("Seat", 10))
	visitor := e.anonymous()

	page := decode[website.Response](t, visitor.want(200, "", "GET", "/public/events/"+ev.Slug, nil))
	if len(page.Tickets) != 1 || page.Tickets[0].Max != 5 || page.Tickets[0].Status != tickets.Available {
		t.Fatalf("wrong tickets on the page: %+v", page.Tickets)
	}

	in := booking(seat.ID, 2)
	in["items"].([]obj)[0]["names"] = []string{"", " Sami "}
	b := visitor.mustBook(ev, in)
	own := decode[bookings.ParticipantResponse](t, visitor.own("GET", "", b))
	if own.Email != "amira@example.tn" || len(own.Tickets) != 2 || own.Tickets[0].HolderName != "Amira Ben Salah" ||
		own.Tickets[1].HolderName != "Sami" || !own.CanCancel || !strings.HasPrefix(own.Tickets[0].QR, "data:image/png;base64,") ||
		own.Tickets[0].QR == own.Tickets[1].QR {
		t.Fatalf("wrong booking: %+v", own)
	}
	for name, bad := range map[string]bookings.CreatedResponse{"no token": {Reference: b.Reference}, "wrong token": {Reference: b.Reference, Token: "x" + b.Token[1:]},
		"unknown reference": {Reference: "AAAAAAAA", Token: b.Token}} {
		if bad.Token != b.Token || bad.Reference != b.Reference {
			if r := visitor.own("GET", "", bad); r.status != 404 {
				t.Errorf("%s: got %d", name, r.status)
			}
			if r := visitor.own("POST", "/cancel", bad); r.status != 404 {
				t.Errorf("%s: cancel got %d", name, r.status)
			}
		}
	}

	if n := e.count("SELECT seats_reserved FROM events WHERE id = ?", ev.ID); n != 2 {
		t.Errorf("%d seats reserved, want 2", n)
	}
	admin.want(409, "ticket_type_used", "DELETE", path(ev)+"/ticket-types/"+seat.ID.String(), nil)
	admin.want(422, "validation_failed", "PUT", path(ev)+"/ticket-types/"+seat.ID.String(), ticketType("Seat", 1))
	if r := admin.setCapacity(ev, 1); r.status != 422 {
		t.Errorf("capacity below the reserved seats: got %d", r.status)
	}

	for range 2 { // cancelling again changes nothing
		own = decode[bookings.ParticipantResponse](t, visitor.own("POST", "/cancel", b))
		if own.Status != bookings.Cancelled || own.CanCancel || own.Tickets[0].QR != "" {
			t.Fatalf("not cancelled: %+v", own)
		}
	}
	if n := e.count("SELECT seats_reserved + (SELECT reserved FROM ticket_types WHERE event_id = events.id) FROM events WHERE id = ?", ev.ID); n != 0 {
		t.Errorf("%d places were not given back", n)
	}
}

// Many people want the last places at the same moment. Exactly the available number is sold.
func TestConcurrentBookingsNeverOversell(t *testing.T) {
	for name, limits := range map[string]struct{ quantity, capacity, want int }{
		"stock of the type":     {7, 100, 7},
		"capacity of the event": {100, 5, 5},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			admin := e.user("admin@example.tn")
			ev := admin.publish(admin.createOrg("Org"), "Forum")
			if r := admin.setCapacity(ev, limits.capacity); r.status != 200 {
				t.Fatalf("capacity: %s", r.body)
			}
			// Two types share the capacity, so locking one type would not be enough.
			types := []tickets.Response{admin.createType(ev, ticketType("A", limits.quantity)), admin.createType(ev, ticketType("B", limits.quantity))}
			if limits.quantity < limits.capacity {
				types[1] = types[0]
			}
			visitors := make([]*client, 40)
			for i := range visitors {
				visitors[i] = e.anonymous()
			}
			var sold, refused atomic.Int32
			var wg sync.WaitGroup
			start := make(chan struct{})
			for i, v := range visitors {
				wg.Go(func() {
					in := booking(types[i%2].ID, 1)
					in["email"] = fmt.Sprintf("visitor%d@example.tn", i)
					<-start
					switch r := v.book(ev, uuid.NewString(), in); {
					case r.status == 201:
						sold.Add(1)
					case r.code() == "sold_out" || r.code() == "event_full":
						refused.Add(1)
					default:
						t.Errorf("unexpected answer %d %s", r.status, r.body)
					}
				})
			}
			close(start)
			wg.Wait()
			if int(sold.Load()) != limits.want || int(sold.Load()+refused.Load()) != len(visitors) {
				t.Errorf("sold %d, refused %d, want %d sold", sold.Load(), refused.Load(), limits.want)
			}
			if n := e.count("SELECT count(*) FROM tickets WHERE event_id = ?", ev.ID); n != limits.want {
				t.Errorf("%d tickets issued, want %d", n, limits.want)
			}
			if n := e.count("SELECT seats_reserved FROM events WHERE id = ?", ev.ID); n != limits.want {
				t.Errorf("%d seats counted, want %d", n, limits.want)
			}
		})
	}
}

func TestRepeatedBookingRequestBooksOnce(t *testing.T) {
	e := newEnv(t)
	admin := e.user("admin@example.tn")
	ev := admin.publish(admin.createOrg("Org"), "Forum")
	seat := admin.createType(ev, ticketType("Seat", 10))
	visitor, key := e.anonymous(), uuid.NewString()

	answers := make([]string, 8)
	var wg sync.WaitGroup
	for i := range answers {
		wg.Go(func() {
			r := visitor.book(ev, key, booking(seat.ID, 2))
			if r.status != 201 {
				t.Errorf("got %d %s", r.status, r.body)
			}
			answers[i] = string(r.body)
		})
	}
	wg.Wait()
	for _, a := range answers {
		if a != answers[0] {
			t.Errorf("different answers: %s and %s", a, answers[0])
		}
	}
	if n := e.count("SELECT count(*) FROM tickets WHERE event_id = ?", ev.ID); n != 2 {
		t.Errorf("%d tickets, want 2", n)
	}
	if n := e.count("SELECT count(*) FROM notifications"); n != 1 {
		t.Errorf("%d emails planned, want 1", n)
	}
	if r := visitor.book(ev, key, booking(seat.ID, 1)); r.code() != "idempotency_conflict" {
		t.Errorf("reused key: got %d %q", r.status, r.code())
	}
	if r := visitor.book(ev, "short", booking(seat.ID, 1)); r.code() != "idempotency_key_required" {
		t.Errorf("short key: got %d %q", r.status, r.code())
	}
}

func TestBookingRules(t *testing.T) {
	e := newEnv(t)
	admin, visitor := e.user("admin@example.tn"), e.anonymous()
	org := admin.createOrg("Org")
	ev, other := admin.publish(org, "Forum"), admin.publish(org, "Other")
	soon, before := time.Now().Add(time.Hour), time.Now().Add(-time.Hour)

	seat := admin.createType(ev, ticketType("Seat", 3))
	foreign := admin.createType(other, ticketType("Seat", 3))
	later, past, hidden := ticketType("Later", 5), ticketType("Past", 5), ticketType("Hidden", 5)
	later["sales_start_at"], past["sales_end_at"], hidden["active"] = soon, before, false
	invite := ticketType("Guests", 5)
	invite["category"] = "invitation"
	guests := admin.createType(ev, invite)

	visitor.refuse(400, "unknown_ticket_type", ev, booking(foreign.ID, 1))
	visitor.refuse(400, "unknown_ticket_type", ev, booking(admin.createType(ev, hidden).ID, 1))
	visitor.refuse(409, "sales_closed", ev, booking(admin.createType(ev, later).ID, 1))
	visitor.refuse(409, "sales_closed", ev, booking(admin.createType(ev, past).ID, 1))
	visitor.refuse(409, "sold_out", ev, booking(seat.ID, 4))
	visitor.refuse(422, "validation_failed", ev, booking(seat.ID, 0))
	twice := booking(seat.ID, 1)
	twice["items"] = append(twice["items"].([]obj), twice["items"].([]obj)[0])
	visitor.refuse(400, "unknown_ticket_type", ev, twice)
	many := ticketType("Many", 50)
	visitor.refuse(422, "validation_failed", ev, booking(admin.createType(ev, many).ID, 6))

	// Invitation tickets need the code of their link, to be seen and to be booked.
	visitor.refuse(400, "unknown_ticket_type", ev, booking(guests.ID, 1))
	_, code, _ := strings.Cut(guests.InvitationURL, "invite=")
	names := func(query string) (out []string) {
		page := decode[website.Response](t, visitor.want(200, "", "GET", "/public/events/"+ev.Slug+query, nil))
		for _, k := range page.Tickets {
			out = append(out, k.Name["en"])
		}
		return out
	}
	if got := names(""); strings.Join(got, ",") != "Seat,Later,Past,Many" {
		t.Errorf("visible tickets: %v", got)
	}
	if got := names("?invite=" + code); len(got) != 5 {
		t.Errorf("visible with the invitation: %v", got)
	}
	in := booking(guests.ID, 1)
	in["invite"] = code
	visitor.mustBook(ev, in)

	// The database itself refuses a price in this version.
	if err := e.db.Exec("UPDATE ticket_types SET price_millimes = 1000 WHERE id = ?", seat.ID).Error; err == nil {
		t.Error("a paid ticket type was stored")
	}

	draft := admin.createEvent(org, "Draft")
	visitor.refuse(404, "not_found", draft, booking(admin.createType(draft, ticketType("Seat", 3)).ID, 1))
	admin.want(200, "", "PATCH", path(ev)+"/status", obj{"status": "closed"})
	visitor.refuse(409, "registrations_closed", ev, booking(seat.ID, 1))
}

// Every booking sends an email, so nobody can use the form to flood somebody else.
func TestOneAddressCannotBookWithoutEnd(t *testing.T) {
	e := newEnv(t)
	admin := e.user("admin@example.tn")
	ev := admin.publish(admin.createOrg("Org"), "Forum")
	seat := admin.createType(ev, ticketType("Seat", 100))
	for range 20 {
		e.anonymous().mustBook(ev, booking(seat.ID, 1))
	}
	in := booking(seat.ID, 1)
	in["email"] = "amira@example.TN"
	e.anonymous().refuse(429, "rate_limited", ev, in)
	in["email"] = "sami@example.tn"
	e.anonymous().mustBook(ev, in)
}

func TestPrivateEventNeedsItsKeyToBook(t *testing.T) {
	e := newEnv(t)
	admin, visitor := e.user("admin@example.tn"), e.anonymous()
	ev := admin.createEvent(admin.createOrg("Org"), "Board")
	in := eventDetails("Board")
	in["visibility"] = "private"
	admin.want(200, "", "PUT", path(ev), in)
	admin.want(200, "", "PATCH", path(ev)+"/status", obj{"status": "published"})
	seat := admin.createType(ev, ticketType("Seat", 3))
	visitor.refuse(404, "not_found", ev, booking(seat.ID, 1))
	url := decode[events.PublicURLResponse](t, admin.want(200, "", "GET", path(ev)+"/public-url", nil)).URL
	_, key, _ := strings.Cut(url, "key=")
	with := booking(seat.ID, 1)
	with["key"] = key
	visitor.mustBook(ev, with)
}

func TestOrganizerManagesRegistrations(t *testing.T) {
	e := newEnv(t)
	admin, visitor := e.user("admin@example.tn"), e.anonymous()
	org := admin.createOrg("Org")
	ev, other := admin.publish(org, "Forum"), admin.publish(org, "Other")
	seat := admin.createType(ev, ticketType("Seat", 10))
	first := visitor.mustBook(ev, booking(seat.ID, 1))
	second := booking(seat.ID, 1)
	second["full_name"], second["email"] = "100% Sami", "sami@example.tn"
	visitor.mustBook(ev, second)

	list := func(query string) []bookings.Response {
		return decode[[]bookings.Response](t, admin.want(200, "", "GET", path(ev)+"/bookings"+query, nil))
	}
	for query, want := range map[string]int{"": 2, "?q=amira": 1, "?q=100%25": 1, "?q=" + first.Reference: 1, "?q=nobody": 0,
		"?status=cancelled": 0, "?ticket_type=" + seat.ID.String(): 2, "?ticket_type=" + uuid.NewString(): 0} {
		if got := list(query); len(got) != want {
			t.Errorf("%q: %d registrations, want %d", query, len(got), want)
		}
	}
	id := list("?q=amira")[0].ID.String()
	// The event of the address decides, so a booking cannot be reached through another event.
	admin.want(404, "not_found", "POST", path(other)+"/bookings/"+id+"/cancel", nil)
	admin.want(404, "not_found", "POST", path(other)+"/bookings/"+id+"/resend", nil)
	admin.want(204, "", "POST", path(ev)+"/bookings/"+id+"/resend", nil)
	admin.want(200, "", "POST", path(ev)+"/bookings/"+id+"/cancel", nil)
	admin.want(409, "booking_cancelled", "POST", path(ev)+"/bookings/"+id+"/resend", nil)
	if got := list("?status=cancelled"); len(got) != 1 || *got[0].CancelledBy != bookings.ByOrganizer {
		t.Errorf("cancelled: %+v", got)
	}
	staff := e.join(admin, org, "staff@example.tn", rbac.EventStaff)
	admin.want(200, "", "PUT", path(ev)+"/assignments", obj{"member_ids": []string{admin.memberID(org, "staff@example.tn")}})
	staff.want(403, "forbidden", "POST", path(ev)+"/ticket-types", ticketType("X", 1))
}

type fakeSMTP struct {
	mu   sync.Mutex
	sent []mailer.Message
	fail bool
}

func (f *fakeSMTP) Send(_ context.Context, m mailer.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail {
		return errors.New("the mail server is down")
	}
	f.sent = append(f.sent, m)
	return nil
}

func TestNotificationsAreDeliveredOnce(t *testing.T) {
	e := newEnv(t)
	admin, visitor := e.user("admin@example.tn"), e.anonymous()
	ev := admin.publish(admin.createOrg("Org"), "Forum")
	seat := admin.createType(ev, ticketType("Seat", 50))
	smtp := &fakeSMTP{fail: true}
	renderer, err := notifications.NewRenderer(appURL)
	if err != nil {
		t.Fatal(err)
	}
	deliverer := notifications.NewDeliverer(e.db, e.bookings, renderer, smtp)
	run := func() {
		t.Helper()
		var wg sync.WaitGroup
		for range 3 { // several workers at once
			wg.Go(func() {
				if _, err := deliverer.Run(context.Background()); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait()
	}
	b := visitor.mustBook(ev, booking(seat.ID, 2))
	run()
	if n := e.count("SELECT count(*) FROM notifications WHERE status = 'pending' AND attempts = 1 AND next_attempt_at > now()"); n != 1 {
		t.Fatal("a failed email must wait for its next attempt")
	}
	smtp.fail = false
	e.db.Exec("UPDATE notifications SET next_attempt_at = now()")
	run()
	run()
	if len(smtp.sent) != 1 {
		t.Fatalf("%d emails sent, want 1", len(smtp.sent))
	}
	m := smtp.sent[0]
	if m.To != "amira@example.tn" || len(m.Images) != 2 || !strings.Contains(m.Text, appURL+"/booking/"+b.Reference+"?token="+b.Token) ||
		!strings.Contains(m.Subject, "Vos billets") {
		t.Errorf("wrong email: %q %d images\n%s", m.Subject, len(m.Images), m.Text)
	}

	// A booking cancelled before the confirmation left only gets the cancellation.
	smtp.sent = nil
	visitor.own("POST", "/cancel", visitor.mustBook(ev, booking(seat.ID, 1)))
	run()
	if len(smtp.sent) != 1 || !strings.Contains(smtp.sent[0].Subject, "annulée") || len(smtp.sent[0].Images) != 0 {
		t.Errorf("wrong emails after a cancellation: %+v", smtp.sent)
	}

	// Cancelling the event tells those who are still registered, once.
	smtp.sent = nil
	admin.want(200, "", "PATCH", path(ev)+"/status", obj{"status": "cancelled"})
	run()
	if len(smtp.sent) != 1 || !strings.Contains(smtp.sent[0].Subject, "est annulé") {
		t.Errorf("wrong emails after the event was cancelled: %+v", smtp.sent)
	}
	if own := decode[bookings.ParticipantResponse](t, visitor.own("GET", "", b)); own.CanCancel || own.Tickets[0].QR != "" {
		t.Error("the tickets of a cancelled event still work")
	}
}
