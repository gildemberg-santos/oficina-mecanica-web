package service

import (
	"context"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
)

// DashboardCharts são os dados dos gráficos do painel, só para o dono. Cada gráfico
// é um campo próprio, para novos entrarem sem mudar os que já existem.
type DashboardCharts struct {
	Today            string           `json:"today"`
	ReceivablesByDue ReceivablesByDue `json:"receivablesByDue"`
	// Months são os últimos 6 meses, do mais antigo ao atual.
	Months         []MonthTotals  `json:"months"`
	PreviousPeriod PreviousPeriod `json:"previousPeriod"`
	DeliveredMix   DeliveredMix   `json:"deliveredMix"`
}

// MonthTotals é o resultado de um mês, pelo mesmo critério dos cartões.
type MonthTotals struct {
	Month         string            `json:"month"` // AAAA-MM
	RevenueCents  domain.MoneyCents `json:"revenueCents"`
	ExpensesCents domain.MoneyCents `json:"expensesCents"`
}

// PreviousPeriod é o faturamento do mês anterior, do dia 1 ao mesmo dia de hoje
// (ou ao último dia dele, se for mais curto).
type PreviousPeriod struct {
	From         string            `json:"from"`
	To           string            `json:"to"`
	RevenueCents domain.MoneyCents `json:"revenueCents"`
}

// DeliveredMix divide os itens das OS entregues no mês, pagos ou não.
type DeliveredMix struct {
	PartsCents    domain.MoneyCents `json:"partsCents"`
	ServicesCents domain.MoneyCents `json:"servicesCents"`
}

const chartMonths = 6

// dailyTotal é a soma dos movimentos de um dia, por tipo e categoria.
type dailyTotal struct {
	Key struct {
		Day      string `bson:"day"`
		Type     string `bson:"type"`
		Category string `bson:"category"`
	} `bson:"_id"`
	Total domain.MoneyCents `bson:"total"`
}

// previousPeriod devolve o primeiro e o último dia comparáveis do mês anterior.
func previousPeriod(today time.Time) (from, to time.Time) {
	month := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, Location)
	from = month.AddDate(0, -1, 0)
	last := month.AddDate(0, 0, -1)
	return from, from.AddDate(0, 0, min(today.Day(), last.Day())-1)
}

// monthlyTotals distribui as somas diárias pelos meses, com zero nos meses sem movimento.
func monthlyTotals(days []dailyTotal, today time.Time) ([]MonthTotals, PreviousPeriod) {
	first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, Location).AddDate(0, 1-chartMonths, 0)
	months := make([]MonthTotals, chartMonths)
	index := map[string]int{}
	for i := range months {
		months[i].Month = first.AddDate(0, i, 0).Format("2006-01")
		index[months[i].Month] = i
	}
	from, to := previousPeriod(today)
	previous := PreviousPeriod{From: from.Format(time.DateOnly), To: to.Format(time.DateOnly)}
	for _, d := range days {
		i, ok := index[d.Key.Day[:len("2006-01")]]
		if !ok || !domain.AffectsResult(d.Key.Category) {
			continue
		}
		revenue := d.Total
		if d.Key.Type == domain.MovementOut {
			// Devolução reduz o faturamento em vez de virar despesa.
			if d.Key.Category != domain.CategoryRefund {
				months[i].ExpensesCents += d.Total
				continue
			}
			revenue = -d.Total
		}
		months[i].RevenueCents += revenue
		if d.Key.Day >= previous.From && d.Key.Day <= previous.To {
			previous.RevenueCents += revenue
		}
	}
	return months, previous
}

func deliveredMix(orders []domain.WorkOrder) DeliveredMix {
	var mix DeliveredMix
	for _, o := range orders {
		for _, item := range o.Items {
			total := domain.ItemTotal(item.UnitPriceCents, item.Quantity)
			if item.Type == domain.ItemProduct {
				mix.PartsCents += total
			} else {
				mix.ServicesCents += total
			}
		}
	}
	return mix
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

	month := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, Location)
	var days []dailyTotal
	err = s.store.Movements.Aggregate(ctx,
		repository.Filter{"createdAt": repository.Filter{"$gte": month.AddDate(0, 1-chartMonths, 0)}},
		[]repository.Filter{{"$group": repository.Filter{
			"_id": repository.Filter{
				"day": repository.Filter{"$dateToString": repository.Filter{
					"format": "%Y-%m-%d", "date": "$createdAt", "timezone": Location.String(),
				}},
				"type": "$type", "category": "$category",
			},
			"total": repository.Filter{"$sum": "$amountCents"},
		}}}, &days)
	if err != nil {
		return c, err
	}
	c.Months, c.PreviousPeriod = monthlyTotals(days, today)

	delivered, err := s.store.Orders.Find(ctx, repository.Filter{
		"deletedAt": nil, "status": domain.StatusDelivered, "closedAt": repository.Filter{"$gte": month},
	}, "")
	if err != nil {
		return c, err
	}
	c.DeliveredMix = deliveredMix(delivered)
	return c, nil
}
