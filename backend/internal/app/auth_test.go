package app_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/redis/go-redis/v9"

	"instantevent/internal/modules/auth"
	"instantevent/internal/modules/notifications"
	"instantevent/internal/testutil"
)

func TestRegistrationRequiresVerification(t *testing.T) {
	e := newEnv(t)
	c := e.anonymous()
	c.want(202, "", "POST", "/auth/register", registration("Amira@Example.tn"))
	login := obj{"email": "amira@example.tn", "password": password}
	c.want(403, "email_not_verified", "POST", "/auth/login", login)
	mail := e.mail.Last(t, "amira@example.tn")
	token := testutil.Token(t, mail)
	c.want(204, "", "POST", "/auth/verify-email", obj{"token": token})
	c.want(400, "invalid_token", "POST", "/auth/verify-email", obj{"token": token})
	r := c.want(204, "", "POST", "/auth/login", login)

	cookie := r.header.Get("Set-Cookie")
	for _, attr := range []string{"ie_session=", "HttpOnly", "SameSite=Lax", "Path=/"} {
		if !strings.Contains(cookie, attr) {
			t.Errorf("cookie %q lacks %s", cookie, attr)
		}
	}
	me := decode[auth.MeResponse](t, c.want(200, "", "GET", "/auth/me", nil))
	if me.User.Email != "amira@example.tn" || len(me.Organizations) != 0 {
		t.Errorf("unexpected profile %+v", me)
	}
	if raw := c.do("GET", "/auth/me", nil).body; strings.Contains(string(raw), "argon2") {
		t.Error("password hash exposed")
	}
	c.want(204, "", "POST", "/auth/logout", nil)
	c.want(401, "unauthenticated", "GET", "/auth/me", nil)
}

func TestTokensAreStoredHashed(t *testing.T) {
	e := newEnv(t)
	c := e.user("a@example.tn")
	token := testutil.Token(t, e.mail.Last(t, "a@example.tn"))
	var n int64
	e.db.Raw("SELECT count(*) FROM user_tokens WHERE token_hash = convert_to(?, 'UTF8')", token).Scan(&n)
	if n != 0 {
		t.Error("email token stored in clear")
	}
	u, _ := http.NewRequest("GET", e.server.URL, nil)
	session := c.http.Jar.Cookies(u.URL)[0].Value
	e.db.Raw("SELECT count(*) FROM sessions WHERE token_hash = convert_to(?, 'UTF8')", session).Scan(&n)
	if n != 0 {
		t.Error("session token stored in clear")
	}
}

func TestExistingAccountsAreNotRevealed(t *testing.T) {
	e := newEnv(t)
	e.user("known@example.tn")
	c := e.anonymous()
	known := c.do("POST", "/auth/register", registration("known@example.tn"))
	unknown := c.do("POST", "/auth/register", registration("new@example.tn"))
	if known.status != unknown.status || string(known.body) != string(unknown.body) {
		t.Errorf("answers differ: %d %s / %d %s", known.status, known.body, unknown.status, unknown.body)
	}
	if got := e.mail.Last(t, "known@example.tn").Template; got != notifications.AccountExists {
		t.Errorf("owner received %q", got)
	}
	// The existing password must be unchanged.
	owner := e.anonymous()
	owner.email = "known@example.tn"
	owner.login()

	before := e.mail.Count()
	c.want(202, "", "POST", "/auth/forgot-password", obj{"email": "nobody@example.tn"})
	c.want(202, "", "POST", "/auth/resend-verification", obj{"email": "nobody@example.tn"})
	c.want(202, "", "POST", "/auth/resend-verification", obj{"email": "known@example.tn"})
	if e.mail.Count() != before {
		t.Error("an email was sent for an address that should be ignored")
	}
	c.want(401, "invalid_credentials", "POST", "/auth/login", obj{"email": "nobody@example.tn", "password": password})
	c.want(401, "invalid_credentials", "POST", "/auth/login", obj{"email": "known@example.tn", "password": "wrong-password"})
}

// Someone registers another person's address first. The real owner must end up with their own password.
func TestUnverifiedRegistrationCannotBeHijacked(t *testing.T) {
	e := newEnv(t)
	attacker, owner := e.anonymous(), e.anonymous()
	in := registration("owner@example.tn")
	in["password"] = "attacker-password"
	attacker.want(202, "", "POST", "/auth/register", in)
	oldToken := testutil.Token(t, e.mail.Last(t, "owner@example.tn"))

	owner.email = "owner@example.tn"
	owner.want(202, "", "POST", "/auth/register", registration(owner.email))
	owner.want(400, "invalid_token", "POST", "/auth/verify-email", obj{"token": oldToken})
	owner.want(204, "", "POST", "/auth/verify-email", obj{"token": testutil.Token(t, e.mail.Last(t, owner.email))})
	owner.login()
	attacker.want(401, "invalid_credentials", "POST", "/auth/login", obj{"email": owner.email, "password": "attacker-password"})
}

func TestRegistrationValidation(t *testing.T) {
	e := newEnv(t)
	c := e.anonymous()
	for name, change := range map[string]obj{
		"short password":    {"password": "short"},
		"bad email":         {"email": "not-an-email"},
		"blank name":        {"full_name": "   "},
		"unknown locale":    {"locale": "de"},
		"password is email": {"password": "a@example.tn", "email": "a@example.tn"},
	} {
		in := registration("a@example.tn")
		for k, v := range change {
			in[k] = v
		}
		if r := c.do("POST", "/auth/register", in); r.status != 422 || r.code() != "validation_failed" {
			t.Errorf("%s: %d %s", name, r.status, r.body)
		}
	}
	in := registration("a@example.tn")
	in["is_super_admin"] = true
	c.want(400, "invalid_json", "POST", "/auth/register", in)
	in = registration("a@example.tn")
	in["full_name"] = strings.Repeat("x", 2<<20)
	c.want(413, "body_too_large", "POST", "/auth/register", in)
}

func TestPasswordResetEndsSessions(t *testing.T) {
	e := newEnv(t)
	c := e.user("a@example.tn")
	other := e.anonymous()
	other.want(202, "", "POST", "/auth/forgot-password", obj{"email": "a@example.tn"})
	in := obj{"token": testutil.Token(t, e.mail.Last(t, "a@example.tn")), "password": "another-long-password"}
	other.want(400, "invalid_token", "POST", "/auth/verify-email", obj{"token": in["token"]}) // wrong purpose
	other.want(204, "", "POST", "/auth/reset-password", in)
	other.want(400, "invalid_token", "POST", "/auth/reset-password", in)
	c.want(401, "unauthenticated", "GET", "/auth/me", nil)
	c.want(401, "invalid_credentials", "POST", "/auth/login", obj{"email": "a@example.tn", "password": password})
	c.want(204, "", "POST", "/auth/login", obj{"email": "a@example.tn", "password": "another-long-password"})
}

func TestExpiredTokenIsRefused(t *testing.T) {
	e := newEnv(t)
	c := e.anonymous()
	c.want(202, "", "POST", "/auth/register", registration("a@example.tn"))
	e.db.Exec("UPDATE user_tokens SET expires_at = now() - interval '1 second'")
	c.want(400, "invalid_token", "POST", "/auth/verify-email", obj{"token": testutil.Token(t, e.mail.Last(t, "a@example.tn"))})
}

func TestChangePasswordKeepsOnlyCurrentSession(t *testing.T) {
	e := newEnv(t)
	c := e.user("a@example.tn")
	other := e.anonymous()
	other.email = "a@example.tn"
	other.login()
	c.want(422, "validation_failed", "POST", "/users/me/password", obj{"current_password": "wrong", "new_password": "another-long-password"})
	c.want(204, "", "POST", "/users/me/password", obj{"current_password": password, "new_password": "another-long-password"})
	c.want(200, "", "GET", "/auth/me", nil)
	other.want(401, "unauthenticated", "GET", "/auth/me", nil)
}

func TestSessionExpiry(t *testing.T) {
	for name, sql := range map[string]string{
		"idle":     "UPDATE sessions SET last_seen_at = now() - interval '25 hours'",
		"absolute": "UPDATE sessions SET expires_at = now() - interval '1 second'",
		"disabled": "UPDATE users SET status = 'disabled'",
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			c := e.user("a@example.tn")
			e.db.Exec(sql)
			c.want(401, "unauthenticated", "GET", "/auth/me", nil)
		})
	}
	t.Run("activity extends the session", func(t *testing.T) {
		e := newEnv(t)
		c := e.user("a@example.tn")
		e.db.Exec("UPDATE sessions SET last_seen_at = now() - interval '23 hours'")
		c.want(200, "", "GET", "/auth/me", nil)
		var fresh bool
		e.db.Raw("SELECT last_seen_at > now() - interval '1 minute' FROM sessions").Scan(&fresh)
		if !fresh {
			t.Error("last_seen_at was not updated")
		}
	})
}

func TestLoginIsRateLimitedPerAccount(t *testing.T) {
	e := newEnv(t)
	c := e.user("a@example.tn")
	for range 10 {
		e.anonymous().want(401, "invalid_credentials", "POST", "/auth/login", obj{"email": "a@example.tn", "password": "wrong"})
	}
	r := e.anonymous().want(429, "rate_limited", "POST", "/auth/login", obj{"email": "A@example.tn", "password": password})
	if r.header.Get("Retry-After") == "" {
		t.Error("Retry-After is missing")
	}
	c.want(200, "", "GET", "/auth/me", nil) // existing sessions keep working
}

func TestAuthIsRateLimitedPerIP(t *testing.T) {
	e := newEnv(t)
	c := e.anonymous()
	for range 60 {
		c.do("POST", "/auth/verify-email", obj{"token": "x"})
	}
	c.want(429, "rate_limited", "POST", "/auth/verify-email", obj{"token": "x"})
	e.anonymous().want(400, "invalid_token", "POST", "/auth/verify-email", obj{"token": "x"})
	// A client-supplied X-Forwarded-For entry in front of the proxy's own must not reset the limit.
	req := c.request("POST", "/auth/verify-email", obj{"token": "x"})
	req.Header.Set("X-Forwarded-For", "1.2.3.4, "+c.ip)
	if r := c.send(req); r.status != 429 {
		t.Errorf("spoofed address bypassed the limit: %d", r.status)
	}
}

func TestAuthRefusesRequestsWithoutRedis(t *testing.T) {
	dead := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	t.Cleanup(func() { _ = dead.Close() })
	e := newEnvWith(t, dead)
	e.anonymous().want(503, "service_unavailable", "POST", "/auth/login", obj{"email": "a@example.tn", "password": password})
	e.anonymous().want(401, "unauthenticated", "GET", "/auth/me", nil) // the general limit fails open
	res, err := http.Get(e.server.URL + "/readyz")
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != 503 {
		t.Errorf("readyz: %d", res.StatusCode)
	}
}

func TestCrossOriginRequestsAreRefused(t *testing.T) {
	e := newEnv(t)
	c := e.user("a@example.tn")
	for _, tc := range []struct {
		header, value string
		status        int
	}{
		{"Origin", "https://evil.example", 403},
		{"Sec-Fetch-Site", "cross-site", 403},
		{"Origin", appURL, 201},
		{"Sec-Fetch-Site", "same-origin", 201},
	} {
		req := c.request("POST", "/organizations", obj{"name": "ATIC", "type": "association"})
		req.Header.Set(tc.header, tc.value)
		if r := c.send(req); r.status != tc.status {
			t.Errorf("%s %s: got %d, want %d", tc.header, tc.value, r.status, tc.status)
		}
	}
}

func TestUpdateProfile(t *testing.T) {
	e := newEnv(t)
	c := e.user("a@example.tn")
	c.want(200, "", "PUT", "/users/me", obj{"full_name": " أميرة ", "locale": "ar"})
	me := decode[auth.MeResponse](t, c.want(200, "", "GET", "/auth/me", nil))
	if me.User.FullName != "أميرة" || me.User.Locale != "ar" {
		t.Errorf("got %+v", me.User)
	}
}
