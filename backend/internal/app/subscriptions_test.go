package app_test

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"instantevent/internal/modules/admin"
	"instantevent/internal/modules/auth"
	"instantevent/internal/modules/events"
	"instantevent/internal/modules/notifications"
	"instantevent/internal/modules/reports"
	"instantevent/internal/modules/settings"
	"instantevent/internal/modules/subscriptions"
	"instantevent/internal/modules/tickets"
	"instantevent/internal/modules/website"
	"instantevent/internal/testutil"
)

func plan(name string, limits obj) obj {
	in := obj{"name": obj{"en": name}, "description": obj{}, "price_millimes": nil, "max_published_events": nil, "max_members": nil,
		"max_registrations": nil, "max_storage_mb": nil, "custom_branding": false, "analytics": false, "position": 5, "active": true, "is_default": false}
	for k, v := range limits {
		in[k] = v
	}
	return in
}

func (c *client) newPlan(in obj) subscriptions.Plan {
	c.e.t.Helper()
	return decode[subscriptions.Plan](c.e.t, c.want(201, "", "POST", "/admin/plans", in))
}

func (c *client) activate(org string, p subscriptions.Plan, endsAt any) subscriptions.Overview {
	c.e.t.Helper()
	return decode[subscriptions.Overview](c.e.t, c.want(200, "", "PUT", "/admin"+org+"/subscription", obj{"plan_id": p.ID, "ends_at": endsAt, "note": "Virement 42"}))
}

func (c *client) subscription(org string) subscriptions.Overview {
	c.e.t.Helper()
	return decode[subscriptions.Overview](c.e.t, c.want(200, "", "GET", org+"/subscription", nil))
}

func (e *env) defaultPlan(root *client) subscriptions.Plan {
	e.t.Helper()
	list := decode[[]subscriptions.Plan](e.t, root.want(200, "", "GET", "/admin/plans", nil))
	return list[slices.IndexFunc(list, func(p subscriptions.Plan) bool { return p.IsDefault })]
}

func TestPlanLimits(t *testing.T) {
	e := newEnv(t)
	owner, root := e.user("owner@example.tn"), e.superAdmin("root@example.tn")
	org := owner.createOrg("Org")
	small := root.newPlan(plan("Small", obj{"max_published_events": 1, "max_members": 2, "max_registrations": 3, "max_storage_mb": 1}))
	root.activate(org, small, nil)

	ev := owner.publish(org, "First")
	t.Run("published events", func(t *testing.T) {
		second := owner.createEvent(org, "Second") // drafts are free
		owner.want(200, "", "PUT", path(second), eventDetails("Second"))
		owner.want(409, "plan_events", "PATCH", path(second)+"/status", obj{"status": "published"})
		// Closing and opening again does not need another place, and does not free one.
		owner.want(200, "", "PATCH", path(ev)+"/status", obj{"status": "closed"})
		owner.want(409, "plan_events", "PATCH", path(second)+"/status", obj{"status": "published"})
		owner.want(200, "", "PATCH", path(ev)+"/status", obj{"status": "published"})
	})
	t.Run("team", func(t *testing.T) {
		invite := func(email string) obj { return obj{"email": email, "role": "event_staff"} }
		owner.want(201, "", "POST", org+"/invitations", invite("one@example.tn"))
		token := obj{"token": testutil.Token(t, e.mail.Last(t, "one@example.tn"))}
		owner.want(409, "plan_members", "POST", org+"/invitations", invite("two@example.tn"))
		// An invitation sent before the plan became smaller cannot get around it.
		tiny := plan("Small", obj{"max_published_events": 1, "max_members": 1, "max_registrations": 3, "max_storage_mb": 1})
		root.want(200, "", "PUT", "/admin/plans/"+small.ID.String(), tiny)
		guest := e.user("one@example.tn")
		guest.want(409, "plan_members", "POST", "/invitations/accept", token)
		tiny["max_members"] = 2
		root.want(200, "", "PUT", "/admin/plans/"+small.ID.String(), tiny)
		guest.want(200, "", "POST", "/invitations/accept", token)
	})
	t.Run("registrations", func(t *testing.T) {
		k := owner.createType(ev, ticketType("Entry", 50))
		visitor := e.anonymous()
		shown := func() tickets.Public {
			return decode[website.Response](t, visitor.want(200, "", "GET", "/public/events/"+ev.Slug, nil)).Tickets[0]
		}
		if got := shown(); got.Max != 3 {
			t.Errorf("the page offers %d tickets", got.Max)
		}
		visitor.refuse(409, "event_full", ev, booking(k.ID, 4))
		b := visitor.mustBook(ev, booking(k.ID, 3))
		if got := shown(); got.Status != tickets.SoldOut {
			t.Errorf("the page shows %s", got.Status)
		}
		visitor.refuse(409, "event_full", ev, booking(k.ID, 1))
		// The organization goes to a larger plan, so sales open again without touching the event.
		root.activate(org, root.newPlan(plan("Large", obj{"max_registrations": 4})), nil)
		visitor.mustBook(ev, booking(k.ID, 1))
		// Back to the small plan: nothing is taken away, but nothing can be added.
		root.activate(org, small, nil)
		visitor.refuse(409, "event_full", ev, booking(k.ID, 1))
		if r := visitor.own("GET", "", b); r.status != 200 {
			t.Errorf("an existing booking answered %d", r.status)
		}
	})
	t.Run("storage", func(t *testing.T) {
		e.db.Exec("UPDATE event_images SET size_bytes = 1")
		if r := owner.upload("POST", path(ev)+"/images", pngImage(t, 40)); r.status != 201 {
			t.Fatalf("upload: %d %s", r.status, r.body)
		}
		files := e.files.Len()
		e.db.Exec("UPDATE event_images SET size_bytes = 1000000")
		if r := owner.upload("POST", path(ev)+"/images", pngImage(t, 40)); r.code() != "plan_storage" {
			t.Errorf("upload: %d %s", r.status, r.body)
		}
		if e.files.Len() != files {
			t.Error("a refused image stayed in storage")
		}
	})
	t.Run("statistics and branding", func(t *testing.T) {
		owner.want(403, "plan_analytics", "GET", org+"/statistics", nil)
		owner.want(403, "plan_analytics", "GET", path(ev)+"/statistics", nil)
		page := func() website.Response {
			return decode[website.Response](t, e.anonymous().want(200, "", "GET", "/public/events/"+ev.Slug, nil))
		}
		if !page().Credit {
			t.Error("the credit line is missing")
		}
		root.activate(org, root.newPlan(plan("Full", obj{"analytics": true, "custom_branding": true})), nil)
		owner.want(200, "", "GET", org+"/statistics", nil)
		if page().Credit {
			t.Error("the credit line is still there")
		}
	})
	u := owner.subscription(org).Usage
	if u.PublishedEvents != 1 || u.Members != 2 || u.Registrations != 4 || u.StorageBytes < 1_000_000 {
		t.Errorf("usage %+v", u)
	}
}

func pngImage(t *testing.T, side int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, side, side))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestPlanLimitsHoldUnderConcurrency(t *testing.T) {
	e := newEnv(t)
	owner, root := e.user("owner@example.tn"), e.superAdmin("root@example.tn")
	org := owner.createOrg("Org")
	root.activate(org, root.newPlan(plan("Small", obj{"max_published_events": 2, "max_members": 3})), nil)
	var drafts []events.Response
	for _, title := range []string{"A", "B", "C", "D", "E", "F"} {
		ev := owner.createEvent(org, title)
		owner.want(200, "", "PUT", path(ev), eventDetails(title))
		drafts = append(drafts, ev)
	}
	var wg sync.WaitGroup
	statuses := make(chan int, 2*len(drafts))
	for i, ev := range drafts {
		wg.Go(func() { statuses <- owner.do("PATCH", path(ev)+"/status", obj{"status": "published"}).status })
		wg.Go(func() {
			statuses <- owner.do("POST", org+"/invitations", obj{"email": "p" + itoa(i) + "@example.tn", "role": "event_staff"}).status
		})
	}
	wg.Wait()
	close(statuses)
	for s := range statuses {
		if s >= 500 {
			t.Errorf("answered %d", s)
		}
	}
	if u := owner.subscription(org).Usage; u.PublishedEvents != 2 || u.Members != 3 {
		t.Errorf("usage %+v", u)
	}
}

func TestSubscriptionRequests(t *testing.T) {
	e := newEnv(t)
	owner, root := e.user("owner@example.tn"), e.superAdmin("root@example.tn")
	org := owner.createOrg("ATIC")
	free, pro := e.defaultPlan(root), root.newPlan(plan("Pro plus", obj{"max_members": 9}))
	hidden := root.newPlan(plan("Hidden", obj{"active": false}))
	root.want(200, "", "PUT", "/admin/settings", obj{"support_email": "support@example.tn", "registrations_open": true, "announcement": obj{}})
	request := org + "/subscription/request"

	start := owner.subscription(org)
	if start.Plan.ID != free.ID || start.Request != nil || start.Since != nil ||
		slices.ContainsFunc(start.Offered, func(p subscriptions.Plan) bool { return p.ID == hidden.ID }) {
		t.Errorf("start %+v", start)
	}
	owner.want(400, "unknown_plan", "POST", request, obj{"plan_id": hidden.ID})
	owner.want(400, "unknown_plan", "POST", request, obj{"plan_id": uuid.NewString()})
	owner.want(409, "same_plan", "POST", request, obj{"plan_id": free.ID})
	owner.want(422, "validation_failed", "POST", request, obj{})

	asked := decode[subscriptions.Overview](t, owner.want(201, "", "POST", request, obj{"plan_id": pro.ID, "message": "Facture au nom de ATIC"}))
	if asked.Plan.ID != free.ID || asked.Request == nil || asked.Request.PlanID != pro.ID {
		t.Errorf("asked %+v", asked)
	}
	if m := e.mail.Last(t, "support@example.tn"); m.Template != notifications.PlanRequested || m.Data["organization"] != "ATIC" || m.Path != "/admin"+org {
		t.Errorf("support got %+v", m)
	}
	owner.want(409, "request_pending", "POST", request, obj{"plan_id": pro.ID})
	owner.want(204, "", "DELETE", request, nil)
	owner.want(404, "not_found", "DELETE", request, nil)

	owner.want(201, "", "POST", request, obj{"plan_id": pro.ID})
	waiting := decode[[]subscriptions.PendingLine](t, root.want(200, "", "GET", "/admin/subscription-requests", nil))
	if len(waiting) != 1 || waiting[0].OrganizationName != "ATIC" || waiting[0].Email != "owner@example.tn" {
		t.Fatalf("waiting %+v", waiting)
	}
	decline := "/admin/subscription-requests/" + waiting[0].ID.String() + "/decline"
	owner.want(404, "not_found", "POST", decline, nil)
	root.want(204, "", "POST", decline, nil)
	root.want(404, "not_found", "POST", decline, nil)
	if m := e.mail.Last(t, "owner@example.tn"); m.Template != notifications.PlanDeclined {
		t.Errorf("owner got %+v", m)
	}

	owner.want(201, "", "POST", request, obj{"plan_id": pro.ID})
	root.want(422, "validation_failed", "PUT", "/admin"+org+"/subscription", obj{"plan_id": pro.ID, "ends_at": time.Now().Add(-time.Hour)})
	root.want(404, "not_found", "PUT", "/admin/organizations/"+uuid.NewString()+"/subscription", obj{"plan_id": pro.ID})
	active := root.activate(org, pro, time.Now().Add(30*24*time.Hour))
	if active.Plan.ID != pro.ID || active.Request != nil || active.EndsAt == nil {
		t.Errorf("active %+v", active)
	}
	if m := e.mail.Last(t, "owner@example.tn"); m.Template != notifications.PlanActivated || m.Data["plan"] != "Pro plus" {
		t.Errorf("owner got %+v", m)
	}

	// The end date alone brings the default plan back.
	e.db.Exec("UPDATE subscriptions SET created_at = now() - interval '2 days', ends_at = now() - interval '1 day'")
	if got := owner.subscription(org); got.Plan.ID != free.ID || got.EndsAt != nil {
		t.Errorf("expired %+v", got)
	}
	root.activate(org, pro, nil)
	root.activate(org, free, nil)
	detail := decode[admin.OrganizationDetail](t, root.want(200, "", "GET", "/admin"+org, nil))
	if detail.Subscription.Plan.ID != free.ID || len(detail.History) != 2 || detail.History[0].EndedAt == nil || detail.History[0].Note != "Virement 42" ||
		time.Since(*detail.History[1].EndedAt) < 20*time.Hour || len(detail.Admins) != 1 {
		t.Errorf("detail %+v", detail)
	}
	if strings.Contains(string(owner.want(200, "", "GET", org+"/subscription", nil).body), "Virement") {
		t.Error("the note is visible to the organization")
	}
}

func TestPlanAdministration(t *testing.T) {
	e := newEnv(t)
	root := e.superAdmin("root@example.tn")
	free := e.defaultPlan(root)
	invalid := obj{"name": obj{}, "max_members": 0, "price_millimes": -1, "max_storage_mb": -5}
	for field, bad := range invalid {
		in := plan("X", obj{field: bad})
		if r := root.want(422, "validation_failed", "POST", "/admin/plans", in); !strings.Contains(string(r.body), `"field":"`+field+`"`) {
			t.Errorf("%s: %s", field, r.body)
		}
	}
	root.want(404, "not_found", "PUT", "/admin/plans/"+uuid.NewString(), plan("X", nil))
	root.want(409, "default_plan_required", "PUT", "/admin/plans/"+free.ID.String(), plan("Free", nil))
	next := root.newPlan(plan("Starter", obj{"is_default": true, "price_millimes": 49500}))
	if got := e.defaultPlan(root); got.ID != next.ID || *got.PriceMillimes != 49500 {
		t.Errorf("default %+v", got)
	}
	root.want(200, "", "PUT", "/admin/plans/"+free.ID.String(), plan("Free", nil))

	other := e.user("other@example.tn")
	reserved := [][2]string{{"GET", "/admin/plans"}, {"POST", "/admin/plans"}, {"PUT", "/admin/plans/" + free.ID.String()},
		{"GET", "/admin/subscription-requests"}, {"GET", "/admin/statistics"}, {"PUT", "/admin/settings"}, {"GET", "/admin/organizations/" + uuid.NewString()},
		{"PUT", "/admin/organizations/" + uuid.NewString() + "/subscription"}}
	for _, r := range reserved {
		other.want(404, "not_found", r[0], r[1], nil)
	}
}

func TestPlatformAdministration(t *testing.T) {
	e := newEnv(t)
	owner, root := e.user("owner@example.tn"), e.superAdmin("root@example.tn")
	owner.createOrg("Alpha 100%")
	beta := owner.createOrg("Beta")
	root.activate(beta, root.newPlan(plan("Pro plus", nil)), nil)
	ev := owner.publish(beta, "Event")
	owner.mustBook(ev, booking(owner.createType(ev, ticketType("Entry", 5)).ID, 2))

	list := decode[[]admin.OrganizationLine](t, root.want(200, "", "GET", "/admin/organizations?q=bet", nil))
	if len(list) != 1 || list[0].PlanName["en"] != "Pro plus" || list[0].Members != 1 || list[0].Events != 1 {
		t.Errorf("list %+v", list)
	}
	if list := decode[[]admin.OrganizationLine](t, root.want(200, "", "GET", "/admin/organizations?q=%25", nil)); len(list) != 1 {
		t.Errorf("%% matched %d organizations", len(list))
	}
	if r := root.want(200, "", "GET", "/admin/users?q=OWNER", nil); !strings.Contains(string(r.body), `"total":1`) {
		t.Errorf("users %s", r.body)
	}
	s := decode[reports.PlatformStats](t, root.want(200, "", "GET", "/admin/statistics", nil))
	if s.Organizations != 2 || s.NewUsers != 2 || s.Upcoming != 1 || s.Tickets != 2 || s.Daily[len(s.Daily)-1].Tickets != 2 {
		t.Errorf("statistics %+v", s)
	}
	total := 0
	for _, p := range s.Plans {
		total += p.Organizations
	}
	if total != 2 {
		t.Errorf("plans %+v", s.Plans)
	}

	closed := obj{"support_email": "help@example.tn", "registrations_open": false, "announcement": obj{"fr": "Maintenance ce soir", "en": " "}}
	root.want(200, "", "PUT", "/admin/settings", closed)
	got := decode[settings.Settings](t, e.anonymous().want(200, "", "GET", "/settings", nil))
	if got.RegistrationsOpen || got.SupportEmail != "help@example.tn" || len(got.Announcement) != 1 {
		t.Errorf("settings %+v", got)
	}
	e.anonymous().want(403, "sign_up_closed", "POST", "/auth/register", registration("late@example.tn"))
	// Invited people still can.
	owner.want(201, "", "POST", beta+"/invitations", obj{"email": "invited@example.tn", "role": "event_staff"})
	in := registration("invited@example.tn")
	in["invitation_token"] = testutil.Token(t, e.mail.Last(t, "invited@example.tn"))
	r := e.anonymous().do(http.MethodPost, "/auth/register", in)
	if got := decode[auth.RegisterResponse](t, r); r.status >= 300 || got.Status != "active" {
		t.Errorf("invited person: %d %s", r.status, r.body)
	}
	closed["support_email"] = "nope"
	root.want(422, "validation_failed", "PUT", "/admin/settings", closed)
}
