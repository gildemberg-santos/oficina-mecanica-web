package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/oficina-mecanica/web/internal/service"
)

type rescheduleRequest struct {
	DueDate string `json:"dueDate"`
}

func (a *api) receivableRoutes(r chi.Router) {
	s := a.svc
	r.Post("/work-orders/{id}/payments", withBody(func(w http.ResponseWriter, r *http.Request, in service.PaymentInput) {
		v, err := s.PayOrder(r.Context(), chi.URLParam(r, "id"), in)
		respond(w, r, http.StatusOK, v, err)
	}))
	r.Post("/work-orders/{id}/refunds", withBody(func(w http.ResponseWriter, r *http.Request, in service.PaymentInput) {
		v, err := s.RefundOrder(r.Context(), chi.URLParam(r, "id"), in)
		respond(w, r, http.StatusOK, v, err)
	}))
	r.Get("/receivables", func(w http.ResponseWriter, r *http.Request) {
		page, err := pageFrom(r)
		if err != nil {
			writeDomainError(w, r, err)
			return
		}
		q := r.URL.Query()
		v, balance, err := s.ListReceivables(r.Context(), service.ReceivableFilter{Status: q.Get("status"), ClientName: q.Get("clientName")}, page)
		writeList(w, r, page, v, &balance, err)
	})
	r.Put("/receivables/{id}", withBody(func(w http.ResponseWriter, r *http.Request, in rescheduleRequest) {
		v, err := s.Reschedule(r.Context(), chi.URLParam(r, "id"), in.DueDate)
		respond(w, r, http.StatusOK, v, err)
	}))
	r.Post("/receivables/{id}/payments", withBody(func(w http.ResponseWriter, r *http.Request, in service.PaymentInput) {
		v, err := s.Receive(r.Context(), chi.URLParam(r, "id"), in)
		respond(w, r, http.StatusOK, v, err)
	}))
}
