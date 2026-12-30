package service

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/platform/token"
	"github.com/oficina-mecanica/web/internal/repository"
)

// maxApprovalTokens limita os links simultâneos da mesma versão; o mais antigo deixa de valer.
const maxApprovalTokens = 5

// Situação do orçamento para quem abre o link.
const (
	LinkPending  = "pendente"
	LinkAnswered = "respondido"
	LinkExpired  = "vencido"
	LinkOutdated = "alterado"
	LinkClosed   = "encerrado"
)

// ErrBadLink não diz se o link nunca existiu, foi cancelado, é de uma empresa desativada ou de uma sem a aprovação por link.
var ErrBadLink error = &domain.Error{Kind: domain.ErrNotFound, Message: "Link inválido ou cancelado. Peça um novo à oficina"}

// ApprovalLinkResult traz o token do link, que só existe nesta resposta: o banco guarda o hash.
type ApprovalLinkResult struct {
	Token     string        `json:"token"`
	WorkOrder WorkOrderView `json:"workOrder"`
}

// PublicBudgetItem é o item sem código, referência nem custo, que são internos da oficina.
type PublicBudgetItem struct {
	Type           string            `json:"type"`
	Description    string            `json:"description"`
	Quantity       float64           `json:"quantity"`
	UnitPriceCents domain.MoneyCents `json:"unitPriceCents"`
	TotalCents     domain.MoneyCents `json:"totalCents"`
}

// PublicBudget é o que o cliente vê pelo link. Veículo, itens e valores só vêm em LinkPending.
type PublicBudget struct {
	State        string             `json:"state"`
	Number       int64              `json:"number"`
	CompanyName  string             `json:"companyName"`
	CompanyPhone string             `json:"companyPhone"`
	VehicleName  string             `json:"vehicleName,omitempty"`
	VehiclePlate string             `json:"vehiclePlate,omitempty"`
	ValidUntil   string             `json:"validUntil,omitempty"`
	Items        []PublicBudgetItem `json:"items,omitempty"`
	TotalCents   domain.MoneyCents  `json:"totalCents,omitempty"`
	// UpdatedAt é a versão avaliada, exigida na resposta.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Result e AnsweredAt só vêm em LinkAnswered.
	Result     string     `json:"result,omitempty"`
	AnsweredAt *time.Time `json:"answeredAt,omitempty"`
}

// CreateApprovalLink gera um link para o cliente responder à versão updatedAt do orçamento.
// Não muda a versão da OS.
func (s *Service) CreateApprovalLink(ctx context.Context, id string, updatedAt time.Time) (ApprovalLinkResult, error) {
	plain, hash, err := token.New()
	if err != nil {
		return ApprovalLinkResult{}, err
	}
	err = s.store.WithTx(ctx, func(tx context.Context) error {
		o, err := s.activeOrder(tx, id)
		if err != nil {
			return err
		}
		switch {
		case !o.PendingBudget():
			return domain.Conflict("Esta OS não é um orçamento pendente")
		case !o.UpdatedAt.Equal(updatedAt):
			return domain.Conflict("O orçamento foi alterado. Recarregue e confira antes de gerar o link")
		case o.ValidUntil == "":
			// Orçamentos antigos não vencem, e um link não pode valer para sempre.
			return domain.Conflict("Edite o orçamento e informe a validade antes de gerar o link")
		case s.expired(o):
			return domain.Conflict("Orçamento vencido. Atualize a validade antes de gerar o link")
		}
		link := domain.ApprovalLink{CreatedAt: s.now(), CreatedBy: domain.ActorFrom(tx).ID, OrderUpdatedAt: o.UpdatedAt}
		if old := o.ApprovalLink; old != nil && old.OrderUpdatedAt.Equal(o.UpdatedAt) {
			link.TokenHashes = old.TokenHashes[max(0, len(old.TokenHashes)-maxApprovalTokens+1):]
		}
		link.TokenHashes = append(slices.Clone(link.TokenHashes), hash)
		if err := s.store.Orders.Update(tx, repository.Filter{"_id": id}, repository.Filter{"approvalLink": link}); err != nil {
			return err
		}
		return s.store.Audit.Insert(tx, s.auditEntry(tx, "work_order", id, "approval_link_create", nil, nil))
	})
	if err != nil {
		return ApprovalLinkResult{}, err
	}
	o, err := s.GetWorkOrder(ctx, id)
	return ApprovalLinkResult{Token: plain, WorkOrder: o}, err
}

// RevokeApprovalLink cancela todos os links do orçamento, por exemplo se foi para o número errado.
func (s *Service) RevokeApprovalLink(ctx context.Context, id string) (WorkOrderView, error) {
	err := s.store.WithTx(ctx, func(tx context.Context) error {
		o, err := s.activeOrder(tx, id)
		if err != nil || o.ApprovalLink == nil {
			return err
		}
		if err := s.store.Orders.Update(tx, repository.Filter{"_id": id}, repository.Filter{"approvalLink": nil}); err != nil {
			return err
		}
		return s.store.Audit.Insert(tx, s.auditEntry(tx, "work_order", id, "approval_link_revoke", nil, nil))
	})
	if err != nil {
		return WorkOrderView{}, err
	}
	return s.GetWorkOrder(ctx, id)
}

// linkState diz o que o cliente pode fazer com o link. A resposta vem antes da versão, que muda com ela.
func (s *Service) linkState(o domain.WorkOrder) string {
	switch {
	case o.Decision != nil:
		return LinkAnswered
	case !o.PendingBudget():
		return LinkClosed
	case o.ApprovalLink == nil || !o.ApprovalLink.OrderUpdatedAt.Equal(o.UpdatedAt):
		return LinkOutdated
	case s.expired(o):
		return LinkExpired
	}
	return LinkPending
}

// openLink acha o orçamento do link e devolve um contexto restrito à empresa dele, sem usuário.
func (s *Service) openLink(ctx context.Context, raw string) (context.Context, domain.WorkOrder, domain.Company, error) {
	o, err := s.store.OrderByApprovalToken(ctx, token.Hash(raw))
	if errors.Is(err, domain.ErrNotFound) {
		err = ErrBadLink
	}
	if err != nil {
		return ctx, o, domain.Company{}, err
	}
	company, err := s.store.Companies.Get(ctx, o.CompanyID)
	if errors.Is(err, domain.ErrNotFound) || err == nil && (!company.Active || !s.featureOn(ctx, company, domain.FeatureApprovalLink)) {
		err = ErrBadLink
	}
	return domain.WithActor(ctx, domain.Actor{CompanyID: o.CompanyID}), o, company, err
}

// BudgetByLink devolve o orçamento para o cliente avaliar, só com o que ele precisa ver.
func (s *Service) BudgetByLink(ctx context.Context, raw string) (PublicBudget, error) {
	ctx, o, company, err := s.openLink(ctx, raw)
	if err != nil {
		return PublicBudget{}, err
	}
	b := PublicBudget{State: s.linkState(o), Number: o.Number, CompanyName: company.Name, CompanyPhone: company.Phone}
	if b.State == LinkAnswered {
		b.Result, b.AnsweredAt = o.Decision.Result, &o.Decision.At
	}
	if b.State != LinkPending {
		return b, nil
	}
	views, err := s.views(ctx, []domain.WorkOrder{o})
	if err != nil {
		return PublicBudget{}, err
	}
	b.VehicleName, b.VehiclePlate = views[0].VehicleName, views[0].VehiclePlate
	b.ValidUntil, b.TotalCents, b.UpdatedAt = o.ValidUntil, o.TotalCents, &o.UpdatedAt
	for _, item := range o.Items {
		b.Items = append(b.Items, PublicBudgetItem{Type: item.Type, Description: item.Description, Quantity: item.Quantity,
			UnitPriceCents: item.UnitPriceCents, TotalCents: item.TotalCents})
	}
	return b, nil
}

// ApproveByLink registra a aprovação feita pelo próprio cliente, total ou por item.
func (s *Service) ApproveByLink(ctx context.Context, raw string, in ApprovalInput) (PublicBudget, error) {
	if len(in.ApprovedItems) == 0 {
		return PublicBudget{}, domain.Invalid("Selecione ao menos um item")
	}
	return s.answerByLink(ctx, raw, in.UpdatedAt, in.Note, s.approveItems(in))
}

// RefuseByLink registra a recusa feita pelo próprio cliente.
func (s *Service) RefuseByLink(ctx context.Context, raw string, updatedAt time.Time, note string) (PublicBudget, error) {
	return s.answerByLink(ctx, raw, updatedAt, note, refuseAll)
}

func (s *Service) answerByLink(ctx context.Context, raw string, updatedAt time.Time, note string, apply applyDecision) (PublicBudget, error) {
	scoped, o, _, err := s.openLink(ctx, raw)
	if err != nil {
		return PublicBudget{}, err
	}
	switch s.linkState(o) {
	case LinkAnswered:
		return PublicBudget{}, domain.Conflict("Este orçamento já foi respondido")
	case LinkClosed:
		return PublicBudget{}, domain.Conflict("Este orçamento foi encerrado pela oficina")
	}
	hash := token.Hash(raw)
	_, err = s.decide(scoped, o.ID, note, func(o domain.WorkOrder, decision *domain.BudgetDecision) (repository.Filter, error) {
		// De novo, dentro da transação: o link pode ter sido cancelado ou o orçamento editado agora.
		if o.ApprovalLink == nil || !slices.Contains(o.ApprovalLink.TokenHashes, hash) {
			return nil, ErrBadLink
		}
		switch state := s.linkState(o); {
		case state == LinkExpired:
			return nil, domain.Conflict("Este orçamento venceu. Peça um novo à oficina")
		case state != LinkPending || !o.UpdatedAt.Equal(updatedAt):
			return nil, domain.Conflict("A oficina alterou este orçamento. Peça o novo link")
		}
		decision.Online = true
		return apply(o, decision)
	})
	if err != nil {
		return PublicBudget{}, err
	}
	return s.BudgetByLink(ctx, raw)
}
