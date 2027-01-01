package service

import (
	"context"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
)

type Dashboard struct {
	Today                    string            `json:"today"`
	OpenWorkOrders           int64             `json:"openWorkOrders"`
	PendingBudgets           int64             `json:"pendingBudgets"`
	InProgressWorkOrders     int64             `json:"inProgressWorkOrders"`
	WaitingPartsWorkOrders   int64             `json:"waitingPartsWorkOrders"`
	ReadyWorkOrders          int64             `json:"readyWorkOrders"`
	DeliveredTodayWorkOrders int64             `json:"deliveredTodayWorkOrders"`
	CancelledWorkOrders      int64             `json:"cancelledWorkOrders"`
	StaleWorkOrders          int64             `json:"staleWorkOrders"`
	RevenueDayCents          domain.MoneyCents `json:"revenueDayCents"`
	RevenueWeekCents         domain.MoneyCents `json:"revenueWeekCents"`
	RevenueMonthCents        domain.MoneyCents `json:"revenueMonthCents"`
	ExpensesMonthCents       domain.MoneyCents `json:"expensesMonthCents"`
	ResultMonthCents         domain.MoneyCents `json:"resultMonthCents"`
	AverageTicketCents       domain.MoneyCents `json:"averageTicketCents"`
	ReceivableCents          domain.MoneyCents `json:"receivableCents"`
	OverdueCents             domain.MoneyCents `json:"overdueCents"`
	CashBalanceCents         domain.MoneyCents `json:"cashBalanceCents"`
	ClientsToday             int64             `json:"clientsToday"`
	TotalClients             int64             `json:"totalClients"`
	TotalVehicles            int64             `json:"totalVehicles"`
	TotalProducts            int64             `json:"totalProducts"`
	LowStockProducts         int64             `json:"lowStockProducts"`
}

// periods devolve o início do dia, da semana (segunda) e do mês no fuso da operação.
func periods(now time.Time) (day, week, month time.Time) {
	day = startOfDay(now)
	week = day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
	month = time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, Location)
	return
}

func (s *Service) Dashboard(ctx context.Context) (Dashboard, error) {
	day, week, month := periods(s.now())
	d := Dashboard{Today: day.Format(time.DateOnly)}

	// Só as OS que entram em algum número: as não finalizadas, as fechadas no mês e as
	// criadas hoje. O histórico não é carregado.
	orders, err := s.store.Orders.Find(ctx, repository.Filter{"deletedAt": nil, "$or": []repository.Filter{
		{"status": repository.Filter{"$in": []string{domain.StatusOpen, domain.StatusInProgress, domain.StatusWaiting, domain.StatusReady}}},
		{"closedAt": repository.Filter{"$gte": month}},
		{"createdAt": repository.Filter{"$gte": day}},
	}}, "")
	if err != nil {
		return d, err
	}
	todayClients := map[string]bool{}
	var ticketSum, ticketCount int64
	for _, o := range orders {
		delivered := o.Status == domain.StatusDelivered && o.ClosedAt != nil
		switch o.Status {
		case domain.StatusOpen:
			if o.PendingBudget() {
				d.PendingBudgets++
			} else {
				d.OpenWorkOrders++
			}
		case domain.StatusInProgress:
			d.InProgressWorkOrders++
		case domain.StatusWaiting:
			d.WaitingPartsWorkOrders++
		case domain.StatusReady:
			d.ReadyWorkOrders++
		case domain.StatusCancelled:
			if o.ClosedAt != nil && !o.ClosedAt.Before(month) {
				d.CancelledWorkOrders++
			}
		}
		if !domain.IsFinal(o.Status) && o.Status != domain.StatusReady && o.CreatedAt.Before(s.staleLimit()) {
			d.StaleWorkOrders++
		}
		if delivered && !o.ClosedAt.Before(day) {
			d.DeliveredTodayWorkOrders++
		}
		if !o.CreatedAt.Before(day) || (delivered && !o.ClosedAt.Before(day)) {
			todayClients[o.ClientID] = true
		}
		if delivered && !o.ClosedAt.Before(month) && len(o.Items) > 0 {
			ticketSum += o.TotalCents
			ticketCount++
		}
	}
	d.ClientsToday = int64(len(todayClients))
	if ticketCount > 0 {
		d.AverageTicketCents = (ticketSum + ticketCount/2) / ticketCount
	}

	since := month
	if week.Before(since) {
		since = week
	}
	movements, err := s.store.Movements.Find(ctx, repository.Filter{"createdAt": repository.Filter{"$gte": since}}, "")
	if err != nil {
		return d, err
	}
	for _, m := range movements {
		if !domain.AffectsResult(m.Category) {
			continue
		}
		at := m.CreatedAt
		// Devolução desfaz um recebimento: reduz o faturamento em vez de virar despesa.
		if m.Type == domain.MovementOut && m.Category == domain.CategoryRefund {
			m.Type, m.AmountCents = domain.MovementIn, -m.AmountCents
		}
		if m.Type == domain.MovementOut {
			if !at.Before(month) {
				d.ExpensesMonthCents += m.AmountCents
			}
			continue
		}
		if !at.Before(day) {
			d.RevenueDayCents += m.AmountCents
		}
		if !at.Before(week) {
			d.RevenueWeekCents += m.AmountCents
		}
		if !at.Before(month) {
			d.RevenueMonthCents += m.AmountCents
		}
	}

	d.ResultMonthCents = d.RevenueMonthCents - d.ExpensesMonthCents

	receivables, _, err := s.ListReceivables(ctx, ReceivableFilter{Status: receivablePending}, domain.Page{})
	if err != nil {
		return d, err
	}
	for _, r := range receivables.Items {
		d.ReceivableCents += r.BalanceCents
		if r.Status == domain.ReceivableOverdue {
			d.OverdueCents += r.BalanceCents
		}
	}

	current, err := s.CurrentCash(ctx)
	if err != nil {
		return d, err
	}
	if current != nil {
		d.CashBalanceCents = current.Summary.BalanceCents
	}
	if d.TotalClients, err = s.store.Clients.Count(ctx, repository.Filter{}); err != nil {
		return d, err
	}
	if d.TotalVehicles, err = s.store.Vehicles.Count(ctx, repository.Filter{}); err != nil {
		return d, err
	}
	products, err := s.store.Products.Find(ctx, repository.Filter{}, "")
	if err != nil {
		return d, err
	}
	d.TotalProducts = int64(len(products))
	for _, p := range products {
		if p.LowStock() {
			d.LowStockProducts++
		}
	}
	return d, nil
}
