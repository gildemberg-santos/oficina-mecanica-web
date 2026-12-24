package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/service"
)

const deleteConfirmation = "EXCLUIR"

type openCashRequest struct {
	OpeningBalanceCents domain.MoneyCents `json:"openingBalanceCents"`
}

type closeCashRequest struct {
	CountedCashCents *domain.MoneyCents `json:"countedCashCents"`
}

type launchRequest struct {
	WorkOrderIDs  []string `json:"workOrderIds"`
	PaymentMethod string   `json:"paymentMethod"`
}

func (a *api) cashRoutes(r chi.Router) {
	s := a.svc
	r.Get("/cash-registers", listHandler(func(r *http.Request, page domain.Page) (domain.List[domain.CashRegister], error) {
		return s.ClosedCash(r.Context(), page)
	}))
	r.Get("/cash-registers/current", func(w http.ResponseWriter, r *http.Request) {
		v, err := s.CurrentCash(r.Context())
		respond(w, r, http.StatusOK, v, err)
	})
	r.Get("/cash-registers/pending-work-orders", func(w http.ResponseWriter, r *http.Request) {
		v, err := s.PendingOrders(r.Context())
		respond(w, r, http.StatusOK, v, err)
	})
	r.Post("/cash-registers/open", withBody(func(w http.ResponseWriter, r *http.Request, in openCashRequest) {
		v, err := s.OpenCash(r.Context(), in.OpeningBalanceCents)
		respond(w, r, http.StatusCreated, v, err)
	}))
	r.Get("/cash-registers/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, err := s.CashDetail(r.Context(), chi.URLParam(r, "id"))
		respond(w, r, http.StatusOK, v, err)
	})
	r.Post("/cash-registers/{id}/close", withBody(func(w http.ResponseWriter, r *http.Request, in closeCashRequest) {
		v, err := s.CloseCash(r.Context(), chi.URLParam(r, "id"), in.CountedCashCents)
		respond(w, r, http.StatusOK, v, err)
	}))
	r.With(requireOwner).Delete("/cash-registers/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("confirm") != deleteConfirmation {
			writeDomainError(w, r, domain.Invalid("Confirme a exclusão informando %s", deleteConfirmation))
			return
		}
		noContent(w, r, s.DeleteCash(r.Context(), chi.URLParam(r, "id")))
	})
	r.Post("/cash-registers/{id}/movements", withBody(func(w http.ResponseWriter, r *http.Request, in service.MovementInput) {
		v, err := s.AddMovement(r.Context(), chi.URLParam(r, "id"), in)
		respond(w, r, http.StatusCreated, v, err)
	}))
	r.Post("/cash-registers/{id}/work-orders", withBody(func(w http.ResponseWriter, r *http.Request, in launchRequest) {
		noContent(w, r, s.LaunchOrders(r.Context(), chi.URLParam(r, "id"), in.WorkOrderIDs, in.PaymentMethod))
	}))
	r.With(requireOwner).Put("/cash-movements/{id}", withBody(func(w http.ResponseWriter, r *http.Request, in service.MovementInput) {
		v, err := s.UpdateMovement(r.Context(), chi.URLParam(r, "id"), in)
		respond(w, r, http.StatusOK, v, err)
	}))
	r.With(requireOwner).Delete("/cash-movements/{id}", func(w http.ResponseWriter, r *http.Request) {
		noContent(w, r, s.DeleteMovement(r.Context(), chi.URLParam(r, "id")))
	})
}
