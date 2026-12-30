package httpapi

import (
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/service"
)

const photoContentType = "image/jpeg"

func (a *api) inspectionRoutes(r chi.Router) {
	const photo = "/work-orders/{id}/inspection/photos/{photoId}"
	// Com a vistoria desligada, o que já foi registrado continua visível.
	on := r.With(requireFeature(domain.FeatureInspection))
	on.Put("/work-orders/{id}/inspection", withBody(func(w http.ResponseWriter, r *http.Request, in service.InspectionInput) {
		v, err := a.svc.SaveInspection(r.Context(), chi.URLParam(r, "id"), in)
		respond(w, r, http.StatusOK, v, err)
	}))
	on.Post("/work-orders/{id}/inspection/photos", a.postInspectionPhoto)
	r.Get(photo, func(w http.ResponseWriter, r *http.Request) {
		data, err := a.svc.InspectionPhoto(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "photoId"))
		if err != nil {
			writeDomainError(w, r, err)
			return
		}
		w.Header().Set("Content-Type", photoContentType)
		_, _ = w.Write(data)
	})
	on.Delete(photo, func(w http.ResponseWriter, r *http.Request) {
		v, err := a.svc.DeleteInspectionPhoto(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "photoId"))
		respond(w, r, http.StatusOK, v, err)
	})
}

// postInspectionPhoto recebe a foto no próprio corpo, sem formulário, como a logo.
func (a *api) postInspectionPhoto(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Content-Type") != photoContentType {
		writeDomainError(w, r, domain.Invalid("A foto deve ser uma imagem JPEG"))
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		writeDomainError(w, r, domain.Invalid("A foto é grande demais"))
		return
	}
	v, err := a.svc.AddInspectionPhoto(r.Context(), chi.URLParam(r, "id"), r.URL.Query().Get("item"), data)
	respond(w, r, http.StatusCreated, v, err)
}
