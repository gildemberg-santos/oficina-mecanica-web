package httpapi_test

import (
	"context"
	"net/url"
	"sync"
	"testing"

	"github.com/oficina-mecanica/web/internal/domain"
)

func (c *client) newGroup(name, prefix, parent string) M {
	c.t.Helper()
	return c.do("POST", "/product-groups", M{"name": name, "prefix": prefix, "parentId": parent}, 201)
}

func (c *client) newProduct(group, description string) M {
	c.t.Helper()
	return c.do("POST", "/products", M{"groupId": group, "description": description, "salePriceCents": 100}, 201)
}

func TestSKUFollowsTheGroupPath(t *testing.T) {
	e := setup(t)
	main := e.newGroup("Filtros", " fil ", "")
	mainID := main["id"].(string)
	sub := e.newGroup("Óleo", "OLE", mainID)
	subID := sub["id"].(string)
	if main["code"] != "FIL" || sub["code"] != "FIL-OLE" {
		t.Fatalf("codes = %v, %v", main["code"], sub["code"])
	}
	want := func(p M, sku string) {
		t.Helper()
		if p["sku"] != sku {
			t.Errorf("sku = %v, want %s", p["sku"], sku)
		}
	}
	first := e.newProduct(subID, "Filtro de óleo")
	want(first, "FIL-OLE-0001")
	want(e.newProduct(subID, "Outro"), "FIL-OLE-0002")
	want(e.newProduct(mainID, "Filtro de ar"), "FIL-0001")

	path := "/products/" + first["id"].(string)
	body := M{"groupId": subID, "description": "Filtro", "salePriceCents": 200}
	want(e.do("PUT", path, body, 200), "FIL-OLE-0001")
	body["groupId"] = mainID
	want(e.do("PUT", path, body, 200), "FIL-0002") // trocar de grupo gera outro
	body["sku"] = "MEU-1"
	e.do("PUT", path, body, 400) // não é digitável
	for _, group := range []string{"", "nao-existe"} {
		e.do("POST", "/products", M{"description": "X", "salePriceCents": 1, "groupId": group}, 400)
	}

	// O filtro pelo grupo principal inclui os subgrupos.
	if a, b := len(e.list("/products?groupId="+mainID)), len(e.list("/products?groupId="+subID)); a != 3 || b != 1 {
		t.Errorf("by group = %d, by subgroup = %d", a, b)
	}

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			e.send("POST", "/products", M{"description": "Simultânea", "salePriceCents": 1, "groupId": subID})
		}()
	}
	wg.Wait()
	if n := len(e.list("/products?q=simultanea")); n != 8 {
		t.Errorf("concurrent products = %d", n)
	}
}

func TestProductGroupRules(t *testing.T) {
	e := setup(t)
	for _, prefix := range []string{"", "F", "FILTRO", "F-1"} {
		e.do("POST", "/product-groups", M{"name": "X", "prefix": prefix}, 400)
	}
	e.do("POST", "/product-groups", M{"name": "", "prefix": "XX"}, 400)
	id := e.newGroup("Filtros", "FIL", "")["id"].(string)
	e.do("POST", "/product-groups", M{"name": "Repetido", "prefix": "FIL"}, 409)
	other := e.newGroup("Freios", "FRE", "")["id"].(string)
	sub := e.newGroup("Ar", "AR", id)["id"].(string)
	e.newGroup("Ar", "AR", other) // a mesma sigla cabe em outro grupo
	e.do("POST", "/product-groups", M{"name": "Terceiro nível", "prefix": "XX", "parentId": sub}, 400)
	e.do("POST", "/product-groups", M{"name": "X", "prefix": "XX", "parentId": "nao-existe"}, 400)
	alone := e.newGroup("Só", "SO", "")["id"].(string)
	e.do("PUT", "/product-groups/"+alone, M{"name": "Só", "prefix": "SO", "parentId": alone}, 400)
	if got := e.do("PUT", "/product-groups/"+alone, M{"name": "Só", "prefix": "SOH", "parentId": id}, 200)["code"]; got != "FIL-SOH" {
		t.Errorf("code = %v", got)
	}

	// Com peças ou subgrupos, só o nome muda.
	p := e.newProduct(sub, "Filtro de ar")["id"].(string)
	for group, prefix := range map[string]string{id: "FIL", sub: "AR"} {
		parent := ""
		if group == sub {
			parent = id
		}
		e.do("PUT", "/product-groups/"+group, M{"name": "Novo nome", "prefix": prefix, "parentId": parent}, 200)
		e.do("PUT", "/product-groups/"+group, M{"name": "X", "prefix": "ZZ", "parentId": parent}, 409)
		e.do("DELETE", "/product-groups/"+group, nil, 409)
	}
	e.do("PUT", "/product-groups/"+sub, M{"name": "X", "prefix": "AR", "parentId": other}, 409)

	// Um grupo recriado continua a numeração.
	e.do("DELETE", "/products/"+p, nil, 204)
	e.do("DELETE", "/product-groups/"+sub, nil, 204)
	if got := e.newProduct(e.newGroup("Ar", "AR", id)["id"].(string), "Filtro")["sku"]; got != "FIL-AR-0002" {
		t.Errorf("sku = %v", got)
	}
}

// Peças anteriores aos grupos convivem com o índice único e ganham SKU ao receber um grupo.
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
	e.do("PUT", "/products/a", M{"description": "Antiga", "salePriceCents": 1}, 400)
	if got := e.do("PUT", "/products/a", M{"description": "Antiga", "salePriceCents": 1, "groupId": e.group()}, 200)["sku"]; got != "TST-0001" {
		t.Errorf("sku = %v", got)
	}
}

func TestSearchItemsForWorkOrder(t *testing.T) {
	e := setup(t)
	oil := e.do("POST", "/products", M{"groupId": e.group(), "description": "Filtro de Óleo", "code": "W 712/95", "salePriceCents": 100}, 201)
	washer := M{"groupId": e.group(), "description": "Arruela", "code": "compatível com TST-0001", "salePriceCents": 100}
	e.do("POST", "/products", washer, 201)
	e.do("POST", "/services", M{"description": "Troca de óleo", "priceCents": 5000}, 201)

	for q, want := range map[string][]string{
		"":            {"Arruela", "Filtro de Óleo", "Troca de óleo"},
		"oleo":        {"Filtro de Óleo", "Troca de óleo"},
		"OLEO filtro": {"Filtro de Óleo"},
		"tst-0001":    {"Filtro de Óleo", "Arruela"}, // SKU exato antes da ordem alfabética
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
	other := e.newGroup("Outro", "OUT", "")["id"].(string)
	e.do("PUT", "/products/"+oil["id"].(string), M{"groupId": other, "description": "Filtro", "salePriceCents": 1}, 200)
	body := M{"clientId": clientID, "items": []M{product(oil["id"].(string), 2)}}
	saved := e.do("PUT", "/work-orders/"+order, body, 200)["items"].([]any)[0].(M)
	if saved["sku"] != "TST-0001" {
		t.Errorf("item sku = %v", saved["sku"])
	}
}
