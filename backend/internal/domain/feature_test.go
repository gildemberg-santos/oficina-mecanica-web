package domain

import "testing"

func TestFeatureOn(t *testing.T) {
	on, off, none := map[string]bool{"x": true}, map[string]bool{"x": false}, map[string]bool(nil)
	for _, c := range []struct {
		name             string
		general, company map[string]bool
		want             bool
	}{
		{"nada gravado", none, none, true},
		{"geral desligada", off, none, false},
		{"geral ligada", on, none, true},
		{"empresa liberada com a geral desligada", off, on, true},
		{"empresa desligada com a geral ligada", on, off, false},
		{"empresa desligada sem geral", none, off, false},
		{"exceção de outra funcionalidade", off, map[string]bool{"y": true}, false},
	} {
		if got := FeatureOn("x", c.general, c.company); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

func TestFeaturesAreDescribedOnce(t *testing.T) {
	seen := map[string]bool{}
	for _, f := range Features {
		if f.Key == "" || f.Name == "" || f.Description == "" || seen[f.Key] || !KnownFeature(f.Key) {
			t.Errorf("funcionalidade incompleta ou repetida: %+v", f)
		}
		seen[f.Key] = true
	}
	if KnownFeature("inexistente") {
		t.Error("aceitou chave fora da lista")
	}
}
