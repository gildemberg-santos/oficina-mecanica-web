package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/oficina-mecanica/web/internal/config"
	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/httpapi"
	"github.com/oficina-mecanica/web/internal/platform/ids"
	"github.com/oficina-mecanica/web/internal/repository"
	"github.com/oficina-mecanica/web/internal/service"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mongodb"
)

var mongoURI string

// TestMain usa MONGO_TEST_URI (replica set) ou sobe um MongoDB via testcontainers.
func TestMain(m *testing.M) {
	ctx := context.Background()
	mongoURI = os.Getenv("MONGO_TEST_URI")
	var container *mongodb.MongoDBContainer
	if mongoURI == "" {
		var err error
		container, err = mongodb.Run(ctx, "mongo:8", mongodb.WithReplicaSet("rs0"))
		if err != nil {
			log.Fatalf("mongo container: %v", err)
		}
		if mongoURI, err = container.ConnectionString(ctx); err != nil {
			log.Fatal(err)
		}
	}
	code := m.Run()
	if container != nil {
		_ = testcontainers.TerminateContainer(container)
	}
	os.Exit(code)
}

const (
	ownerEmail = "owner@example.com"
	adminEmail = "admin@example.com"
	testPass   = "senha-de-teste"
)

type client struct {
	t    *testing.T
	http *http.Client
	base string
	csrf string
}

type env struct {
	*client
	admin *client
	store *repository.Store
	svc   *service.Service
	url   string
}

func setup(t *testing.T) env {
	t.Helper()
	ctx := context.Background()
	db, closeDB, err := repository.Connect(ctx, mongoURI, "test_"+ids.New())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Drop(ctx); _ = closeDB(ctx) })
	store := repository.NewStore(db)
	if err := store.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	svc := service.New(store)
	if err := svc.BootstrapAdmin(ctx, "Admin", adminEmail, testPass); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{SessionTTL: time.Hour, SessionIdle: time.Hour, CORSAllowedOrigin: "http://localhost"}
	srv := httptest.NewServer(httpapi.NewRouter(cfg, svc, store))
	t.Cleanup(srv.Close)
	admin := login(t, srv.URL, adminEmail)
	admin.company("Oficina A", ownerEmail)
	return env{client: login(t, srv.URL, ownerEmail), admin: admin, store: store, svc: svc, url: srv.URL}
}

// company cria uma empresa (como administrador) e devolve o id.
func (c *client) company(name, owner string) string {
	c.t.Helper()
	return c.do("POST", "/companies", M{"name": name, "ownerName": "Dono", "ownerEmail": owner, "ownerPassword": testPass}, 201)["id"].(string)
}

func newClient(t *testing.T, url string) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: t, http: &http.Client{Jar: jar}, base: url}
}

func login(t *testing.T, url, email string) *client {
	t.Helper()
	c := newClient(t, url)
	res := c.send("POST", "/auth/login", map[string]string{"email": email, "password": testPass})
	if res.status != 200 {
		t.Fatalf("login: %d %s", res.status, res.body)
	}
	for _, cookie := range res.cookies {
		if cookie.Name == "om_csrf" {
			c.csrf = cookie.Value
		}
	}
	return c
}

type response struct {
	status  int
	body    []byte
	cookies []*http.Cookie
}

func (c *client) send(method, path string, body any) response {
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.base+"/api/v1"+path, reader)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", c.csrf)
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Error(err)
		return response{}
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return response{res.StatusCode, b, res.Cookies()}
}

// do exige o status esperado e devolve o campo data.
func (c *client) do(method, path string, body any, want int) map[string]any {
	c.t.Helper()
	data, _ := c.raw(method, path, body, want).(map[string]any)
	return data
}

func (c *client) list(path string) []any {
	c.t.Helper()
	data, _ := c.raw("GET", path, nil, 200).([]any)
	return data
}

func (c *client) raw(method, path string, body any, want int) any {
	c.t.Helper()
	res := c.send(method, path, body)
	if res.status != want {
		c.t.Fatalf("%s %s: status %d, want %d: %s", method, path, res.status, want, res.body)
	}
	var out struct{ Data any }
	_ = json.Unmarshal(res.body, &out)
	return out.Data
}

type M = map[string]any

// group devolve o grupo de peças usado nos testes.
func (c *client) group() string {
	c.t.Helper()
	if found := c.list("/product-groups?q=TST"); len(found) > 0 {
		return found[0].(M)["id"].(string)
	}
	return c.do("POST", "/product-groups", M{"name": "Testes", "prefix": "TST"}, 201)["id"].(string)
}

func (c *client) fixtures() (clientID, vehicleID, productID, serviceID string) {
	clientID = c.do("POST", "/clients", M{"name": "Ana"}, 201)["id"].(string)
	vehicleID = c.do("POST", "/vehicles", M{"clientId": clientID, "plate": "abc-1d23", "model": "Gol"}, 201)["id"].(string)
	productID = c.do("POST", "/products", M{"groupId": c.group(), "description": "Filtro", "stockQty": 10, "minStockQty": 2, "salePriceCents": 100}, 201)["id"].(string)
	serviceID = c.do("POST", "/services", M{"description": "Troca de óleo", "priceCents": 5000}, 201)["id"].(string)
	return
}

func (c *client) order(clientID string, items ...M) string {
	c.t.Helper()
	return c.do("POST", "/work-orders", M{"clientId": clientID, "items": items}, 201)["id"].(string)
}

func (c *client) toReady(id string) {
	c.t.Helper()
	for _, s := range []string{"em_andamento", "pronto"} {
		c.do("PATCH", "/work-orders/"+id+"/status", M{"status": s}, 200)
	}
}

func (c *client) openCash() string {
	return c.do("POST", "/cash-registers/open", M{"openingBalanceCents": 1000}, 201)["id"].(string)
}

func (c *client) balance() float64 {
	return c.do("GET", "/cash-registers/current", nil, 200)["summary"].(M)["balanceCents"].(float64)
}

func product(ref string, qty float64) M { return M{"type": "produto", "refId": ref, "quantity": qty} }

func TestDeliveryIsAtomicAndHappensOnce(t *testing.T) {
	e := setup(t)
	cl, _, p, sv := e.fixtures()
	id := e.order(cl, product(p, 2), M{"type": "servico", "refId": sv, "quantity": 1})
	e.toReady(id)

	// Sem caixa aberto nada acontece.
	e.do("PATCH", "/work-orders/"+id+"/status", M{"status": "entregue"}, 409)
	if got := e.do("GET", "/products/"+p, nil, 200)["stockQty"]; got != 10.0 {
		t.Fatalf("stock changed: %v", got)
	}
	e.openCash()

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			e.send("PATCH", "/work-orders/"+id+"/status", M{"status": "entregue"})
		}()
	}
	wg.Wait()

	if got := e.balance(); got != 1000+200+5000 {
		t.Fatalf("balance = %v", got)
	}
	if got := e.do("GET", "/products/"+p, nil, 200)["stockQty"]; got != 8.0 {
		t.Fatalf("stock = %v", got)
	}
	if got := len(e.list("/products/" + p + "/stock-movements")); got != 1 {
		t.Fatalf("stock movements = %d", got)
	}
	order := e.do("GET", "/work-orders/"+id, nil, 200)
	if order["status"] != "entregue" || order["closedAt"] == nil || order["clientName"] != "Ana" {
		t.Fatalf("order = %v", order)
	}
	e.do("PUT", "/work-orders/"+id, M{"clientId": cl, "items": []M{product(p, 1)}}, 409)
	e.do("PATCH", "/work-orders/"+id+"/status", M{"status": "cancelado"}, 409)

	// Exclusão lógica mantém o lançamento financeiro.
	e.do("DELETE", "/work-orders/"+id, nil, 204)
	e.do("GET", "/work-orders/"+id, nil, 404)
	if got := e.balance(); got != 6200 {
		t.Fatalf("balance after delete = %v", got)
	}
}

func TestCancelHasNoEffects(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	e.openCash()
	id := e.order(cl, product(p, 1))
	got := e.do("PATCH", "/work-orders/"+id+"/status", M{"status": "cancelado"}, 200)
	if got["closedAt"] == nil || e.balance() != 1000 || e.do("GET", "/products/"+p, nil, 200)["stockQty"] != 10.0 {
		t.Fatalf("unexpected effects: %v", got)
	}
}

func TestWorkOrderValidation(t *testing.T) {
	e := setup(t)
	cl, v, p, _ := e.fixtures()
	other := e.do("POST", "/clients", M{"name": "Bia"}, 201)["id"].(string)
	for name, body := range map[string]M{
		"sem cliente":       {"items": []M{product(p, 1)}},
		"cliente inválido":  {"clientId": ids.New(), "items": []M{product(p, 1)}},
		"veículo de outro":  {"clientId": other, "vehicleId": v, "items": []M{product(p, 1)}},
		"sem itens":         {"clientId": cl, "items": []M{}},
		"quantidade zero":   {"clientId": cl, "items": []M{product(p, 0)}},
		"tipo de item":      {"clientId": cl, "items": []M{{"type": "product", "refId": p, "quantity": 1}}},
		"produto inexiste":  {"clientId": cl, "items": []M{product(ids.New(), 1)}},
		"preço negativo":    {"clientId": cl, "items": []M{{"type": "produto", "refId": p, "quantity": 1, "unitPriceCents": -1}}},
		"status na criação": {"clientId": cl, "status": "entregue", "items": []M{product(p, 1)}},
	} {
		t.Run(name, func(t *testing.T) {
			c := *e.client
			c.t = t
			c.do("POST", "/work-orders", body, 400)
		})
	}
}

func TestUpdateKeepsStoredPrice(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	id := e.order(cl, product(p, 1))
	e.do("PUT", "/products/"+p, M{"groupId": e.group(), "description": "Filtro novo", "salePriceCents": 999}, 200)
	got := e.do("PUT", "/work-orders/"+id, M{"clientId": cl, "notes": "x", "items": []M{product(p, 0.29)}}, 200)
	if got["totalCents"] != 29.0 {
		t.Fatalf("total = %v", got["totalCents"])
	}
}

func TestProductEditDoesNotChangeStock(t *testing.T) {
	e := setup(t)
	_, _, p, _ := e.fixtures()
	e.do("POST", "/products/"+p+"/stock-movements", M{"type": "saida", "quantity": 3}, 201)
	// Um formulário aberto antes da baixa não pode restaurar o estoque antigo.
	e.do("PUT", "/products/"+p, M{"groupId": e.group(), "description": "Filtro", "stockQty": 10, "salePriceCents": 100}, 400)
	got := e.do("PUT", "/products/"+p, M{"groupId": e.group(), "description": "Filtro novo", "salePriceCents": 100}, 200)
	if got["stockQty"] != 7.0 || got["description"] != "Filtro novo" {
		t.Fatalf("product = %v", got)
	}
	if n := len(e.list("/products/" + p + "/stock-movements")); n != 1 {
		t.Fatalf("stock movements = %d", n)
	}
}

func TestOrderKeepsPartCost(t *testing.T) {
	e := setup(t)
	cl, _, p, sv := e.fixtures()
	edit := func(cost int) {
		e.do("PUT", "/products/"+p, M{"groupId": e.group(), "description": "Filtro", "costCents": cost, "salePriceCents": 100}, 200)
	}
	cost := func(id string, item int) any {
		return e.do("GET", "/work-orders/"+id, nil, 200)["items"].([]any)[item].(M)["costCents"]
	}
	edit(40)
	service := M{"type": "servico", "refId": sv, "quantity": 1}
	id := e.order(cl, product(p, 2), service)
	if cost(id, 0) != 40.0 || cost(id, 1) != nil {
		t.Fatalf("cost = %v, %v", cost(id, 0), cost(id, 1))
	}
	e.do("PUT", "/work-orders/"+id, M{"clientId": cl, "items": []M{product(p, 3), service}}, 200)
	if cost(id, 0) != 40.0 {
		t.Fatalf("cost after edit = %v", cost(id, 0))
	}

	// Na entrega vale o custo vigente; depois dela, o valor não muda mais.
	edit(55)
	e.openCash()
	e.toReady(id)
	e.do("PATCH", "/work-orders/"+id+"/status", M{"status": "entregue"}, 200)
	edit(90)
	if cost(id, 0) != 55.0 || cost(id, 1) != nil {
		t.Fatalf("delivered cost = %v, %v", cost(id, 0), cost(id, 1))
	}

	// Peça excluída antes da entrega: fica o custo copiado no lançamento.
	other := e.order(cl, product(p, 1))
	e.do("DELETE", "/products/"+p, nil, 204)
	e.toReady(other)
	e.do("PATCH", "/work-orders/"+other+"/status", M{"status": "entregue"}, 200)
	if cost(other, 0) != 90.0 {
		t.Fatalf("cost of deleted part = %v", cost(other, 0))
	}
}

func TestCashLifecycle(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	var wg sync.WaitGroup
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			e.send("POST", "/cash-registers/open", M{"openingBalanceCents": 1000})
		}()
	}
	wg.Wait()
	id := e.do("GET", "/cash-registers/current", nil, 200)["register"].(M)["id"].(string)
	e.do("POST", "/cash-registers/open", M{"openingBalanceCents": 0}, 409)

	movement := M{"type": "saida", "category": "Retirada", "description": "Troco", "amountCents": 300, "paymentMethod": "dinheiro"}
	m := e.do("POST", "/cash-registers/"+id+"/movements", movement, 201)["id"].(string)
	for field, value := range (M{"type": "x", "category": "x", "paymentMethod": "cheque", "amountCents": 0, "description": " "}) {
		bad := M{}
		for k, v := range movement {
			bad[k] = v
		}
		bad[field] = value
		e.do("POST", "/cash-registers/"+id+"/movements", bad, 400)
	}
	e.do("POST", "/cash-registers/"+ids.New()+"/movements", movement, 404)
	movement["amountCents"] = 200
	e.do("PUT", "/cash-movements/"+m, movement, 200)
	if got := e.balance(); got != 800 {
		t.Fatalf("balance = %v", got)
	}

	// OS entregue cujo lançamento foi excluído volta a ficar pendente.
	order := e.order(cl, product(p, 1))
	e.toReady(order)
	e.do("PATCH", "/work-orders/"+order+"/status", M{"status": "entregue", "paymentMethod": "pix"}, 200)
	if n := len(e.list("/cash-registers/pending-work-orders")); n != 0 {
		t.Fatalf("pending = %d", n)
	}
	for _, item := range e.do("GET", "/cash-registers/current", nil, 200)["movements"].([]any) {
		if mv := item.(M); mv["workOrderId"] == order {
			e.do("DELETE", "/cash-movements/"+mv["id"].(string), nil, 204)
		}
	}
	launch := M{"workOrderIds": []string{order}, "paymentMethod": "dinheiro"}
	e.do("POST", "/cash-registers/"+id+"/work-orders", launch, 204)
	e.do("POST", "/cash-registers/"+id+"/work-orders", launch, 409)

	// Só dinheiro vivo entra na conferência da gaveta.
	e.do("POST", "/cash-registers/"+id+"/movements", M{"type": "entrada", "category": "Outros", "description": "Pix",
		"amountCents": 5000, "paymentMethod": "pix"}, 201)
	summary := e.do("GET", "/cash-registers/current", nil, 200)["summary"].(M)
	if summary["balanceCents"] != 5900.0 || summary["drawerCents"] != 900.0 || len(summary["byMethod"].([]any)) != 2 {
		t.Fatalf("summary = %v", summary)
	}
	for _, body := range []any{nil, M{}, M{"countedCashCents": -1}} {
		e.do("POST", "/cash-registers/"+id+"/close", body, 400)
	}
	closed := e.do("POST", "/cash-registers/"+id+"/close", M{"countedCashCents": 850}, 200)
	for key, want := range map[string]float64{"closingBalanceCents": 5900, "expectedCashCents": 900,
		"countedCashCents": 850, "differenceCents": -50} {
		if closed[key] != want {
			t.Errorf("%s = %v, want %v", key, closed[key], want)
		}
	}
	e.do("POST", "/cash-registers/"+id+"/movements", movement, 409)
	e.do("DELETE", "/cash-movements/"+m, nil, 409)
	if n := len(e.list("/cash-registers")); n != 1 {
		t.Fatalf("closed registers = %d", n)
	}
	e.do("DELETE", "/cash-registers/"+id, nil, 400)
	e.do("DELETE", "/cash-registers/"+id+"?confirm=EXCLUIR", nil, 204)
	e.do("GET", "/cash-registers/"+id, nil, 404)
}

func TestCatalogRulesAndSearch(t *testing.T) {
	e := setup(t)
	cl, v, p, sv := e.fixtures()
	e.do("POST", "/vehicles", M{"clientId": cl}, 400)
	e.do("POST", "/clients", M{"name": "  "}, 400)
	e.do("POST", "/products", M{"description": "Sem preço"}, 400)
	e.do("POST", "/clients", M{"name": "X", "id": "forjado"}, 400)
	e.do("PUT", "/clients/"+ids.New(), M{"name": "X"}, 404)
	e.do("PUT", "/clients/"+cl, M{"name": "Ana Maria", "phone": "8599"}, 200)
	e.do("PUT", "/vehicles/"+v, M{"clientId": cl, "plate": "ABC1D23"}, 200)
	e.do("PUT", "/services/"+sv, M{"description": "Alinhamento", "priceCents": 1}, 200)

	for path, want := range map[string]int{
		"/clients?q=8599": 1, "/clients?q=.*": 0, "/clients?withWorkOrders=true": 0,
		"/vehicles?q=abc-1d": 1, "/vehicles?inShop=true": 0, "/products?lowStock=true": 0, "/services?q=alinha": 1,
	} {
		if got := len(e.list(path)); got != want {
			t.Errorf("%s = %d, want %d", path, got, want)
		}
	}
	e.do("POST", "/products/"+p+"/stock-movements", M{"type": "saida", "quantity": 8, "reason": "perda"}, 201)
	if len(e.list("/products?lowStock=true")) != 1 {
		t.Error("expected low stock")
	}

	id := e.do("POST", "/work-orders", M{"clientId": cl, "vehicleId": v, "items": []M{product(p, 1)}}, 201)["id"].(string)
	today := time.Now().In(service.Location).Format(time.DateOnly)
	for _, q := range []string{"status=aberto", "clientName=maria", "plate=ABC-1D23", "from=" + today + "&to=" + today} {
		if got := len(e.list("/work-orders?" + q)); got != 1 {
			t.Errorf("%s = %d", q, got)
		}
	}
	if len(e.list("/work-orders?stale=true")) != 0 || len(e.list("/vehicles?inShop=true")) != 1 {
		t.Error("unexpected filters")
	}
	e.do("DELETE", "/clients/"+cl, nil, 409)
	e.do("DELETE", "/vehicles/"+v, nil, 409)
	e.do("DELETE", "/work-orders/"+id, nil, 204)
	e.do("DELETE", "/clients/"+cl, nil, 204)
	e.do("GET", "/vehicles/"+v, nil, 404)
	e.do("DELETE", "/products/"+p, nil, 204)
	e.do("DELETE", "/services/"+sv, nil, 204)
}

func TestDashboard(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	register := e.openCash()
	// Aporte e retirada mudam o saldo, não o faturamento nem as despesas.
	for _, m := range [][3]any{{"entrada", "Aporte", 500}, {"saida", "Retirada", 200}, {"saida", "Despesa Operacional", 50}} {
		e.do("POST", "/cash-registers/"+register+"/movements", M{"type": m[0], "category": m[1], "description": "x",
			"amountCents": m[2], "paymentMethod": "dinheiro"}, 201)
	}
	id := e.order(cl, product(p, 3))
	e.toReady(id)
	e.do("PATCH", "/work-orders/"+id+"/status", M{"status": "entregue"}, 200)
	e.order(cl, product(p, 1))
	d := e.do("GET", "/dashboard/summary", nil, 200)
	for key, want := range map[string]float64{"openWorkOrders": 1, "deliveredTodayWorkOrders": 1, "revenueDayCents": 300,
		"revenueWeekCents": 300, "revenueMonthCents": 300, "averageTicketCents": 300, "expensesMonthCents": 50, "cashBalanceCents": 1550, "clientsToday": 1} {
		if d[key] != want {
			t.Errorf("%s = %v, want %v", key, d[key], want)
		}
	}
}

// A data de referência é o relógio real: as datas antigas são gravadas direto no banco.
func TestDashboardMonthOrders(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	e.openCash()
	company, err := e.store.Companies.FindOne(context.Background(), repository.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := domain.WithActor(context.Background(), domain.Actor{CompanyID: company.ID})
	old := time.Now().AddDate(0, -3, 0)
	set := func(id string, fields repository.Filter) {
		t.Helper()
		if err := e.store.Orders.Update(ctx, repository.Filter{"_id": id}, fields); err != nil {
			t.Fatal(err)
		}
	}
	cancel := func() string {
		id := e.order(cl, product(p, 1))
		e.do("PATCH", "/work-orders/"+id+"/status", M{"status": "cancelado"}, 200)
		return id
	}

	set(cancel(), repository.Filter{"createdAt": old, "closedAt": old})
	cancel() // criada e cancelada hoje
	// Aberta há meses e cancelada agora: conta no mês.
	set(cancel(), repository.Filter{"createdAt": old})
	e.do("DELETE", "/work-orders/"+cancel(), nil, 204)

	delivered := e.order(cl, product(p, 1))
	e.toReady(delivered)
	e.do("PATCH", "/work-orders/"+delivered+"/status", M{"status": "entregue"}, 200)
	set(delivered, repository.Filter{"createdAt": old, "closedAt": old})

	set(e.order(cl, product(p, 1)), repository.Filter{"createdAt": old})
	ready := e.order(cl, product(p, 1))
	e.toReady(ready)
	set(ready, repository.Filter{"createdAt": old})

	d := e.do("GET", "/dashboard/summary", nil, 200)
	for key, want := range map[string]float64{"cancelledWorkOrders": 2, "openWorkOrders": 1, "readyWorkOrders": 1,
		"staleWorkOrders": 1, "deliveredTodayWorkOrders": 0, "averageTicketCents": 0, "clientsToday": 1} {
		if d[key] != want {
			t.Errorf("%s = %v, want %v", key, d[key], want)
		}
	}
	now := time.Now().In(service.Location)
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, service.Location).Format(time.DateOnly)
	if got := len(e.list("/work-orders?status=cancelado&from=" + from)); got != 2 {
		t.Errorf("lista de canceladas do mês = %d, want 2", got)
	}
}

func TestSecurity(t *testing.T) {
	e := setup(t)
	anonymous := newClient(t, e.url)
	anonymous.do("GET", "/clients", nil, 401)

	forged := *e.client
	forged.csrf = "outro"
	forged.do("POST", "/clients", M{"name": "X"}, 403)

	e.do("POST", "/users", M{"name": "Op", "email": "op@example.com", "password": "curta", "role": "operator"}, 400)
	id := e.do("POST", "/users", M{"name": "Op", "email": "op@example.com", "password": testPass, "role": "operator"}, 201)["id"].(string)
	e.do("POST", "/users", M{"name": "Op", "email": "OP@example.com", "password": testPass, "role": "operator"}, 409)
	operator := login(t, e.url, "op@example.com")
	operator.do("GET", "/users", nil, 403)
	operator.do("GET", "/audit-logs", nil, 403)
	operator.do("DELETE", "/cash-movements/"+ids.New(), nil, 403)
	operator.do("DELETE", "/work-orders/"+ids.New(), nil, 403)

	// Desativar derruba a sessão.
	e.do("PUT", "/users/"+id, M{"name": "Op", "role": "operator", "active": false}, 200)
	operator.do("GET", "/auth/me", nil, 401)
	me := e.do("GET", "/auth/me", nil, 200)["id"].(string)
	e.do("PUT", "/users/"+me, M{"name": "Owner", "role": "operator", "active": true}, 409)

	if len(e.list("/audit-logs?entity=user")) < 2 {
		t.Error("expected user audit entries")
	}

	for i := range 6 {
		want := 401
		if i == 5 {
			want = 429
		}
		anonymous.do("POST", "/auth/login", M{"email": "nobody@example.com", "password": "errada123"}, want)
	}

	big := M{"name": string(bytes.Repeat([]byte("a"), 2<<20))}
	e.do("POST", "/clients", big, 400)

	e.do("POST", "/auth/logout", nil, 204)
	e.do("GET", "/auth/me", nil, 401)
}
