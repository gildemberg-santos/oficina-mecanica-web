package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/oficina-mecanica/web/internal/service"
)

type statusRequest struct {
	Status        string `json:"status"`
	PaymentMethod string `json:"paymentMethod"`
}

type refuseRequest struct {
	Note string `json:"note"`
}

func (a *api) workOrderRoutes(r chi.Router) {
	s := a.svc
	r.Get("/work-orders", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		v, err := s.ListWorkOrders(r.Context(), service.WorkOrderFilter{Status: q.Get("status"), Type: q.Get("type"), ClientName: q.Get("clientName"),
			Plate: q.Get("plate"), From: q.Get("from"), To: q.Get("to"), Stale: q.Get("stale") == "true"})
		respond(w, r, http.StatusOK, v, err)
	})
	r.Get("/work-orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, err := s.GetWorkOrder(r.Context(), chi.URLParam(r, "id"))
		respond(w, r, http.StatusOK, v, err)
	})
	r.Post("/work-orders", withBody(func(w http.ResponseWriter, r *http.Request, in service.WorkOrderInput) {
		v, err := s.CreateWorkOrder(r.Context(), in)
		respond(w, r, http.StatusCreated, v, err)
	}))
	r.Put("/work-orders/{id}", withBody(func(w http.ResponseWriter, r *http.Request, in service.WorkOrderInput) {
		v, err := s.UpdateWorkOrder(r.Context(), chi.URLParam(r, "id"), in)
		respond(w, r, http.StatusOK, v, err)
	}))
	r.Patch("/work-orders/{id}/status", withBody(func(w http.ResponseWriter, r *http.Request, in statusRequest) {
		v, err := s.ChangeStatus(r.Context(), chi.URLParam(r, "id"), in.Status, in.PaymentMethod)
		respond(w, r, http.StatusOK, v, err)
	}))
	r.Post("/work-orders/{id}/approve", withBody(func(w http.ResponseWriter, r *http.Request, in service.ApprovalInput) {
		v, err := s.ApproveBudget(r.Context(), chi.URLParam(r, "id"), in)
		respond(w, r, http.StatusOK, v, err)
	}))
	r.Post("/work-orders/{id}/refuse", withBody(func(w http.ResponseWriter, r *http.Request, in refuseRequest) {
		v, err := s.RefuseBudget(r.Context(), chi.URLParam(r, "id"), in.Note)
		respond(w, r, http.StatusOK, v, err)
	}))
	r.With(requireOwner).Delete("/work-orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		noContent(w, r, s.DeleteWorkOrder(r.Context(), chi.URLParam(r, "id")))
	})
}
