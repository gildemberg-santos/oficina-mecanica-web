package httpapi

import (
	"io"
	"net/http"

	"github.com/oficina-mecanica/web/internal/domain"
)

const logoContentType = "image/png"

func (a *api) getLogo(w http.ResponseWriter, r *http.Request) {
	logo, err := a.svc.Logo(r.Context())
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", logoContentType)
	_, _ = w.Write(logo.Data)
}

// putLogo recebe a imagem no próprio corpo, sem formulário.
func (a *api) putLogo(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Content-Type") != logoContentType {
		writeDomainError(w, r, domain.Invalid("A logo deve ser uma imagem PNG"))
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		writeDomainError(w, r, domain.Invalid("A logo deve ter até 1 MB"))
		return
	}
	v, err := a.svc.SetLogo(r.Context(), data)
	respond(w, r, http.StatusOK, v, err)
}

func (a *api) deleteLogo(w http.ResponseWriter, r *http.Request) {
	v, err := a.svc.DeleteLogo(r.Context())
	respond(w, r, http.StatusOK, v, err)
}
