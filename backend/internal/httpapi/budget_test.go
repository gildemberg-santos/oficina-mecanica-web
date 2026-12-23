package httpapi_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/platform/ids"
	"github.com/oficina-mecanica/web/internal/repository"
	"github.com/oficina-mecanica/web/internal/service"
)

func (c *client) budget(clientID string, items ...M) M {
	c.t.Helper()
	return c.do("POST", "/work-orders", M{"clientId": clientID, "type": "orcamento", "items": items}, 201)
}

func approval(o M, items ...int) M { return M{"approvedItems": items, "updatedAt": o["updatedAt"]} }

func day(offset int) string {
	return time.Now().In(service.Location).AddDate(0, 0, offset).Format(time.DateOnly)
}

func TestPartialApprovalBecomesServiceOrder(t *testing.T) {
	e := setup(t)
	cl, _, p, sv := e.fixtures()
	o := e.budget(cl, product(p, 2), M{"type": "servico", "refId": sv, "quantity": 1})
	path := "/work-orders/" + o["id"].(string)
	if o["validUntil"] != day(10) || o["expired"] != false {
		t.Fatalf("budget = %v", o)
	}
	// Sem aprovação o serviço não começa e o orçamento não vira OS pela edição.
	e.do("PATCH", path+"/status", M{"status": "em_andamento"}, 409)
	e.do("PUT", path, M{"clientId": cl, "type": "servico", "items": []M{product(p, 2)}}, 409)

	dash := e.do("GET", "/dashboard/summary", nil, 200)
	if dash["pendingBudgets"] != 1.0 || dash["openWorkOrders"] != 0.0 {
		t.Errorf("dashboard = %v", dash)
	}
	if len(e.list("/work-orders?type=orcamento")) != 1 || len(e.list("/work-orders?type=servico")) != 0 {
		t.Error("filtro por tipo")
	}

	e.do("POST", path+"/approve", approval(o), 400)
	e.do("POST", path+"/approve", approval(o, 2), 400)
	body := approval(o, 0, 0)
	body["note"] = " por WhatsApp "
	got := e.do("POST", path+"/approve", body, 200)
	decision := got["decision"].(M)
	if got["type"] != "servico" || got["status"] != "aberto" || got["number"] != o["number"] || got["totalCents"] != 200.0 ||
		len(got["items"].([]any)) != 1 || len(got["refusedItems"].([]any)) != 1 {
		t.Fatalf("approved = %v", got)
	}
	if decision["result"] != "aprovado_parcial" || decision["quotedTotalCents"] != 5200.0 || decision["note"] != "por WhatsApp" {
		t.Fatalf("decision = %v", decision)
	}
	e.do("POST", path+"/approve", approval(got, 0), 409)
	e.do("POST", path+"/refuse", M{}, 409)
	e.do("PUT", path, M{"clientId": cl, "type": "orcamento", "items": []M{product(p, 2)}}, 409)

	// Só o item aprovado chega ao caixa e ao estoque.
	e.openCash()
	e.toReady(o["id"].(string))
	e.do("PATCH", path+"/status", M{"status": "entregue"}, 200)
	if e.balance() != 1200 || e.do("GET", "/products/"+p, nil, 200)["stockQty"] != 8.0 {
		t.Errorf("balance = %v", e.balance())
	}
}

func TestApprovalRequiresCurrentAndValidBudget(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	for _, date := range []string{day(-1), "31/12/2026"} {
		e.do("POST", "/work-orders", M{"clientId": cl, "type": "orcamento", "validUntil": date, "items": []M{product(p, 1)}}, 400)
	}
	o := e.budget(cl, product(p, 1))
	id := o["id"].(string)
	path := "/work-orders/" + id
	time.Sleep(2 * time.Millisecond) // updatedAt tem precisão de milissegundo
	edit := M{"clientId": cl, "type": "orcamento", "validUntil": day(0), "items": []M{product(p, 3)}}
	edited := e.do("PUT", path, edit, 200)
	e.do("POST", path+"/approve", approval(o, 0), 409)

	company := e.do("GET", "/auth/me", nil, 200)["company"].(M)["id"].(string)
	ctx := domain.WithActor(context.Background(), domain.Actor{CompanyID: company})
	if err := e.store.Orders.Update(ctx, repository.Filter{"_id": id}, repository.Filter{"validUntil": day(-1)}); err != nil {
		t.Fatal(err)
	}
	if e.do("GET", path, nil, 200)["expired"] != true {
		t.Error("orçamento deveria estar vencido")
	}
	e.do("POST", path+"/approve", approval(edited, 0), 409)

	renewed := e.do("PUT", path, edit, 200)
	got := e.do("POST", path+"/approve", approval(renewed, 0), 200)
	if got["decision"].(M)["result"] != "aprovado" || got["refusedItems"] != nil {
		t.Errorf("approved = %v", got)
	}
}

func TestRefusedBudgetIsCancelled(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	service := e.order(cl, product(p, 1))
	e.do("POST", "/work-orders/"+service+"/refuse", M{}, 409)
	e.do("POST", "/work-orders/"+ids.New()+"/refuse", M{}, 404)

	id := e.budget(cl, product(p, 1))["id"].(string)
	got := e.do("POST", "/work-orders/"+id+"/refuse", M{"note": "achou caro"}, 200)
	if got["status"] != "cancelado" || got["closedAt"] == nil || got["decision"].(M)["result"] != "recusado" || len(got["items"].([]any)) != 1 {
		t.Fatalf("refused = %v", got)
	}
	// A observação pode ter dados pessoais e não vai para a auditoria.
	for _, l := range e.list("/audit-logs?entity=work_order") {
		if log := l.(M); log["action"] == "budget_decision" && log["after"].(M)["note"] != nil {
			t.Error("observação na auditoria")
		}
	}
}

func TestConcurrentDecisionsApplyOnce(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	o := e.budget(cl, product(p, 1))
	path := "/work-orders/" + o["id"].(string)
	var mu sync.Mutex
	var wg sync.WaitGroup
	accepted := 0
	for i := range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res := response{}
			if i%2 == 0 {
				res = e.send("POST", path+"/approve", approval(o, 0))
			} else {
				res = e.send("POST", path+"/refuse", M{})
			}
			if res.status == 200 {
				mu.Lock()
				accepted++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if accepted != 1 {
		t.Fatalf("accepted = %d", accepted)
	}
}

// Orçamentos que já estavam em execução antes da aprovação existir seguem o ciclo.
func TestLegacyBudgetInProgressIsNotStuck(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	id := e.budget(cl, product(p, 1))["id"].(string)
	company := e.do("GET", "/auth/me", nil, 200)["company"].(M)["id"].(string)
	ctx := domain.WithActor(context.Background(), domain.Actor{CompanyID: company})
	if err := e.store.Orders.Update(ctx, repository.Filter{"_id": id}, repository.Filter{"status": "em_andamento"}); err != nil {
		t.Fatal(err)
	}
	e.do("PUT", "/work-orders/"+id, M{"clientId": cl, "type": "orcamento", "items": []M{product(p, 2)}}, 200)
	e.do("PATCH", "/work-orders/"+id+"/status", M{"status": "pronto"}, 200)
}
