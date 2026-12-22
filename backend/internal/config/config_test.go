package config

import "testing"

func TestLoad(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("AUTH_COOKIE_SECURE", "")
	t.Setenv("AUTH_SESSION_TTL_HOURS", "2")
	cfg, err := Load()
	if err != nil || !cfg.CookieSecure || cfg.SessionTTL.Hours() != 2 {
		t.Fatalf("unexpected config %+v %v", cfg, err)
	}
	t.Setenv("AUTH_SESSION_TTL_HOURS", "x")
	if _, err := Load(); err == nil {
		t.Fatal("expected error")
	}
}
