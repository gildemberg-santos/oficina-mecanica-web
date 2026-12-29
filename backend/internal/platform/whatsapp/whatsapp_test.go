package whatsapp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/oficina-mecanica/web/internal/domain"
)

var message = domain.OutgoingMessage{Kind: domain.MessageReady, To: "5585999990000", Params: []string{"Ana", "Oficina A"}}

func TestSendUsesApprovedTemplate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			To       string
			Type     string
			Template struct {
				Name       string
				Language   struct{ Code string }
				Components []struct {
					Type       string
					Parameters []parameter
				}
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if r.Method != "POST" || r.URL.Path != "/123/messages" || r.Header.Get("Authorization") != "Bearer token-falso" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		tpl := body.Template
		if body.To != message.To || body.Type != "template" || tpl.Name != "oficina_veiculo_pronto" || tpl.Language.Code != "pt_BR" ||
			len(tpl.Components) != 1 || tpl.Components[0].Type != "body" || tpl.Components[0].Parameters[1].Text != "Oficina A" {
			t.Errorf("body = %+v", body)
		}
		_, _ = w.Write([]byte(`{"messages":[{"id":"wamid.teste"}]}`))
	}))
	defer srv.Close()
	if err := New(srv.URL, "123", "token-falso").Send(context.Background(), message); err != nil {
		t.Fatal(err)
	}
}

func TestSendReportsFailureWithoutPersonalData(t *testing.T) {
	for _, c := range []struct {
		status int
		body   string
	}{
		{400, `{"error":{"code":131026,"message":"5585999990000 undeliverable"}}`},
		{502, `indisponível`},
		{200, `{}`},
		{200, `não é json`},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(c.status)
			_, _ = w.Write([]byte(c.body))
		}))
		err := New(srv.URL, "123", "token-falso").Send(context.Background(), message)
		srv.Close()
		if err == nil || strings.Contains(err.Error(), message.To) || strings.Contains(err.Error(), "token-falso") {
			t.Errorf("%d %s: err = %v", c.status, c.body, err)
		}
	}
	if New("http://127.0.0.1", "123", "x").Send(context.Background(), domain.OutgoingMessage{Kind: "outro"}) == nil {
		t.Error("tipo sem modelo deveria falhar")
	}
}
