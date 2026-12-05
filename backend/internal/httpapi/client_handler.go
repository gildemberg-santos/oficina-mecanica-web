package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ClientHandler struct{ repo *repository.ClientRepository }

func NewClientHandler(repo *repository.ClientRepository) *ClientHandler {
	return &ClientHandler{repo: repo}
}

func (h *ClientHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.List(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *ClientHandler) Get(w http.ResponseWriter, r *http.Request) {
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

func (h *ClientHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in repository.Client
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "JSON inválido", nil)
		return
	}
	if in.Name == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Nome é obrigatório", nil)
		return
	}
	item, err := h.repo.Create(r.Context(), in)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": item})
}

func (h *ClientHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := repository.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		writeDomainError(w, domain.ErrValidation)
		return
	}
	var in repository.Client
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "JSON inválido", nil)
		return
	}
	if in.Name == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Nome é obrigatório", nil)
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

func (h *ClientHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
