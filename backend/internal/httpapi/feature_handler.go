package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/oficina-mecanica/web/internal/domain"
)

type featureRequest struct {
	Enabled *bool `json:"enabled"`
}

type companyFeaturesRequest struct {
	// Features são só as exceções; a chave ausente segue a geral.
	Features map[string]bool `json:"features"`
}

// featureRoutes são as chaves das funcionalidades, só do administrador (ADR 0013).
func (a *api) featureRoutes(r chi.Router) {
	r.Get("/features", func(w http.ResponseWriter, r *http.Request) {
		v, err := a.svc.ListFeatures(r.Context())
		respond(w, r, http.StatusOK, v, err)
	})
	r.Put("/features/{key}", withBody(func(w http.ResponseWriter, r *http.Request, in featureRequest) {
		if in.Enabled == nil {
			writeDomainError(w, r, domain.Invalid("Informe se a funcionalidade fica ligada"))
			return
		}
		noContent(w, r, a.svc.SetFeature(r.Context(), chi.URLParam(r, "key"), *in.Enabled))
	}))
	r.Put("/companies/{id}/features", withBody(func(w http.ResponseWriter, r *http.Request, in companyFeaturesRequest) {
		noContent(w, r, a.svc.SetCompanyFeatures(r.Context(), chi.URLParam(r, "id"), in.Features))
	}))
}

// requireFeature recusa a rota quando a funcionalidade está desligada para a empresa.
func requireFeature(key string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !accountFrom(r.Context()).Features[key] {
				writeDomainError(w, r, domain.ErrFeatureOff)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
