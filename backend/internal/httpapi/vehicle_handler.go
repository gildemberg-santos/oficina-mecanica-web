package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type VehicleHandler struct{ repo *repository.VehicleRepository }

func NewVehicleHandler(repo *repository.VehicleRepository) *VehicleHandler {
	return &VehicleHandler{repo: repo}
}

type vehicleRequest struct {
	ClientID string `json:"clientId"`
	Plate    string `json:"plate"`
	Model    string `json:"model"`
	Brand    string `json:"brand"`
	Year     int    `json:"year"`
	Color    string `json:"color"`
	Mileage  int    `json:"mileage"`
}

func (h *VehicleHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.List(r.Context(), r.URL.Query().Get("clientId"), r.URL.Query().Get("plate"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}
func (h *VehicleHandler) Get(w http.ResponseWriter, r *http.Request) {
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
func (h *VehicleHandler) toModel(req vehicleRequest) (repository.Vehicle, error) {
	cid, err := repository.ObjectIDFromHex(req.ClientID)
	if err != nil {
		return repository.Vehicle{}, domain.ErrValidation
	}
	return repository.Vehicle{ClientID: cid, Plate: req.Plate, Model: req.Model, Brand: req.Brand, Year: req.Year, Color: req.Color, Mileage: req.Mileage}, nil
}
func (h *VehicleHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req vehicleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, 400, "INVALID_JSON", "JSON inválido", nil)
		return
	}
	v, err := h.toModel(req)
	if err != nil {
		writeError(w, 400, "VALIDATION_ERROR", "clientId inválido", nil)
		return
	}
	item, err := h.repo.Create(r.Context(), v)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": item})
}
func (h *VehicleHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := repository.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		writeDomainError(w, domain.ErrValidation)
		return
	}
	var req vehicleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, 400, "INVALID_JSON", "JSON inválido", nil)
		return
	}
	v, err := h.toModel(req)
	if err != nil {
		writeError(w, 400, "VALIDATION_ERROR", "clientId inválido", nil)
		return
	}
	item, err := h.repo.Update(r.Context(), id, v)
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
func (h *VehicleHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
