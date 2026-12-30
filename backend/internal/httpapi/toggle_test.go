package httpapi_test

import (
	"strings"
	"testing"
)

// feature muda a exceção da empresa criada em setup.
func (e env) feature(key string, on bool) {
	e.t.Helper()
	e.admin.do("PUT", "/companies/"+e.companyID()+"/features", M{"features": M{key: on}}, 204)
}

// off exige a recusa por funcionalidade desligada.
func (c *client) off(method, path string, body any) {
	c.t.Helper()
	if res := c.send(method, path, body); res.status != 403 || !strings.Contains(string(res.body), "FEATURE_DISABLED") {
		c.t.Errorf("%s %s desligada: %d %s", method, path, res.status, res.body)
	}
}

func (c *client) features() M {
	c.t.Helper()
	return c.do("GET", "/auth/me", nil, 200)["features"].(M)
}

func TestFeatureSwitches(t *testing.T) {
	e := setup(t)
	const key = "inspection"
	id := e.companyID()
	e.admin.company("Empresa B", "b@example.com")
	b := login(t, e.url, "b@example.com")

	// Sem nada gravado, tudo ligado, para as empresas antigas e novas.
	for _, f := range e.admin.list("/features") {
		if f := f.(M); f["enabled"] != true || f["name"] == "" || f["description"] == "" || e.features()[f["key"].(string)] != true {
			t.Errorf("padrão = %v", f)
		}
	}
	// Só o administrador mexe, e só no que existe.
	for _, path := range []string{"/features/" + key, "/companies/" + id + "/features"} {
		e.do("PUT", path, M{}, 403)
	}
	e.do("GET", "/features", nil, 403)
	e.admin.do("PUT", "/features/inexistente", M{"enabled": false}, 404)
	e.admin.do("PUT", "/features/"+key, M{}, 400)
	e.admin.do("PUT", "/companies/"+id+"/features", M{"features": M{"inexistente": true}}, 400)
	e.admin.do("PUT", "/companies/inexistente/features", M{"features": M{key: true}}, 404)

	// A geral vale para todas, menos para a empresa com exceção.
	e.admin.do("PUT", "/features/"+key, M{"enabled": false}, 204)
	if e.features()[key] != false || b.features()[key] != false {
		t.Error("a chave geral não desligou")
	}
	e.feature(key, true)
	if e.features()[key] != true || b.features()[key] != false {
		t.Error("a exceção vazou ou não valeu")
	}
	e.admin.do("PUT", "/features/"+key, M{"enabled": true}, 204)
	e.feature(key, false)
	if e.features()[key] != false || b.features()[key] != true {
		t.Error("a exceção não venceu a geral ligada")
	}
	for _, c := range e.admin.list("/companies") {
		if c := c.(M); len(c["featureOverrides"].(M)) != map[bool]int{true: 1}[c["id"] == id] {
			t.Errorf("exceções na lista = %v", c["featureOverrides"])
		}
	}

	// Editar o cadastro não mexe nas exceções; a empresa não as enxerga, e a mudança fica na auditoria dela.
	if strings.Contains(string(e.send("GET", "/auth/me", nil).body), "featureOverrides") {
		t.Error("a empresa vê as exceções")
	}
	logged := false
	for _, l := range e.list("/audit-logs") {
		l := l.(M)
		logged = logged || (l["action"] == "features" && l["byAdmin"] == true && l["after"].(M)[key] == false)
	}
	if !logged {
		t.Error("mudança fora da auditoria")
	}

	// O acesso de suporte vê a empresa como ela é.
	account := e.admin.session("/companies/"+id+"/access", 200)
	if account["features"].(M)[key] != false || e.admin.features()[key] != false {
		t.Errorf("suporte = %v", account["features"])
	}
	e.admin.session("/auth/leave-company", 200)

	// Sem exceção, volta a seguir a geral.
	e.admin.do("PUT", "/companies/"+id+"/features", M{"features": M{}}, 204)
	if e.features()[key] != true {
		t.Error("não voltou a seguir a geral")
	}
}
