package config

import (
	"strings"
	"testing"
)

// setEnv parte de um ambiente limpo, para o .env de quem roda não interferir.
func setEnv(t *testing.T, env map[string]string) {
	t.Helper()
	for _, k := range []string{"APP_ENV", "PORT", "MONGO_URI", "MONGODB_URI", "MONGO_DB", "CORS_ALLOWED_ORIGIN", "AUTH_COOKIE_SECURE",
		"AUTH_COOKIE_DOMAIN", "AUTH_SESSION_TTL_HOURS", "AUTH_SESSION_IDLE_MINUTES", "TRUST_PROXY",
		"ADMIN_BOOTSTRAP_NAME", "ADMIN_BOOTSTRAP_EMAIL", "ADMIN_BOOTSTRAP_PASSWORD",
		"WHATSAPP_COMPANY_ID", "WHATSAPP_PHONE_NUMBER_ID", "WHATSAPP_ACCESS_TOKEN"} {
		t.Setenv(k, env[k])
	}
}

func prod(extra ...string) map[string]string {
	env := map[string]string{"APP_ENV": "production", "MONGO_URI": "mongodb+srv://u:segredo@host/", "MONGO_DB": "oficina_mecanica"}
	for i := 0; i < len(extra); i += 2 {
		env[extra[i]] = extra[i+1]
	}
	return env
}

func TestLoadDefaults(t *testing.T) {
	setEnv(t, nil)
	cfg, err := Load()
	if err != nil || cfg.CookieSecure || cfg.MongoDB != "oficina_mecanica_dev" || cfg.CORSAllowedOrigin == "" {
		t.Fatalf("unexpected config %+v %v", cfg, err)
	}
}

func TestLoadProduction(t *testing.T) {
	setEnv(t, prod("AUTH_SESSION_TTL_HOURS", "2"))
	cfg, err := Load()
	if err != nil || !cfg.CookieSecure || cfg.SessionTTL.Hours() != 2 || cfg.CORSAllowedOrigin != "" {
		t.Fatalf("unexpected config %+v %v", cfg, err)
	}
	setEnv(t, prod("CORS_ALLOWED_ORIGIN", "https://oficina.example.com"))
	if _, err := Load(); err != nil {
		t.Fatal(err)
	}
}

func TestLoadWhatsApp(t *testing.T) {
	setEnv(t, prod("WHATSAPP_COMPANY_ID", "empresa", "WHATSAPP_PHONE_NUMBER_ID", "123", "WHATSAPP_ACCESS_TOKEN", "falso"))
	if cfg, err := Load(); err != nil || cfg.WhatsAppCompanyID != "empresa" || cfg.WhatsAppPhoneNumberID != "123" || cfg.WhatsAppAccessToken != "falso" {
		t.Fatalf("unexpected config %v", err)
	}
}

func TestLoadMongoURI(t *testing.T) {
	for _, c := range []struct{ uri, alias, want string }{
		{"", "mongodb+srv://alias/", "mongodb+srv://alias/"},
		{"mongodb://principal/", "mongodb://alias/", "mongodb://principal/"},
		{" mongodb://principal/\n", "", "mongodb://principal/"},
	} {
		setEnv(t, prod("MONGO_URI", c.uri, "MONGODB_URI", c.alias))
		if cfg, err := Load(); err != nil || cfg.MongoURI != c.want {
			t.Errorf("%+v: got %q %v", c, cfg.MongoURI, err)
		}
	}
}

func TestLoadRejectsInvalid(t *testing.T) {
	for _, c := range [][2]string{
		{"APP_ENV", "prod"}, {"PORT", "0"}, {"MONGO_URI", ""}, {"MONGO_URI", `"mongodb://u:segredo@host"`}, {"MONGO_DB", ""},
		{"CORS_ALLOWED_ORIGIN", "https://SEU-FRONTEND.onrender.com"}, {"CORS_ALLOWED_ORIGIN", "https://a.com/"},
		{"CORS_ALLOWED_ORIGIN", "http://a.com"}, {"CORS_ALLOWED_ORIGIN", "*"}, {"AUTH_COOKIE_SECURE", "sim"},
		{"TRUST_PROXY", "1"}, {"AUTH_SESSION_TTL_HOURS", "x"}, {"AUTH_SESSION_IDLE_MINUTES", "0"},
		{"ADMIN_BOOTSTRAP_EMAIL", "a@example.com"}, {"WHATSAPP_ACCESS_TOKEN", "segredo"},
	} {
		setEnv(t, prod(c[0], c[1]))
		_, err := Load()
		if err == nil || !strings.Contains(err.Error(), c[0]) {
			t.Errorf("%s=%q: got %v", c[0], c[1], err)
		} else if strings.Contains(err.Error(), "segredo") {
			t.Errorf("%s: message leaks the value", c[0])
		}
	}
}
