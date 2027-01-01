package service

import (
	"context"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
)

// DashboardCharts são os dados dos gráficos do painel, só para o dono. Cada gráfico
// é um campo próprio, para novos entrarem sem mudar os que já existem.
type DashboardCharts struct {
	Today            string           `json:"today"`
	ReceivablesByDue ReceivablesByDue `json:"receivablesByDue"`
}

// ReceivablesByDue divide o saldo das parcelas em aberto pelo vencimento.
type ReceivablesByDue struct {
	OverdueCents   domain.MoneyCents `json:"overdueCents"`
	Next7DaysCents domain.MoneyCents `json:"next7DaysCents"`   // de hoje a hoje+7
	Days8To30Cents domain.MoneyCents `json:"days8To30Cents"`   // de hoje+8 a hoje+30
	After30Cents   domain.MoneyCents `json:"after30DaysCents"` // de hoje+31 em diante
	TotalCents     domain.MoneyCents `json:"totalCents"`
}

// receivablesByDue soma o saldo de cada parcela na sua faixa. today é o dia no fuso da operação.
func receivablesByDue(views []ReceivableView, today time.Time) ReceivablesByDue {
	now := today.Format(time.DateOnly)
	day7 := today.AddDate(0, 0, 7).Format(time.DateOnly)
	day30 := today.AddDate(0, 0, 30).Format(time.DateOnly)
	var out ReceivablesByDue
	for _, v := range views {
		if v.BalanceCents <= 0 {
			continue
		}
		switch {
		case v.DueDate < now:
			out.OverdueCents += v.BalanceCents
		case v.DueDate <= day7:
			out.Next7DaysCents += v.BalanceCents
		case v.DueDate <= day30:
			out.Days8To30Cents += v.BalanceCents
		default:
			out.After30Cents += v.BalanceCents
		}
		out.TotalCents += v.BalanceCents
	}
	return out
}

func (s *Service) DashboardCharts(ctx context.Context) (DashboardCharts, error) {
	today := startOfDay(s.now())
	c := DashboardCharts{Today: today.Format(time.DateOnly)}
	// Mesma fonte do cartão "A receber": o saldo vem dos movimentos de caixa (ADR 0005).
	pending, _, err := s.ListReceivables(ctx, ReceivableFilter{Status: receivablePending}, domain.Page{})
	if err != nil {
		return c, err
	}
	c.ReceivablesByDue = receivablesByDue(pending.Items, today)
	return c, nil
}
