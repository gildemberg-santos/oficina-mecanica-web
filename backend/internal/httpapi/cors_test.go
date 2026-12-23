package httpapi_test

import (
	"net/http/httptest"
	"testing"

	"github.com/oficina-mecanica/web/internal/config"
	"github.com/oficina-mecanica/web/internal/httpapi"
)

func TestCORSOnlyForConfiguredOrigin(t *testing.T) {
	for _, c := range []struct{ allowed, want string }{{"", ""}, {"https://a.com", ""}, {"https://b.com", "https://b.com"}} {
		req := httptest.NewRequest("GET", "/healthz", nil)
		req.Header.Set("Origin", "https://b.com")
		rec := httptest.NewRecorder()
		httpapi.NewRouter(config.Config{CORSAllowedOrigin: c.allowed}, nil, nil).ServeHTTP(rec, req)
		if got := rec.Header().Get("Access-Control-Allow-Origin"); rec.Code != 200 || got != c.want {
			t.Errorf("allowed %q: status %d, header %q", c.allowed, rec.Code, got)
		}
	}
}
