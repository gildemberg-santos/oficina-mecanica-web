// Package httpapi expõe a API REST.
package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/oficina-mecanica/web/internal/config"
	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/service"
)

// Pinger verifica a disponibilidade do banco.
type Pinger interface{ Ping(context.Context) error }

type api struct {
	cfg    config.Config
	svc    *service.Service
	policy service.SessionPolicy
	logins *limiter
	// linkUses conta os acessos por link do cliente; linkMisses, os links inválidos por IP.
	linkUses, linkMisses *limiter
}

func NewRouter(cfg config.Config, svc *service.Service, db Pinger) http.Handler {
	a := &api{cfg: cfg, svc: svc, policy: service.SessionPolicy{TTL: cfg.SessionTTL, Idle: cfg.SessionIdle},
		logins:   newLimiter(5, 5*time.Minute),
		linkUses: newLimiter(60, 5*time.Minute), linkMisses: newLimiter(30, 5*time.Minute)}

	r := chi.NewRouter()
	r.Use(requestLog, middleware.Timeout(30*time.Second), securityHeaders)
	// Sem origem configurada não há CORS: a biblioteca liberaria todas.
	if cfg.CORSAllowedOrigin != "" {
		r.Use(cors.Handler(cors.Options{
			AllowedOrigins:   []string{cfg.CORSAllowedOrigin},
			AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowedHeaders:   []string{"Accept", "Content-Type", csrfHeader, budgetTokenHeader},
			AllowCredentials: true,
			MaxAge:           300,
		}))
	}

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "error"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/login", withBody(a.login))
		a.publicBudgetRoutes(r)
		r.Group(func(r chi.Router) {
			r.Use(requireAuth(svc, sessionCookie(cfg), a.policy))
			r.Get("/auth/me", func(w http.ResponseWriter, r *http.Request) {
				writeData(w, http.StatusOK, accountFrom(r.Context()))
			})
			r.Post("/auth/logout", a.logout)
			r.Post("/auth/password", withBody(a.changePassword))
			r.Post("/auth/leave-company", a.leaveCompany)
			// Administração da plataforma: empresas.
			r.Group(func(r chi.Router) {
				r.Use(requireRole(domain.RoleAdmin))
				a.companyRoutes(r)
				a.featureRoutes(r)
			})
			// Dados da empresa do usuário.
			r.Group(func(r chi.Router) {
				r.Use(requireRole(domain.RoleOwner, domain.RoleOperator))
				a.catalogRoutes(r)
				a.workOrderRoutes(r)
				a.cashRoutes(r)
				a.receivableRoutes(r)
				r.Get("/company/logo", a.getLogo)
				r.Get("/dashboard/summary", func(w http.ResponseWriter, r *http.Request) {
					v, err := svc.Dashboard(r.Context())
					respond(w, r, http.StatusOK, v, err)
				})
				r.Group(func(r chi.Router) {
					r.Use(requireOwner)
					r.Get("/dashboard/charts", func(w http.ResponseWriter, r *http.Request) {
						v, err := svc.DashboardCharts(r.Context())
						respond(w, r, http.StatusOK, v, err)
					})
					r.Put("/company/card-fees", withBody(func(w http.ResponseWriter, r *http.Request, in domain.CardFees) {
						v, err := svc.SetCardFees(r.Context(), in)
						respond(w, r, http.StatusOK, v, err)
					}))
					r.Put("/company/logo", a.putLogo)
					r.Delete("/company/logo", a.deleteLogo)
					r.Get("/users", func(w http.ResponseWriter, r *http.Request) {
						v, err := svc.ListUsers(r.Context())
						respond(w, r, http.StatusOK, v, err)
					})
					r.Post("/users", withBody(func(w http.ResponseWriter, r *http.Request, in service.UserInput) {
						v, err := svc.CreateUser(r.Context(), in)
						respond(w, r, http.StatusCreated, v, err)
					}))
					r.Put("/users/{id}", withBody(func(w http.ResponseWriter, r *http.Request, in service.UserInput) {
						v, err := svc.UpdateUser(r.Context(), chi.URLParam(r, "id"), in)
						respond(w, r, http.StatusOK, v, err)
					}))
					r.Get("/audit-logs", func(w http.ResponseWriter, r *http.Request) {
						v, err := svc.AuditLogs(r.Context(), r.URL.Query().Get("entity"))
						respond(w, r, http.StatusOK, v, err)
					})
				})
			})
		})
	})
	return r
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (a *api) cookie(name, value string, expires time.Time, httpOnly bool) *http.Cookie {
	c := &http.Cookie{Name: name, Value: value, Path: "/", Domain: a.cfg.CookieDomain, Expires: expires,
		HttpOnly: httpOnly, Secure: a.cfg.CookieSecure, SameSite: http.SameSiteLaxMode}
	if value == "" {
		c.MaxAge = -1
	}
	return c
}

func (a *api) login(w http.ResponseWriter, r *http.Request, in loginRequest) {
	key := clientIP(r, a.cfg.TrustProxy) + "|" + strings.ToLower(strings.TrimSpace(in.Email))
	if a.logins.blocked(key) {
		writeError(w, http.StatusTooManyRequests, "RATE_LIMITED", "Muitas tentativas. Aguarde alguns minutos.")
		return
	}
	res, err := a.svc.Login(r.Context(), in.Email, in.Password, a.policy)
	if errors.Is(err, domain.ErrUnauthorized) {
		a.logins.fail(key)
		writeError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "E-mail ou senha inválidos")
		return
	}
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	a.startSession(w, res)
}

// startSession grava os cookies da sessão nova e devolve a conta.
func (a *api) startSession(w http.ResponseWriter, res service.LoginResult) {
	http.SetCookie(w, a.cookie(sessionCookie(a.cfg), res.Token, res.ExpiresAt, true))
	// Legível pelo frontend, que o devolve no cabeçalho X-CSRF-Token.
	http.SetCookie(w, a.cookie(csrfCookie, res.CSRF, res.ExpiresAt, false))
	writeData(w, http.StatusOK, res.Account)
}

// sessionToken é o token da sessão em uso; requireAuth já garantiu que existe.
func (a *api) sessionToken(r *http.Request) string {
	c, _ := r.Cookie(sessionCookie(a.cfg))
	return c.Value
}

// accessCompany troca a sessão do administrador por uma dentro da empresa.
func (a *api) accessCompany(w http.ResponseWriter, r *http.Request) {
	res, err := a.svc.AccessCompany(r.Context(), a.sessionToken(r), chi.URLParam(r, "id"), a.policy)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	a.startSession(w, res)
}

// leaveCompany volta o administrador para a administração da plataforma.
func (a *api) leaveCompany(w http.ResponseWriter, r *http.Request) {
	res, err := a.svc.LeaveCompany(r.Context(), a.sessionToken(r), a.policy)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	a.startSession(w, res)
}

type changePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func (a *api) changePassword(w http.ResponseWriter, r *http.Request, in changePasswordRequest) {
	// Uma sessão deixada aberta não pode servir para adivinhar a senha.
	key := "password|" + domain.ActorFrom(r.Context()).ID
	if a.logins.blocked(key) {
		writeError(w, http.StatusTooManyRequests, "RATE_LIMITED", "Muitas tentativas. Aguarde alguns minutos.")
		return
	}
	c, err := r.Cookie(sessionCookie(a.cfg))
	if err == nil {
		err = a.svc.ChangePassword(r.Context(), c.Value, in.CurrentPassword, in.NewPassword)
	}
	if errors.Is(err, service.ErrWrongPassword) {
		a.logins.fail(key)
	}
	noContent(w, r, err)
}

func (a *api) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie(a.cfg)); err == nil {
		if err := a.svc.Logout(r.Context(), c.Value); err != nil {
			writeDomainError(w, r, err)
			return
		}
	}
	http.SetCookie(w, a.cookie(sessionCookie(a.cfg), "", time.Time{}, true))
	http.SetCookie(w, a.cookie(csrfCookie, "", time.Time{}, false))
	w.WriteHeader(http.StatusNoContent)
}
