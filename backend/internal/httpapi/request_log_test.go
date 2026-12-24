package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/oficina-mecanica/web/internal/config"
	"github.com/oficina-mecanica/web/internal/httpapi"
)

type pinger func(context.Context) error

func (p pinger) Ping(ctx context.Context) error { return p(ctx) }

// serve atende uma requisição e devolve a resposta e as linhas de log.
func serve(t *testing.T, h http.Handler, r *http.Request) (*httptest.ResponseRecorder, string, []M) {
	t.Helper()
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	defer slog.SetDefault(previous)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	lines := []M{}
	for dec := json.NewDecoder(strings.NewReader(buf.String())); dec.More(); {
		var line M
		if err := dec.Decode(&line); err != nil {
			t.Fatal(err)
		}
		lines = append(lines, line)
	}
	return rec, buf.String(), lines
}

func TestRequestLogHasRouteAndNoPersonalData(t *testing.T) {
	router := httpapi.NewRouter(config.Config{}, nil, pinger(func(context.Context) error { return nil }))
	req := httptest.NewRequest("GET", "/api/v1/clients/id-secreto?q=nome-de-cliente", nil)
	req.Header.Set("X-Request-ID", "forjado")
	rec, raw, lines := serve(t, router, req)
	id := rec.Header().Get("X-Request-ID")
	if len(lines) != 1 || id == "" || id == "forjado" {
		t.Fatalf("id %q, log %s", id, raw)
	}
	l := lines[0]
	if l["requestId"] != id || l["route"] != "/api/v1/clients/{id}" || l["status"] != 401.0 || l["method"] != "GET" || l["durationMs"] == nil {
		t.Errorf("got %v", l)
	}
	for _, private := range []string{"nome-de-cliente", "id-secreto", "forjado"} {
		if strings.Contains(raw, private) {
			t.Errorf("%q in the log: %s", private, raw)
		}
	}
	if _, raw, _ := serve(t, router, httptest.NewRequest("GET", "/nome-de-cliente", nil)); strings.Contains(raw, "nome-de-cliente") {
		t.Errorf("unknown path in the log: %s", raw)
	}
	if _, raw, _ := serve(t, router, httptest.NewRequest("GET", "/readyz", nil)); raw != "" {
		t.Errorf("health check logged: %s", raw)
	}
}

func TestPanicBecomesInternalError(t *testing.T) {
	router := httpapi.NewRouter(config.Config{}, nil, pinger(func(context.Context) error { panic("falha") }))
	rec, raw, lines := serve(t, router, httptest.NewRequest("GET", "/readyz", nil))
	var body struct{ Error M }
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	id := rec.Header().Get("X-Request-ID")
	if rec.Code != 500 || body.Error["code"] != "INTERNAL_ERROR" || body.Error["requestId"] != id {
		t.Errorf("got %d %s", rec.Code, rec.Body)
	}
	if len(lines) != 2 || lines[0]["msg"] != "panic" || lines[0]["requestId"] != id || lines[1]["level"] != "ERROR" {
		t.Errorf("log: %s", raw)
	}
}
