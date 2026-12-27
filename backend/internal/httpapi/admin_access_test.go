package httpapi_test

import (
	"encoding/json"
	"net/url"
	"testing"
)

// session troca a sessão do cliente pela devolvida em path e devolve a conta.
func (c *client) session(path string, want int) map[string]any {
	c.t.Helper()
	res := c.send("POST", path, nil)
	if res.status != want {
		c.t.Fatalf("POST %s: status %d, want %d: %s", path, res.status, want, res.body)
	}
	for _, cookie := range res.cookies {
		if cookie.Name == "om_csrf" {
			c.csrf = cookie.Value
		}
	}
	var out struct{ Data map[string]any }
	_ = json.Unmarshal(res.body, &out)
	return out.Data
}

func TestAdminAccessesCompany(t *testing.T) {
	t.Parallel()
	e := setup(t)
	first := e.admin.list("/companies")[0].(map[string]any)
	id := first["id"].(string)
	// A lista traz o resumo da equipe, para o suporte.
	if first["ownerEmail"] != ownerEmail || first["users"] != float64(1) || first["lastAccessAt"] == nil {
		t.Fatalf("resumo da empresa: %v", first)
	}

	// Só o administrador abre o acesso, e só a empresas ativas.
	e.do("POST", "/companies/"+id+"/access", nil, 403)
	other := e.admin.company("Oficina B", "b@example.com")
	e.admin.do("PUT", "/companies/"+other, M{"name": "Oficina B", "active": false}, 200)
	e.admin.session("/companies/"+other+"/access", 400)
	e.admin.session("/companies/inexistente/access", 404)
	e.admin.session("/auth/leave-company", 400)

	account := e.admin.session("/companies/"+id+"/access", 200)
	if account["role"] != "owner" || account["impersonating"] != true || account["company"].(map[string]any)["id"] != id {
		t.Fatalf("conta dentro da empresa: %v", account)
	}
	if me := e.admin.do("GET", "/auth/me", nil, 200); me["impersonating"] != true {
		t.Fatalf("me: %v", me)
	}
	// Vê e altera os dados da empresa como o dono, mas não os da plataforma.
	for _, path := range []string{"/work-orders", "/catalog-items", "/dashboard/summary", "/users", "/cash-registers"} {
		e.admin.raw("GET", path, nil, 200)
	}
	e.admin.do("PUT", "/company/card-fees", M{"creditBps": 300, "debitBps": 150}, 200)
	e.admin.do("GET", "/companies", nil, 403)
	// O que é pessoal da equipe continua fora do alcance.
	e.admin.do("POST", "/auth/password", M{"currentPassword": testPass, "newPassword": "outra-senha-123"}, 403)

	// A empresa enxerga o acesso na auditoria, separado da equipe.
	logs := e.list("/audit-logs")
	found := false
	for _, l := range logs {
		entry := l.(map[string]any)
		if entry["action"] == "card_fees" && entry["byAdmin"] != true {
			t.Fatalf("alteração do administrador sem marca: %v", entry)
		}
		found = found || (entry["action"] == "admin_access_start" && entry["byAdmin"] == true)
	}
	if !found {
		t.Fatalf("acesso fora da auditoria: %v", logs)
	}

	// Ao sair, volta a ser administrador da plataforma.
	account = e.admin.session("/auth/leave-company", 200)
	if account["role"] != "platform_admin" || account["impersonating"] != nil {
		t.Fatalf("conta ao sair: %v", account)
	}
	e.admin.raw("GET", "/companies", nil, 200)
	e.admin.do("GET", "/clients", nil, 403)

	// Desativar a empresa derruba também o acesso do administrador.
	e.admin.session("/companies/"+id+"/access", 200)
	admin := login(t, e.url, adminEmail)
	admin.do("PUT", "/companies/"+id, M{"name": "Oficina A", "active": false}, 200)
	e.admin.do("GET", "/auth/me", nil, 401)
}

func TestAdminAccessReplacesAdminSession(t *testing.T) {
	t.Parallel()
	e := setup(t)
	id := e.admin.list("/companies")[0].(map[string]any)["id"].(string)
	base, _ := url.Parse(e.url)
	before := e.admin.http.Jar.Cookies(base)
	e.admin.session("/companies/"+id+"/access", 200)

	// A sessão de administrador anterior deixa de valer.
	stale := newClient(t, e.url)
	stale.http.Jar.SetCookies(base, before)
	stale.do("GET", "/auth/me", nil, 401)
	// Sair da empresa também encerra a sessão dentro dela.
	inside := e.admin.http.Jar.Cookies(base)
	e.admin.session("/auth/leave-company", 200)
	stale = newClient(t, e.url)
	stale.http.Jar.SetCookies(base, inside)
	stale.do("GET", "/auth/me", nil, 401)
}
