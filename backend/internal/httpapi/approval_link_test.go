package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
)

// link gera o link do orçamento e devolve o token.
func (e env) link(o M) string {
	e.t.Helper()
	return e.do("POST", "/work-orders/"+o["id"].(string)+"/approval-link", M{"updatedAt": o["updatedAt"]}, 201)["token"].(string)
}

// public acessa a API como o cliente da oficina: sem cookie nem CSRF, só com o token.
func (e env) public(method, path, token string, body any) response {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.url+"/api/v1/public/budget"+path, reader)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Budget-Token", token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Error(err)
		return response{}
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return response{status: res.StatusCode, body: b}
}

func (e env) publicData(method, path, token string, body any, want int) M {
	e.t.Helper()
	res := e.public(method, path, token, body)
	if res.status != want {
		e.t.Fatalf("%s %s: status %d, want %d: %s", method, path, res.status, want, res.body)
	}
	var out struct{ Data M }
	_ = json.Unmarshal(res.body, &out)
	return out.Data
}

func (e env) setValidity(id, date string) {
	e.t.Helper()
	ctx := domain.WithActor(e.t.Context(), domain.Actor{CompanyID: e.companyID()})
	if err := e.store.Orders.Update(ctx, repository.Filter{"_id": id}, repository.Filter{"validUntil": date}); err != nil {
		e.t.Fatal(err)
	}
}

func TestClientApprovesItemsByLink(t *testing.T) {
	e := setup(t)
	cl, v, p, sv := e.fixtures()
	o := e.do("POST", "/work-orders", M{"clientId": cl, "vehicleId": v, "type": "orcamento", "notes": "nota interna",
		"items": []M{product(p, 2), {"type": "servico", "refId": sv, "quantity": 1}}}, 201)
	path := "/work-orders/" + o["id"].(string)
	token := e.link(o)

	// Só o necessário para decidir: nada de custo, código, referência, observação ou dados do cliente.
	res := e.public("GET", "", token, nil)
	if res.status != 200 {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	for _, hidden := range []string{"costCents", "refId", "sku", "nota interna", "Ana", o["id"].(string), "tokenHashes"} {
		if strings.Contains(string(res.body), hidden) {
			t.Errorf("dado interno exposto: %s", hidden)
		}
	}
	got := e.publicData("GET", "", token, nil, 200)
	if got["state"] != "pendente" || got["companyName"] != "Oficina A" || got["totalCents"] != 5200.0 || len(got["items"].([]any)) != 2 ||
		got["vehiclePlate"] != "ABC1D23" || got["updatedAt"] != o["updatedAt"] {
		t.Fatalf("budget = %v", got)
	}

	// Gerar o link não muda a versão, e a OS nunca devolve o token nem o hash.
	detail := e.send("GET", path, nil)
	if strings.Contains(string(detail.body), token) || strings.Contains(string(detail.body), "tokenHashes") {
		t.Error("token exposto na OS")
	}
	if e.do("GET", path, nil, 200)["updatedAt"] != o["updatedAt"] {
		t.Error("o link mudou a versão do orçamento")
	}

	e.publicData("POST", "/approve", token, approval(o), 400)
	e.publicData("POST", "/approve", token, approval(o, 2), 400)
	body := approval(o, 0)
	body["note"] = "pode fazer"
	got = e.publicData("POST", "/approve", token, body, 200)
	if got["state"] != "respondido" || got["result"] != "aprovado_parcial" || got["items"] != nil {
		t.Fatalf("answer = %v", got)
	}
	after := e.do("GET", path, nil, 200)
	decision := after["decision"].(M)
	if after["type"] != "servico" || after["totalCents"] != 200.0 || len(after["refusedItems"].([]any)) != 1 ||
		decision["online"] != true || decision["by"] != "" || decision["note"] != "pode fazer" {
		t.Fatalf("order = %v", after)
	}

	// O link vale para uma resposta só.
	e.publicData("POST", "/approve", token, approval(after, 0), 409)
	e.publicData("POST", "/refuse", token, M{"updatedAt": after["updatedAt"]}, 409)
	audited := false
	for _, l := range e.list("/audit-logs?entity=work_order") {
		if log := l.(M); log["action"] == "budget_decision" {
			audited = log["actorId"] == "" && log["after"].(M)["online"] == true && log["after"].(M)["note"] == nil
		}
	}
	if !audited {
		t.Error("resposta pelo link sem auditoria correta")
	}
}

func TestLinkFollowsBudgetVersionAndValidity(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	o := e.budget(cl, product(p, 1))
	id := o["id"].(string)
	path := "/work-orders/" + id
	first, second := e.link(o), e.link(o)
	if first == second {
		t.Fatal("token repetido")
	}
	// Gerar outro link não derruba o que já foi enviado.
	e.publicData("GET", "", first, nil, 200)

	time.Sleep(2 * time.Millisecond) // updatedAt tem precisão de milissegundo
	edited := e.do("PUT", path, M{"clientId": cl, "type": "orcamento", "items": []M{product(p, 3)}}, 200)
	got := e.publicData("GET", "", first, nil, 200)
	if got["state"] != "alterado" || got["items"] != nil || got["totalCents"] != nil {
		t.Fatalf("budget = %v", got)
	}
	// Nem com a versão nova um link antigo aprova.
	e.publicData("POST", "/approve", first, approval(edited, 0), 409)
	e.do("POST", path+"/approval-link", M{"updatedAt": o["updatedAt"]}, 409)

	token := e.link(edited)
	e.publicData("GET", "", first, nil, 404)
	e.publicData("POST", "/approve", token, approval(o, 0), 409)

	e.setValidity(id, day(-1))
	if got := e.publicData("GET", "", token, nil, 200); got["state"] != "vencido" || got["items"] != nil {
		t.Errorf("budget = %v", got)
	}
	e.publicData("POST", "/approve", token, approval(edited, 0), 409)
	e.publicData("POST", "/refuse", token, M{"updatedAt": edited["updatedAt"]}, 409)
	e.do("POST", path+"/approval-link", M{"updatedAt": edited["updatedAt"]}, 409)
	e.setValidity(id, "") // orçamento antigo, que não vence
	e.do("POST", path+"/approval-link", M{"updatedAt": edited["updatedAt"]}, 409)
	e.setValidity(id, day(0))

	if e.do("DELETE", path+"/approval-link", nil, 200)["approvalLink"] != nil {
		t.Error("link não cancelado")
	}
	e.publicData("GET", "", token, nil, 404)
	e.publicData("POST", "/approve", token, approval(edited, 0), 404)
	if e.do("GET", path, nil, 200)["type"] != "orcamento" {
		t.Error("orçamento respondido por link inválido")
	}
}

func TestOnlyNewestLinksStayActive(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	o := e.budget(cl, product(p, 1))
	tokens := []string{}
	for range 6 {
		tokens = append(tokens, e.link(o))
	}
	e.publicData("GET", "", tokens[0], nil, 404)
	for _, token := range tokens[1:] {
		e.publicData("GET", "", token, nil, 200)
	}
}

func TestClientRefusesByLink(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	o := e.budget(cl, product(p, 1))
	token := e.link(o)
	if got := e.publicData("POST", "/refuse", token, M{"updatedAt": o["updatedAt"], "note": "vou esperar"}, 200); got["result"] != "recusado" {
		t.Fatalf("answer = %v", got)
	}
	after := e.do("GET", "/work-orders/"+o["id"].(string), nil, 200)
	if after["status"] != "cancelado" || after["decision"].(M)["online"] != true {
		t.Fatalf("order = %v", after)
	}

	// Encerrado pela oficina sem resposta, ou excluído, o link deixa de servir.
	cancelled := e.budget(cl, product(p, 1))
	token = e.link(cancelled)
	path := "/work-orders/" + cancelled["id"].(string)
	e.do("PATCH", path+"/status", M{"status": "cancelado"}, 200)
	if got := e.publicData("GET", "", token, nil, 200); got["state"] != "encerrado" || got["items"] != nil {
		t.Errorf("budget = %v", got)
	}
	e.publicData("POST", "/approve", token, approval(cancelled, 0), 409)
	e.do("DELETE", path, nil, 204)
	e.publicData("GET", "", token, nil, 404)
	e.do("POST", "/work-orders/"+e.order(cl, product(p, 1))+"/approval-link", M{"updatedAt": o["updatedAt"]}, 409)
}

func TestLinkStopsWithInactiveCompany(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	o := e.budget(cl, product(p, 1))
	token := e.link(o)
	e.admin.do("PUT", "/companies/"+e.companyID(), M{"name": "Oficina A", "active": false}, 200)
	e.publicData("GET", "", token, nil, 404)
	e.publicData("POST", "/approve", token, approval(o, 0), 404)
}

func TestLinkAndStaffAnswersApplyOnce(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	o := e.budget(cl, product(p, 1))
	token := e.link(o)
	var accepted atomic.Int64
	var wg sync.WaitGroup
	for i := range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var res response
			switch i % 3 {
			case 0:
				res = e.public("POST", "/approve", token, approval(o, 0))
			case 1:
				res = e.public("POST", "/refuse", token, M{"updatedAt": o["updatedAt"]})
			default:
				res = e.send("POST", "/work-orders/"+o["id"].(string)+"/approve", approval(o, 0))
			}
			if res.status == 200 {
				accepted.Add(1)
			}
		}()
	}
	wg.Wait()
	if accepted.Load() != 1 {
		t.Fatalf("accepted = %d", accepted.Load())
	}
}

func TestPublicLinkIsRateLimited(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	o := e.budget(cl, product(p, 1))
	token, other := e.link(o), e.link(o)
	last := 0
	for range 31 {
		last = e.public("GET", "", "invalido", nil).status
	}
	if last != 429 {
		t.Errorf("links inválidos: %d", last)
	}
	// O mesmo IP continua abrindo um link válido, até o limite do próprio link.
	for range 60 {
		e.publicData("GET", "", token, nil, 200)
	}
	e.publicData("GET", "", token, nil, 429)
	e.publicData("GET", "", other, nil, 200)
}
