package httpapi

import (
	"github.com/go-chi/chi/v5"
	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"net/http"
)

type ServiceHandler struct{ repo *repository.ServiceRepository }

func NewServiceHandler(repo *repository.ServiceRepository) *ServiceHandler {
	return &ServiceHandler{repo: repo}
}
func (h *ServiceHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.List(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"data": items})
}
func (h *ServiceHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := repository.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		writeDomainError(w, domain.ErrValidation)
		return
	}
	item, err := h.repo.Get(r.Context(), id)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			writeDomainError(w, domain.ErrNotFound)
			return
		}
		writeDomainError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"data": item})
}
func (h *ServiceHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in repository.ServiceItem
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, 400, "INVALID_JSON", "JSON inválido", nil)
		return
	}
	if in.Description == "" {
		writeError(w, 400, "VALIDATION_ERROR", "Descrição é obrigatória", nil)
		return
	}
	item, err := h.repo.Create(r.Context(), in)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"data": item})
}
func (h *ServiceHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := repository.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		writeDomainError(w, domain.ErrValidation)
		return
	}
	var in repository.ServiceItem
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, 400, "INVALID_JSON", "JSON inválido", nil)
		return
	}
	item, err := h.repo.Update(r.Context(), id, in)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			writeDomainError(w, domain.ErrNotFound)
			return
		}
		writeDomainError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"data": item})
}
func (h *ServiceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := repository.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		writeDomainError(w, domain.ErrValidation)
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		if err == mongo.ErrNoDocuments {
			writeDomainError(w, domain.ErrNotFound)
			return
		}
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(204)
}
