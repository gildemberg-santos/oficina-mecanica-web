package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/oficina-mecanica/web/internal/domain"
)

const maxBodyBytes = 1 << 20

const (
	defaultPageSize = 20
	maxPageSize     = 100
	maxPage         = 1_000_000
)

type apiError struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"requestId,omitempty"`
}

// listMeta acompanha as listagens; page e pageSize só aparecem quando pedidos.
type listMeta struct {
	Page     int   `json:"page,omitempty"`
	PageSize int   `json:"pageSize,omitempty"`
	Total    int64 `json:"total"`
	// BalanceCents é o saldo de todas as parcelas do filtro, só em /receivables.
	BalanceCents *domain.MoneyCents `json:"balanceCents,omitempty"`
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
	writeJSON(w, status, map[string]any{"error": apiError{Code: code, Message: message}})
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
		{domain.ErrFeatureOff, http.StatusForbidden, "FEATURE_DISABLED"},
		{domain.ErrCashRegisterClosed, http.StatusConflict, "CASH_REGISTER_CLOSED"},
		{domain.ErrCashRegisterOpen, http.StatusConflict, "CASH_REGISTER_OPEN"},
	} {
		if errors.Is(err, m.kind) {
			writeError(w, m.status, m.code, err.Error())
			return
		}
	}
	slog.ErrorContext(r.Context(), "request failed", append(requestAttrs(r), "err", err)...)
	writeInternalError(w, r)
}

func writeInternalError(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusInternalServerError, map[string]any{
		"error": apiError{Code: "INTERNAL_ERROR", Message: "Erro interno", RequestID: requestID(r)}})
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

// pageFrom lê page e pageSize. Sem nenhum dos dois, a lista vem inteira.
func pageFrom(r *http.Request) (domain.Page, error) {
	q := r.URL.Query()
	if !q.Has("page") && !q.Has("pageSize") {
		return domain.Page{}, nil
	}
	p := domain.Page{Number: 1, Size: defaultPageSize}
	for _, f := range []struct {
		name string
		dst  *int
		max  int
	}{{"page", &p.Number, maxPage}, {"pageSize", &p.Size, maxPageSize}} {
		if !q.Has(f.name) {
			continue
		}
		n, err := strconv.Atoi(q.Get(f.name))
		if err != nil || n < 1 || n > f.max {
			return p, domain.Invalid("%s deve estar entre 1 e %d", f.name, f.max)
		}
		*f.dst = n
	}
	return p, nil
}

// listHandler responde uma listagem com a página pedida e o total.
func listHandler[T any](list func(*http.Request, domain.Page) (domain.List[T], error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, err := pageFrom(r)
		if err != nil {
			writeDomainError(w, r, err)
			return
		}
		v, err := list(r, page)
		writeList(w, r, page, v, nil, err)
	}
}

func writeList[T any](w http.ResponseWriter, r *http.Request, page domain.Page, v domain.List[T], balance *domain.MoneyCents, err error) {
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": v.Items,
		"meta": listMeta{Page: page.Number, PageSize: page.Size, Total: v.Total, BalanceCents: balance}})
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
