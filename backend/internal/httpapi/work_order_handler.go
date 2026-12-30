package httpapi

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/service"
)

// versionRequest traz a versão da OS que a tela mostrava.
type versionRequest struct {
	UpdatedAt time.Time `json:"updatedAt"`
}

type refuseRequest struct {
	Note string `json:"note"`
}

func (a *api) workOrderRoutes(r chi.Router) {
	s := a.svc
	r.Get("/work-orders", listHandler(func(r *http.Request, page domain.Page) (domain.List[service.WorkOrderView], error) {
		q := r.URL.Query()
		return s.ListWorkOrders(r.Context(), service.WorkOrderFilter{Status: q.Get("status"), Type: q.Get("type"), ClientName: q.Get("clientName"),
			Plate: q.Get("plate"), From: q.Get("from"), To: q.Get("to"), Stale: q.Get("stale") == "true"}, page)
	}))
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
	r.Patch("/work-orders/{id}/status", withBody(func(w http.ResponseWriter, r *http.Request, in service.StatusInput) {
		v, err := s.ChangeStatus(r.Context(), chi.URLParam(r, "id"), in)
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
	r.With(requireFeature(domain.FeatureApprovalLink)).Post("/work-orders/{id}/approval-link", withBody(func(w http.ResponseWriter, r *http.Request, in versionRequest) {
		v, err := s.CreateApprovalLink(r.Context(), chi.URLParam(r, "id"), in.UpdatedAt)
		respond(w, r, http.StatusCreated, v, err)
	}))
	r.Delete("/work-orders/{id}/approval-link", func(w http.ResponseWriter, r *http.Request) {
		v, err := s.RevokeApprovalLink(r.Context(), chi.URLParam(r, "id"))
		respond(w, r, http.StatusOK, v, err)
	})
	messages := r.With(requireFeature(domain.FeatureWhatsApp))
	messages.Get("/work-orders/{id}/messages/{kind}", func(w http.ResponseWriter, r *http.Request) {
		v, err := s.PreviewMessage(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "kind"))
		respond(w, r, http.StatusOK, v, err)
	})
	messages.Post("/work-orders/{id}/messages/{kind}", withBody(func(w http.ResponseWriter, r *http.Request, in versionRequest) {
		v, err := s.SendMessage(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "kind"), in.UpdatedAt)
		respond(w, r, http.StatusOK, v, err)
	}))
	a.inspectionRoutes(r)
	r.With(requireOwner).Delete("/work-orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		noContent(w, r, s.DeleteWorkOrder(r.Context(), chi.URLParam(r, "id")))
	})
}
