package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type WorkOrderService struct {
	orders   *repository.WorkOrderRepository
	cash     *repository.CashRepository
	products *repository.ProductRepository
	stock    *repository.StockRepository
	audit    *repository.AuditRepository
}

func NewWorkOrderService(orders *repository.WorkOrderRepository, cash *repository.CashRepository, products *repository.ProductRepository, stock *repository.StockRepository, audit *repository.AuditRepository) *WorkOrderService {
	return &WorkOrderService{orders: orders, cash: cash, products: products, stock: stock, audit: audit}
}

func (s *WorkOrderService) Create(ctx context.Context, in repository.WorkOrder) (repository.WorkOrder, error) {
	if in.ClientID.IsZero() {
		return repository.WorkOrder{}, fmt.Errorf("%w: cliente é obrigatório", domain.ErrValidation)
	}
	if in.Status == "" {
		in.Status = string(domain.WorkOrderStatusOpen)
	}
	if in.Type == "" {
		in.Type = string(domain.WorkOrderTypeService)
	}
	in.TotalCents = calcTotal(in.Items)
	n, err := s.orders.NextNumber(ctx)
	if err != nil {
		return repository.WorkOrder{}, err
	}
	in.Number = n
	return s.orders.Create(ctx, in)
}

func (s *WorkOrderService) Update(ctx context.Context, id bson.ObjectID, in repository.WorkOrder) (repository.WorkOrder, error) {
	existing, err := s.orders.Get(ctx, id)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return repository.WorkOrder{}, domain.ErrNotFound
		}
		return repository.WorkOrder{}, err
	}
	if existing.Status == string(domain.WorkOrderStatusDelivered) || existing.Status == string(domain.WorkOrderStatusCancelled) {
		return repository.WorkOrder{}, fmt.Errorf("%w: OS finalizada não pode ser editada", domain.ErrConflict)
	}
	set := bson.M{
		"clientId": in.ClientID, "vehicleId": in.VehicleID, "type": in.Type, "mileage": in.Mileage, "notes": in.Notes,
		"items": in.Items, "totalCents": calcTotal(in.Items),
	}
	if err := s.orders.Update(ctx, id, set); err != nil {
		return repository.WorkOrder{}, err
	}
	return s.orders.Get(ctx, id)
}

func (s *WorkOrderService) ChangeStatus(ctx context.Context, id bson.ObjectID, newStatus string, actorID string) (repository.WorkOrder, error) {
	wo, err := s.orders.Get(ctx, id)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return repository.WorkOrder{}, domain.ErrNotFound
		}
		return repository.WorkOrder{}, err
	}
	if wo.Status == newStatus {
		return wo, nil
	}
	if wo.Status == string(domain.WorkOrderStatusDelivered) || wo.Status == string(domain.WorkOrderStatusCancelled) {
		return repository.WorkOrder{}, fmt.Errorf("%w: OS já finalizada", domain.ErrConflict)
	}

	switch newStatus {
	case string(domain.WorkOrderStatusDelivered):
		return s.deliver(ctx, wo, actorID)
	case string(domain.WorkOrderStatusCancelled):
		if err := s.orders.Update(ctx, id, bson.M{"status": newStatus, "closedAt": repository.Now()}); err != nil {
			return repository.WorkOrder{}, err
		}
		return s.orders.Get(ctx, id)
	case string(domain.WorkOrderStatusOpen), string(domain.WorkOrderStatusInProgress), string(domain.WorkOrderStatusWaiting), string(domain.WorkOrderStatusReady):
		if err := s.orders.Update(ctx, id, bson.M{"status": newStatus}); err != nil {
			return repository.WorkOrder{}, err
		}
		return s.orders.Get(ctx, id)
	default:
		return repository.WorkOrder{}, fmt.Errorf("%w: status inválido", domain.ErrValidation)
	}
}

func (s *WorkOrderService) deliver(ctx context.Context, wo repository.WorkOrder, actorID string) (repository.WorkOrder, error) {
	// Regra crítica (paridade Android): entrega exige efeitos consistentes.
	openCash, err := s.cash.GetOpen(ctx)
	if err != nil {
		return repository.WorkOrder{}, err
	}
	if len(wo.Items) > 0 && openCash == nil {
		return repository.WorkOrder{}, domain.ErrCashRegisterClosed
	}

	// 1) cria movimento financeiro (se houver itens e caixa aberto)
	if len(wo.Items) > 0 && openCash != nil {
		_, err := s.cash.AddMovement(ctx, repository.CashMovement{
			CashRegisterID: openCash.ID,
			Type:           "entrada",
			Category:       "Venda de Serviço",
			Description:    fmt.Sprintf("OS #%d", wo.Number),
			AmountCents:    wo.TotalCents,
			PaymentMethod:  "dinheiro",
			WorkOrderID:    &wo.ID,
		})
		if err != nil {
			return repository.WorkOrder{}, err
		}
	}

	// 2) baixa estoque para itens de produto
	for _, item := range wo.Items {
		if item.Type != "product" || item.RefID == "" || item.Quantity <= 0 {
			continue
		}
		pid, err := repository.ObjectIDFromHex(item.RefID)
		if err != nil {
			continue
		}
		if err := s.products.AdjustStock(ctx, pid, -item.Quantity); err != nil {
			return repository.WorkOrder{}, err
		}
		_ = s.stock.Add(ctx, repository.StockMovement{ProductID: pid, Type: "out", Quantity: item.Quantity, Reason: fmt.Sprintf("OS #%d", wo.Number), WorkOrderID: &wo.ID})
	}

	// 3) atualiza OS
	if err := s.orders.Update(ctx, wo.ID, bson.M{"status": string(domain.WorkOrderStatusDelivered), "closedAt": repository.Now()}); err != nil {
		return repository.WorkOrder{}, err
	}
	if s.audit != nil {
		s.audit.Add(ctx, repository.AuditLog{Entity: "work_order", EntityID: wo.ID.Hex(), Action: "deliver", ActorID: actorID, Metadata: map[string]any{"number": wo.Number, "totalCents": wo.TotalCents}})
	}
	return s.orders.Get(ctx, wo.ID)
}

func calcTotal(items []repository.WorkOrderItem) int64 {
	var total int64
	for i := range items {
		items[i].TotalCents = int64(float64(items[i].UnitPriceCents) * items[i].Quantity)
		total += items[i].TotalCents
	}
	return total
}
