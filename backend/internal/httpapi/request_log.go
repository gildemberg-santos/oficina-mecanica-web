package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/oficina-mecanica/web/internal/platform/ids"
)

const requestIDHeader = "X-Request-ID"

type requestIDKey struct{}

func requestID(r *http.Request) string {
	id, _ := r.Context().Value(requestIDKey{}).(string)
	return id
}

// requestAttrs identifica a requisição no log. Vai só o padrão da rota: nunca URL,
// corpo ou dados pessoais.
func requestAttrs(r *http.Request) []any {
	route := ""
	if rc := chi.RouteContext(r.Context()); rc != nil {
		route = rc.RoutePattern()
	}
	return []any{"requestId", requestID(r), "method", r.Method, "route", route}
}

// requestLog dá um ID a cada requisição, registra o resultado e converte panics em
// erro 500. O ID é sempre gerado aqui: um recebido do cliente poderia levar dados ao log.
func requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start, id := time.Now(), ids.New()
		w.Header().Set(requestIDHeader, id)
		r = r.WithContext(context.WithValue(r.Context(), requestIDKey{}, id))
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		defer func() {
			if p := recover(); p != nil {
				if p == http.ErrAbortHandler {
					panic(p)
				}
				slog.ErrorContext(r.Context(), "panic", append(requestAttrs(r), "err", p, "stack", string(debug.Stack()))...)
				if ww.Status() == 0 {
					writeInternalError(ww, r)
				}
			}
			status, level := ww.Status(), slog.LevelInfo
			if status == 0 {
				status = http.StatusOK
			}
			if status >= http.StatusInternalServerError {
				level = slog.LevelError
			} else if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
				return // a plataforma consulta a cada poucos segundos
			}
			slog.Log(r.Context(), level, "request", append(requestAttrs(r), "status", status, "durationMs", time.Since(start).Milliseconds())...)
		}()
		next.ServeHTTP(ww, r)
	})
}
