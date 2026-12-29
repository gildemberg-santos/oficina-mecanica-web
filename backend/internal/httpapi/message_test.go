package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/oficina-mecanica/web/internal/platform/whatsapp"
)

const testPhone = "(85) 99999-0000"

func (e env) withWhatsApp(clientID, number string) {
	e.t.Helper()
	e.do("PUT", "/clients/"+clientID, M{"name": "Ana", "whatsapp": number}, 200)
}

func (e env) companyID() string {
	return e.do("GET", "/auth/me", nil, 200)["company"].(M)["id"].(string)
}

func TestBudgetMessageByLink(t *testing.T) {
	e := setup(t)
	cl, v, p, _ := e.fixtures()
	o := e.do("POST", "/work-orders", M{"clientId": cl, "vehicleId": v, "type": "orcamento", "items": []M{product(p, 2)}}, 201)
	order := "/work-orders/" + o["id"].(string)
	path := order + "/messages/orcamento"

	e.do("GET", path, nil, 409) // cliente sem número
	e.withWhatsApp(cl, testPhone)
	e.do("GET", order+"/messages/outra", nil, 400)
	e.do("GET", order+"/messages/veiculo_pronto", nil, 409)

	preview := e.do("GET", path, nil, 200)
	link, err := url.Parse(preview["url"].(string))
	if err != nil || link.Host != "wa.me" || link.Path != "/5585999990000" || link.Query().Get("text") != preview["text"] ||
		preview["channel"] != "link" {
		t.Fatalf("preview = %v", preview)
	}
	for _, want := range []string{"Ana", "Oficina A", "Filtro: 2 × R$ 1,00 = R$ 2,00", "placa ABC-1D23"} {
		if !strings.Contains(preview["text"].(string), want) {
			t.Errorf("falta %q em %v", want, preview["text"])
		}
	}
	if e.do("GET", order, nil, 200)["messages"] != nil {
		t.Error("a prévia não pode registrar envio")
	}

	got := e.do("POST", path, M{"updatedAt": preview["updatedAt"]}, 200)
	m := got["messages"].(M)["orcamento"].(M)
	if m["status"] != "aberta" || m["channel"] != "link" || m["orderUpdatedAt"] != o["updatedAt"] {
		t.Fatalf("message = %v", m)
	}
	for _, l := range e.list("/audit-logs?entity=work_order") {
		if log := l.(M); log["action"] == "message" && len(log["after"].(M)) != 3 {
			t.Errorf("auditoria com dados a mais: %v", log["after"])
		}
	}

	// Depois de editado, a prévia antiga não vale mais.
	time.Sleep(2 * time.Millisecond) // updatedAt tem precisão de milissegundo
	edited := e.do("PUT", order, M{"clientId": cl, "type": "orcamento", "items": []M{product(p, 3)}}, 200)
	e.do("POST", path, M{"updatedAt": preview["updatedAt"]}, 409)

	// O envio não muda a versão: a aprovação do que o cliente recebeu continua valendo.
	e.do("POST", path, M{"updatedAt": edited["updatedAt"]}, 200)
	e.do("POST", order+"/approve", approval(edited, 0), 200)
	e.do("GET", path, nil, 409)
}

func TestReadyMessageRequiresReadyOrder(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	e.withWhatsApp(cl, testPhone)
	id := e.order(cl, product(p, 2))
	path := "/work-orders/" + id + "/messages/veiculo_pronto"
	e.do("GET", path, nil, 409)
	e.toReady(id)
	if text := e.do("GET", path, nil, 200)["text"].(string); !strings.Contains(text, "Saldo a pagar: R$ 2,00") {
		t.Error(text)
	}
}

func TestAutomaticMessageIsSentOnce(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	e.withWhatsApp(cl, testPhone)
	var calls, status atomic.Int64
	status.Store(200)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(int(status.Load()))
		_, _ = w.Write([]byte(`{"messages":[{"id":"wamid.teste"}]}`))
	}))
	defer provider.Close()
	company := e.companyID()
	e.svc.UseMessenger(company, whatsapp.New(provider.URL, "123", "token-falso"))

	o := e.budget(cl, product(p, 1))
	path := "/work-orders/" + o["id"].(string) + "/messages/orcamento"
	e.do("GET", path, nil, 409) // empresa sem telefone
	e.admin.do("PUT", "/companies/"+company, M{"name": "Oficina A", "phone": "(85) 3333-0000", "active": true}, 200)
	preview := e.do("GET", path, nil, 200)
	if preview["channel"] != "automatico" || preview["url"] != nil || !strings.Contains(preview["text"].(string), "(85) 3333-0000") {
		t.Fatalf("preview = %v", preview)
	}

	// A falha fica registrada e permite tentar de novo.
	body := M{"updatedAt": o["updatedAt"]}
	status.Store(500)
	e.do("POST", path, body, 409)
	sent := func() any {
		return e.do("GET", "/work-orders/"+o["id"].(string), nil, 200)["messages"].(M)["orcamento"].(M)["status"]
	}
	if sent() != "falhou" {
		t.Errorf("status = %v", sent())
	}

	status.Store(200)
	calls.Store(0)
	var accepted atomic.Int64
	var wg sync.WaitGroup
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if e.send("POST", path, body).status == 200 {
				accepted.Add(1)
			}
		}()
	}
	wg.Wait()
	if calls.Load() != 1 || accepted.Load() != 1 || sent() != "aceita" {
		t.Fatalf("calls = %d, accepted = %d, status = %v", calls.Load(), accepted.Load(), sent())
	}

	// O número é de uma empresa só: as outras continuam com o link.
	e.svc.UseMessenger("outra-empresa", whatsapp.New(provider.URL, "123", "token-falso"))
	if got := e.do("GET", path, nil, 200)["channel"]; got != "link" {
		t.Errorf("channel = %v", got)
	}
}
