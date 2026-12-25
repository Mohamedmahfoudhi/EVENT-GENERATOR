package app_test

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"instantevent/internal/modules/events"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/modules/website"
)

var eventStart = time.Now().UTC().Add(30 * 24 * time.Hour).Truncate(time.Hour)

func newEvent(title string) obj {
	return obj{"title": title, "default_locale": "fr", "category": "conference", "venue_type": "in_person",
		"starts_at": eventStart, "ends_at": eventStart.Add(8 * time.Hour), "time_zone": "Africa/Tunis"}
}

func eventDetails(title string) obj {
	return obj{"default_locale": "fr", "translations": obj{"fr": obj{"title": title, "summary": "Résumé"}, "ar": obj{"title": "مؤتمر"}},
		"category": "conference", "visibility": "public", "venue_type": "hybrid", "venue_name": "Cité de la culture",
		"venue_address": "Avenue Mohamed V", "venue_city": "Tunis", "online_url": "https://meet.example.tn/secret",
		"starts_at": eventStart, "ends_at": eventStart.Add(8 * time.Hour), "time_zone": "Africa/Tunis", "capacity": 100, "cover_image_id": nil}
}

func (c *client) createEvent(org, title string) events.Response {
	c.e.t.Helper()
	return decode[events.Response](c.e.t, c.want(201, "", "POST", org+"/events", newEvent(title)))
}

func path(e events.Response) string { return "/events/" + e.ID.String() }

// publish completes the details and publishes.
func (c *client) publish(org, title string) events.Response {
	c.e.t.Helper()
	e := c.createEvent(org, title)
	c.want(200, "", "PUT", path(e), eventDetails(title))
	return decode[events.Response](c.e.t, c.want(200, "", "PATCH", path(e)+"/status", obj{"status": "published"}))
}

func TestEventLifecycle(t *testing.T) {
	e := newEnv(t)
	c, visitor := e.user("a@example.tn"), e.anonymous()
	org := c.createOrg("Org")
	ev := c.createEvent(org, "Conférence IA Tunisie 2027")
	if ev.Slug != "conference-ia-tunisie-2027" || ev.Status != events.Draft || ev.PublicURL != appURL+"/e/"+ev.Slug {
		t.Fatalf("got %+v", ev)
	}
	page := "/public/events/" + ev.Slug
	visitor.want(404, "not_found", "GET", page, nil)
	c.want(200, "", "GET", path(ev)+"/preview", nil)

	r := c.want(409, "event_not_ready", "PATCH", path(ev)+"/status", obj{"status": "published"})
	if !strings.Contains(string(r.body), `"venue_name"`) {
		t.Errorf("missing fields are not listed: %s", r.body)
	}
	c.want(200, "", "PUT", path(ev), eventDetails("Conférence IA"))
	c.want(200, "", "PATCH", path(ev)+"/status", obj{"status": "published"})
	r = visitor.want(200, "", "GET", page, nil)
	if strings.Contains(string(r.body), "meet.example.tn") {
		t.Error("the online meeting link is public")
	}
	pub := decode[website.Response](t, r)
	if pub.Translations["ar"].Title != "مؤتمر" || pub.Organizer.Name != "Org" || !pub.Indexable {
		t.Errorf("got %+v", pub)
	}
	incomplete := eventDetails("Conférence IA")
	incomplete["venue_name"] = ""
	c.want(422, "validation_failed", "PUT", path(ev), incomplete)
	c.want(409, "event_not_draft", "DELETE", path(ev), nil)
	c.want(200, "", "PATCH", path(ev)+"/status", obj{"status": "closed"})
	visitor.want(200, "", "GET", page, nil)
	c.want(200, "", "PATCH", path(ev)+"/status", obj{"status": "published"})
	c.want(200, "", "PATCH", path(ev)+"/status", obj{"status": "cancelled"})
	pub = decode[website.Response](t, visitor.want(200, "", "GET", page, nil))
	if pub.Status != events.Cancelled || pub.Indexable {
		t.Errorf("cancelled event: %s, indexable %v", pub.Status, pub.Indexable)
	}
	c.want(409, "invalid_transition", "PATCH", path(ev)+"/status", obj{"status": "published"})
	c.want(409, "event_over", "PUT", path(ev), eventDetails("x"))
	draft := c.createEvent(org, "Draft")
	c.want(204, "", "DELETE", path(draft), nil)
	c.want(404, "not_found", "GET", path(draft), nil)
}

func TestEventValidation(t *testing.T) {
	e := newEnv(t)
	c := e.user("a@example.tn")
	org := c.createOrg("Org")
	for field, bad := range (obj{"title": " ", "category": "x", "time_zone": "Mars/Base", "ends_at": eventStart.Add(-time.Hour), "default_locale": "de"}) {
		in := newEvent("Event")
		in[field] = bad
		c.want(422, "validation_failed", "POST", org+"/events", in)
	}
	ev := c.createEvent(org, "Event")
	in := eventDetails("Event")
	in["default_locale"] = "en"
	c.want(422, "validation_failed", "PUT", path(ev), in) // no English translation
	in = eventDetails("Event")
	in["online_url"] = "javascript:alert(1)"
	c.want(422, "validation_failed", "PUT", path(ev), in)
	in = eventDetails("Event")
	in["cover_image_id"] = uuid.NewString()
	c.want(400, "unknown_image", "PUT", path(ev), in)
}

func TestSlugs(t *testing.T) {
	e := newEnv(t)
	c, visitor := e.user("a@example.tn"), e.anonymous()
	org := c.createOrg("Org")
	first := c.publish(org, "React Training")
	second := c.createEvent(org, "React Training")
	if first.Slug != "react-training" || !strings.HasPrefix(second.Slug, "react-training-") {
		t.Fatalf("slugs %q and %q", first.Slug, second.Slug)
	}
	check := func(slug string) events.SlugCheckResponse {
		return decode[events.SlugCheckResponse](t, c.want(200, "", "GET", path(second)+"/slug-check?slug="+slug, nil))
	}
	for slug, reason := range map[string]string{"react-training": "taken", "admin": "reserved", "A_b": "invalid", "free-slug": ""} {
		got := check(slug)
		if got.Reason != reason || got.Available != (reason == "") {
			t.Errorf("%s: %+v", slug, got)
		}
		if !got.Available && !check(got.Suggestion).Available {
			t.Errorf("%s: suggestion %q is not available", slug, got.Suggestion)
		}
	}
	c.want(409, "slug_taken", "PATCH", path(second)+"/slug", obj{"slug": "react-training"})
	c.want(422, "validation_failed", "PATCH", path(second)+"/slug", obj{"slug": "api"})
	c.want(200, "", "PATCH", path(first)+"/slug", obj{"slug": "react-tunisia"})
	pub := decode[website.Response](t, visitor.want(200, "", "GET", "/public/events/react-training", nil))
	if pub.Slug != "react-tunisia" {
		t.Errorf("the old address gives %q", pub.Slug)
	}
	c.want(409, "slug_taken", "PATCH", path(second)+"/slug", obj{"slug": "react-training"}) // still owned by the first
	c.want(200, "", "PATCH", path(first)+"/slug", obj{"slug": "react-training"})
}

func TestConcurrentEventsGetDistinctSlugs(t *testing.T) {
	e := newEnv(t)
	c := e.user("a@example.tn")
	org := c.createOrg("Org")
	slugs := make([]string, 12)
	var wg sync.WaitGroup
	for i := range slugs {
		wg.Go(func() {
			if r := c.do("POST", org+"/events", newEvent("Same Title")); r.status == 201 {
				slugs[i] = decode[events.Response](t, r).Slug
			} else {
				t.Errorf("%d %s", r.status, r.body)
			}
		})
	}
	wg.Wait()
	seen := map[string]bool{}
	for _, s := range slugs {
		if seen[s] {
			t.Errorf("duplicate slug %q", s)
		}
		seen[s] = true
	}
}

func TestVisibility(t *testing.T) {
	e := newEnv(t)
	c, visitor := e.user("a@example.tn"), e.anonymous()
	org := c.createOrg("Org")
	ev := c.publish(org, "Réunion")
	list := func() int {
		return len(decode[[]events.PublicSummary](t, visitor.want(200, "", "GET", "/public/events?q=réunion&category=conference", nil)))
	}
	if list() != 1 {
		t.Error("public event is not listed")
	}
	in := eventDetails("Réunion")
	in["visibility"] = "unlisted"
	c.want(200, "", "PUT", path(ev), in)
	if pub := decode[website.Response](t, visitor.want(200, "", "GET", "/public/events/"+ev.Slug, nil)); pub.Indexable || list() != 0 {
		t.Error("unlisted event can be found")
	}
	in["visibility"] = "private"
	got := decode[events.Response](t, c.want(200, "", "PUT", path(ev), in))
	visitor.want(404, "not_found", "GET", "/public/events/"+ev.Slug, nil)
	visitor.want(404, "not_found", "GET", "/public/events/"+ev.Slug+"?key=wrong", nil)
	_, link, _ := strings.Cut(got.PublicURL, "/e/")
	if !strings.Contains(link, "?key=") {
		t.Fatalf("no key in %q", got.PublicURL)
	}
	visitor.want(200, "", "GET", "/public/events/"+link, nil)
	e.db.Exec("UPDATE organizations SET status = 'suspended'")
	visitor.want(404, "not_found", "GET", "/public/events/"+link, nil)
}

func eventRoutes(id string) []route {
	e := "/events/" + id
	return []route{
		{"GET", e, nil, rbac.EventsView},
		{"PUT", e, eventDetails("Event"), rbac.EventsUpdate},
		{"PATCH", e + "/status", obj{"status": "published"}, rbac.EventsPublish},
		{"GET", e + "/public-url", nil, rbac.EventsView},
		{"GET", e + "/slug-check?slug=abc", nil, rbac.EventsSlug},
		{"PATCH", e + "/slug", obj{"slug": "new-slug"}, rbac.EventsSlug},
		{"GET", e + "/program", nil, rbac.EventsView},
		{"PUT", e + "/program", obj{"speakers": []obj{}, "sessions": []obj{}, "sponsors": []obj{}}, rbac.EventsUpdate},
		{"POST", e + "/images", nil, rbac.EventsUpdate},
		{"GET", e + "/assignments", nil, rbac.EventsView},
		{"PUT", e + "/assignments", obj{"member_ids": []string{}}, rbac.EventsAssign},
		{"GET", e + "/preview", nil, rbac.EventsView},
		{"GET", e + "/page", nil, rbac.EventsView},
		{"PUT", e + "/page", obj{"config": obj{}}, rbac.EventsUpdate},
		{"GET", e + "/ticket-types", nil, rbac.EventsView},
		{"POST", e + "/ticket-types", ticketType("Seat", 10), rbac.TicketsManage},
		{"PUT", e + "/ticket-types/:typeId", ticketType("Seat", 10), rbac.TicketsManage},
		{"DELETE", e + "/ticket-types/:typeId", nil, rbac.TicketsManage},
		{"GET", e + "/bookings", nil, rbac.BookingsView},
		{"POST", e + "/bookings/:bookingId/cancel", nil, rbac.BookingsManage},
		{"POST", e + "/bookings/:bookingId/resend", nil, rbac.BookingsManage},
		{"GET", e + "/bookings/export", nil, rbac.BookingsView},
		{"GET", e + "/check-ins", nil, rbac.CheckinScan},
		{"POST", e + "/check-ins", obj{"code": "x"}, rbac.CheckinScan},
		{"GET", e + "/check-ins/search?q=a", nil, rbac.CheckinScan},
		{"DELETE", e + "/check-ins/:ticketId", nil, rbac.CheckinUndo},
		{"GET", e + "/statistics", nil, rbac.ReportsView},
		{"DELETE", e, nil, rbac.EventsDelete},
	}
}

func TestEventRoutesAreAllListed(t *testing.T) {
	e := newEnv(t)
	listed := map[string]bool{}
	for _, r := range eventRoutes(":eventId") {
		p, _, _ := strings.Cut(r.path, "?")
		listed[r.method+" /api/v1"+p] = true
	}
	for _, r := range e.router.Routes() {
		if strings.Contains(r.Path, ":eventId") && !listed[r.Method+" "+r.Path] {
			t.Errorf("%s %s is missing from the isolation and permission tests", r.Method, r.Path)
		}
	}
}

func TestEventIsolationAndPermissions(t *testing.T) {
	granted := map[rbac.RoleKey][]rbac.Permission{
		rbac.EventManager: {rbac.EventsView, rbac.EventsUpdate, rbac.EventsPublish, rbac.EventsDelete,
			rbac.TicketsManage, rbac.BookingsView, rbac.BookingsManage,
			rbac.CheckinScan, rbac.CheckinUndo, rbac.ReportsView},
		rbac.EventStaff: {rbac.EventsView, rbac.CheckinScan},
	}
	e := newEnv(t)
	admin, stranger := e.user("admin@example.tn"), e.user("stranger@example.tn")
	stranger.createOrg("Other")
	org := admin.createOrg("Org")
	for role, perms := range granted {
		ev := admin.createEvent(org, "Event")
		email := string(role) + "@example.tn"
		c := e.join(admin, org, email, role)
		routes := eventRoutes(ev.ID.String())
		for _, r := range routes {
			if got := stranger.do(r.method, r.path, r.body); got.status != 404 {
				t.Errorf("stranger %s %s: %d", r.method, r.path, got.status)
			}
			if got := e.anonymous().do(r.method, r.path, r.body); got.status != 401 {
				t.Errorf("anonymous %s %s: %d", r.method, r.path, got.status)
			}
			if got := c.do(r.method, r.path, r.body); got.status != 404 {
				t.Errorf("unassigned %s %s %s: %d", role, r.method, r.path, got.status)
			}
		}
		if n := len(decode[[]events.Response](t, c.want(200, "", "GET", org+"/events", nil))); n != 0 {
			t.Errorf("unassigned %s sees %d events", role, n)
		}
		admin.want(200, "", "PUT", path(ev)+"/assignments", obj{"member_ids": []string{admin.memberID(org, email)}})
		if n := len(decode[[]events.Response](t, c.want(200, "", "GET", org+"/events", nil))); n != 1 {
			t.Errorf("assigned %s sees %d events", role, n)
		}
		access := rbac.Access{Permissions: perms}
		for _, r := range routes {
			got := c.do(r.method, r.path, r.body)
			if allowed := got.status != 403; allowed != access.Can(r.permission) {
				t.Errorf("%s %s %s: %d %s", role, r.method, r.path, got.status, got.body)
			}
		}
	}
	ev := admin.createEvent(org, "Event")
	admin.want(400, "unknown_member", "PUT", path(ev)+"/assignments", obj{"member_ids": []string{uuid.NewString()}})
}

func TestManagersKeepTheEventsTheyCreate(t *testing.T) {
	e := newEnv(t)
	admin := e.user("admin@example.tn")
	org := admin.createOrg("Org")
	c := e.join(admin, org, "m@example.tn", rbac.EventManager)
	c.want(200, "", "GET", path(c.createEvent(org, "Mine")), nil)
}

func TestProgramAndImages(t *testing.T) {
	e := newEnv(t)
	c := e.user("a@example.tn")
	org := c.createOrg("Org")
	ev, other := c.createEvent(org, "Event"), c.createEvent(org, "Other")
	var img bytes.Buffer
	_ = png.Encode(&img, image.NewGray(image.Rect(0, 0, 30, 30)))
	photo := decode[events.ImageResponse](t, c.upload("POST", path(ev)+"/images", img.Bytes()))
	unused := decode[events.ImageResponse](t, c.upload("POST", path(ev)+"/images", img.Bytes()))
	e.anonymous().want(200, "", "GET", strings.TrimPrefix(photo.URL, "/api/v1"), nil)

	program := obj{
		"speakers": []obj{{"name": "Leila", "headline": obj{"fr": "Chercheuse"}, "photo_id": photo.ID}, {"name": "Sami"}},
		"sessions": []obj{
			{"title": obj{"fr": "Après-midi"}, "starts_at": eventStart.Add(4 * time.Hour), "ends_at": eventStart.Add(5 * time.Hour), "speakers": []int{1, 0}},
			{"title": obj{"fr": "Ouverture", "ar": "الافتتاح"}, "starts_at": eventStart, "ends_at": eventStart.Add(time.Hour), "speakers": []int{0}},
		},
		"sponsors": []obj{{"name": "ATIC", "website": "https://atic.tn"}},
	}
	for range 2 { // replacing must be repeatable
		got := decode[events.ProgramResponse](t, c.want(200, "", "PUT", path(ev)+"/program", program))
		if len(got.Speakers) != 2 || got.Speakers[0].Photo == nil || got.Sessions[0].Title["ar"] != "الافتتاح" ||
			len(got.Sessions[1].Speakers) != 2 || got.Sponsors[0].Name != "ATIC" {
			t.Fatalf("got %+v", got)
		}
	}
	c.want(400, "unknown_image", "PUT", path(other)+"/program", program)
	for _, bad := range []obj{
		{"sessions": []obj{{"title": obj{"fr": "x"}, "starts_at": eventStart, "ends_at": eventStart.Add(time.Hour), "speakers": []int{0}}}},
		{"sessions": []obj{{"title": obj{"de": "x"}, "starts_at": eventStart, "ends_at": eventStart.Add(time.Hour)}}},
		{"sessions": []obj{{"title": obj{"fr": " "}, "starts_at": eventStart, "ends_at": eventStart.Add(time.Hour)}}},
		{"speakers": []obj{{"name": ""}}},
	} {
		c.want(422, "validation_failed", "PUT", path(ev)+"/program", bad)
	}

	// Old unused uploads disappear, used ones stay.
	e.db.Exec("UPDATE event_images SET created_at = now() - interval '2 days'")
	n, err := e.events.PurgeUnusedImages(context.Background())
	if err != nil || n != 1 {
		t.Fatalf("purged %d, err %v", n, err)
	}
	e.anonymous().want(404, "not_found", "GET", strings.TrimPrefix(unused.URL, "/api/v1"), nil)
	e.anonymous().want(200, "", "GET", strings.TrimPrefix(photo.URL, "/api/v1"), nil)
}

func TestEndedEventsAreCompleted(t *testing.T) {
	e := newEnv(t)
	c := e.user("a@example.tn")
	org := c.createOrg("Org")
	past, future, draft := c.publish(org, "Past"), c.publish(org, "Future"), c.createEvent(org, "Draft")
	e.db.Exec("UPDATE events SET starts_at = now() - interval '2 days', ends_at = now() - interval '1 day' WHERE id IN ?", []uuid.UUID{past.ID, draft.ID})
	if n, err := events.NewRepository(e.db).CompleteEnded(context.Background(), time.Now()); err != nil || n != 1 {
		t.Fatalf("completed %d, err %v", n, err)
	}
	if s := decode[events.Response](t, c.want(200, "", "GET", path(past), nil)).Status; s != events.Completed {
		t.Errorf("past event is %s", s)
	}
	if s := decode[events.Response](t, c.want(200, "", "GET", path(future), nil)).Status; s != events.Published {
		t.Errorf("future event is %s", s)
	}
}
