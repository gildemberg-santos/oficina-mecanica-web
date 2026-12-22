// Package config lê e valida a configuração do ambiente.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	AppEnv            string
	Port              string
	MongoURI          string
	MongoDB           string
	CORSAllowedOrigin string
	SessionTTL        time.Duration
	SessionIdle       time.Duration
	CookieSecure      bool
	CookieDomain      string
	// TrustProxy usa X-Real-IP; ligue apenas atrás de um proxy próprio.
	TrustProxy        bool
	BootstrapName     string
	BootstrapEmail    string
	BootstrapPassword string
}

func Load() (Config, error) {
	cfg := Config{
		AppEnv:            getenv("APP_ENV", "development"),
		Port:              getenv("PORT", "8080"),
		MongoURI:          getenv("MONGO_URI", "mongodb://localhost:27017/?directConnection=true"),
		MongoDB:           getenv("MONGO_DB", "oficina_mecanica_dev"),
		CORSAllowedOrigin: getenv("CORS_ALLOWED_ORIGIN", "http://localhost:5173"),
		CookieDomain:      os.Getenv("AUTH_COOKIE_DOMAIN"),
		TrustProxy:        os.Getenv("TRUST_PROXY") == "true",
		BootstrapName:     os.Getenv("ADMIN_BOOTSTRAP_NAME"),
		BootstrapEmail:    os.Getenv("ADMIN_BOOTSTRAP_EMAIL"),
		BootstrapPassword: os.Getenv("ADMIN_BOOTSTRAP_PASSWORD"),
	}
	cfg.CookieSecure = getenv("AUTH_COOKIE_SECURE", strconv.FormatBool(cfg.AppEnv == "production")) == "true"

	ttl, err := positiveInt("AUTH_SESSION_TTL_HOURS", 12)
	if err != nil {
		return Config{}, err
	}
	idle, err := positiveInt("AUTH_SESSION_IDLE_MINUTES", 60)
	if err != nil {
		return Config{}, err
	}
	cfg.SessionTTL = time.Duration(ttl) * time.Hour
	cfg.SessionIdle = time.Duration(idle) * time.Minute
	return cfg, nil
}

func positiveInt(key string, fallback int) (int, error) {
	n, err := strconv.Atoi(getenv(key, strconv.Itoa(fallback)))
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s deve ser um inteiro positivo", key)
	}
	return n, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
