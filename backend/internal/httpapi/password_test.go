package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/oficina-mecanica/web/internal/config"
	"github.com/oficina-mecanica/web/internal/httpapi"
	"github.com/oficina-mecanica/web/internal/service"
)

func TestChangeOwnPassword(t *testing.T) {
	const next = "outra-senha-forte"
	e := setup(t)
	e.do("POST", "/users", M{"name": "Op", "email": "op@example.com", "password": testPass, "role": "operator"}, 201)
	newClient(t, e.url).do("POST", "/auth/password", M{"currentPassword": testPass, "newPassword": next}, 401)

	for _, email := range []string{adminEmail, ownerEmail, "op@example.com"} {
		current, other := login(t, e.url, email), login(t, e.url, email)
		current.do("POST", "/auth/password", M{"currentPassword": "errada", "newPassword": next}, 400)
		current.do("POST", "/auth/password", M{"currentPassword": testPass, "newPassword": "onze-letras"}, 400)
		current.do("POST", "/auth/password", M{"currentPassword": testPass, "newPassword": testPass}, 400)
		other.do("GET", "/auth/me", nil, 200)

		current.do("POST", "/auth/password", M{"currentPassword": testPass, "newPassword": next}, 204)
		current.do("GET", "/auth/me", nil, 200)
		other.do("GET", "/auth/me", nil, 401)
		newClient(t, e.url).do("POST", "/auth/login", M{"email": email, "password": testPass}, 401)
		newClient(t, e.url).do("POST", "/auth/login", M{"email": email, "password": next}, 200)
	}

	owner := newClient(t, e.url)
	owner.do("POST", "/auth/login", M{"email": ownerEmail, "password": next}, 200)
	changes := 0
	for _, l := range owner.list("/audit-logs?entity=user") {
		if l.(M)["action"] == "password_change" {
			changes++
		}
	}
	if changes != 2 {
		t.Errorf("got %d audited changes, want 2 (owner and operator)", changes)
	}
}

func TestChangePasswordRateLimit(t *testing.T) {
	e := setup(t)
	for range 5 {
		e.do("POST", "/auth/password", M{"currentPassword": "errada", "newPassword": "outra-senha-forte"}, 400)
	}
	e.do("POST", "/auth/password", M{"currentPassword": testPass, "newPassword": "outra-senha-forte"}, 429)
}

func TestSessionCookieName(t *testing.T) {
	e := setup(t)
	for _, c := range []struct {
		secure       bool
		domain, want string
	}{{true, "", "__Host-om_session"}, {true, "example.com", "om_session"}, {false, "", "om_session"}} {
		cfg := config.Config{SessionTTL: time.Hour, SessionIdle: time.Hour, CookieSecure: c.secure, CookieDomain: c.domain}
		router := httpapi.NewRouter(cfg, service.New(e.store), e.store)
		req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(`{"email":"`+ownerEmail+`","password":"`+testPass+`"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		var session *http.Cookie
		for _, cookie := range rec.Result().Cookies() {
			if cookie.HttpOnly {
				session = cookie
			}
		}
		if session == nil || session.Name != c.want || session.Path != "/" || session.Secure != c.secure {
			t.Fatalf("secure=%v domain=%q: got %+v", c.secure, c.domain, session)
		}
		me := httptest.NewRequest("GET", "/api/v1/auth/me", nil)
		me.AddCookie(session)
		rec = httptest.NewRecorder()
		if router.ServeHTTP(rec, me); rec.Code != 200 {
			t.Errorf("me with %s: status %d", session.Name, rec.Code)
		}
	}
}
