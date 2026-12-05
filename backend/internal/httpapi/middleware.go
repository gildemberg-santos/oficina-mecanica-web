package httpapi

import (
	"context"
	"net/http"

	"github.com/oficina-mecanica/web/internal/service"
)

type ctxKey string

const userCtxKey ctxKey = "user"

type AuthUser struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

func UserFromContext(ctx context.Context) (AuthUser, bool) {
	u, ok := ctx.Value(userCtxKey).(AuthUser)
	return u, ok
}

func RequireAuth(auth *service.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie("om_session")
			if err != nil || c.Value == "" {
				writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Não autenticado", nil)
				return
			}
			u, err := auth.Me(r.Context(), c.Value)
			if err != nil {
				writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Não autenticado", nil)
				return
			}
			au := AuthUser{ID: u.ID.Hex(), Name: u.Name, Email: u.Email, Role: u.Role}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userCtxKey, au)))
		})
	}
}

func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := map[string]bool{}
	for _, r := range roles {
		allowed[r] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := UserFromContext(r.Context())
			if !ok || !allowed[u.Role] {
				writeError(w, http.StatusForbidden, "FORBIDDEN", "Sem permissão", nil)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
