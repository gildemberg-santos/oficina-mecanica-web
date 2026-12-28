package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
)

// receivablePending filtra o que falta receber: parcelas abertas e vencidas.
const receivablePending = "pendente"

type PaymentInput struct {
	AmountCents   domain.MoneyCents `json:"amountCents"`
	PaymentMethod string            `json:"paymentMethod"`
}

type InstallmentInput struct {
	DueDate     string            `json:"dueDate"`
	AmountCents domain.MoneyCents `json:"amountCents"`
}

// ReceivableView é a parcela com os valores calculados a partir do caixa.
type ReceivableView struct {
	domain.Receivable
	ClientName    string            `json:"clientName"`
	ReceivedCents domain.MoneyCents `json:"receivedCents"`
	BalanceCents  domain.MoneyCents `json:"balanceCents"`
	Status        string            `json:"status"`
}

type ReceivableFilter struct {
	Status     string
	ClientName string
}

func formatMoney(v domain.MoneyCents) string {
	reais := strconv.FormatInt(v/100, 10)
	for i := len(reais) - 3; i > 0; i -= 3 {
		reais = reais[:i] + "." + reais[i:]
	}
	return fmt.Sprintf("R$ %s,%02d", reais, v%100)
}

func (in PaymentInput) validate() error {
	if in.AmountCents <= 0 || !domain.ValidMoney(in.AmountCents) {
		return domain.Invalid("Valor inválido")
	}
	if !slices.Contains(domain.PaymentMethods, in.PaymentMethod) {
		return domain.Invalid("Forma de pagamento inválida")
	}
	return nil
}

func (s *Service) validDueDate(date string) error {
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return domain.Invalid("Vencimento inválido")
	}
	if date < s.today() {
		return domain.Invalid("O vencimento não pode ser anterior a hoje")
	}
	return nil
}

// validateSettlement confere o formato; a soma é conferida com o saldo dentro da transação.
func (s *Service) validateSettlement(in *StatusInput) error {
	if in.PaymentMethod == "" {
		in.PaymentMethod = domain.PaymentCash
	}
	if !slices.Contains(domain.PaymentMethods, in.PaymentMethod) {
		return domain.Invalid("Forma de pagamento inválida")
	}
	if in.Status != domain.StatusDelivered && len(in.Payments)+len(in.Installments) > 0 {
		return domain.Invalid("Pagamentos e parcelas só são aceitos na entrega")
	}
	if len(in.Payments) > 10 || len(in.Installments) > 48 {
		return domain.Invalid("Use até 10 pagamentos e 48 parcelas")
	}
	for _, p := range in.Payments {
		if err := p.validate(); err != nil {
			return err
		}
	}
	for _, i := range in.Installments {
		if i.AmountCents <= 0 || !domain.ValidMoney(i.AmountCents) {
			return domain.Invalid("Valor da parcela inválido")
		}
		if err := s.validDueDate(i.DueDate); err != nil {
			return err
		}
	}
	return nil
}

// settlement resume o acerto de uma OS.
type settlement struct {
	direct       domain.MoneyCents // pago fora das parcelas, menos devoluções
	installments domain.MoneyCents // recebido das parcelas
	scheduled    domain.MoneyCents // total das parcelas
}

func (t settlement) total() domain.MoneyCents { return t.direct + t.installments }

// uncovered é o valor da OS que não foi pago nem parcelado.
func (t settlement) uncovered(o domain.WorkOrder) domain.MoneyCents {
	return o.TotalCents - t.direct - t.scheduled
}

func (s *Service) settlements(ctx context.Context, orderIDs []string) (map[string]settlement, error) {
	filter := repository.Filter{"workOrderId": repository.Filter{"$in": orderIDs}}
	movements, err := s.store.Movements.Find(ctx, filter, "")
	if err != nil {
		return nil, err
	}
	receivables, err := s.store.Receivables.Find(ctx, filter, "")
	if err != nil {
		return nil, err
	}
	out := map[string]settlement{}
	for _, m := range movements {
		t := out[m.WorkOrderID]
		switch {
		case m.ReceivableID != "":
			t.installments += m.AmountCents
		case m.Type == domain.MovementOut:
			t.direct -= m.AmountCents
		default:
			t.direct += m.AmountCents
		}
		out[m.WorkOrderID] = t
	}
	for _, r := range receivables {
		t := out[r.WorkOrderID]
		t.scheduled += r.AmountCents
		out[r.WorkOrderID] = t
	}
	return out, nil
}

// lockCurrent trava o caixa aberto, o que também serializa os recebimentos da empresa.
func (s *Service) lockCurrent(tx context.Context) (domain.CashRegister, error) {
	register, err := s.store.LockRegister(tx, nil)
	if errors.Is(err, domain.ErrNotFound) {
		return register, domain.ErrCashRegisterClosed
	}
	return register, err
}

type payment struct {
	kind         string // vazio para entrada
	category     string
	amount       domain.MoneyCents
	method       string
	suffix       string
	receivableID string
}

// insertPayment lança no caixa um pagamento da OS e, se houver, a taxa do cartão.
func (s *Service) insertPayment(tx context.Context, registerID string, o domain.WorkOrder, p payment) error {
	client, err := s.store.Clients.Get(tx, o.ClientID)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return err
	}
	order := fmt.Sprintf("OS #%d", o.Number)
	description := order
	if client.Name != "" {
		description += " - " + client.Name
	}
	if p.kind == "" {
		p.kind = domain.MovementIn
	}
	m := domain.CashMovement{ID: s.newID(), CashRegisterID: registerID, Type: p.kind, Category: p.category,
		Description: description + p.suffix, AmountCents: p.amount, PaymentMethod: p.method,
		WorkOrderID: o.ID, ReceivableID: p.receivableID, CreatedAt: s.now()}
	if err := s.store.Movements.Insert(tx, m); err != nil || m.Type != domain.MovementIn {
		return err
	}
	company, err := s.store.Companies.Get(tx, domain.ActorFrom(tx).CompanyID)
	if err != nil {
		return err
	}
	fee := company.CardFees.Fee(p.method, p.amount)
	if fee == 0 {
		return nil
	}
	return s.store.Movements.Insert(tx, domain.CashMovement{ID: s.newID(), CashRegisterID: registerID, Type: domain.MovementOut,
		Category: domain.CategoryCardFee, Description: "Taxa de cartão " + order, AmountCents: fee, PaymentMethod: p.method,
		FeeOf: m.ID, CreatedAt: m.CreatedAt})
}

// settle acerta o saldo na entrega. Só exige caixa aberto quando há algo a receber agora.
func (s *Service) settle(tx context.Context, o domain.WorkOrder, in StatusInput) error {
	settlements, err := s.settlements(tx, []string{o.ID})
	if err != nil {
		return err
	}
	balance := settlements[o.ID].uncovered(o)
	payments := in.Payments
	if len(payments)+len(in.Installments) == 0 && balance > 0 {
		payments = []PaymentInput{{AmountCents: balance, PaymentMethod: in.PaymentMethod}}
	}
	var sum domain.MoneyCents
	for _, p := range payments {
		sum += p.AmountCents
	}
	for _, i := range in.Installments {
		sum += i.AmountCents
	}
	if sum != balance {
		return domain.Invalid("Pagamentos e parcelas devem somar %s, o saldo da OS", formatMoney(balance))
	}
	if len(payments) > 0 {
		register, err := s.lockCurrent(tx)
		if err != nil {
			return err
		}
		for _, p := range payments {
			if err := s.insertPayment(tx, register.ID, o, payment{category: domain.CategoryServiceSale, amount: p.AmountCents, method: p.PaymentMethod}); err != nil {
				return err
			}
		}
	}
	now := s.now()
	for n, i := range in.Installments {
		if err := s.store.Receivables.Insert(tx, domain.Receivable{ID: s.newID(), WorkOrderID: o.ID, OrderNumber: o.Number,
			ClientID: o.ClientID, Installment: n + 1, Count: len(in.Installments), DueDate: i.DueDate, AmountCents: i.AmountCents,
			CreatedAt: now, UpdatedAt: now}); err != nil {
			return err
		}
	}
	return nil
}

// PayOrder registra um sinal, antes da entrega.
func (s *Service) PayOrder(ctx context.Context, id string, in PaymentInput) (WorkOrderView, error) {
	return s.moveDeposit(ctx, id, in, "deposit", func(o domain.WorkOrder, paid settlement) (payment, error) {
		if o.PendingBudget() {
			return payment{}, domain.Conflict("Aprove o orçamento antes de receber o sinal")
		}
		if domain.IsFinal(o.Status) {
			return payment{}, domain.Conflict("OS finalizada não recebe sinal")
		}
		if in.AmountCents > paid.uncovered(o) {
			return payment{}, domain.Conflict("O saldo da OS é %s", formatMoney(paid.uncovered(o)))
		}
		return payment{category: domain.CategoryOrderPayment, suffix: " (sinal)"}, nil
	})
}

// RefundOrder devolve, no todo ou em parte, o que foi pago por uma OS não entregue.
func (s *Service) RefundOrder(ctx context.Context, id string, in PaymentInput) (WorkOrderView, error) {
	return s.moveDeposit(ctx, id, in, "refund", func(o domain.WorkOrder, paid settlement) (payment, error) {
		if o.Status == domain.StatusDelivered {
			return payment{}, domain.Conflict("OS entregue não aceita devolução do sinal")
		}
		if in.AmountCents > paid.direct {
			return payment{}, domain.Conflict("O valor pago é %s", formatMoney(paid.direct))
		}
		return payment{kind: domain.MovementOut, category: domain.CategoryRefund, suffix: " (devolução)"}, nil
	})
}

func (s *Service) moveDeposit(ctx context.Context, id string, in PaymentInput, action string,
	check func(domain.WorkOrder, settlement) (payment, error),
) (WorkOrderView, error) {
	if err := in.validate(); err != nil {
		return WorkOrderView{}, err
	}
	err := s.store.WithTx(ctx, func(tx context.Context) error {
		o, err := s.activeOrder(tx, id)
		if err != nil {
			return err
		}
		settlements, err := s.settlements(tx, []string{id})
		if err != nil {
			return err
		}
		p, err := check(o, settlements[id])
		if err != nil {
			return err
		}
		register, err := s.lockCurrent(tx)
		if err != nil {
			return err
		}
		p.amount, p.method = in.AmountCents, in.PaymentMethod
		if err := s.insertPayment(tx, register.ID, o, p); err != nil {
			return err
		}
		// Gravar na OS faz esta operação conflitar com edição, entrega e cancelamento simultâneos.
		if err := s.store.Orders.Update(tx, repository.Filter{"_id": id}, repository.Filter{"updatedAt": s.now()}); err != nil {
			return err
		}
		return s.store.Audit.Insert(tx, s.auditEntry(tx, "work_order", id, action, nil,
			map[string]any{"amountCents": in.AmountCents, "paymentMethod": in.PaymentMethod}))
	})
	if err != nil {
		return WorkOrderView{}, err
	}
	return s.GetWorkOrder(ctx, id)
}

// checkRefundRemoval impede que excluir uma devolução deixe a OS com mais pagamento que valor.
func (s *Service) checkRefundRemoval(tx context.Context, refund domain.CashMovement) error {
	o, err := s.store.Orders.Get(tx, refund.WorkOrderID)
	if err != nil {
		return err
	}
	settlements, err := s.settlements(tx, []string{o.ID})
	if err != nil {
		return err
	}
	if refund.AmountCents > settlements[o.ID].uncovered(o) {
		return domain.Conflict("Sem esta devolução, os pagamentos passariam do valor da OS")
	}
	return nil
}

// ---- Parcelas ----

func (s *Service) receivableViews(ctx context.Context, receivables []domain.Receivable) ([]ReceivableView, error) {
	ids, clientIDs := []string{}, []string{}
	for _, r := range receivables {
		ids = append(ids, r.ID)
		clientIDs = append(clientIDs, r.ClientID)
	}
	movements, err := s.store.Movements.Find(ctx, repository.Filter{"receivableId": repository.Filter{"$in": ids}}, "")
	if err != nil {
		return nil, err
	}
	clients, err := s.store.Clients.Find(ctx, repository.Filter{"_id": repository.Filter{"$in": clientIDs}}, "")
	if err != nil {
		return nil, err
	}
	received, names := map[string]domain.MoneyCents{}, map[string]string{}
	for _, m := range movements {
		received[m.ReceivableID] += m.AmountCents
	}
	for _, c := range clients {
		names[c.ID] = c.Name
	}
	today := s.today()
	out := make([]ReceivableView, 0, len(receivables))
	for _, r := range receivables {
		v := ReceivableView{Receivable: r, ClientName: names[r.ClientID], ReceivedCents: received[r.ID],
			BalanceCents: r.AmountCents - received[r.ID], Status: domain.ReceivableOpen}
		switch {
		case v.BalanceCents <= 0:
			v.Status = domain.ReceivablePaid
		case r.DueDate < today:
			v.Status = domain.ReceivableOverdue
		}
		out = append(out, v)
	}
	return out, nil
}

// ListReceivables devolve a página e o saldo a receber de todo o filtro. Situação e
// saldo vêm do caixa, então o filtro é aplicado depois de calcular as parcelas.
func (s *Service) ListReceivables(ctx context.Context, f ReceivableFilter, page domain.Page) (domain.List[ReceivableView], domain.MoneyCents, error) {
	receivables, err := s.store.Receivables.Find(ctx, repository.Filter{}, "dueDate")
	if err != nil {
		return domain.List[ReceivableView]{}, 0, err
	}
	views, err := s.receivableViews(ctx, receivables)
	if err != nil {
		return domain.List[ReceivableView]{}, 0, err
	}
	name := strings.ToLower(strings.TrimSpace(f.ClientName))
	views = slices.DeleteFunc(views, func(v ReceivableView) bool {
		if !strings.Contains(strings.ToLower(v.ClientName), name) {
			return true
		}
		if f.Status == receivablePending {
			return v.Status == domain.ReceivablePaid
		}
		return f.Status != "" && v.Status != f.Status
	})
	var balance domain.MoneyCents
	for _, v := range views {
		balance += v.BalanceCents
	}
	return domain.Paginate(views, page), balance, nil
}

func (s *Service) receivable(ctx context.Context, id string) (ReceivableView, error) {
	r, err := s.store.Receivables.Get(ctx, id)
	if err != nil {
		return ReceivableView{}, err
	}
	views, err := s.receivableViews(ctx, []domain.Receivable{r})
	if err != nil {
		return ReceivableView{}, err
	}
	return views[0], nil
}

// Receive recebe uma parcela, no todo ou em parte.
func (s *Service) Receive(ctx context.Context, id string, in PaymentInput) (ReceivableView, error) {
	if err := in.validate(); err != nil {
		return ReceivableView{}, err
	}
	err := s.store.WithTx(ctx, func(tx context.Context) error {
		r, err := s.receivable(tx, id)
		if err != nil {
			return err
		}
		if in.AmountCents > r.BalanceCents {
			return domain.Conflict("O saldo da parcela é %s", formatMoney(r.BalanceCents))
		}
		register, err := s.lockCurrent(tx)
		if err != nil {
			return err
		}
		o, err := s.store.Orders.Get(tx, r.WorkOrderID)
		if err != nil {
			return err
		}
		if err := s.insertPayment(tx, register.ID, o, payment{category: domain.CategoryOrderPayment, amount: in.AmountCents,
			method: in.PaymentMethod, suffix: fmt.Sprintf(" (parcela %d/%d)", r.Installment, r.Count), receivableID: id}); err != nil {
			return err
		}
		return s.store.Audit.Insert(tx, s.auditEntry(tx, "receivable", id, "receive", nil,
			map[string]any{"amountCents": in.AmountCents, "paymentMethod": in.PaymentMethod}))
	})
	if err != nil {
		return ReceivableView{}, err
	}
	return s.receivable(ctx, id)
}

// Reschedule renegocia o vencimento de uma parcela em aberto.
func (s *Service) Reschedule(ctx context.Context, id, dueDate string) (ReceivableView, error) {
	if err := s.validDueDate(dueDate); err != nil {
		return ReceivableView{}, err
	}
	r, err := s.receivable(ctx, id)
	if err != nil {
		return r, err
	}
	if r.Status == domain.ReceivablePaid {
		return r, domain.Conflict("Parcela já paga")
	}
	if err := s.store.Receivables.Update(ctx, repository.Filter{"_id": id}, repository.Filter{"dueDate": dueDate, "updatedAt": s.now()}); err != nil {
		return r, err
	}
	s.audit(ctx, "receivable", id, "reschedule", map[string]any{"dueDate": r.DueDate}, map[string]any{"dueDate": dueDate})
	return s.receivable(ctx, id)
}
