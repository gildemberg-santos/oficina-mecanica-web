package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
	"github.com/oficina-mecanica/web/internal/service"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type WorkOrderHandler struct {
	repo *repository.WorkOrderRepository
	svc  *service.WorkOrderService
}

func NewWorkOrderHandler(repo *repository.WorkOrderRepository, svc *service.WorkOrderService) *WorkOrderHandler {
	return &WorkOrderHandler{repo: repo, svc: svc}
}

type workOrderRequest struct {
	ClientID  string                     `json:"clientId"`
	VehicleID *string                    `json:"vehicleId"`
	Status    string                     `json:"status"`
	Type      string                     `json:"type"`
	Mileage   int                        `json:"mileage"`
	Notes     string                     `json:"notes"`
	Items     []repository.WorkOrderItem `json:"items"`
}

func (h *WorkOrderHandler) toModel(req workOrderRequest) (repository.WorkOrder, error) {
	cid, err := repository.ObjectIDFromHex(req.ClientID)
	if err != nil {
		return repository.WorkOrder{}, domain.ErrValidation
	}
	var vid *bson.ObjectID
	if req.VehicleID != nil && *req.VehicleID != "" {
		v, err := repository.ObjectIDFromHex(*req.VehicleID)
		if err != nil {
			return repository.WorkOrder{}, domain.ErrValidation
		}
		vid = &v
	}
	return repository.WorkOrder{ClientID: cid, VehicleID: vid, Status: req.Status, Type: req.Type, Mileage: req.Mileage, Notes: req.Notes, Items: req.Items}, nil
}

func (h *WorkOrderHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.List(r.Context(), r.URL.Query().Get("status"), r.URL.Query().Get("clientId"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *WorkOrderHandler) Get(w http.ResponseWriter, r *http.Request) {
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

func (h *WorkOrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req workOrderRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, 400, "INVALID_JSON", "JSON inválido", nil)
		return
	}
	in, err := h.toModel(req)
	if err != nil {
		writeError(w, 400, "VALIDATION_ERROR", "IDs inválidos", nil)
		return
	}
	u, _ := UserFromContext(r.Context())
	in.CreatedBy = u.ID
	item, err := h.svc.Create(r.Context(), in)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": item})
}

func (h *WorkOrderHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := repository.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		writeDomainError(w, domain.ErrValidation)
		return
	}
	var req workOrderRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, 400, "INVALID_JSON", "JSON inválido", nil)
		return
	}
	in, err := h.toModel(req)
	if err != nil {
		writeError(w, 400, "VALIDATION_ERROR", "IDs inválidos", nil)
		return
	}
	item, err := h.svc.Update(r.Context(), id, in)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": item})
}

func (h *WorkOrderHandler) ChangeStatus(w http.ResponseWriter, r *http.Request) {
	id, err := repository.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		writeDomainError(w, domain.ErrValidation)
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, 400, "INVALID_JSON", "JSON inválido", nil)
		return
	}
	u, _ := UserFromContext(r.Context())
	item, err := h.svc.ChangeStatus(r.Context(), id, body.Status, u.ID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": item})
}

func (h *WorkOrderHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
