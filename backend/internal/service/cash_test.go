package service

import (
	"testing"

	"github.com/oficina-mecanica/web/internal/domain"
)

func TestSummarizeSeparatesPaymentMethods(t *testing.T) {
	s := summarize(1000, []domain.CashMovement{
		{Type: domain.MovementIn, PaymentMethod: "pix", AmountCents: 700},
		{Type: domain.MovementIn, PaymentMethod: "dinheiro", AmountCents: 500},
		{Type: domain.MovementOut, PaymentMethod: "dinheiro", AmountCents: 200},
	})
	if s.EntriesCents != 1200 || s.ExitsCents != 200 || s.BalanceCents != 2000 || s.DrawerCents != 1300 {
		t.Fatalf("summary = %+v", s)
	}
	want := []MethodSummary{{"dinheiro", 500, 200, 300}, {"pix", 700, 0, 700}}
	if len(s.ByMethod) != 2 || s.ByMethod[0] != want[0] || s.ByMethod[1] != want[1] {
		t.Fatalf("byMethod = %+v", s.ByMethod)
	}
	if empty := summarize(1000, nil); empty.DrawerCents != 1000 || empty.ByMethod == nil {
		t.Fatalf("empty = %+v", empty)
	}
}
