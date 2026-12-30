package service

import (
	"context"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
)

// defaultBudgetDays é a validade quando nenhuma é informada (CDC, art. 40, § 1º).
const defaultBudgetDays = 10

// ApprovalInput traz os itens aceitos, pela posição na OS. UpdatedAt é a versão que o
// cliente avaliou: se o orçamento mudou depois dela, a aprovação é recusada.
type ApprovalInput struct {
	ApprovedItems []int     `json:"approvedItems"`
	UpdatedAt     time.Time `json:"updatedAt"`
	Note          string    `json:"note"`
}

func (s *Service) today() string { return s.now().In(Location).Format(time.DateOnly) }

func (s *Service) expired(o domain.WorkOrder) bool {
	// Orçamentos anteriores a este campo não têm validade e não vencem.
	return o.PendingBudget() && o.ValidUntil != "" && o.ValidUntil < s.today()
}

func (s *Service) budgetValidity(date string) (string, error) {
	if date == "" {
		return startOfDay(s.now()).AddDate(0, 0, defaultBudgetDays).Format(time.DateOnly), nil
	}
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return "", domain.Invalid("Validade inválida")
	}
	if date < s.today() {
		return "", domain.Invalid("A validade não pode ser anterior a hoje")
	}
	return date, nil
}

// ApproveBudget transforma o orçamento em OS de serviço com os itens aceitos. Os demais
// ficam em RefusedItems, fora do total, do caixa e do estoque.
func (s *Service) ApproveBudget(ctx context.Context, id string, in ApprovalInput) (WorkOrderView, error) {
	if len(in.ApprovedItems) == 0 {
		return WorkOrderView{}, domain.Invalid("Selecione ao menos um item aprovado")
	}
	return s.decide(ctx, id, in.Note, s.approveItems(in))
}

type applyDecision func(domain.WorkOrder, *domain.BudgetDecision) (repository.Filter, error)

func (s *Service) approveItems(in ApprovalInput) applyDecision {
	return func(o domain.WorkOrder, decision *domain.BudgetDecision) (repository.Filter, error) {
		if !o.UpdatedAt.Equal(in.UpdatedAt) {
			return nil, domain.Conflict("O orçamento foi alterado. Recarregue e confira antes de aprovar")
		}
		if s.expired(o) {
			return nil, domain.Conflict("Orçamento vencido. Atualize a validade antes de aprovar")
		}
		accepted := map[int]bool{}
		for _, i := range in.ApprovedItems {
			if i < 0 || i >= len(o.Items) {
				return nil, domain.Invalid("Item aprovado inválido")
			}
			accepted[i] = true
		}
		items, refused, total := []domain.WorkOrderItem{}, []domain.WorkOrderItem{}, domain.MoneyCents(0)
		for i, item := range o.Items {
			if accepted[i] {
				items = append(items, item)
				total += item.TotalCents
			} else {
				refused = append(refused, item)
			}
		}
		decision.Result = domain.BudgetApproved
		if len(refused) > 0 {
			decision.Result = domain.BudgetPartial
		}
		return repository.Filter{"type": domain.TypeService, "items": items, "refusedItems": refused, "totalCents": total}, nil
	}
}

// RefuseBudget encerra o orçamento como cancelado, sem efeito no caixa nem no estoque.
func (s *Service) RefuseBudget(ctx context.Context, id, note string) (WorkOrderView, error) {
	return s.decide(ctx, id, note, refuseAll)
}

func refuseAll(_ domain.WorkOrder, decision *domain.BudgetDecision) (repository.Filter, error) {
	decision.Result = domain.BudgetRefused
	return repository.Filter{"status": domain.StatusCancelled, "closedAt": decision.At}, nil
}

// decide grava, em uma transação, a resposta a um orçamento pendente. apply define o
// resultado e devolve os campos da OS que mudam.
func (s *Service) decide(ctx context.Context, id, note string, apply applyDecision) (WorkOrderView, error) {
	if err := clean(200, &note); err != nil {
		return WorkOrderView{}, err
	}
	err := s.store.WithTx(ctx, func(tx context.Context) error {
		o, err := s.activeOrder(tx, id)
		if err != nil {
			return err
		}
		if !o.PendingBudget() {
			return domain.Conflict("Esta OS não é um orçamento pendente")
		}
		decision := domain.BudgetDecision{At: s.now(), By: domain.ActorFrom(tx).ID, Note: note, QuotedTotalCents: o.TotalCents}
		set, err := apply(o, &decision)
		if err != nil {
			return err
		}
		set["decision"], set["updatedAt"] = decision, decision.At
		if err := s.store.Orders.Update(tx, repository.Filter{"_id": id}, set); err != nil {
			return err
		}
		after, err := s.activeOrder(tx, id)
		if err != nil {
			return err
		}
		snapshot := orderSnapshot(after)
		snapshot["decision"] = decision.Result
		if decision.Online {
			snapshot["online"] = true
		}
		return s.store.Audit.Insert(tx, s.auditEntry(tx, "work_order", id, "budget_decision", orderSnapshot(o), snapshot))
	})
	if err != nil {
		return WorkOrderView{}, err
	}
	return s.GetWorkOrder(ctx, id)
}
