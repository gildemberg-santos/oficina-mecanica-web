package service

import (
	"context"
	"errors"
	"slices"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
)

type CashSummary struct {
	EntriesCents domain.MoneyCents `json:"entriesCents"`
	ExitsCents   domain.MoneyCents `json:"exitsCents"`
	BalanceCents domain.MoneyCents `json:"balanceCents"`
	// DrawerCents é o dinheiro em espécie esperado na gaveta, incluindo o saldo inicial.
	DrawerCents domain.MoneyCents `json:"drawerCents"`
	// ByMethod traz só as formas de pagamento movimentadas, sem o saldo inicial.
	ByMethod []MethodSummary `json:"byMethod"`
}

type MethodSummary struct {
	PaymentMethod string            `json:"paymentMethod"`
	EntriesCents  domain.MoneyCents `json:"entriesCents"`
	ExitsCents    domain.MoneyCents `json:"exitsCents"`
	BalanceCents  domain.MoneyCents `json:"balanceCents"`
}

type CashDetail struct {
	Register  domain.CashRegister   `json:"register"`
	Movements []domain.CashMovement `json:"movements"`
	Summary   CashSummary           `json:"summary"`
}

func summarize(opening domain.MoneyCents, movements []domain.CashMovement) CashSummary {
	s := CashSummary{DrawerCents: opening, ByMethod: []MethodSummary{}}
	for _, method := range domain.PaymentMethods {
		sum, used := MethodSummary{PaymentMethod: method}, false
		for _, m := range movements {
			if m.PaymentMethod != method {
				continue
			}
			used = true
			if m.Type == domain.MovementIn {
				sum.EntriesCents += m.AmountCents
			} else {
				sum.ExitsCents += m.AmountCents
			}
		}
		if !used {
			continue
		}
		sum.BalanceCents = sum.EntriesCents - sum.ExitsCents
		if method == domain.PaymentCash {
			s.DrawerCents += sum.BalanceCents
		}
		s.EntriesCents += sum.EntriesCents
		s.ExitsCents += sum.ExitsCents
		s.ByMethod = append(s.ByMethod, sum)
	}
	s.BalanceCents = opening + s.EntriesCents - s.ExitsCents
	return s
}

func (s *Service) movements(ctx context.Context, registerID string) ([]domain.CashMovement, error) {
	return s.store.Movements.Find(ctx, repository.Filter{"cashRegisterId": registerID}, "createdAt")
}

func (s *Service) CashDetail(ctx context.Context, id string) (CashDetail, error) {
	register, err := s.store.Registers.Get(ctx, id)
	if err != nil {
		return CashDetail{}, err
	}
	movements, err := s.movements(ctx, id)
	if err != nil {
		return CashDetail{}, err
	}
	return CashDetail{register, movements, summarize(register.OpeningBalanceCents, movements)}, nil
}

// CurrentCash devolve o caixa aberto ou nil.
func (s *Service) CurrentCash(ctx context.Context) (*CashDetail, error) {
	register, err := s.store.Registers.FindOne(ctx, repository.Filter{"status": domain.RegisterOpen})
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	detail, err := s.CashDetail(ctx, register.ID)
	return &detail, err
}

func (s *Service) ClosedCash(ctx context.Context, page domain.Page) (domain.List[domain.CashRegister], error) {
	return s.store.Registers.FindPage(ctx, repository.Filter{"status": domain.RegisterClosed}, "-openedAt", page)
}

func (s *Service) OpenCash(ctx context.Context, opening domain.MoneyCents) (domain.CashRegister, error) {
	if !domain.ValidMoney(opening) {
		return domain.CashRegister{}, domain.Invalid("Saldo inicial inválido")
	}
	register := domain.CashRegister{ID: s.newID(), Status: domain.RegisterOpen, OpenedAt: s.now(),
		OpeningBalanceCents: opening, OpenedBy: domain.ActorFrom(ctx).ID}
	// O índice único parcial garante um só caixa aberto, mesmo com concorrência.
	if err := s.store.Registers.Insert(ctx, register); errors.Is(err, domain.ErrConflict) {
		return register, domain.ErrCashRegisterOpen
	} else if err != nil {
		return register, err
	}
	s.audit(ctx, "cash_register", register.ID, "open", nil, map[string]any{"openingBalanceCents": opening})
	return register, nil
}

// lockOpen trava o caixa informado, que precisa estar aberto.
func (s *Service) lockOpen(tx context.Context, id string) (domain.CashRegister, error) {
	register, err := s.store.LockRegister(tx, repository.Filter{"_id": id})
	if errors.Is(err, domain.ErrNotFound) {
		if _, getErr := s.store.Registers.Get(tx, id); getErr != nil {
			return register, getErr
		}
		return register, domain.Conflict("Caixa já está fechado")
	}
	return register, err
}

// CloseCash fecha o caixa e registra a diferença entre o dinheiro contado e o esperado.
// A diferença é só informada: não altera o saldo final nem gera movimento.
func (s *Service) CloseCash(ctx context.Context, id string, counted *domain.MoneyCents) (domain.CashRegister, error) {
	if counted == nil || !domain.ValidMoney(*counted) {
		return domain.CashRegister{}, domain.Invalid("Informe o dinheiro contado na gaveta")
	}
	err := s.store.WithTx(ctx, func(tx context.Context) error {
		register, err := s.lockOpen(tx, id)
		if err != nil {
			return err
		}
		movements, err := s.movements(tx, id)
		if err != nil {
			return err
		}
		summary := summarize(register.OpeningBalanceCents, movements)
		closing := map[string]any{"closingBalanceCents": summary.BalanceCents, "expectedCashCents": summary.DrawerCents,
			"countedCashCents": *counted, "differenceCents": *counted - summary.DrawerCents}
		if err := s.store.Registers.Update(tx, repository.Filter{"_id": id}, repository.Filter{
			"status": domain.RegisterClosed, "closedAt": s.now(), "closedBy": domain.ActorFrom(tx).ID,
			"closingBalanceCents": closing["closingBalanceCents"], "expectedCashCents": closing["expectedCashCents"],
			"countedCashCents": closing["countedCashCents"], "differenceCents": closing["differenceCents"],
		}); err != nil {
			return err
		}
		return s.store.Audit.Insert(tx, s.auditEntry(tx, "cash_register", id, "close", nil, closing))
	})
	if err != nil {
		return domain.CashRegister{}, err
	}
	return s.store.Registers.Get(ctx, id)
}

// DeleteCash remove o caixa e seus movimentos, deixando os valores na auditoria.
func (s *Service) DeleteCash(ctx context.Context, id string) error {
	return s.store.WithTx(ctx, func(tx context.Context) error {
		register, err := s.store.Registers.Get(tx, id)
		if err != nil {
			return err
		}
		movements, err := s.movements(tx, id)
		if err != nil {
			return err
		}
		snapshots := []map[string]any{}
		for _, m := range movements {
			snapshots = append(snapshots, movementSnapshot(m))
		}
		if err := s.store.Movements.DeleteMany(tx, repository.Filter{"cashRegisterId": id}); err != nil {
			return err
		}
		if err := s.store.Registers.Delete(tx, id); err != nil {
			return err
		}
		return s.store.Audit.Insert(tx, s.auditEntry(tx, "cash_register", id, "delete",
			map[string]any{"openingBalanceCents": register.OpeningBalanceCents, "closingBalanceCents": register.ClosingBalanceCents, "movements": snapshots}, nil))
	})
}

type MovementInput struct {
	Type          string            `json:"type"`
	Category      string            `json:"category"`
	Description   string            `json:"description"`
	AmountCents   domain.MoneyCents `json:"amountCents"`
	PaymentMethod string            `json:"paymentMethod"`
}

func (in *MovementInput) validate() error {
	if err := clean(200, &in.Description); err != nil {
		return err
	}
	switch {
	case in.Type != domain.MovementIn && in.Type != domain.MovementOut:
		return domain.Invalid("Tipo inválido")
	case !slices.Contains(domain.CashCategories, in.Category):
		return domain.Invalid("Categoria inválida")
	case !slices.Contains(domain.PaymentMethods, in.PaymentMethod):
		return domain.Invalid("Forma de pagamento inválida")
	case in.Description == "":
		return domain.Invalid("Descrição é obrigatória")
	case in.AmountCents <= 0 || !domain.ValidMoney(in.AmountCents):
		return domain.Invalid("Valor inválido")
	}
	return nil
}

// movementSnapshot omite a descrição, que pode conter o nome do cliente.
func movementSnapshot(m domain.CashMovement) map[string]any {
	return map[string]any{"type": m.Type, "category": m.Category, "amountCents": m.AmountCents,
		"paymentMethod": m.PaymentMethod, "workOrderId": m.WorkOrderID}
}

func (s *Service) AddMovement(ctx context.Context, registerID string, in MovementInput) (domain.CashMovement, error) {
	if err := in.validate(); err != nil {
		return domain.CashMovement{}, err
	}
	m := domain.CashMovement{ID: s.newID(), CashRegisterID: registerID, Type: in.Type, Category: in.Category,
		Description: in.Description, AmountCents: in.AmountCents, PaymentMethod: in.PaymentMethod, CreatedAt: s.now()}
	err := s.store.WithTx(ctx, func(tx context.Context) error {
		if _, err := s.lockOpen(tx, registerID); err != nil {
			return err
		}
		if err := s.store.Movements.Insert(tx, m); err != nil {
			return err
		}
		return s.store.Audit.Insert(tx, s.auditEntry(tx, "cash_movement", m.ID, "create", nil, movementSnapshot(m)))
	})
	return m, err
}

func (s *Service) UpdateMovement(ctx context.Context, id string, in MovementInput) (domain.CashMovement, error) {
	if err := in.validate(); err != nil {
		return domain.CashMovement{}, err
	}
	err := s.store.WithTx(ctx, func(tx context.Context) error {
		before, err := s.store.Movements.Get(tx, id)
		if err != nil {
			return err
		}
		if before.WorkOrderID != "" || before.FeeOf != "" {
			return domain.Conflict("Lançamento de OS não pode ser editado. Exclua e registre de novo")
		}
		if _, err := s.lockOpen(tx, before.CashRegisterID); err != nil {
			return err
		}
		set := repository.Filter{"type": in.Type, "category": in.Category, "description": in.Description,
			"amountCents": in.AmountCents, "paymentMethod": in.PaymentMethod}
		if err := s.store.Movements.Update(tx, repository.Filter{"_id": id}, set); err != nil {
			return err
		}
		after := before
		after.Type, after.Category, after.AmountCents, after.PaymentMethod = in.Type, in.Category, in.AmountCents, in.PaymentMethod
		return s.store.Audit.Insert(tx, s.auditEntry(tx, "cash_movement", id, "update", movementSnapshot(before), movementSnapshot(after)))
	})
	if err != nil {
		return domain.CashMovement{}, err
	}
	return s.store.Movements.Get(ctx, id)
}

// DeleteMovement desfaz o lançamento. Se era pagamento de OS, leva junto a taxa de cartão, e
// o valor volta a ficar em aberto na OS ou na parcela.
func (s *Service) DeleteMovement(ctx context.Context, id string) error {
	return s.store.WithTx(ctx, func(tx context.Context) error {
		before, err := s.store.Movements.Get(tx, id)
		if err != nil {
			return err
		}
		if _, err := s.lockOpen(tx, before.CashRegisterID); err != nil {
			return err
		}
		if before.FeeOf != "" {
			return domain.Conflict("A taxa sai junto com o recebimento. Exclua o recebimento")
		}
		if before.WorkOrderID != "" && before.Type == domain.MovementOut {
			if err := s.checkRefundRemoval(tx, before); err != nil {
				return err
			}
		}
		if err := s.store.Movements.DeleteMany(tx, repository.Filter{"feeOf": id}); err != nil {
			return err
		}
		if err := s.store.Movements.Delete(tx, id); err != nil {
			return err
		}
		return s.store.Audit.Insert(tx, s.auditEntry(tx, "cash_movement", id, "delete", movementSnapshot(before), nil))
	})
}

// PendingOrders lista OS entregues com valor que não foi pago nem parcelado.
func (s *Service) PendingOrders(ctx context.Context) ([]WorkOrderView, error) {
	orders, err := s.store.Orders.Find(ctx, repository.Filter{"status": domain.StatusDelivered, "deletedAt": nil,
		"totalCents": repository.Filter{"$gt": 0}}, "-number")
	if err != nil {
		return nil, err
	}
	views, err := s.views(ctx, orders)
	return slices.DeleteFunc(views, func(o WorkOrderView) bool { return o.UncoveredCents <= 0 }), err
}

// LaunchOrders lança no caixa as OS entregues pendentes, tudo ou nada.
func (s *Service) LaunchOrders(ctx context.Context, registerID string, orderIDs []string, paymentMethod string) error {
	if paymentMethod == "" {
		paymentMethod = domain.PaymentCash
	}
	if len(orderIDs) == 0 || len(orderIDs) > 100 || !slices.Contains(domain.PaymentMethods, paymentMethod) {
		return domain.Invalid("Selecione as OS e uma forma de pagamento válida")
	}
	return s.store.WithTx(ctx, func(tx context.Context) error {
		if _, err := s.lockOpen(tx, registerID); err != nil {
			return err
		}
		pending, err := s.PendingOrders(tx)
		if err != nil {
			return err
		}
		for _, id := range orderIDs {
			i := slices.IndexFunc(pending, func(o WorkOrderView) bool { return o.ID == id })
			if i < 0 {
				return domain.Conflict("Há OS que não está mais pendente de lançamento")
			}
			if err := s.insertPayment(tx, registerID, pending[i].WorkOrder, payment{category: domain.CategoryServiceSale,
				amount: pending[i].UncoveredCents, method: paymentMethod}); err != nil {
				return err
			}
			if err := s.store.Audit.Insert(tx, s.auditEntry(tx, "work_order", id, "launch_cash", nil,
				map[string]any{"cashRegisterId": registerID, "amountCents": pending[i].UncoveredCents})); err != nil {
				return err
			}
		}
		return nil
	})
}
