package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ProductHandler struct{ repo *repository.ProductRepository }

func NewProductHandler(repo *repository.ProductRepository) *ProductHandler {
	return &ProductHandler{repo: repo}
}
func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.List(r.Context(), r.URL.Query().Get("q"), r.URL.Query().Get("lowStock") == "true")
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}
func (h *ProductHandler) Get(w http.ResponseWriter, r *http.Request) {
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
	writeJSON(w, http.StatusOK, map[string]any{"data": item})
}
func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in repository.Product
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, 400, "INVALID_JSON", "JSON inválido", nil)
		return
	}
	if in.Description == "" {
		writeError(w, 400, "VALIDATION_ERROR", "Descrição é obrigatória", nil)
		return
	}
	in.Active = true
	item, err := h.repo.Create(r.Context(), in)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": item})
}
func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := repository.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		writeDomainError(w, domain.ErrValidation)
		return
	}
	var in repository.Product
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, 400, "INVALID_JSON", "JSON inválido", nil)
		return
	}
	if in.Description == "" {
		writeError(w, 400, "VALIDATION_ERROR", "Descrição é obrigatória", nil)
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
	writeJSON(w, http.StatusOK, map[string]any{"data": item})
}
func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
	w.WriteHeader(http.StatusNoContent)
}
