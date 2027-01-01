package service

import (
	"testing"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
)

func TestReceivablesByDueLimits(t *testing.T) {
	// Perto da virada do ano, para os limites cruzarem o mês e o ano.
	today := time.Date(2026, 12, 20, 0, 0, 0, 0, Location)
	view := func(offset int, balance domain.MoneyCents) ReceivableView {
		return ReceivableView{Receivable: domain.Receivable{DueDate: today.AddDate(0, 0, offset).Format(time.DateOnly)},
			BalanceCents: balance}
	}
	got := receivablesByDue([]ReceivableView{
		view(-1, 1), view(0, 2), view(7, 4), view(8, 8), view(30, 16), view(31, 32), view(-5, 0),
	}, today)
	want := ReceivablesByDue{OverdueCents: 1, Next7DaysCents: 6, Days8To30Cents: 24, After30Cents: 32, TotalCents: 63}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
