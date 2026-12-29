package service

import (
	"strings"
	"testing"

	"github.com/oficina-mecanica/web/internal/domain"
)

func messageOrder(items int) WorkOrderView {
	o := WorkOrderView{ClientName: "Ana\nSouza", VehicleName: "VW Gol", VehiclePlate: "ABC1D23", BalanceCents: 123456}
	o.Number, o.ValidUntil, o.TotalCents = 12, "2027-01-05", 123456
	for range items {
		o.Items = append(o.Items, domain.WorkOrderItem{Description: "Óleo 5W30", Quantity: 1.5, UnitPriceCents: 1000, TotalCents: 1500})
	}
	return o
}

func TestFormatMoney(t *testing.T) {
	for cents, want := range map[domain.MoneyCents]string{5: "R$ 0,05", 99999: "R$ 999,99", 123456: "R$ 1.234,56",
		100000000: "R$ 1.000.000,00"} {
		if got := formatMoney(cents); got != want {
			t.Errorf("%d = %s", cents, got)
		}
	}
}

func TestLinkText(t *testing.T) {
	company := domain.Company{Name: "Oficina A", Address: "Rua 1"}
	budget := linkText(messageOrder(1), domain.MessageBudget, company)
	for _, want := range []string{"Oficina A", "Orçamento nº 12", "VW Gol, placa ABC-1D23", "- Óleo 5W30: 1,5 × R$ 10,00 = R$ 15,00",
		"Total: R$ 1.234,56", "Válido até 05/01/2027"} {
		if !strings.Contains(budget, want) {
			t.Errorf("falta %q em:\n%s", want, budget)
		}
	}
	long := linkText(messageOrder(200), domain.MessageBudget, company)
	if n := len([]rune(long)); n > 2000 || !strings.Contains(long, "no total do orçamento") {
		t.Errorf("orçamento longo com %d caracteres", n)
	}
	o := messageOrder(1)
	if ready := linkText(o, domain.MessageReady, company); !strings.Contains(ready, "Saldo a pagar: R$ 1.234,56") || !strings.Contains(ready, "Rua 1") {
		t.Error(ready)
	}
	o.BalanceCents = 0
	if ready := linkText(o, domain.MessageReady, company); strings.Contains(ready, "Saldo") {
		t.Error(ready)
	}
}

func TestAutoTextsMatchTheirParams(t *testing.T) {
	long := strings.Repeat("x", 200)
	for kind, text := range autoTexts {
		o := messageOrder(200)
		o.ClientName, o.VehicleName = long, long
		params := autoParams(o, kind, domain.Company{Name: long, Phone: long})
		if got := strings.Count(text, "{{"); got != len(params) {
			t.Errorf("%s: %d campos e %d valores", kind, got, len(params))
		}
		if filled := fillTemplate(text, params); strings.Contains(filled, "{{") || len([]rune(filled)) > 1024 {
			t.Errorf("%s: %d caracteres", kind, len([]rune(filled)))
		}
		for _, p := range autoParams(WorkOrderView{ClientName: "Ana\nSouza"}, kind, domain.Company{Name: "A", Phone: "1"}) {
			if strings.ContainsAny(p, "\n\t") {
				t.Errorf("%s: campo com quebra de linha %q", kind, p)
			}
		}
	}
}
