// Package config lê e valida a configuração do ambiente.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const production = "production"

type Config struct {
	AppEnv   string
	Port     string
	MongoURI string
	MongoDB  string
	// CORSAllowedOrigin vazio desliga o CORS: site e API na mesma origem.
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
	// Envio automático pelo WhatsApp, só para a empresa dona do número; vazios o mantêm desligado.
	WhatsAppCompanyID     string
	WhatsAppPhoneNumberID string
	WhatsAppAccessToken   string
}

// Load recusa configuração inválida: é melhor não subir do que subir errado.
func Load() (Config, error) {
	cfg := Config{
		AppEnv: getenv("APP_ENV", "development"),
		Port:   getenv("PORT", "8080"),
		// MONGODB_URI é o nome usado pelo Atlas e pelo brocados-lanches.
		MongoURI:              getenv("MONGO_URI", getenv("MONGODB_URI", "")),
		MongoDB:               getenv("MONGO_DB", ""),
		CORSAllowedOrigin:     getenv("CORS_ALLOWED_ORIGIN", ""),
		CookieDomain:          getenv("AUTH_COOKIE_DOMAIN", ""),
		BootstrapName:         getenv("ADMIN_BOOTSTRAP_NAME", ""),
		BootstrapEmail:        getenv("ADMIN_BOOTSTRAP_EMAIL", ""),
		BootstrapPassword:     os.Getenv("ADMIN_BOOTSTRAP_PASSWORD"),
		WhatsAppCompanyID:     getenv("WHATSAPP_COMPANY_ID", ""),
		WhatsAppPhoneNumberID: getenv("WHATSAPP_PHONE_NUMBER_ID", ""),
		WhatsAppAccessToken:   getenv("WHATSAPP_ACCESS_TOKEN", ""),
	}
	isProduction := cfg.AppEnv == production
	if !isProduction {
		// Em produção não há padrão, para nunca usar por engano o banco de desenvolvimento.
		if cfg.MongoURI == "" {
			cfg.MongoURI = "mongodb://localhost:27017/?directConnection=true"
		}
		cfg.MongoDB = getenv("MONGO_DB", "oficina_mecanica_dev")
		cfg.CORSAllowedOrigin = getenv("CORS_ALLOWED_ORIGIN", "http://localhost:5173")
	}

	var errs [5]error
	var ttl, idle int
	cfg.CookieSecure, errs[0] = boolean("AUTH_COOKIE_SECURE", isProduction)
	cfg.TrustProxy, errs[1] = boolean("TRUST_PROXY", false)
	ttl, errs[2] = positiveInt("AUTH_SESSION_TTL_HOURS", 12)
	idle, errs[3] = positiveInt("AUTH_SESSION_IDLE_MINUTES", 60)
	errs[4] = cfg.validate()
	if err := errors.Join(errs[:]...); err != nil {
		return Config{}, err
	}
	cfg.SessionTTL = time.Duration(ttl) * time.Hour
	cfg.SessionIdle = time.Duration(idle) * time.Minute
	return cfg, nil
}

// validate não repete valores nas mensagens: eles podem conter segredos.
func (c Config) validate() error {
	var errs []error
	check := func(ok bool, message string) {
		if !ok {
			errs = append(errs, errors.New(message))
		}
	}
	isProduction := c.AppEnv == production
	check(isProduction || c.AppEnv == "development" || c.AppEnv == "test", "APP_ENV deve ser development, test ou production")
	port, err := strconv.Atoi(c.Port)
	check(err == nil && port > 0 && port <= 65535, "PORT deve ser uma porta válida")
	check(strings.HasPrefix(c.MongoURI, "mongodb://") || strings.HasPrefix(c.MongoURI, "mongodb+srv://"),
		"MONGO_URI (ou MONGODB_URI) é obrigatória e deve começar com mongodb:// ou mongodb+srv:// (sem aspas)")
	check(c.MongoDB != "", "MONGO_DB é obrigatória em produção")
	check(c.CORSAllowedOrigin == "" || validOrigin(c.CORSAllowedOrigin, isProduction),
		"CORS_ALLOWED_ORIGIN deve ser só a origem, em minúsculas e sem barra no final (https em produção); deixe vazia se site e API têm o mesmo endereço")
	check(allOrNone(c.BootstrapName, c.BootstrapEmail, c.BootstrapPassword),
		"ADMIN_BOOTSTRAP_NAME, ADMIN_BOOTSTRAP_EMAIL e ADMIN_BOOTSTRAP_PASSWORD devem ser definidas juntas")
	check(allOrNone(c.WhatsAppCompanyID, c.WhatsAppPhoneNumberID, c.WhatsAppAccessToken),
		"WHATSAPP_COMPANY_ID, WHATSAPP_PHONE_NUMBER_ID e WHATSAPP_ACCESS_TOKEN devem ser definidas juntas")
	return errors.Join(errs...)
}

func allOrNone(values ...string) bool {
	filled := 0
	for _, v := range values {
		if v != "" {
			filled++
		}
	}
	return filled == 0 || filled == len(values)
}

// validOrigin exige a forma exata que o navegador envia no cabeçalho Origin.
func validOrigin(raw string, httpsOnly bool) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || raw != strings.ToLower(u.Scheme+"://"+u.Host) {
		return false
	}
	return u.Scheme == "https" || (u.Scheme == "http" && !httpsOnly)
}

func boolean(key string, fallback bool) (bool, error) {
	switch getenv(key, strconv.FormatBool(fallback)) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	}
	return false, fmt.Errorf("%s deve ser true ou false", key)
}

func positiveInt(key string, fallback int) (int, error) {
	n, err := strconv.Atoi(getenv(key, strconv.Itoa(fallback)))
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s deve ser um inteiro positivo", key)
	}
	return n, nil
}

// getenv ignora espaços nas pontas, comuns ao colar valores no painel da hospedagem.
func getenv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
