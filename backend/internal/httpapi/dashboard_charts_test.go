package httpapi_test

import (
	"testing"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
)

func TestDashboardChartsReceivablesByDue(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	e.openCash()
	id := e.order(cl, product(p, 10)) // R$ 10,00
	e.toReady(id)
	due := func(offset, cents int) M { return M{"dueDate": day(offset), "amountCents": cents} }
	// A parcela vencida nasce para hoje, porque a entrega recusa data passada.
	got := e.do("PATCH", "/work-orders/"+id+"/status", M{"status": "entregue", "installments": []M{
		due(0, 10), due(0, 20), due(7, 40), due(8, 80), due(30, 160), due(31, 690),
	}}, 200)
	installment := func(i int) string { return got["receivables"].([]any)[i].(M)["id"].(string) }

	company := e.do("GET", "/auth/me", nil, 200)["company"].(M)["id"].(string)
	ctx := domain.WithActor(t.Context(), domain.Actor{CompanyID: company})
	if err := e.store.Receivables.Update(ctx, repository.Filter{"_id": installment(0)}, repository.Filter{"dueDate": day(-1)}); err != nil {
		t.Fatal(err)
	}
	e.do("POST", "/receivables/"+installment(3)+"/payments", pay("pix", 30), 200) // paga em parte

	charts := e.do("GET", "/dashboard/charts", nil, 200)
	bands := charts["receivablesByDue"].(M)
	for key, want := range map[string]float64{
		"overdueCents": 10, "next7DaysCents": 60, "days8To30Cents": 210, "after30DaysCents": 690, "totalCents": 970,
	} {
		if bands[key] != want {
			t.Errorf("%s = %v, want %v", key, bands[key], want)
		}
	}
	summary := e.do("GET", "/dashboard/summary", nil, 200)
	if summary["receivableCents"] != bands["totalCents"] || summary["overdueCents"] != bands["overdueCents"] {
		t.Errorf("cartões = %v, gráfico = %v", summary, bands)
	}

	e.do("POST", "/users", M{"name": "Op", "email": "op@example.com", "password": testPass, "role": "operator"}, 201)
	login(t, e.url, "op@example.com").do("GET", "/dashboard/charts", nil, 403)

	e.admin.company("Oficina B", "b@example.com")
	other := login(t, e.url, "b@example.com").do("GET", "/dashboard/charts", nil, 200)
	if other["receivablesByDue"].(M)["totalCents"] != 0.0 {
		t.Errorf("outra empresa vê %v", other)
	}
}

func TestDashboardChartsMonthsAndMix(t *testing.T) {
	e := setup(t)
	cl, _, p, sv := e.fixtures()
	e.openCash()
	id := e.order(cl, product(p, 2), M{"type": "servico", "refId": sv, "quantity": 1})
	e.toReady(id)
	e.do("PATCH", "/work-orders/"+id+"/status", M{"status": "entregue", "paymentMethod": "pix"}, 200)

	charts := e.do("GET", "/dashboard/charts", nil, 200)
	months := charts["months"].([]any)
	if len(months) != 6 {
		t.Fatalf("meses = %v", months)
	}
	summary := e.do("GET", "/dashboard/summary", nil, 200)
	current := months[5].(M)
	if current["revenueCents"] != summary["revenueMonthCents"] || current["expensesCents"] != summary["expensesMonthCents"] {
		t.Errorf("gráfico = %v, cartões = %v", current, summary)
	}
	if mix := charts["deliveredMix"].(M); mix["partsCents"] != 200.0 || mix["servicesCents"] != 5000.0 {
		t.Errorf("peças e serviços = %v", mix)
	}

	e.admin.company("Oficina B", "b@example.com")
	other := login(t, e.url, "b@example.com").do("GET", "/dashboard/charts", nil, 200)
	if mix := other["deliveredMix"].(M); mix["partsCents"] != 0.0 || mix["servicesCents"] != 0.0 {
		t.Errorf("outra empresa vê %v", mix)
	}
	for _, m := range other["months"].([]any) {
		if m.(M)["revenueCents"] != 0.0 {
			t.Errorf("outra empresa vê %v", m)
		}
	}
}
