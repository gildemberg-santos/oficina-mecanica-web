package httpapi_test

import (
	"encoding/json"
	"fmt"
	"testing"
)

// page devolve os itens e os metadados de uma listagem.
func (c *client) page(path string) (items []M, meta M) {
	c.t.Helper()
	res := c.send("GET", path, nil)
	var out struct {
		Data []M
		Meta M
	}
	if err := json.Unmarshal(res.body, &out); err != nil || res.status != 200 {
		c.t.Fatalf("GET %s: %d %s", path, res.status, res.body)
	}
	return out.Data, out.Meta
}

func TestListsArePaginated(t *testing.T) {
	e := setup(t)
	clientID, _, _, _ := e.fixtures()
	for i := range 4 {
		e.do("POST", "/clients", M{"name": fmt.Sprintf("Cliente %d", i)}, 201)
		// Descrições iguais: o desempate pelo id evita repetir ou pular itens entre páginas.
		e.do("POST", "/products", M{"groupId": e.group(), "description": "Vela", "stockQty": i, "minStockQty": 2, "salePriceCents": 100}, 201)
		e.do("POST", "/services", M{"description": "Alinhamento", "priceCents": 100}, 201)
		e.do("POST", "/vehicles", M{"clientId": clientID, "model": "Uno"}, 201)
		e.order(clientID, M{"type": "servico", "refId": e.do("POST", "/services", M{"description": "Balanceamento", "priceCents": 100}, 201)["id"], "quantity": 1})
		e.do("POST", "/cash-registers/"+e.openCash()+"/close", M{"countedCashCents": 1000}, 200)
	}
	for path, total := range map[string]int{
		"/clients?": 5, "/clients?q=cliente": 4, "/vehicles?": 5, "/products?": 5, "/products?lowStock=true": 3,
		"/services?": 9, "/work-orders?": 4, "/work-orders?status=aberto": 4, "/cash-registers?": 4,
	} {
		all, meta := e.page(path)
		if len(all) != total || meta["total"] != float64(total) || meta["page"] != nil {
			t.Errorf("%s: %d items, meta %v, want all %d", path, len(all), meta, total)
		}
		got := []M{}
		for n := 1; n <= (total+1)/2; n++ {
			items, meta := e.page(fmt.Sprintf("%s&page=%d&pageSize=2", path, n))
			if meta["total"] != float64(total) || meta["page"] != float64(n) || meta["pageSize"] != 2.0 || len(items) > 2 {
				t.Errorf("%s page %d: %d items, meta %v", path, n, len(items), meta)
			}
			got = append(got, items...)
		}
		if len(got) != len(all) {
			t.Fatalf("%s: pages have %d items, want %d", path, len(got), len(all))
		}
		for i := range all {
			if got[i]["id"] != all[i]["id"] {
				t.Errorf("%s: item %d differs between the pages and the full list", path, i)
			}
		}
	}
	if items, meta := e.page("/clients?page=9"); len(items) != 0 || items == nil || meta["total"] != 5.0 || meta["pageSize"] != 20.0 {
		t.Errorf("page past the end: %v %v", items, meta)
	}
	for _, q := range []string{"page=0", "page=x", "page=", "page=-1", "pageSize=0", "pageSize=101", "page=1000001"} {
		e.do("GET", "/clients?"+q, nil, 400)
		e.do("GET", "/receivables?"+q, nil, 400)
	}
}

func TestReceivablesPageKeepsTheFullBalance(t *testing.T) {
	e := setup(t)
	clientID, _, _, serviceID := e.fixtures()
	id := e.order(clientID, M{"type": "servico", "refId": serviceID, "quantity": 1})
	e.toReady(id)
	installments := []M{}
	for i := range 5 {
		installments = append(installments, M{"dueDate": day(i + 1), "amountCents": 1000})
	}
	e.do("PATCH", "/work-orders/"+id+"/status", M{"status": "entregue", "installments": installments}, 200)

	items, meta := e.page("/receivables?status=pendente&page=3&pageSize=2")
	if len(items) != 1 || items[0]["dueDate"] != day(5) || meta["total"] != 5.0 || meta["balanceCents"] != 5000.0 {
		t.Errorf("got %v, meta %v", items, meta)
	}
	if items, meta = e.page("/receivables?clientName=ninguem&page=1"); len(items) != 0 || items == nil || meta["balanceCents"] != 0.0 {
		t.Errorf("got %v, meta %v", items, meta)
	}
}
