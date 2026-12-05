package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type CashHandler struct{ repo *repository.CashRepository }

func NewCashHandler(repo *repository.CashRepository) *CashHandler { return &CashHandler{repo: repo} }

func (h *CashHandler) Current(w http.ResponseWriter, r *http.Request) {
	c, err := h.repo.GetOpen(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if c == nil {
		writeJSON(w, 200, map[string]any{"data": nil})
		return
	}
	movs, _ := h.repo.ListMovements(r.Context(), c.ID)
	entries, exits, _ := h.repo.SumByType(r.Context(), c.ID)
	writeJSON(w, 200, map[string]any{"data": c, "movements": movs, "summary": map[string]any{"entriesCents": entries, "exitsCents": exits, "balanceCents": c.OpeningBalanceCents + entries - exits}})
}

func (h *CashHandler) Open(w http.ResponseWriter, r *http.Request) {
	var body struct {
		OpeningBalanceCents int64 `json:"openingBalanceCents"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, 400, "INVALID_JSON", "JSON inválido", nil)
		return
	}
	cur, err := h.repo.GetOpen(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if cur != nil {
		writeDomainError(w, domain.ErrCashRegisterOpen)
		return
	}
	u, _ := UserFromContext(r.Context())
	uid, _ := bson.ObjectIDFromHex(u.ID)
	c, err := h.repo.Open(r.Context(), body.OpeningBalanceCents, uid)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"data": c})
}

func (h *CashHandler) Close(w http.ResponseWriter, r *http.Request) {
	id, err := repository.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		writeDomainError(w, domain.ErrValidation)
		return
	}
	c, err := h.repo.Get(r.Context(), id)
	if err != nil {
		writeDomainError(w, domain.ErrNotFound)
		return
	}
	if c.Status != "open" {
		writeError(w, 409, "CONFLICT", "Caixa já está fechado", nil)
		return
	}
	entries, exits, err := h.repo.SumByType(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	u, _ := UserFromContext(r.Context())
	uid, _ := bson.ObjectIDFromHex(u.ID)
	if err := h.repo.Close(r.Context(), id, c.OpeningBalanceCents+entries-exits, uid); err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (h *CashHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.List(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"data": items})
}

func (h *CashHandler) AddMovement(w http.ResponseWriter, r *http.Request) {
	id, err := repository.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		writeDomainError(w, domain.ErrValidation)
		return
	}
	var body struct {
		Type          string  `json:"type"`
		Category      string  `json:"category"`
		Description   string  `json:"description"`
		AmountCents   int64   `json:"amountCents"`
		PaymentMethod string  `json:"paymentMethod"`
		WorkOrderID   *string `json:"workOrderId"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, 400, "INVALID_JSON", "JSON inválido", nil)
		return
	}
	if body.Type != "entrada" && body.Type != "saida" {
		writeError(w, 400, "VALIDATION_ERROR", "Tipo inválido", nil)
		return
	}
	if body.Description == "" || body.AmountCents <= 0 {
		writeError(w, 400, "VALIDATION_ERROR", "Descrição e valor são obrigatórios", nil)
		return
	}
	var woID *bson.ObjectID
	if body.WorkOrderID != nil && *body.WorkOrderID != "" {
		v, err := bson.ObjectIDFromHex(*body.WorkOrderID)
		if err == nil {
			woID = &v
		}
	}
	m, err := h.repo.AddMovement(r.Context(), repository.CashMovement{CashRegisterID: id, Type: body.Type, Category: body.Category, Description: body.Description, AmountCents: body.AmountCents, PaymentMethod: body.PaymentMethod, WorkOrderID: woID})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"data": m})
}

func (h *CashHandler) ListMovements(w http.ResponseWriter, r *http.Request) {
	id, err := repository.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		writeDomainError(w, domain.ErrValidation)
		return
	}
	items, err := h.repo.ListMovements(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"data": items})
}

func (h *CashHandler) UpdateMovement(w http.ResponseWriter, r *http.Request) {
	id, err := repository.ObjectIDFromHex(chi.URLParam(r, "movementId"))
	if err != nil {
		writeDomainError(w, domain.ErrValidation)
		return
	}
	var body struct {
		Type          string `json:"type"`
		Category      string `json:"category"`
		Description   string `json:"description"`
		AmountCents   int64  `json:"amountCents"`
		PaymentMethod string `json:"paymentMethod"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, 400, "INVALID_JSON", "JSON inválido", nil)
		return
	}
	m, err := h.repo.UpdateMovement(r.Context(), id, repository.CashMovement{Type: body.Type, Category: body.Category, Description: body.Description, AmountCents: body.AmountCents, PaymentMethod: body.PaymentMethod})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"data": m})
}

func (h *CashHandler) DeleteMovement(w http.ResponseWriter, r *http.Request) {
	id, err := repository.ObjectIDFromHex(chi.URLParam(r, "movementId"))
	if err != nil {
		writeDomainError(w, domain.ErrValidation)
		return
	}
	if err := h.repo.DeleteMovement(r.Context(), id); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
