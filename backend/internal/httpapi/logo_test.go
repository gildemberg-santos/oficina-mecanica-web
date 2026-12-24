package httpapi_test

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"sync"
	"testing"
)

func pngImage(t *testing.T, width, height int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func (c *client) putLogo(contentType string, data []byte) int {
	req, _ := http.NewRequest("PUT", c.base+"/api/v1/company/logo", bytes.NewReader(data))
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

func (c *client) logoID() any {
	c.t.Helper()
	return c.do("GET", "/auth/me", nil, 200)["company"].(M)["logoId"]
}

func TestCompanyLogo(t *testing.T) {
	e := setup(t)
	e.do("GET", "/company/logo", nil, 404)
	if e.logoID() != "" {
		t.Error("empresa nova com logo")
	}

	good := pngImage(t, 300, 100)
	for name, c := range map[string]struct {
		contentType string
		data        []byte
	}{
		"vazia":     {"image/png", nil},
		"não é PNG": {"image/png", []byte("<svg onload=alert(1)>")},
		"cortada":   {"image/png", good[:len(good)-20]},
		"dimensões": {"image/png", pngImage(t, 1001, 10)},
		"tamanho":   {"image/png", append(bytes.Clone(good), make([]byte, 1<<20)...)},
		"tipo":      {"image/svg+xml", good},
	} {
		if status := e.putLogo(c.contentType, c.data); status != 400 {
			t.Errorf("%s: status %d", name, status)
		}
	}

	if status := e.putLogo("image/png", good); status != 200 {
		t.Fatalf("put: %d", status)
	}
	first := e.logoID()
	if res := e.send("GET", "/company/logo", nil); first == "" || res.status != 200 || !bytes.Equal(res.body, good) {
		t.Errorf("id %v, status %d", first, res.status)
	}

	// O operador vê, para imprimir, mas não altera.
	e.do("POST", "/users", M{"name": "Op", "email": "op@example.com", "password": testPass, "role": "operator"}, 201)
	op := login(t, e.url, "op@example.com")
	if status := op.send("GET", "/company/logo", nil).status; status != 200 {
		t.Errorf("operador: %d", status)
	}
	if status := op.putLogo("image/png", good); status != 403 {
		t.Errorf("operador alterou: %d", status)
	}
	op.do("DELETE", "/company/logo", nil, 403)

	// Outra empresa não vê nem remove.
	e.admin.company("Oficina B", "b@example.com")
	b := login(t, e.url, "b@example.com")
	b.do("GET", "/company/logo", nil, 404)
	b.do("DELETE", "/company/logo", nil, 200)
	if e.logoID() != first {
		t.Error("logo alterada por outra empresa")
	}

	// Envios simultâneos deixam uma só.
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if status := e.putLogo("image/png", good); status != 200 {
				t.Errorf("simultâneo: %d", status)
			}
		}()
	}
	wg.Wait()
	if e.logoID() == first {
		t.Error("o id deveria mudar a cada envio")
	}
	if got := e.do("DELETE", "/company/logo", nil, 200)["logoId"]; got != "" {
		t.Errorf("logoId = %v", got)
	}
	e.do("GET", "/company/logo", nil, 404)
}
