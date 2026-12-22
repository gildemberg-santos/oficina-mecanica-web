package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/oficina-mecanica/web/internal/domain"
)

const maxBodyBytes = 1 << 20

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeData(w http.ResponseWriter, status int, v any) {
	writeJSON(w, status, map[string]any{"data": v})
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": apiError{code, message}})
}

func writeDomainError(w http.ResponseWriter, r *http.Request, err error) {
	for _, m := range []struct {
		kind   error
		status int
		code   string
	}{
		{domain.ErrValidation, http.StatusBadRequest, "VALIDATION_ERROR"},
		{domain.ErrNotFound, http.StatusNotFound, "NOT_FOUND"},
		{domain.ErrConflict, http.StatusConflict, "CONFLICT"},
		{domain.ErrUnauthorized, http.StatusUnauthorized, "UNAUTHORIZED"},
		{domain.ErrForbidden, http.StatusForbidden, "FORBIDDEN"},
		{domain.ErrCashRegisterClosed, http.StatusConflict, "CASH_REGISTER_CLOSED"},
		{domain.ErrCashRegisterOpen, http.StatusConflict, "CASH_REGISTER_OPEN"},
	} {
		if errors.Is(err, m.kind) {
			writeError(w, m.status, m.code, err.Error())
			return
		}
	}
	// Só o padrão da rota vai para o log: nunca URL, corpo ou dados pessoais.
	slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "err", err)
	writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Erro interno")
}

// decodeJSON lê um corpo JSON limitado, recusando campos desconhecidos.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return domain.Invalid("Envie o corpo como application/json")
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return domain.Invalid("JSON inválido")
	}
	if _, err := dec.Token(); err != io.EOF {
		return domain.Invalid("JSON inválido")
	}
	return nil
}

// respond escreve o resultado de um caso de uso.
func respond[T any](w http.ResponseWriter, r *http.Request, status int, v T, err error) {
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeData(w, status, v)
}

func noContent(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// withBody decodifica o corpo em In antes de chamar fn.
func withBody[In any](fn func(http.ResponseWriter, *http.Request, In)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in In
		if err := decodeJSON(w, r, &in); err != nil {
			writeDomainError(w, r, err)
			return
		}
		fn(w, r, in)
	}
}
