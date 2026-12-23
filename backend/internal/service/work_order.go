package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
)

// ItemInput é um item enviado pelo cliente. Sem preço, vale o do cadastro.
type ItemInput struct {
	Type           string             `json:"type"`
	RefID          string             `json:"refId"`
	Quantity       float64            `json:"quantity"`
	UnitPriceCents *domain.MoneyCents `json:"unitPriceCents"`
}

type WorkOrderInput struct {
	ClientID  string `json:"clientId"`
	VehicleID string `json:"vehicleId"`
	Type      string `json:"type"`
	Mileage   int    `json:"mileage"`
	// ValidUntil vale só para orçamento; vazio usa a validade padrão.
	ValidUntil string      `json:"validUntil"`
	Notes      string      `json:"notes"`
	Items      []ItemInput `json:"items"`
}

// WorkOrderView é a OS com os dados de exibição do cliente e do veículo.
type WorkOrderView struct {
	domain.WorkOrder
	ClientName   string `json:"clientName"`
	VehiclePlate string `json:"vehiclePlate"`
	VehicleName  string `json:"vehicleName"`
	// Expired indica orçamento pendente com a validade vencida.
	Expired bool `json:"expired"`
}

type WorkOrderFilter struct {
	Status     string
	Type       string
	ClientName string
	Plate      string
	From, To   string // AAAA-MM-DD no fuso da operação
	Stale      bool   // pendentes abertas há 7 dias ou mais
}

func startOfDay(t time.Time) time.Time {
	l := t.In(Location)
	return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, Location)
}

// staleLimit é o início do dia seguinte a "hoje - 7 dias".
func (s *Service) staleLimit() time.Time { return startOfDay(s.now()).AddDate(0, 0, -6) }

func (s *Service) ListWorkOrders(ctx context.Context, f WorkOrderFilter) ([]WorkOrderView, error) {
	filter := repository.Filter{"deletedAt": nil}
	created := repository.Filter{}
	if f.Status != "" {
		filter["status"] = f.Status
	}
	if f.Type != "" {
		filter["type"] = f.Type
	}
	// "Entregues hoje" filtra pelo fechamento; os demais, pela abertura.
	dateField := "createdAt"
	if f.Status == domain.StatusDelivered {
		dateField = "closedAt"
	}
	for _, bound := range []struct {
		value, op string
		days      int
	}{{f.From, "$gte", 0}, {f.To, "$lt", 1}} {
		if bound.value == "" {
			continue
		}
		d, err := time.ParseInLocation(time.DateOnly, bound.value, Location)
		if err != nil {
			return nil, domain.Invalid("Data inválida")
		}
		created[bound.op] = d.AddDate(0, 0, bound.days)
	}
	if len(created) > 0 {
		filter[dateField] = created
	}
	if f.Stale {
		filter["$and"] = []repository.Filter{
			{"status": repository.Filter{"$in": domain.PendingStatuses}},
			{"createdAt": repository.Filter{"$lt": s.staleLimit()}},
		}
	}
	if f.ClientName != "" {
		clients, err := s.store.Clients.Find(ctx, repository.Filter{"name": repository.Contains(f.ClientName)}, "")
		if err != nil {
			return nil, err
		}
		ids := []string{}
		for _, c := range clients {
			ids = append(ids, c.ID)
		}
		filter["clientId"] = repository.Filter{"$in": ids}
	}
	if f.Plate != "" {
		vehicles, err := s.store.Vehicles.Find(ctx, repository.Filter{"plate": repository.Contains(normalizePlate(f.Plate))}, "")
		if err != nil {
			return nil, err
		}
		ids := []string{}
		for _, v := range vehicles {
			ids = append(ids, v.ID)
		}
		filter["vehicleId"] = repository.Filter{"$in": ids}
	}
	orders, err := s.store.Orders.Find(ctx, filter, "-number")
	if err != nil {
		return nil, err
	}
	return s.views(ctx, orders)
}

func (s *Service) views(ctx context.Context, orders []domain.WorkOrder) ([]WorkOrderView, error) {
	clientIDs, vehicleIDs := []string{}, []string{}
	for _, o := range orders {
		clientIDs = append(clientIDs, o.ClientID)
		vehicleIDs = append(vehicleIDs, o.VehicleID)
	}
	clients, err := s.store.Clients.Find(ctx, repository.Filter{"_id": repository.Filter{"$in": clientIDs}}, "")
	if err != nil {
		return nil, err
	}
	vehicles, err := s.store.Vehicles.Find(ctx, repository.Filter{"_id": repository.Filter{"$in": vehicleIDs}}, "")
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, c := range clients {
		names[c.ID] = c.Name
	}
	byID := map[string]domain.Vehicle{}
	for _, v := range vehicles {
		byID[v.ID] = v
	}
	out := make([]WorkOrderView, 0, len(orders))
	for _, o := range orders {
		v := byID[o.VehicleID]
		out = append(out, WorkOrderView{WorkOrder: o, ClientName: names[o.ClientID], VehiclePlate: v.Plate,
			VehicleName: strings.TrimSpace(v.Brand + " " + v.Model), Expired: s.expired(o)})
	}
	return out, nil
}

func (s *Service) activeOrder(ctx context.Context, id string) (domain.WorkOrder, error) {
	return s.store.Orders.FindOne(ctx, repository.Filter{"_id": id, "deletedAt": nil})
}

func (s *Service) GetWorkOrder(ctx context.Context, id string) (WorkOrderView, error) {
	o, err := s.activeOrder(ctx, id)
	if err != nil {
		return WorkOrderView{}, err
	}
	views, err := s.views(ctx, []domain.WorkOrder{o})
	if err != nil {
		return WorkOrderView{}, err
	}
	return views[0], nil
}

// build valida a entrada e monta a OS. previous mantém descrição e preço de itens já lançados.
func (s *Service) build(ctx context.Context, in WorkOrderInput, previous []domain.WorkOrderItem) (domain.WorkOrder, error) {
	var o domain.WorkOrder
	if err := clean(2000, &in.Notes); err != nil {
		return o, err
	}
	if in.Type == "" {
		in.Type = domain.TypeService
	}
	switch {
	case in.ClientID == "":
		return o, domain.Invalid("Cliente é obrigatório")
	case in.Type != domain.TypeService && in.Type != domain.TypeBudget:
		return o, domain.Invalid("Tipo de OS inválido")
	case in.Mileage < 0:
		return o, domain.Invalid("Quilometragem inválida")
	case len(in.Items) == 0:
		return o, domain.Invalid("Adicione ao menos um item")
	case len(in.Items) > 200:
		return o, domain.Invalid("Itens demais na OS")
	}
	if _, err := s.store.Clients.Get(ctx, in.ClientID); errors.Is(err, domain.ErrNotFound) {
		return o, domain.Invalid("Cliente não encontrado")
	} else if err != nil {
		return o, err
	}
	if in.VehicleID != "" {
		v, err := s.store.Vehicles.Get(ctx, in.VehicleID)
		if errors.Is(err, domain.ErrNotFound) || (err == nil && v.ClientID != in.ClientID) {
			return o, domain.Invalid("O veículo não pertence ao cliente")
		} else if err != nil {
			return o, err
		}
	}
	o = domain.WorkOrder{ClientID: in.ClientID, VehicleID: in.VehicleID, Type: in.Type, Mileage: in.Mileage, Notes: in.Notes,
		Items: make([]domain.WorkOrderItem, 0, len(in.Items))}
	for _, it := range in.Items {
		if it.Quantity <= 0 || !domain.ValidQuantity(it.Quantity) {
			return o, domain.Invalid("Quantidade inválida")
		}
		item := domain.WorkOrderItem{Type: it.Type, RefID: it.RefID, Quantity: it.Quantity}
		i := slices.IndexFunc(previous, func(p domain.WorkOrderItem) bool { return p.Type == it.Type && p.RefID == it.RefID })
		var err error
		switch {
		case it.Type != domain.ItemProduct && it.Type != domain.ItemService:
			return o, domain.Invalid("Tipo de item inválido")
		case i >= 0:
			item.Description, item.UnitPriceCents = previous[i].Description, previous[i].UnitPriceCents
			item.CostCents = previous[i].CostCents
		case it.Type == domain.ItemProduct:
			var p domain.Product
			p, err = s.store.Products.Get(ctx, it.RefID)
			item.Description, item.UnitPriceCents = p.Description, p.SalePriceCents
			item.CostCents = &p.CostCents
		default:
			var sv domain.Service
			sv, err = s.store.Services.Get(ctx, it.RefID)
			item.Description, item.UnitPriceCents = sv.Description, sv.PriceCents
		}
		if errors.Is(err, domain.ErrNotFound) {
			return o, domain.Invalid("Peça ou serviço não encontrado no cadastro")
		} else if err != nil {
			return o, err
		}
		if it.UnitPriceCents != nil {
			item.UnitPriceCents = *it.UnitPriceCents
		}
		if !domain.ValidMoney(item.UnitPriceCents) {
			return o, domain.Invalid("Valor unitário inválido")
		}
		item.TotalCents = domain.ItemTotal(item.UnitPriceCents, item.Quantity)
		o.TotalCents += item.TotalCents
		if !domain.ValidMoney(o.TotalCents) {
			return o, domain.Invalid("Total da OS acima do limite")
		}
		o.Items = append(o.Items, item)
	}
	return o, nil
}

func orderSnapshot(o domain.WorkOrder) map[string]any {
	return map[string]any{"number": o.Number, "status": o.Status, "totalCents": o.TotalCents, "items": len(o.Items)}
}

// CreateWorkOrder cria a OS sempre com status aberto.
func (s *Service) CreateWorkOrder(ctx context.Context, in WorkOrderInput) (WorkOrderView, error) {
	o, err := s.build(ctx, in, nil)
	if err != nil {
		return WorkOrderView{}, err
	}
	if o.Type == domain.TypeBudget {
		if o.ValidUntil, err = s.budgetValidity(in.ValidUntil); err != nil {
			return WorkOrderView{}, err
		}
	}
	now := s.now()
	o.ID, o.Status, o.CreatedBy = s.newID(), domain.StatusOpen, domain.ActorFrom(ctx).ID
	o.OpenedAt, o.CreatedAt, o.UpdatedAt = now, now, now
	if o.Number, err = s.store.NextNumber(ctx, "work_order_number"); err != nil {
		return WorkOrderView{}, err
	}
	if err := s.store.Orders.Insert(ctx, o); err != nil {
		return WorkOrderView{}, err
	}
	s.audit(ctx, "work_order", o.ID, "create", nil, orderSnapshot(o))
	return s.GetWorkOrder(ctx, o.ID)
}

func (s *Service) UpdateWorkOrder(ctx context.Context, id string, in WorkOrderInput) (WorkOrderView, error) {
	err := s.store.WithTx(ctx, func(tx context.Context) error {
		current, err := s.activeOrder(tx, id)
		if err != nil {
			return err
		}
		if domain.IsFinal(current.Status) {
			return domain.Conflict("OS finalizada não pode ser editada")
		}
		o, err := s.build(tx, in, current.Items)
		if err != nil {
			return err
		}
		o.Number, o.Status = current.Number, current.Status
		if current.Type != o.Type {
			if current.Type == domain.TypeBudget {
				return domain.Conflict("Orçamento só vira OS de serviço com a aprovação")
			}
			if current.Status != domain.StatusOpen || current.Decision != nil {
				return domain.Conflict("Esta OS não pode mais virar orçamento")
			}
		}
		set := repository.Filter{
			"clientId": o.ClientID, "vehicleId": o.VehicleID, "type": o.Type, "mileage": o.Mileage, "notes": o.Notes,
			"items": o.Items, "totalCents": o.TotalCents, "updatedAt": s.now(),
		}
		if o.PendingBudget() {
			if set["validUntil"], err = s.budgetValidity(in.ValidUntil); err != nil {
				return err
			}
		}
		if err := s.store.Orders.Update(tx, repository.Filter{"_id": id}, set); err != nil {
			return err
		}
		return s.store.Audit.Insert(tx, s.auditEntry(tx, "work_order", id, "update", orderSnapshot(current), orderSnapshot(o)))
	})
	if err != nil {
		return WorkOrderView{}, err
	}
	return s.GetWorkOrder(ctx, id)
}

// ChangeStatus aplica a transição. A entrega lança no caixa e baixa estoque de forma atômica.
func (s *Service) ChangeStatus(ctx context.Context, id, status, paymentMethod string) (WorkOrderView, error) {
	if !slices.Contains(domain.Statuses, status) {
		return WorkOrderView{}, domain.Invalid("Status inválido")
	}
	if paymentMethod == "" {
		paymentMethod = domain.PaymentCash
	}
	if !slices.Contains(domain.PaymentMethods, paymentMethod) {
		return WorkOrderView{}, domain.Invalid("Forma de pagamento inválida")
	}
	err := s.store.WithTx(ctx, func(tx context.Context) error {
		o, err := s.activeOrder(tx, id)
		if err != nil || o.Status == status {
			return err
		}
		if !domain.CanTransition(o.Status, status) {
			return domain.Conflict("Transição de status não permitida")
		}
		if o.PendingBudget() && status != domain.StatusCancelled {
			return domain.Conflict("Aprove o orçamento antes de iniciar o serviço")
		}
		now := s.now()
		set := repository.Filter{"status": status, "updatedAt": now}
		if domain.IsFinal(status) {
			set["closedAt"] = now
		}
		if status == domain.StatusDelivered {
			if err := s.applyDelivery(tx, o, paymentMethod, now); err != nil {
				return err
			}
			set["items"] = o.Items
		}
		// O filtro pelo status anterior impede que duas requisições apliquem os efeitos.
		if err := s.store.Orders.Update(tx, repository.Filter{"_id": id, "status": o.Status}, set); err != nil {
			return err
		}
		return s.store.Audit.Insert(tx, s.auditEntry(tx, "work_order", id, "status",
			map[string]any{"status": o.Status}, map[string]any{"status": status, "totalCents": o.TotalCents}))
	})
	if err != nil {
		return WorkOrderView{}, err
	}
	return s.GetWorkOrder(ctx, id)
}

// applyDelivery lança a OS no caixa, baixa o estoque e fixa em o.Items o custo vigente das peças.
func (s *Service) applyDelivery(tx context.Context, o domain.WorkOrder, paymentMethod string, now time.Time) error {
	if len(o.Items) == 0 {
		return nil
	}
	register, err := s.store.LockRegister(tx, nil)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrCashRegisterClosed
	} else if err != nil {
		return err
	}
	if err := s.insertOrderMovement(tx, register.ID, o, paymentMethod, now); err != nil {
		return err
	}
	for i, item := range o.Items {
		if item.Type != domain.ItemProduct {
			continue
		}
		p, err := s.store.Products.Get(tx, item.RefID)
		if errors.Is(err, domain.ErrNotFound) {
			continue // produto excluído do cadastro: não há estoque a baixar
		} else if err != nil {
			return err
		}
		o.Items[i].CostCents = &p.CostCents
		if err := s.store.AdjustStock(tx, item.RefID, -item.Quantity, now); err != nil {
			return err
		}
		if err := s.store.Stock.Insert(tx, domain.StockMovement{ID: s.newID(), ProductID: item.RefID, Type: domain.StockOut,
			Quantity: item.Quantity, Reason: fmt.Sprintf("OS #%d", o.Number), WorkOrderID: o.ID, CreatedAt: now}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) insertOrderMovement(tx context.Context, registerID string, o domain.WorkOrder, paymentMethod string, now time.Time) error {
	client, err := s.store.Clients.Get(tx, o.ClientID)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return err
	}
	description := fmt.Sprintf("OS #%d", o.Number)
	if client.Name != "" {
		description += " - " + client.Name
	}
	return s.store.Movements.Insert(tx, domain.CashMovement{ID: s.newID(), CashRegisterID: registerID, Type: domain.MovementIn,
		Category: domain.CategoryServiceSale, Description: description, AmountCents: o.TotalCents,
		PaymentMethod: paymentMethod, WorkOrderID: o.ID, CreatedAt: now})
}

// DeleteWorkOrder faz exclusão lógica, preservando a rastreabilidade financeira.
func (s *Service) DeleteWorkOrder(ctx context.Context, id string) error {
	o, err := s.activeOrder(ctx, id)
	if err != nil {
		return err
	}
	if err := s.store.Orders.Update(ctx, repository.Filter{"_id": id, "deletedAt": nil}, repository.Filter{"deletedAt": s.now()}); err != nil {
		return err
	}
	s.audit(ctx, "work_order", id, "delete", orderSnapshot(o), nil)
	return nil
}
