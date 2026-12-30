package httpapi_test

import (
	"testing"
)

func TestCompaniesAreIsolated(t *testing.T) {
	e := setup(t)
	cl, v, p, sv := e.fixtures()
	register := e.openCash()
	movement := M{"type": "entrada", "category": "Outros", "description": "Aporte", "amountCents": 500, "paymentMethod": "pix"}
	m := e.do("POST", "/cash-registers/"+register+"/movements", movement, 201)["id"].(string)
	order := e.order(cl, product(p, 1))
	group := e.do("POST", "/product-groups", M{"name": "Filtros", "prefix": "FIL"}, 201)["id"].(string)
	budget := e.do("POST", "/work-orders", M{"clientId": cl, "type": "orcamento", "items": []M{product(p, 1)}}, 201)
	delivered := e.order(cl, product(p, 1))
	e.toReady(delivered)
	e.do("PATCH", "/work-orders/"+delivered+"/status", M{"status": "entregue"}, 200)
	credit := e.order(cl, product(p, 1))
	e.toReady(credit)
	installments := e.do("PATCH", "/work-orders/"+credit+"/status", M{"status": "entregue",
		"installments": []M{{"dueDate": day(30), "amountCents": 100}}}, 200)["receivables"].([]any)
	receivable := installments[0].(M)["id"].(string)
	image := jpegImage(t, 40, 30)
	if status := e.postPhoto(order, "", "image/jpeg", image); status != 201 {
		t.Fatalf("foto: %d", status)
	}
	photo := "/work-orders/" + order + "/inspection/photos/" + e.photos(order)[0].(M)["id"].(string)
	user := e.do("GET", "/auth/me", nil, 200)["id"].(string)

	e.admin.company("Oficina B", "b@example.com")
	b := login(t, e.url, "b@example.com")
	b.t = t

	for _, path := range []string{"/clients", "/vehicles", "/products", "/product-groups", "/catalog-items", "/catalog-items?q=filtro", "/services", "/work-orders", "/cash-registers", "/receivables",
		"/cash-registers/pending-work-orders", "/products/" + p + "/stock-movements"} {
		if n := len(b.list(path)); n != 0 {
			t.Errorf("%s: %d registros de outra empresa", path, n)
		}
	}
	if b.raw("GET", "/cash-registers/current", nil, 200) != nil {
		t.Error("caixa de outra empresa visível")
	}
	dash := b.do("GET", "/dashboard/summary", nil, 200)
	for key, value := range dash {
		if key != "today" && value != 0.0 {
			t.Errorf("dashboard %s = %v", key, value)
		}
	}
	// Só a própria empresa aparece em usuários e auditoria.
	if users := b.list("/users"); len(users) != 1 || users[0].(M)["email"] != "b@example.com" {
		t.Errorf("users = %v", users)
	}
	if n := len(b.list("/audit-logs")); n != 1 {
		t.Errorf("audit = %d", n)
	}

	for _, path := range []string{"/clients/" + cl, "/vehicles/" + v, "/products/" + p, "/product-groups/" + group, "/services/" + sv,
		"/work-orders/" + order, "/cash-registers/" + register} {
		b.do("GET", path, nil, 404)
	}
	b.do("PUT", "/clients/"+cl, M{"name": "Invasor"}, 404)
	b.do("PUT", "/products/"+p, M{"description": "Invasor", "salePriceCents": 1}, 404)
	b.do("PUT", "/product-groups/"+group, M{"name": "Invasor", "prefix": "INV"}, 404)
	b.do("DELETE", "/product-groups/"+group, nil, 404)
	b.do("POST", "/products", M{"description": "X", "salePriceCents": 1, "groupId": group}, 400)
	b.do("POST", "/product-groups", M{"name": "X", "prefix": "XX", "parentId": group}, 400)
	// O código do grupo é único só dentro da empresa.
	b.do("DELETE", "/product-groups/"+b.do("POST", "/product-groups", M{"name": "Filtros", "prefix": "FIL"}, 201)["id"].(string), nil, 204)
	b.do("PUT", "/services/"+sv, M{"description": "Invasor"}, 404)
	b.do("PATCH", "/work-orders/"+order+"/status", M{"status": "cancelado"}, 404)
	b.do("POST", "/work-orders/"+budget["id"].(string)+"/approve", M{"approvedItems": []int{0}, "updatedAt": budget["updatedAt"]}, 404)
	b.do("POST", "/work-orders/"+budget["id"].(string)+"/refuse", M{}, 404)
	b.do("GET", "/work-orders/"+budget["id"].(string)+"/messages/orcamento", nil, 404)
	b.do("POST", "/work-orders/"+budget["id"].(string)+"/messages/orcamento", M{"updatedAt": budget["updatedAt"]}, 404)
	b.do("POST", "/work-orders/"+budget["id"].(string)+"/approval-link", M{"updatedAt": budget["updatedAt"]}, 404)
	b.do("DELETE", "/work-orders/"+budget["id"].(string)+"/approval-link", nil, 404)
	b.do("GET", photo, nil, 404)
	b.do("DELETE", photo, nil, 404)
	b.do("PUT", "/work-orders/"+order+"/inspection", M{"fuel": "cheio"}, 404)
	if status := b.postPhoto(order, "", "image/jpeg", image); status != 404 {
		t.Errorf("foto em OS de outra empresa: %d", status)
	}
	b.do("POST", "/work-orders/"+order+"/payments", M{"amountCents": 1, "paymentMethod": "pix"}, 404)
	b.do("POST", "/work-orders/"+order+"/refunds", M{"amountCents": 1, "paymentMethod": "pix"}, 404)
	b.do("PUT", "/receivables/"+receivable, M{"dueDate": day(1)}, 404)
	b.do("POST", "/receivables/"+receivable+"/payments", M{"amountCents": 1, "paymentMethod": "pix"}, 404)
	b.do("PUT", "/company/card-fees", M{"creditBps": 100, "debitBps": 0}, 200)
	b.do("DELETE", "/work-orders/"+order, nil, 404)
	b.do("DELETE", "/clients/"+cl, nil, 404)
	b.do("DELETE", "/vehicles/"+v, nil, 404)
	b.do("DELETE", "/products/"+p, nil, 404)
	b.do("DELETE", "/services/"+sv, nil, 404)
	b.do("PUT", "/users/"+user, M{"name": "Invasor", "role": "operator", "active": false}, 404)
	b.do("POST", "/products/"+p+"/stock-movements", M{"type": "saida", "quantity": 1}, 404)
	b.do("POST", "/cash-registers/"+register+"/close", M{"countedCashCents": 0}, 404)
	b.do("POST", "/cash-registers/"+register+"/movements", movement, 404)
	b.do("PUT", "/cash-movements/"+m, movement, 404)
	b.do("DELETE", "/cash-movements/"+m, nil, 404)
	b.do("DELETE", "/cash-registers/"+register+"?confirm=EXCLUIR", nil, 404)

	// Referências a cadastros alheios são recusadas; numeração e caixa são por empresa.
	own := b.do("POST", "/clients", M{"name": "Bia"}, 201)["id"].(string)
	b.do("POST", "/vehicles", M{"clientId": cl, "model": "Uno"}, 400)
	b.do("POST", "/work-orders", M{"clientId": cl, "items": []M{product(p, 1)}}, 400)
	b.do("POST", "/work-orders", M{"clientId": own, "items": []M{product(p, 1)}}, 400)
	b.do("POST", "/work-orders", M{"clientId": own, "vehicleId": v, "items": []M{product(p, 1)}}, 400)
	ownService := b.do("POST", "/services", M{"description": "Revisão", "priceCents": 10}, 201)["id"].(string)
	created := b.do("POST", "/work-orders", M{"clientId": own, "items": []M{{"type": "servico", "refId": ownService, "quantity": 1}}}, 201)
	if created["number"] != 1.0 {
		t.Errorf("number = %v", created["number"])
	}
	other := b.openCash()
	b.do("POST", "/cash-registers/"+other+"/work-orders", M{"workOrderIds": []string{delivered}}, 409)

	// Nada mudou na primeira empresa.
	if e.do("GET", "/clients/"+cl, nil, 200)["name"] != "Ana" || e.do("GET", "/products/"+p, nil, 200)["stockQty"] != 8.0 || e.balance() != 1600 ||
		len(e.photos(order)) != 1 ||
		e.do("GET", "/auth/me", nil, 200)["company"].(M)["cardFees"].(M)["creditBps"] != 0.0 {
		t.Error("dados da primeira empresa foram alterados")
	}
}

func TestPlatformAdministration(t *testing.T) {
	e := setup(t)
	// Cada lado só acessa o que é seu.
	for _, path := range []string{"/clients", "/work-orders", "/dashboard/summary", "/users", "/audit-logs"} {
		e.admin.do("GET", path, nil, 403)
	}
	e.do("GET", "/companies", nil, 403)
	e.do("POST", "/companies", M{"name": "X"}, 403)

	newCompany := M{"name": "B", "ownerName": "Dono", "ownerEmail": ownerEmail, "ownerPassword": testPass}
	e.admin.do("POST", "/companies", newCompany, 409) // e-mail já usado
	if n := len(e.admin.list("/companies")); n != 1 {
		t.Fatalf("empresa órfã criada: %d", n)
	}
	id := e.admin.company("Oficina B", "b@example.com")
	b := login(t, e.url, "b@example.com")
	if b.do("GET", "/auth/me", nil, 200)["company"].(M)["name"] != "Oficina B" {
		t.Error("empresa ausente na sessão")
	}

	// Desativar derruba sessões e bloqueia o login, só dessa empresa.
	e.admin.do("PUT", "/companies/"+id, M{"name": "Oficina B", "active": false}, 200)
	b.do("GET", "/auth/me", nil, 401)
	newClient(t, e.url).do("POST", "/auth/login", M{"email": "b@example.com", "password": testPass}, 401)
	e.do("GET", "/auth/me", nil, 200)

	e.admin.do("PUT", "/companies/"+id, M{"name": "Oficina B", "active": true}, 200)
	e.admin.do("POST", "/companies/"+id+"/reset-password", M{"email": ownerEmail, "password": "nova-senha-123"}, 400)
	e.admin.do("POST", "/companies/"+id+"/reset-password", M{"email": "b@example.com", "password": "nova-senha-123"}, 204)
	newClient(t, e.url).do("POST", "/auth/login", M{"email": "b@example.com", "password": "nova-senha-123"}, 200)
}
