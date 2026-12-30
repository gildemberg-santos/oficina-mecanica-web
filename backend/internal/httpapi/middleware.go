package httpapi

import (
	"context"
	"net"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/oficina-mecanica/web/internal/config"
	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/service"
)

const (
	baseSessionCookie = "om_session"
	csrfCookie        = "om_csrf"
	csrfHeader        = "X-CSRF-Token"
)

// sessionCookie devolve o nome do cookie de sessão. Com o prefixo __Host-, o
// navegador só o aceita por HTTPS e deste endereço exato, sem Domain.
func sessionCookie(cfg config.Config) string {
	if cfg.CookieSecure && cfg.CookieDomain == "" {
		return "__Host-" + baseSessionCookie
	}
	return baseSessionCookie
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// requireAuth exige sessão válida e, em escritas, o token CSRF.
func requireAuth(svc *service.Service, cookieName string, policy service.SessionPolicy) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(cookieName)
			if err != nil || c.Value == "" {
				writeDomainError(w, r, domain.ErrUnauthorized)
				return
			}
			account, session, err := svc.Authenticate(r.Context(), c.Value, policy)
			if err != nil {
				writeDomainError(w, r, err)
				return
			}
			if r.Method != http.MethodGet && r.Method != http.MethodHead && !service.ValidCSRF(session, r.Header.Get(csrfHeader)) {
				writeError(w, http.StatusForbidden, "CSRF_INVALID", "Token de segurança inválido. Entre novamente.")
				return
			}
			ctx := context.WithValue(domain.WithActor(r.Context(), account.Actor), accountKey{}, account)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

type accountKey struct{}

func accountFrom(ctx context.Context) service.Account {
	a, _ := ctx.Value(accountKey{}).(service.Account)
	return a
}

func requireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !slices.Contains(roles, domain.ActorFrom(r.Context()).Role) {
				writeDomainError(w, r, domain.ErrForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

var requireOwner = requireRole(domain.RoleOwner)

// forbidImpersonation recusa ao administrador, dentro de uma empresa, o que é pessoal da equipe.
func forbidImpersonation(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if domain.ActorFrom(r.Context()).Impersonating {
			writeDomainError(w, r, service.ErrImpersonating)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// limiter conta falhas por chave em janelas fixas. Vale para uma instância da API.
type limiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string]*bucket
}

type bucket struct {
	count int
	reset time.Time
}

func newLimiter(max int, window time.Duration) *limiter {
	return &limiter{max: max, window: window, hits: map[string]*bucket{}}
}

func (l *limiter) get(key string, now time.Time) *bucket {
	b := l.hits[key]
	if b == nil || now.After(b.reset) {
		for k, old := range l.hits {
			if now.After(old.reset) {
				delete(l.hits, k)
			}
		}
		b = &bucket{reset: now.Add(l.window)}
		l.hits[key] = b
	}
	return b
}

// blocked não guarda a chave: quem testa chaves ao acaso não ocupa memória.
func (l *limiter) blocked(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.hits[key]
	return b != nil && !time.Now().After(b.reset) && b.count >= l.max
}

func (l *limiter) fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.get(key, time.Now()).count++
}

func clientIP(r *http.Request, trustProxy bool) string {
	if ip := r.Header.Get("X-Real-IP"); trustProxy && ip != "" {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
