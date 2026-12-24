package httpapi_test

import (
	"context"
	"net/url"
	"sync"
	"testing"

	"github.com/oficina-mecanica/web/internal/domain"
)

func (c *client) product(fields M) M {
	c.t.Helper()
	body := M{"salePriceCents": 100}
	for k, v := range fields {
		body[k] = v
	}
	return c.do("POST", "/products", body, 201)
}

func TestSKUIsGeneratedAndUnique(t *testing.T) {
	e := setup(t)
	group := e.do("POST", "/product-groups", M{"name": "Filtros", "prefix": " fil "}, 201)
	if group["prefix"] != "FIL" {
		t.Fatalf("prefix = %v", group["prefix"])
	}
	id := group["id"].(string)
	want := func(p M, sku string) {
		t.Helper()
		if p["sku"] != sku {
			t.Errorf("sku = %v, want %s", p["sku"], sku)
		}
	}
	first := e.product(M{"description": "Filtro de óleo", "groupId": id})
	want(first, "FIL-0001")
	want(e.product(M{"description": "Digitado", "sku": "fil-0002"}), "FIL-0002")
	want(e.product(M{"description": "Pula o digitado", "groupId": id}), "FIL-0003")
	want(e.product(M{"description": "Sem grupo"}), "PRD-0001")

	path := "/products/" + first["id"].(string)
	body := M{"description": "Filtro", "salePriceCents": 100}
	want(e.do("PUT", path, body, 200), "FIL-0001") // sem sku, mantém o atual
	body["sku"] = "FIL-0002"
	e.do("PUT", path, body, 409)
	body["sku"] = "com espaço"
	e.do("PUT", path, body, 400)
	e.do("POST", "/products", M{"description": "X", "salePriceCents": 1, "sku": "FIL-0002"}, 409)
	e.do("POST", "/products", M{"description": "X", "salePriceCents": 1, "groupId": "nao-existe"}, 400)

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			e.send("POST", "/products", M{"description": "Simultânea", "salePriceCents": 1, "groupId": id})
		}()
	}
	wg.Wait()
	if n := len(e.list("/products?q=simultanea&groupId=" + id)); n != 8 {
		t.Errorf("concurrent products = %d", n)
	}
}

func TestProductGroupRules(t *testing.T) {
	e := setup(t)
	id := e.do("POST", "/product-groups", M{"name": "Filtros", "prefix": "FIL"}, 201)["id"].(string)
	for _, prefix := range []string{"", "F", "FILTRO", "F-1", "PRD"} {
		e.do("POST", "/product-groups", M{"name": "X", "prefix": prefix}, 400)
	}
	e.do("POST", "/product-groups", M{"name": "", "prefix": "XX"}, 400)
	e.do("POST", "/product-groups", M{"name": "Repetido", "prefix": "FIL"}, 409)
	p := e.product(M{"description": "Filtro", "groupId": id})

	// O prefixo novo não altera o SKU existente.
	e.do("PUT", "/product-groups/"+id, M{"name": "Filtros", "prefix": "FLT"}, 200)
	if got := e.do("GET", "/products/"+p["id"].(string), nil, 200)["sku"]; got != "FIL-0001" {
		t.Errorf("sku = %v", got)
	}
	e.do("DELETE", "/product-groups/"+id, nil, 409)
	e.do("DELETE", "/products/"+p["id"].(string), nil, 204)
	e.do("DELETE", "/product-groups/"+id, nil, 204)
}

// Peças anteriores ao SKU convivem com o índice único e ganham um ao serem salvas.
func TestProductsWithoutSKU(t *testing.T) {
	e := setup(t)
	companies, err := e.store.Companies.Find(context.Background(), nil, "")
	if err != nil || len(companies) != 1 {
		t.Fatal(companies, err)
	}
	ctx := domain.WithActor(context.Background(), domain.Actor{CompanyID: companies[0].ID})
	for _, id := range []string{"a", "b"} {
		if err := e.store.Products.Insert(ctx, domain.Product{ID: id, Description: "Antiga", SalePriceCents: 1}); err != nil {
			t.Fatal(err)
		}
	}
	if got := e.do("PUT", "/products/a", M{"description": "Antiga", "salePriceCents": 1}, 200)["sku"]; got != "PRD-0001" {
		t.Errorf("sku = %v", got)
	}
}

func TestSearchItemsForWorkOrder(t *testing.T) {
	e := setup(t)
	oil := e.product(M{"description": "Filtro de Óleo", "sku": "FIL-1", "code": "W 712/95"})
	e.product(M{"description": "Arruela", "sku": "FIL-10"})
	e.do("POST", "/services", M{"description": "Troca de óleo", "priceCents": 5000}, 201)

	for q, want := range map[string][]string{
		"":            {"Arruela", "Filtro de Óleo", "Troca de óleo"},
		"oleo":        {"Filtro de Óleo", "Troca de óleo"},
		"OLEO filtro": {"Filtro de Óleo"},
		"fil-1":       {"Filtro de Óleo", "Arruela"}, // SKU exato antes da ordem alfabética
		"w 712/95":    {"Filtro de Óleo"},
		".*":          {},
	} {
		got := e.list("/catalog-items?q=" + url.QueryEscape(q))
		names := []string{}
		for _, item := range got {
			names = append(names, item.(M)["description"].(string))
		}
		if len(names) != len(want) {
			t.Errorf("%q: got %v, want %v", q, names, want)
			continue
		}
		for i := range want {
			if names[i] != want[i] {
				t.Errorf("%q: got %v, want %v", q, names, want)
				break
			}
		}
	}

	// A OS guarda o SKU do lançamento.
	clientID := e.do("POST", "/clients", M{"name": "Ana"}, 201)["id"].(string)
	order := e.order(clientID, product(oil["id"].(string), 1))
	e.do("PUT", "/products/"+oil["id"].(string), M{"description": "Filtro", "salePriceCents": 1, "sku": "NOVO-1"}, 200)
	body := M{"clientId": clientID, "items": []M{product(oil["id"].(string), 2)}}
	saved := e.do("PUT", "/work-orders/"+order, body, 200)["items"].([]any)[0].(M)
	if saved["sku"] != "FIL-1" {
		t.Errorf("item sku = %v", saved["sku"])
	}
}
