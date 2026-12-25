package app_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"instantevent/internal/app"
	"instantevent/internal/modules/bookings"
	"instantevent/internal/modules/events"
	"instantevent/internal/modules/members"
	"instantevent/internal/modules/organizations"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/platform/config"
	"instantevent/internal/testutil"
)

const (
	appURL    = "http://web.test"
	appSecret = "a-secret-that-is-only-used-by-tests"
	password  = "a-long-test-password"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	slog.SetDefault(slog.New(slog.DiscardHandler))
	os.Exit(m.Run())
}

type env struct {
	t        *testing.T
	db       *gorm.DB
	mail     *testutil.Outbox
	files    *testutil.MemoryStorage
	server   *httptest.Server
	router   *gin.Engine
	events   *events.Service
	bookings *bookings.Service
}

func newEnv(t *testing.T) *env { return newEnvWith(t, testutil.Redis(t)) }

func newEnvWith(t *testing.T, rdb *redis.Client) *env {
	t.Helper()
	t.Parallel()
	db := testutil.Database(t)
	// Limits have their own tests. The others start with everything allowed.
	if err := db.Exec(`UPDATE subscription_plans SET max_published_events = NULL, max_members = NULL, max_registrations = NULL,
		max_storage_mb = NULL, analytics = true WHERE is_default`).Error; err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, db: db, mail: &testutil.Outbox{}, files: testutil.NewMemoryStorage()}
	a, err := app.New(app.Deps{
		Config: config.Config{AppURL: appURL, AppSecret: appSecret, HTTP: config.HTTP{TrustedProxies: []string{"127.0.0.1"}},
			Session: config.Session{IdleTTL: 24 * time.Hour, AbsoluteTTL: 48 * time.Hour}},
		Log: slog.New(slog.DiscardHandler), DB: e.db, Redis: rdb, Storage: e.files, Mail: e.mail,
		KeyPrefix: "test-" + uuid.NewString(),
	})
	if err != nil {
		t.Fatal(err)
	}
	e.router, e.events, e.bookings = a.Router, a.Events, a.Bookings
	e.server = httptest.NewServer(a.Router)
	t.Cleanup(e.server.Close)
	return e
}

// client is a browser with its own cookies and IP address.
type client struct {
	e     *env
	http  *http.Client
	ip    string
	email string
}

var nextIP = make(chan string)

func init() {
	go func() {
		for i := 1; ; i++ {
			nextIP <- "10.1." + string(rune('0'+i/100%10)) + "." + itoa(i%250+1)
		}
	}()
}

func itoa(i int) string { b, _ := json.Marshal(i); return string(b) }

func (e *env) anonymous() *client {
	jar, _ := cookiejar.New(nil)
	return &client{e: e, http: &http.Client{Jar: jar}, ip: <-nextIP}
}

type response struct {
	status int
	header http.Header
	body   []byte
}

func (r response) code() string {
	var b struct{ Error struct{ Code string } }
	_ = json.Unmarshal(r.body, &b)
	return b.Error.Code
}

func (c *client) send(req *http.Request) response {
	c.e.t.Helper()
	if req.Header.Get("X-Forwarded-For") == "" {
		req.Header.Set("X-Forwarded-For", c.ip)
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.e.t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return response{res.StatusCode, res.Header, body}
}

func (c *client) request(method, path string, body any) *http.Request {
	var r io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			c.e.t.Fatal(err)
		}
		r = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, c.e.server.URL+"/api/v1"+path, r)
	if err != nil {
		c.e.t.Fatal(err)
	}
	return req
}

func (c *client) do(method, path string, body any) response {
	c.e.t.Helper()
	return c.send(c.request(method, path, body))
}

// want checks the status and the error code, which is empty for a success.
func (c *client) want(status int, code, method, path string, body any) response {
	c.e.t.Helper()
	r := c.do(method, path, body)
	if r.status != status || r.code() != code {
		c.e.t.Fatalf("%s %s: got %d %q, want %d %q: %s", method, path, r.status, r.code(), status, code, r.body)
	}
	return r
}

func decode[T any](t *testing.T, r response) T {
	t.Helper()
	var b struct{ Data T }
	if err := json.Unmarshal(r.body, &b); err != nil {
		t.Fatalf("decode %s: %v", r.body, err)
	}
	return b.Data
}

type obj = map[string]any

func registration(email string) obj {
	return obj{"full_name": "Test User", "email": email, "password": password, "locale": "en"}
}

// user registers, confirms and signs in.
func (e *env) user(email string) *client {
	e.t.Helper()
	c := e.anonymous()
	c.email = email
	c.want(202, "", "POST", "/auth/register", registration(email))
	c.want(204, "", "POST", "/auth/verify-email", obj{"token": testutil.Token(e.t, e.mail.Last(e.t, email))})
	c.login()
	return c
}

func (e *env) superAdmin(email string) *client {
	e.t.Helper()
	c := e.user(email)
	e.db.Exec("UPDATE users SET is_super_admin = true WHERE email = ?", email)
	return c
}

func (c *client) login() {
	c.e.t.Helper()
	c.want(204, "", "POST", "/auth/login", obj{"email": c.email, "password": password})
}

func (c *client) createOrg(name string) string {
	c.e.t.Helper()
	r := c.want(201, "", "POST", "/organizations", obj{"name": name, "type": "company"})
	return "/organizations/" + decode[organizations.Response](c.e.t, r).ID.String()
}

// join invites a new user to an organization and accepts the invitation.
func (e *env) join(admin *client, org, email string, role rbac.RoleKey) *client {
	e.t.Helper()
	c := e.user(email)
	admin.want(201, "", "POST", org+"/invitations", obj{"email": email, "role": role})
	c.want(200, "", "POST", "/invitations/accept", obj{"token": testutil.Token(e.t, e.mail.Last(e.t, email))})
	return c
}

func (c *client) memberID(org, email string) string {
	c.e.t.Helper()
	for _, m := range decode[[]members.MemberResponse](c.e.t, c.want(200, "", "GET", org+"/members", nil)) {
		if m.Email == email {
			return m.ID.String()
		}
	}
	c.e.t.Fatalf("%s is not a member", email)
	return ""
}
