package httpapi

import (
	"net/http"
	"os"
	"time"

	"github.com/oficina-mecanica/web/internal/repository"
	"github.com/oficina-mecanica/web/internal/service"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler { return &AuthHandler{auth: auth} }

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "JSON inválido", nil)
		return
	}
	res, err := h.auth.Login(r.Context(), req.Email, req.Password, r.UserAgent())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	secure := os.Getenv("AUTH_COOKIE_SECURE") == "true"
	http.SetCookie(w, &http.Cookie{
		Name:     "om_session",
		Value:    res.Token,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(12 * time.Hour),
	})
	writeJSON(w, http.StatusOK, map[string]any{"user": sanitizeUser(res.User)})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie("om_session")
	if err == nil {
		_ = h.auth.Logout(r.Context(), c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "om_session", Value: "", Path: "/", HttpOnly: true, MaxAge: -1})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Não autenticado", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": u})
}

func sanitizeUser(u repository.User) map[string]any {
	return map[string]any{
		"id": u.ID.Hex(), "name": u.Name, "email": u.Email, "role": u.Role, "active": u.Active,
	}
}
