package service

import (
	"testing"

	"github.com/oficina-mecanica/web/internal/repository"
)

func TestCalcTotal(t *testing.T) {
	items := []repository.WorkOrderItem{
		{Description: "Serviço", Quantity: 2, UnitPriceCents: 5000},
		{Description: "Peça", Quantity: 1, UnitPriceCents: 3500},
	}
	total := calcTotal(items)
	if total != 13500 {
		t.Fatalf("expected 13500, got %d", total)
	}
	if items[0].TotalCents != 10000 {
		t.Fatalf("expected item total 10000, got %d", items[0].TotalCents)
	}
}

func TestCalcTotalEmpty(t *testing.T) {
	if got := calcTotal(nil); got != 0 {
		t.Fatalf("expected 0, got %d", got)
	}
}
