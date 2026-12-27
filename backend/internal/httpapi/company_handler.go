package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/oficina-mecanica/web/internal/service"
)

type resetPasswordRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (a *api) companyRoutes(r chi.Router) {
	r.Get("/companies", func(w http.ResponseWriter, r *http.Request) {
		v, err := a.svc.ListCompanies(r.Context())
		respond(w, r, http.StatusOK, v, err)
	})
	r.Post("/companies", withBody(func(w http.ResponseWriter, r *http.Request, in service.NewCompanyInput) {
		v, err := a.svc.CreateCompany(r.Context(), in)
		respond(w, r, http.StatusCreated, v, err)
	}))
	r.Put("/companies/{id}", withBody(func(w http.ResponseWriter, r *http.Request, in service.UpdateCompanyInput) {
		v, err := a.svc.UpdateCompany(r.Context(), chi.URLParam(r, "id"), in)
		respond(w, r, http.StatusOK, v, err)
	}))
	r.Post("/companies/{id}/access", a.accessCompany)
	r.Post("/companies/{id}/reset-password", withBody(func(w http.ResponseWriter, r *http.Request, in resetPasswordRequest) {
		if err := a.svc.ResetOwnerPassword(r.Context(), chi.URLParam(r, "id"), in.Email, in.Password); err != nil {
			writeDomainError(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
}
