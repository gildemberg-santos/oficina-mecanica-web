package service

import (
	"slices"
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

func total(day, kind, category string, cents domain.MoneyCents) dailyTotal {
	d := dailyTotal{Total: cents}
	d.Key.Day, d.Key.Type, d.Key.Category = day, kind, category
	return d
}

func TestMonthlyTotalsAcrossYearsWithShorterPreviousMonth(t *testing.T) {
	// 31 de março: fevereiro só vai até o dia 28, e a janela começa no ano anterior.
	today := time.Date(2027, 3, 31, 0, 0, 0, 0, Location)
	months, previous := monthlyTotals([]dailyTotal{
		total("2026-09-30", domain.MovementIn, "Outros", 999), // fora da janela
		total("2026-10-01", domain.MovementIn, "Outros", 10),
		total("2027-02-28", domain.MovementIn, "Outros", 100),
		total("2027-02-28", domain.MovementOut, domain.CategoryRefund, 30),
		total("2027-03-05", domain.MovementIn, domain.CategoryContribution, 500),
		total("2027-03-05", domain.MovementOut, domain.CategoryWithdrawal, 500),
		total("2027-03-05", domain.MovementOut, "Outros", 7),
	}, today)
	want := []MonthTotals{
		{"2026-10", 10, 0}, {"2026-11", 0, 0}, {"2026-12", 0, 0},
		{"2027-01", 0, 0}, {"2027-02", 70, 0}, {"2027-03", 0, 7},
	}
	if !slices.Equal(months, want) {
		t.Fatalf("got %+v", months)
	}
	if want := (PreviousPeriod{From: "2027-02-01", To: "2027-02-28", RevenueCents: 70}); previous != want {
		t.Fatalf("got %+v", previous)
	}
}

func TestPreviousPeriodStopsAtSameDay(t *testing.T) {
	from, to := previousPeriod(time.Date(2027, 1, 10, 0, 0, 0, 0, Location))
	if from.Format(time.DateOnly) != "2026-12-01" || to.Format(time.DateOnly) != "2026-12-10" {
		t.Fatalf("got %s %s", from, to)
	}
}
