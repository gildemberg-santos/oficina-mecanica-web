package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/oficina-mecanica/web/internal/domain"
)

type apiError struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string, details interface{}) {
	writeJSON(w, status, map[string]any{"error": apiError{Code: code, Message: message, Details: details}})
}

func writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrValidation):
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Recurso não encontrado", nil)
	case errors.Is(err, domain.ErrConflict):
		writeError(w, http.StatusConflict, "CONFLICT", err.Error(), nil)
	case errors.Is(err, domain.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Não autenticado", nil)
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, "FORBIDDEN", "Sem permissão", nil)
	case errors.Is(err, domain.ErrCashRegisterClosed):
		writeError(w, http.StatusConflict, "CASH_REGISTER_CLOSED", "Não há caixa aberto. Abra o caixa antes de entregar a OS.", nil)
	case errors.Is(err, domain.ErrCashRegisterOpen):
		writeError(w, http.StatusConflict, "CASH_REGISTER_OPEN", "Já existe um caixa aberto.", nil)
	default:
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Erro interno", nil)
	}
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}
