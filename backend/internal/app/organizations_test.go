package app_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"instantevent/internal/modules/admin"
	"instantevent/internal/modules/auth"
	"instantevent/internal/modules/members"
	"instantevent/internal/modules/organizations"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/modules/users"
	"instantevent/internal/testutil"
)

func profile() obj {
	return obj{"name": "ATIC", "type": "association", "description": "", "email": "contact@atic.tn", "phone": "+216 71 123 456",
		"website": "https://atic.tn", "address_line": "Rue du Lac", "city": "Tunis", "postal_code": "1053", "country": "TN"}
}

func TestOrganizationProfile(t *testing.T) {
	e := newEnv(t)
	c := e.user("a@example.tn")
	org := c.createOrg("ATIC")
	got := decode[organizations.Response](t, c.want(200, "", "PUT", org, profile()))
	if got.Phone != "+216 71 123 456" || got.City != "Tunis" || got.Status != "active" {
		t.Errorf("got %+v", got)
	}
	cleared := profile()
	cleared["phone"], cleared["website"] = "", ""
	got = decode[organizations.Response](t, c.want(200, "", "PUT", org, cleared))
	if got.Phone != "" || got.Website != "" {
		t.Error("optional fields were not cleared")
	}
	invalid := obj{"name": "", "type": "x", "email": "x", "phone": "call me", "website": "javascript:alert(1)", "country": "Tunisia"}
	for field, bad := range invalid {
		in := profile()
		in[field] = bad
		if r := c.do("PUT", org, in); r.status != 422 || !strings.Contains(string(r.body), `"field":"`+field+`"`) {
			t.Errorf("%s: %d %s", field, r.status, r.body)
		}
	}
	in := profile()
	in["status"] = "active"
	c.want(400, "invalid_json", "PUT", org, in)
}

type route struct {
	method, path string
	body         obj
	permission   rbac.Permission // empty when every member may use the route
}

// orgRoutes lists every route under an organization. TestOrgRoutesAreAllListed keeps it complete.
func orgRoutes(org, memberID, invitationID string) []route {
	return []route{
		{"GET", org, nil, rbac.OrganizationView},
		{"PUT", org, profile(), rbac.OrganizationUpdate},
		{"PUT", org + "/logo", nil, rbac.OrganizationUpdate},
		{"DELETE", org + "/logo", nil, rbac.OrganizationUpdate},
		{"GET", org + "/members", nil, rbac.MembersView},
		{"PATCH", org + "/members/" + memberID, obj{"role": "event_staff"}, rbac.MembersManage},
		{"DELETE", org + "/members/" + memberID, nil, rbac.MembersManage},
		{"GET", org + "/invitations", nil, rbac.MembersManage},
		{"POST", org + "/invitations", obj{"email": "x@example.tn", "role": "event_staff"}, rbac.MembersManage},
		{"POST", org + "/invitations/" + invitationID + "/resend", nil, rbac.MembersManage},
		{"DELETE", org + "/invitations/" + invitationID, nil, rbac.MembersManage},
		{"DELETE", org + "/membership", nil, ""},
		{"GET", org + "/events", nil, rbac.EventsView},
		{"GET", org + "/statistics", nil, rbac.ReportsView},
		{"GET", org + "/subscription", nil, rbac.SubscriptionView},
		{"POST", org + "/subscription/request", obj{"plan_id": uuid.NewString()}, rbac.SubscriptionManage},
		{"DELETE", org + "/subscription/request", nil, rbac.SubscriptionManage},
		{"POST", org + "/events", newEvent("Event"), rbac.EventsCreate},
	}
}

func TestOrgRoutesAreAllListed(t *testing.T) {
	e := newEnv(t)
	listed := map[string]bool{}
	for _, r := range orgRoutes("/api/v1/organizations/:orgId", ":memberId", ":invitationId") {
		listed[r.method+" "+r.path] = true
	}
	for _, r := range e.router.Routes() {
		if strings.Contains(r.Path, ":orgId") && !listed[r.Method+" "+r.Path] {
			t.Errorf("%s %s is missing from the isolation and permission tests", r.Method, r.Path)
		}
	}
}

func TestTenantIsolation(t *testing.T) {
	e := newEnv(t)
	alice, bob := e.user("alice@example.tn"), e.user("bob@example.tn")
	orgA, orgB := alice.createOrg("Org A"), bob.createOrg("Org B")
	e.join(alice, orgA, "staff@example.tn", rbac.EventStaff)
	inv := decode[members.InvitationResponse](t, alice.want(201, "", "POST", orgA+"/invitations", obj{"email": "p@example.tn", "role": "event_staff"}))
	member := alice.memberID(orgA, "staff@example.tn")

	// Bob addresses organization A directly.
	for _, r := range orgRoutes(orgA, member, inv.ID.String()) {
		if got := bob.do(r.method, r.path, r.body); got.status != 404 || got.code() != "not_found" {
			t.Errorf("%s %s: %d %s", r.method, r.path, got.status, got.body)
		}
		if got := e.anonymous().do(r.method, r.path, r.body); got.status != 401 {
			t.Errorf("anonymous %s %s: %d", r.method, r.path, got.status)
		}
	}
	// Bob uses his own organization with the IDs of organization A.
	for _, r := range orgRoutes(orgB, member, inv.ID.String()) {
		if strings.Contains(r.path, member) || strings.Contains(r.path, inv.ID.String()) {
			if got := bob.do(r.method, r.path, r.body); got.status != 404 {
				t.Errorf("%s %s: %d %s", r.method, r.path, got.status, got.body)
			}
		}
	}
	list := decode[[]members.MemberResponse](t, alice.want(200, "", "GET", orgA+"/members", nil))
	pending := decode[[]members.InvitationResponse](t, alice.want(200, "", "GET", orgA+"/invitations", nil))
	if len(list) != 2 || len(pending) != 1 {
		t.Errorf("organization A was modified: %d members, %d invitations", len(list), len(pending))
	}
	bob.want(404, "not_found", "GET", "/organizations/"+uuid.NewString(), nil)
	bob.want(404, "not_found", "GET", "/organizations/not-a-uuid", nil)
}

func TestPermissionMatrix(t *testing.T) {
	granted := map[rbac.RoleKey][]rbac.Permission{
		rbac.EventManager: {rbac.OrganizationView, rbac.MembersView, rbac.EventsView, rbac.EventsCreate, rbac.ReportsView},
		rbac.EventStaff:   {rbac.OrganizationView, rbac.EventsView},
	}
	e := newEnv(t)
	admin := e.user("admin@example.tn")
	org := admin.createOrg("Org")
	for role, perms := range granted {
		email := string(role) + "@example.tn"
		c := e.join(admin, org, email, role)
		access := rbac.Access{Permissions: perms}
		for _, r := range orgRoutes(org, uuid.NewString(), uuid.NewString()) {
			if r.permission == "" {
				continue
			}
			got := c.do(r.method, r.path, r.body)
			if allowed := got.status != 403; allowed != access.Can(r.permission) {
				t.Errorf("%s %s %s: %d", role, r.method, r.path, got.status)
			}
		}
		c.want(204, "", "DELETE", org+"/membership", nil)
		c.want(404, "not_found", "GET", org, nil)
	}
}

func TestInvitations(t *testing.T) {
	e := newEnv(t)
	admin := e.user("admin@example.tn")
	org := admin.createOrg("ATIC")
	invite := func(email string) string {
		admin.want(201, "", "POST", org+"/invitations", obj{"email": email, "role": "event_manager"})
		return testutil.Token(t, e.mail.Last(t, email))
	}

	t.Run("new account through an invitation", func(t *testing.T) {
		token := invite("new@example.tn")
		c := e.anonymous()
		c.email = "new@example.tn"
		p := decode[members.InvitationPreview](t, c.want(200, "", "POST", "/invitations/lookup", obj{"token": token}))
		if p.OrganizationName != "ATIC" || p.Email != c.email || p.Role != rbac.EventManager {
			t.Errorf("preview %+v", p)
		}
		other := registration("thief@example.tn")
		other["invitation_token"] = token
		c.want(400, "invalid_invitation", "POST", "/auth/register", other)
		in := registration(c.email)
		in["invitation_token"] = token
		c.want(201, "", "POST", "/auth/register", in)
		c.login()
		c.want(200, "", "POST", "/invitations/accept", obj{"token": token})
		c.want(404, "invalid_invitation", "POST", "/invitations/accept", obj{"token": token})
		me := decode[auth.MeResponse](t, c.want(200, "", "GET", "/auth/me", nil))
		if len(me.Organizations) != 1 || me.Organizations[0].Role != rbac.EventManager {
			t.Errorf("memberships %+v", me.Organizations)
		}
		admin.want(409, "already_member", "POST", org+"/invitations", obj{"email": "NEW@example.tn", "role": "event_staff"})
	})
	t.Run("forwarded link", func(t *testing.T) {
		token := invite("target@example.tn")
		e.user("other@example.tn").want(403, "invitation_for_another_address", "POST", "/invitations/accept", obj{"token": token})
		admin.want(409, "already_invited", "POST", org+"/invitations", obj{"email": "Target@example.tn", "role": "event_staff"})
	})
	t.Run("resend, revoke and expiry", func(t *testing.T) {
		old := invite("r@example.tn")
		var id string
		for _, i := range decode[[]members.InvitationResponse](t, admin.want(200, "", "GET", org+"/invitations", nil)) {
			if i.Email == "r@example.tn" {
				id = i.ID.String()
			}
		}
		admin.want(202, "", "POST", org+"/invitations/"+id+"/resend", nil)
		fresh := testutil.Token(t, e.mail.Last(t, "r@example.tn"))
		anon := e.anonymous()
		anon.want(404, "invalid_invitation", "POST", "/invitations/lookup", obj{"token": old})
		anon.want(200, "", "POST", "/invitations/lookup", obj{"token": fresh})
		admin.want(204, "", "DELETE", org+"/invitations/"+id, nil)
		anon.want(404, "invalid_invitation", "POST", "/invitations/lookup", obj{"token": fresh})
		admin.want(404, "not_found", "DELETE", org+"/invitations/"+id, nil)

		token := invite("r@example.tn")
		e.db.Exec("UPDATE organization_invitations SET expires_at = now() - interval '1 second' WHERE email = 'r@example.tn'")
		anon.want(404, "invalid_invitation", "POST", "/invitations/lookup", obj{"token": token})
		invite("r@example.tn") // an expired invitation does not block a new one
	})
}

func TestOrganizationKeepsAnAdmin(t *testing.T) {
	e := newEnv(t)
	a := e.user("a@example.tn")
	org := a.createOrg("Org")
	self := org + "/members/" + a.memberID(org, "a@example.tn")
	a.want(409, "last_admin", "PATCH", self, obj{"role": "event_staff"})
	a.want(409, "last_admin", "DELETE", self, nil)
	a.want(409, "last_admin", "DELETE", org+"/membership", nil)
	e.join(a, org, "b@example.tn", rbac.OrganizationAdmin)
	a.want(200, "", "PATCH", self, obj{"role": "event_manager"})
	a.want(403, "forbidden", "PATCH", self, obj{"role": "organization_admin"})
}

func TestConcurrentAdminsCannotBothLeave(t *testing.T) {
	e := newEnv(t)
	a := e.user("a@example.tn")
	for i := range 5 {
		org := a.createOrg("Org " + itoa(i))
		b := e.anonymous()
		b.email = "b" + itoa(i) + "@example.tn"
		b = e.join(a, org, b.email, rbac.OrganizationAdmin)
		start, results := make(chan struct{}), make([]response, 2)
		var wg sync.WaitGroup
		for n, c := range []*client{a, b} {
			wg.Go(func() {
				<-start
				results[n] = c.do("DELETE", org+"/membership", nil)
			})
		}
		close(start)
		wg.Wait()
		statuses := []int{results[0].status, results[1].status}
		if !(statuses[0] == 204 && statuses[1] == 409) && !(statuses[0] == 409 && statuses[1] == 204) {
			t.Fatalf("round %d: got %v, want one 204 and one 409", i, statuses)
		}
	}
}

func (c *client) upload(method, path string, data []byte) response {
	c.e.t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, _ := w.CreateFormFile("file", "logo.png")
	_, _ = part.Write(data)
	_ = w.Close()
	req, _ := http.NewRequest(method, c.e.server.URL+"/api/v1"+path, &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return c.send(req)
}

func TestLogo(t *testing.T) {
	e := newEnv(t)
	c := e.user("a@example.tn")
	org := c.createOrg("Org")
	var img bytes.Buffer
	_ = png.Encode(&img, image.NewGray(image.Rect(0, 0, 900, 900)))

	first := decode[organizations.Response](t, c.upload("PUT", org+"/logo", img.Bytes()))
	second := decode[organizations.Response](t, c.upload("PUT", org+"/logo", img.Bytes()))
	if first.LogoURL == "" || first.LogoURL == second.LogoURL || e.files.Len() != 1 {
		t.Fatalf("urls %q %q, %d files", first.LogoURL, second.LogoURL, e.files.Len())
	}
	r := e.anonymous().do("GET", strings.TrimPrefix(second.LogoURL, "/api/v1"), nil)
	if r.status != 200 || r.header.Get("Content-Type") != "image/jpeg" || !strings.Contains(r.header.Get("Cache-Control"), "immutable") {
		t.Errorf("logo: %d %v", r.status, r.header)
	}
	e.anonymous().want(404, "not_found", "GET", "/files/organizations/secret.txt", nil)
	e.anonymous().want(404, "not_found", "GET", strings.TrimPrefix(first.LogoURL, "/api/v1"), nil)
	if r := c.upload("PUT", org+"/logo", []byte("<svg/>")); r.status != 415 {
		t.Errorf("svg: %d %s", r.status, r.body)
	}
	if r := c.upload("PUT", org+"/logo", make([]byte, 2<<20+1)); r.status != 413 {
		t.Errorf("too large: %d %s", r.status, r.body)
	}
	if r := c.upload("PUT", org+"/logo", make([]byte, 6<<20)); r.status != 413 {
		t.Errorf("far too large: %d %s", r.status, r.body)
	}
	c.want(200, "", "DELETE", org+"/logo", nil)
	if e.files.Len() != 0 {
		t.Error("file left behind")
	}
}

func TestSuperAdmin(t *testing.T) {
	e := newEnv(t)
	owner, root := e.user("owner@example.tn"), e.user("root@example.tn")
	org := owner.createOrg("Org")
	root.want(404, "not_found", "GET", "/admin/organizations", nil)
	e.db.Exec("UPDATE users SET is_super_admin = true WHERE email = 'root@example.tn'")

	orgs := decode[[]admin.OrganizationLine](t, root.want(200, "", "GET", "/admin/organizations", nil))
	if len(orgs) != 1 {
		t.Fatalf("%d organizations", len(orgs))
	}
	root.want(404, "not_found", "GET", org, nil) // no implicit access to tenant data

	status := "/admin" + org + "/status"
	root.want(200, "", "PATCH", status, obj{"status": "suspended"})
	owner.want(200, "", "GET", org, nil)
	owner.want(403, "organization_suspended", "PUT", org, profile())
	root.want(200, "", "PATCH", status, obj{"status": "active"})
	owner.want(200, "", "PUT", org, profile())
	root.want(404, "not_found", "PATCH", "/admin/organizations/"+uuid.NewString()+"/status", obj{"status": "active"})

	var ownerID, rootID string
	for _, u := range decode[[]users.Response](t, root.want(200, "", "GET", "/admin/users", nil)) {
		if u.Email == "owner@example.tn" {
			ownerID = u.ID.String()
		} else {
			rootID = u.ID.String()
		}
	}
	root.want(409, "own_account", "PATCH", "/admin/users/"+rootID+"/status", obj{"status": "disabled"})
	root.want(200, "", "PATCH", "/admin/users/"+ownerID+"/status", obj{"status": "disabled"})
	owner.want(401, "unauthenticated", "GET", "/auth/me", nil)
	owner.want(403, "account_disabled", "POST", "/auth/login", obj{"email": "owner@example.tn", "password": password})
}

func TestAuditLog(t *testing.T) {
	e := newEnv(t)
	c := e.user("a@example.tn")
	org := c.createOrg("Org")
	c.want(200, "", "PUT", org, profile())
	var rows []struct {
		Action, Email, IP string
	}
	e.db.Raw(`SELECT l.action, u.email, l.ip FROM audit_logs l JOIN users u ON u.id = l.actor_id
		WHERE l.organization_id = ? ORDER BY l.created_at, l.id`, strings.TrimPrefix(org, "/organizations/")).Scan(&rows)
	if len(rows) != 2 || rows[0].Action != "organization.created" || rows[1].Action != "organization.updated" ||
		rows[0].Email != "a@example.tn" || rows[0].IP != c.ip {
		t.Errorf("got %+v", rows)
	}
}

func TestPaginationAndRoles(t *testing.T) {
	e := newEnv(t)
	c := e.user("a@example.tn")
	org := c.createOrg("Org")
	c.want(422, "validation_failed", "GET", org+"/members?per_page=1000", nil)
	c.want(422, "validation_failed", "GET", org+"/members?page=0", nil)
	var page struct {
		Data []any
		Meta struct{ Page, Total int }
	}
	_ = json.Unmarshal(c.want(200, "", "GET", org+"/members?page=2&per_page=1", nil).body, &page)
	if page.Data == nil || len(page.Data) != 0 || page.Meta.Total != 1 || page.Meta.Page != 2 {
		t.Errorf("got %+v", page)
	}
	roles := decode[[]rbac.RoleResponse](t, c.want(200, "", "GET", "/roles", nil))
	if len(roles) != 3 || roles[0].Key != rbac.OrganizationAdmin || !slices.Contains(roles[0].Permissions, rbac.MembersManage) {
		t.Errorf("got %+v", roles)
	}
}

// Every route must be documented, and nothing may be documented that does not exist.
func TestOpenAPIMatchesRoutes(t *testing.T) {
	e := newEnv(t)
	raw, err := os.ReadFile("../../docs/swagger.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct{ Paths map[string]map[string]any }
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	documented := map[string]bool{}
	for path, methods := range doc.Paths {
		for m := range methods {
			documented[strings.ToUpper(m)+" "+path] = true
		}
	}
	param := regexp.MustCompile(`[:*](\w+)`)
	for _, r := range e.router.Routes() {
		path, ok := strings.CutPrefix(r.Path, "/api/v1")
		if !ok {
			continue
		}
		key := r.Method + " " + param.ReplaceAllString(path, "{$1}")
		if !documented[key] {
			t.Errorf("%s is not documented", key)
		}
		delete(documented, key)
	}
	for key := range documented {
		t.Errorf("%s is documented but does not exist", key)
	}
}
