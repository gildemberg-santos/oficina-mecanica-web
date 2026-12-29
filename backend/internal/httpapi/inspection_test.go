package httpapi_test

import (
	"bytes"
	"image"
	"image/jpeg"
	"net/http"
	"sync"
	"testing"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
)

func jpegImage(t *testing.T, width, height int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, width, height)), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// postPhoto envia a foto e devolve só o status, para poder rodar em paralelo.
func (c *client) postPhoto(orderID, item, contentType string, data []byte) int {
	req, _ := http.NewRequest("POST", c.base+"/api/v1/work-orders/"+orderID+"/inspection/photos?item="+item, bytes.NewReader(data))
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-CSRF-Token", c.csrf)
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Error(err)
		return 0
	}
	_ = res.Body.Close()
	return res.StatusCode
}

func (c *client) photos(orderID string) []any {
	c.t.Helper()
	inspection, _ := c.do("GET", "/work-orders/"+orderID, nil, 200)["inspection"].(M)
	list, _ := inspection["photos"].([]any)
	return list
}

func TestInspectionChecklist(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	budget := e.budget(cl, product(p, 1))
	id := budget["id"].(string)
	path := "/work-orders/" + id + "/inspection"
	if _, ok := budget["inspection"]; ok {
		t.Error("OS nova já veio com vistoria")
	}

	body := M{"fuel": "meio", "belongings": "guarda-chuva", "notes": "", "updatedAt": nil,
		"items": []M{{"code": "lataria", "state": "avaria", "note": " risco na porta "}, {"code": "estepe", "state": "ok"}}}
	e.do("PUT", path, M{"fuel": "metade"}, 400)
	e.do("PUT", path, M{"items": []M{{"code": "motor", "state": "ok"}}}, 400)
	saved := e.do("PUT", path, body, 200)
	inspection := saved["inspection"].(M)
	if inspection["fuel"] != "meio" || inspection["items"].([]any)[0].(M)["note"] != "risco na porta" || len(inspection["photos"].([]any)) != 0 {
		t.Fatalf("inspection = %v", inspection)
	}
	// Quem abriu a tela antes não apaga o que o outro gravou.
	e.do("PUT", path, body, 409)
	body["updatedAt"], body["fuel"] = inspection["updatedAt"], "cheio"
	e.do("PUT", path, body, 200)

	// A vistoria não muda a versão do orçamento, e sobrevive à edição e à aprovação.
	if saved["updatedAt"] != budget["updatedAt"] {
		t.Error("a vistoria mudou a versão do orçamento")
	}
	approved := e.do("POST", "/work-orders/"+id+"/approve", approval(budget, 0), 200)
	if approved["inspection"].(M)["fuel"] != "cheio" {
		t.Errorf("vistoria perdida na aprovação: %v", approved["inspection"])
	}
	edited := e.do("PUT", "/work-orders/"+id, M{"clientId": cl, "type": "servico", "items": []M{product(p, 2)}}, 200)
	if edited["inspection"].(M)["fuel"] != "cheio" {
		t.Errorf("vistoria perdida na edição: %v", edited["inspection"])
	}

	// A auditoria registra as quantidades, sem os textos.
	for _, log := range e.list("/audit-logs?entity=work_order") {
		if log := log.(M); log["action"] == "inspection_update" {
			if after := log["after"].(M); len(after) != 3 || after["damaged"] != 1.0 {
				t.Errorf("audit = %v", after)
			}
		}
	}
}

func TestInspectionPhotos(t *testing.T) {
	e := setup(t)
	cl, _, p, _ := e.fixtures()
	id := e.order(cl, product(p, 1))
	good := jpegImage(t, 640, 480)

	for name, c := range map[string]struct {
		item, contentType string
		data              []byte
	}{
		"vazia":     {"", "image/jpeg", nil},
		"não é JPG": {"", "image/jpeg", pngImage(t, 10, 10)},
		"cortada":   {"", "image/jpeg", good[:len(good)/2]},
		"dimensões": {"", "image/jpeg", jpegImage(t, 1601, 10)},
		"tamanho":   {"", "image/jpeg", append(bytes.Clone(good), make([]byte, 500<<10)...)},
		"corpo":     {"", "image/jpeg", append(bytes.Clone(good), make([]byte, 1<<20)...)},
		"tipo":      {"", "image/png", good},
		"item":      {"motor", "image/jpeg", good},
	} {
		if status := e.postPhoto(id, c.item, c.contentType, c.data); status != 400 {
			t.Errorf("%s: status %d", name, status)
		}
	}
	if status := e.postPhoto("inexistente", "", "image/jpeg", good); status != 404 {
		t.Errorf("OS inexistente: %d", status)
	}

	// O operador faz a vistoria.
	e.do("POST", "/users", M{"name": "Op", "email": "op@example.com", "password": testPass, "role": "operator"}, 201)
	op := login(t, e.url, "op@example.com")
	if status := op.postPhoto(id, "lataria", "image/jpeg", good); status != 201 {
		t.Fatalf("post: %d", status)
	}
	first := e.photos(id)[0].(M)
	photo := "/work-orders/" + id + "/inspection/photos/" + first["id"].(string)
	if res := e.send("GET", photo, nil); first["item"] != "lataria" || res.status != 200 || !bytes.Equal(res.body, good) {
		t.Errorf("foto %v, status %d", first, res.status)
	}
	// O endereço vale só para a OS da foto.
	other := e.order(cl, product(p, 1))
	e.do("GET", "/work-orders/"+other+"/inspection/photos/"+first["id"].(string), nil, 404)
	e.do("DELETE", "/work-orders/"+other+"/inspection/photos/"+first["id"].(string), nil, 404)

	// Com uma foto antes do checklist, a primeira gravação dele ainda não tem versão.
	e.do("PUT", "/work-orders/"+id+"/inspection", M{"fuel": "cheio", "updatedAt": nil}, 200)

	op.do("DELETE", photo, nil, 200)
	op.do("DELETE", photo, nil, 404)
	e.do("GET", photo, nil, 404)

	// Envios simultâneos não passam do limite nem deixam imagem sem dono.
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if status := e.postPhoto(id, "", "image/jpeg", good); status != 201 && status != 409 {
				t.Errorf("simultâneo: %d", status)
			}
		}()
	}
	wg.Wait()
	list := e.photos(id)
	if len(list) != 12 {
		t.Errorf("fotos = %d", len(list))
	}
	company := e.do("GET", "/auth/me", nil, 200)["company"].(M)["id"].(string)
	ctx := domain.WithActor(t.Context(), domain.Actor{CompanyID: company})
	images, err := e.store.Images.Count(ctx, repository.Filter{"workOrderId": id})
	if err != nil || images != int64(len(list)) {
		t.Errorf("imagens = %d, erro %v", images, err)
	}

	// Finalizada, a vistoria só pode ser vista.
	photo = "/work-orders/" + id + "/inspection/photos/" + list[0].(M)["id"].(string)
	e.do("PATCH", "/work-orders/"+id+"/status", M{"status": "cancelado"}, 200)
	if status := e.postPhoto(id, "", "image/jpeg", good); status != 409 {
		t.Errorf("OS finalizada: %d", status)
	}
	e.do("DELETE", photo, nil, 409)
	if status := e.send("GET", photo, nil).status; status != 200 {
		t.Errorf("foto da OS finalizada: %d", status)
	}
	// Excluída a OS, as fotos deixam de ser servidas.
	e.do("DELETE", "/work-orders/"+id, nil, 204)
	e.do("GET", photo, nil, 404)
}
