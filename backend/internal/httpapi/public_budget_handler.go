package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/oficina-mecanica/web/internal/platform/token"
	"github.com/oficina-mecanica/web/internal/service"
)

// budgetTokenHeader leva o token do link do cliente. Fora da URL, ele não aparece em logs de acesso.
const budgetTokenHeader = "X-Budget-Token"

type linkRefusal struct {
	UpdatedAt time.Time `json:"updatedAt"`
	Note      string    `json:"note"`
}

// publicBudgetRoutes atende o cliente da oficina, sem login: só o token dá acesso, e a um orçamento.
// Não há cookie envolvido, então não há CSRF a tratar.
func (a *api) publicBudgetRoutes(r chi.Router) {
	r.Get("/public/budget", a.byLink(func(r *http.Request, raw string) (service.PublicBudget, error) {
		return a.svc.BudgetByLink(r.Context(), raw)
	}))
	r.Post("/public/budget/approve", withBody(func(w http.ResponseWriter, r *http.Request, in service.ApprovalInput) {
		a.byLink(func(r *http.Request, raw string) (service.PublicBudget, error) {
			return a.svc.ApproveByLink(r.Context(), raw, in)
		})(w, r)
	}))
	r.Post("/public/budget/refuse", withBody(func(w http.ResponseWriter, r *http.Request, in linkRefusal) {
		a.byLink(func(r *http.Request, raw string) (service.PublicBudget, error) {
			return a.svc.RefuseByLink(r.Context(), raw, in.UpdatedAt, in.Note)
		})(w, r)
	}))
}

// byLink limita o uso de cada link e as tentativas com links inválidos. O limite por IP nunca barra
// um link válido: atrás do proxy da hospedagem, clientes diferentes podem chegar com o mesmo IP.
func (a *api) byLink(fn func(*http.Request, string) (service.PublicBudget, error)) http.HandlerFunc {
	tooMany := func(w http.ResponseWriter) {
		writeError(w, http.StatusTooManyRequests, "RATE_LIMITED", "Muitos acessos. Aguarde alguns minutos.")
	}
	return func(w http.ResponseWriter, r *http.Request) {
		raw := r.Header.Get(budgetTokenHeader)
		use := token.Hash(raw)
		if a.linkUses.blocked(use) {
			tooMany(w)
			return
		}
		v, err := fn(r, raw)
		if errors.Is(err, service.ErrBadLink) {
			ip := clientIP(r, a.cfg.TrustProxy)
			if a.linkMisses.blocked(ip) {
				tooMany(w)
				return
			}
			a.linkMisses.fail(ip)
		} else {
			a.linkUses.fail(use)
		}
		respond(w, r, http.StatusOK, v, err)
	}
}
