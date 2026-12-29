package service

import (
	"strings"
	"testing"

	"github.com/oficina-mecanica/web/internal/domain"
)

func TestInspectionInputValidation(t *testing.T) {
	item := func(code, state string) domain.InspectionItem { return domain.InspectionItem{Code: code, State: state} }
	good := InspectionInput{Fuel: "meio", Notes: " risco na porta ", Items: []domain.InspectionItem{
		item("lataria", domain.InspectionDamaged), item("estepe", domain.InspectionMissing)}}
	if err := good.validate(); err != nil {
		t.Fatal(err)
	}
	if good.Notes != "risco na porta" {
		t.Errorf("notes = %q", good.Notes)
	}
	for name, in := range map[string]InspectionInput{
		"combustível": {Fuel: "metade"},
		"item":        {Items: []domain.InspectionItem{item("motor", domain.InspectionOK)}},
		"repetido":    {Items: []domain.InspectionItem{item("pneus", domain.InspectionOK), item("pneus", domain.InspectionDamaged)}},
		"situação":    {Items: []domain.InspectionItem{item("pneus", "")}},
		"observação":  {Items: []domain.InspectionItem{{Code: "pneus", State: domain.InspectionOK, Note: strings.Repeat("x", 201)}}},
		"pertences":   {Belongings: strings.Repeat("x", 501)},
	} {
		if in.validate() == nil {
			t.Errorf("%s: deveria ser recusado", name)
		}
	}
}
