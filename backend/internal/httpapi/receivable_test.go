package httpapi_test

import (
	"sync"
	"testing"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
)

func pay(method string, cents int) M { return M{"paymentMethod": method, "amountCents": cents} }

func (c *client) movements() []any {
	return c.do("GET", "/cash-registers/current", nil, 200)["movements"].([]any)
}

func TestDepositSplitAndInstallments(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	id := e.order(cl, product(p, 10)) // R$ 10,00
	path := "/work-orders/" + id
	e.do("POST", path+"/payments", pay("dinheiro", 200), 409) // caixa fechado
	e.openCash()
	e.do("POST", path+"/payments", pay("dinheiro", 1001), 409)
	e.do("POST", path+"/payments", pay("cheque", 1), 400)
	e.do("POST", path+"/payments", pay("dinheiro", 0), 400)
	got := e.do("POST", path+"/payments", pay("dinheiro", 200), 200)
	if got["paidCents"] != 200.0 || got["balanceCents"] != 800.0 || len(got["payments"].([]any)) != 1 {
		t.Fatalf("deposit = %v", got)
	}
	// Com sinal pago, a OS não pode valer menos que ele, virar orçamento nem ser excluída.
	e.do("PUT", path, M{"clientId": cl, "items": []M{product(p, 1)}}, 409)
	e.do("PUT", path, M{"clientId": cl, "type": "orcamento", "items": []M{product(p, 10)}}, 409)
	e.do("DELETE", path, nil, 409)

	e.toReady(id)
	deliver := func(payments, installments []M, want int) M {
		return e.do("PATCH", path+"/status", M{"status": "entregue", "payments": payments, "installments": installments}, want)
	}
	due := func(date string, cents int) M { return M{"dueDate": date, "amountCents": cents} }
	deliver([]M{pay("pix", 100)}, nil, 400) // não soma o saldo
	deliver(nil, []M{due(day(-1), 800)}, 400)
	if e.do("GET", "/products/"+p, nil, 200)["stockQty"] != 10.0 {
		t.Fatal("entrega recusada baixou estoque")
	}
	got = deliver([]M{pay("pix", 100), pay("debito", 200)}, []M{due(day(30), 250), due(day(60), 250)}, 200)
	if got["paidCents"] != 500.0 || got["balanceCents"] != 500.0 || got["uncoveredCents"] != 0.0 || len(got["receivables"].([]any)) != 2 {
		t.Fatalf("delivered = %v", got)
	}
	if e.balance() != 1500 || len(e.list("/cash-registers/pending-work-orders")) != 0 {
		t.Errorf("balance = %v", e.balance())
	}
	e.do("POST", path+"/payments", pay("pix", 1), 409)
	e.do("POST", path+"/refunds", pay("pix", 1), 409)
	e.do("DELETE", path, nil, 409)

	first := "/receivables/" + got["receivables"].([]any)[0].(M)["id"].(string)
	e.do("POST", first+"/payments", pay("pix", 251), 409)
	if r := e.do("POST", first+"/payments", pay("pix", 100), 200); r["status"] != "aberta" || r["balanceCents"] != 150.0 {
		t.Errorf("partial = %v", r)
	}
	if r := e.do("POST", first+"/payments", pay("dinheiro", 150), 200); r["status"] != "paga" {
		t.Errorf("paid = %v", r)
	}
	e.do("PUT", first, M{"dueDate": day(5)}, 409)
	for query, want := range map[string]int{"": 2, "?status=pendente": 1, "?status=paga": 1, "?status=vencida": 0, "?clientName=ANA": 2, "?clientName=x": 0} {
		if n := len(e.list("/receivables" + query)); n != want {
			t.Errorf("%s = %d, want %d", query, n, want)
		}
	}
	dash := e.do("GET", "/dashboard/summary", nil, 200)
	if dash["receivableCents"] != 250.0 || dash["overdueCents"] != 0.0 || dash["revenueDayCents"] != 750.0 {
		t.Errorf("dashboard = %v", dash)
	}

	// Excluir o recebimento reabre a parcela; lançamento de OS não é editável.
	for _, item := range e.movements() {
		if m := item.(M); m["amountCents"] == 150.0 {
			e.do("PUT", "/cash-movements/"+m["id"].(string), M{"type": "entrada", "category": "Outros", "description": "x",
				"amountCents": 1, "paymentMethod": "pix"}, 409)
			e.do("DELETE", "/cash-movements/"+m["id"].(string), nil, 204)
		}
	}
	if r := e.list("/receivables?status=pendente"); len(r) != 2 || r[0].(M)["balanceCents"] != 150.0 {
		t.Errorf("reopened = %v", r)
	}
}

func TestCreditDeliveryWithClosedCashAndOverdue(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	id := e.order(cl, product(p, 1))
	e.toReady(id)
	// Fiado integral não recebe nada agora, então dispensa caixa aberto.
	got := e.do("PATCH", "/work-orders/"+id+"/status", M{"status": "entregue", "installments": []M{{"dueDate": day(0), "amountCents": 100}}}, 200)
	receivable := got["receivables"].([]any)[0].(M)["id"].(string)
	company := e.do("GET", "/auth/me", nil, 200)["company"].(M)["id"].(string)
	ctx := domain.WithActor(t.Context(), domain.Actor{CompanyID: company})
	if err := e.store.Receivables.Update(ctx, repository.Filter{"_id": receivable}, repository.Filter{"dueDate": day(-1)}); err != nil {
		t.Fatal(err)
	}
	if len(e.list("/receivables?status=vencida")) != 1 || e.do("GET", "/dashboard/summary", nil, 200)["overdueCents"] != 100.0 {
		t.Error("parcela deveria estar vencida")
	}
	e.do("POST", "/receivables/"+receivable+"/payments", pay("pix", 100), 409)
	e.do("PUT", "/receivables/"+receivable, M{"dueDate": day(-1)}, 400)
	if r := e.do("PUT", "/receivables/"+receivable, M{"dueDate": day(7)}, 200); r["status"] != "aberta" {
		t.Errorf("rescheduled = %v", r)
	}
}

func TestDepositRefund(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	e.openCash()
	id := e.order(cl, product(p, 1))
	path := "/work-orders/" + id
	e.do("POST", path+"/payments", pay("pix", 100), 200)
	e.do("PATCH", path+"/status", M{"status": "cancelado"}, 200)
	e.do("POST", path+"/refunds", pay("dinheiro", 101), 409)
	if got := e.do("POST", path+"/refunds", pay("dinheiro", 100), 200); got["paidCents"] != 0.0 || got["balanceCents"] != 0.0 {
		t.Errorf("refunded = %v", got)
	}
	dash := e.do("GET", "/dashboard/summary", nil, 200)
	if dash["revenueDayCents"] != 0.0 || dash["expensesMonthCents"] != 0.0 || e.balance() != 1000 {
		t.Errorf("dashboard = %v", dash)
	}

	// Excluir uma devolução não pode deixar a OS paga duas vezes.
	other := "/work-orders/" + e.order(cl, product(p, 1))
	e.do("POST", other+"/payments", pay("pix", 100), 200)
	refunded := e.do("POST", other+"/refunds", pay("pix", 100), 200)["payments"].([]any)
	refund := refunded[len(refunded)-1].(M)["id"].(string)
	e.do("POST", other+"/payments", pay("pix", 100), 200)
	e.do("DELETE", "/cash-movements/"+refund, nil, 409)
}

func TestCardFees(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	e.openCash()
	e.do("PUT", "/company/card-fees", M{"creditBps": 5001, "debitBps": 0}, 400)
	company := e.do("PUT", "/company/card-fees", M{"creditBps": 350, "debitBps": 150}, 200)
	if company["cardFees"].(M)["creditBps"] != 350.0 {
		t.Fatalf("company = %v", company)
	}
	// O administrador da plataforma edita o cadastro sem apagar as taxas.
	e.admin.do("PUT", "/companies/"+company["id"].(string), M{"name": "Oficina A", "active": true}, 200)

	id := e.order(cl, product(p, 10))
	e.toReady(id)
	e.do("PATCH", "/work-orders/"+id+"/status", M{"status": "entregue", "paymentMethod": "credito"}, 200)
	if e.balance() != 1965 { // 1000 + 1000 - 3,5%
		t.Fatalf("balance = %v", e.balance())
	}
	var sale, fee string
	for _, item := range e.movements() {
		if m := item.(M); m["feeOf"] != nil {
			fee = m["id"].(string)
			if m["category"] != "Taxa de Cartão" || m["amountCents"] != 35.0 || m["feeOf"] == "" {
				t.Errorf("fee = %v", m)
			}
		} else {
			sale = m["id"].(string)
		}
	}
	e.do("DELETE", "/cash-movements/"+fee, nil, 409)
	e.do("DELETE", "/cash-movements/"+sale, nil, 204)
	if e.balance() != 1000 || len(e.list("/cash-registers/pending-work-orders")) != 1 {
		t.Errorf("balance = %v", e.balance())
	}

	e.do("POST", "/users", M{"name": "Op", "email": "op@example.com", "password": testPass, "role": "operator"}, 201)
	login(t, e.url, "op@example.com").do("PUT", "/company/card-fees", M{"creditBps": 0, "debitBps": 0}, 403)
}

func TestConcurrentReceiptsNeverExceedTheBalance(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	e.openCash()
	deposit := e.order(cl, product(p, 1))
	credit := e.order(cl, product(p, 1))
	e.toReady(credit)
	got := e.do("PATCH", "/work-orders/"+credit+"/status", M{"status": "entregue", "installments": []M{{"dueDate": day(1), "amountCents": 100}}}, 200)
	receivable := got["receivables"].([]any)[0].(M)["id"].(string)
	var wg sync.WaitGroup
	for range 5 {
		for _, path := range []string{"/work-orders/" + deposit + "/payments", "/receivables/" + receivable + "/payments"} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				e.send("POST", path, pay("pix", 60))
			}()
		}
	}
	wg.Wait()
	if e.balance() != 1120 {
		t.Fatalf("balance = %v", e.balance())
	}
}
