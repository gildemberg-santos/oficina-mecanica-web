package httpapi

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/service"
)

const (
	sessionCookie = "om_session"
	csrfCookie    = "om_csrf"
	csrfHeader    = "X-CSRF-Token"
)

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
func requireAuth(svc *service.Service, policy service.SessionPolicy) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(sessionCookie)
			if err != nil || c.Value == "" {
				writeDomainError(w, r, domain.ErrUnauthorized)
				return
			}
			u, session, err := svc.Authenticate(r.Context(), c.Value, policy)
			if err != nil {
				writeDomainError(w, r, err)
				return
			}
			if r.Method != http.MethodGet && r.Method != http.MethodHead && !service.ValidCSRF(session, r.Header.Get(csrfHeader)) {
				writeError(w, http.StatusForbidden, "CSRF_INVALID", "Token de segurança inválido. Entre novamente.")
				return
			}
			actor := domain.Actor{ID: u.ID, Name: u.Name, Email: u.Email, Role: u.Role}
			next.ServeHTTP(w, r.WithContext(domain.WithActor(r.Context(), actor)))
		})
	}
}

func requireOwner(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if domain.ActorFrom(r.Context()).Role != domain.RoleOwner {
			writeDomainError(w, r, domain.ErrForbidden)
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

func (l *limiter) blocked(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.get(key, time.Now()).count >= l.max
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
