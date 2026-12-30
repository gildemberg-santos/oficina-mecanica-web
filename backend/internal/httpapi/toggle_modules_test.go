package httpapi_test

import "testing"

func TestApprovalLinkOff(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	o := e.budget(cl, product(p, 1))
	path := "/work-orders/" + o["id"].(string)
	token := e.link(o)
	e.publicData("GET", "", token, nil, 200)

	e.feature("approval_link", false)
	e.off("POST", path+"/approval-link", M{"updatedAt": o["updatedAt"]})
	// O link já enviado para de abrir e de aceitar resposta; a oficina ainda responde por ele.
	e.publicData("GET", "", token, nil, 404)
	e.publicData("POST", "/approve", token, M{"updatedAt": o["updatedAt"], "approvedItems": []int{0}}, 404)
	e.publicData("POST", "/refuse", token, M{"updatedAt": o["updatedAt"]}, 404)
	e.feature("approval_link", true)
	e.publicData("GET", "", token, nil, 200)
	e.feature("approval_link", false)
	e.do("DELETE", path+"/approval-link", nil, 200)
	e.do("POST", path+"/approve", M{"updatedAt": o["updatedAt"], "approvedItems": []int{0}}, 200)
}

func TestInspectionOff(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	id := e.order(cl, product(p, 1))
	path := "/work-orders/" + id + "/inspection"
	if code := e.postPhoto(id, "", "image/jpeg", jpegImage(t, 10, 10)); code != 201 {
		t.Fatalf("foto = %d", code)
	}
	photo := path + "/photos/" + e.photos(id)[0].(M)["id"].(string)

	e.feature("inspection", false)
	e.off("PUT", path, M{"fuel": "meio"})
	e.off("DELETE", photo, nil)
	if code := e.postPhoto(id, "", "image/jpeg", jpegImage(t, 10, 10)); code != 403 {
		t.Errorf("foto nova = %d", code)
	}
	// O que já foi registrado continua à vista.
	if res := e.send("GET", photo, nil); res.status != 200 || len(e.photos(id)) != 1 {
		t.Errorf("foto antiga = %d", res.status)
	}
}

func TestWhatsAppOff(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	e.withWhatsApp(cl, testPhone)
	id := e.order(cl, product(p, 1))
	e.toReady(id)
	path := "/work-orders/" + id + "/messages/veiculo_pronto"
	version := e.do("GET", path, nil, 200)["updatedAt"]

	e.feature("whatsapp", false)
	e.off("GET", path, nil)
	e.off("POST", path, M{"updatedAt": version})
	e.feature("whatsapp", true)
	e.do("POST", path, M{"updatedAt": version}, 200)
}

func TestReceivablesOffKeepsWhatIsOwed(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	installments := M{"status": "entregue", "installments": []M{{"dueDate": day(5), "amountCents": 100}}}
	first := e.order(cl, product(p, 1))
	e.toReady(first)
	got := e.do("PATCH", "/work-orders/"+first+"/status", installments, 200)
	owed := got["receivables"].([]any)[0].(M)["id"].(string)
	second := e.order(cl, product(p, 1))
	e.toReady(second)

	e.feature("receivables", false)
	e.off("PATCH", "/work-orders/"+second+"/status", installments)
	e.openCash()
	e.do("PATCH", "/work-orders/"+second+"/status", M{"status": "entregue", "payments": []M{pay("pix", 100)}}, 200)
	// O que já era devido ainda pode ser visto e recebido.
	if len(e.list("/receivables")) != 1 {
		t.Error("a parcela em aberto sumiu")
	}
	e.do("PUT", "/receivables/"+owed, M{"dueDate": day(9)}, 200)
	e.do("POST", "/receivables/"+owed+"/payments", pay("pix", 100), 200)
}
