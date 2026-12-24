package service

import (
	"context"
	"errors"
	"strings"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
)

// ---- Clientes (sem PII na auditoria) ----

func (s *Service) ListClients(ctx context.Context, q string, withWorkOrders bool, page domain.Page) (domain.List[domain.Client], error) {
	filter := repository.Filter{}
	if q != "" {
		c := repository.Contains(q)
		filter["$or"] = []repository.Filter{{"name": c}, {"phone": c}, {"whatsapp": c}, {"document": c}}
	}
	if withWorkOrders {
		orders, err := s.store.Orders.Find(ctx, repository.Filter{"deletedAt": nil}, "")
		if err != nil {
			return domain.List[domain.Client]{}, err
		}
		ids := []string{}
		for _, o := range orders {
			ids = append(ids, o.ClientID)
		}
		filter["_id"] = repository.Filter{"$in": ids}
	}
	return s.store.Clients.FindPage(ctx, filter, "name", page)
}

func (s *Service) GetClient(ctx context.Context, id string) (domain.Client, error) {
	return s.store.Clients.Get(ctx, id)
}

func validateClient(c *domain.Client) error {
	if err := clean(200, &c.Name, &c.Document, &c.Phone, &c.WhatsApp, &c.Email, &c.Address); err != nil {
		return err
	}
	if c.Name == "" {
		return domain.Invalid("Nome é obrigatório")
	}
	return nil
}

// SaveClient cria (id vazio) ou atualiza um cliente.
func (s *Service) SaveClient(ctx context.Context, id string, c domain.Client) (domain.Client, error) {
	if err := validateClient(&c); err != nil {
		return c, err
	}
	c.UpdatedAt = s.now()
	if id == "" {
		c.ID, c.CreatedAt = s.newID(), c.UpdatedAt
		if err := s.store.Clients.Insert(ctx, c); err != nil {
			return c, err
		}
		s.audit(ctx, "client", c.ID, "create", nil, nil)
		return c, nil
	}
	if err := s.store.Clients.Update(ctx, repository.Filter{"_id": id}, repository.Filter{
		"name": c.Name, "document": c.Document, "phone": c.Phone, "whatsapp": c.WhatsApp,
		"email": c.Email, "address": c.Address, "updatedAt": c.UpdatedAt,
	}); err != nil {
		return c, err
	}
	s.audit(ctx, "client", id, "update", nil, nil)
	return s.store.Clients.Get(ctx, id)
}

// DeleteClient remove o cliente e seus veículos; clientes com OS são preservados.
func (s *Service) DeleteClient(ctx context.Context, id string) error {
	err := s.store.WithTx(ctx, func(tx context.Context) error {
		n, err := s.store.Orders.Count(tx, repository.Filter{"clientId": id, "deletedAt": nil})
		if err != nil {
			return err
		}
		if n > 0 {
			return domain.Conflict("Cliente possui ordens de serviço e não pode ser excluído")
		}
		if err := s.store.Clients.Delete(tx, id); err != nil {
			return err
		}
		return s.store.Vehicles.DeleteMany(tx, repository.Filter{"clientId": id})
	})
	if err == nil {
		s.audit(ctx, "client", id, "delete", nil, nil)
	}
	return err
}

// ---- Veículos ----

type VehicleFilter struct {
	ClientID string
	Q        string
	InShop   bool
}

func (s *Service) ListVehicles(ctx context.Context, f VehicleFilter, page domain.Page) (domain.List[domain.Vehicle], error) {
	filter := repository.Filter{}
	if f.ClientID != "" {
		filter["clientId"] = f.ClientID
	}
	if f.Q != "" {
		c := repository.Contains(f.Q)
		or := []repository.Filter{{"plate": c}, {"model": c}, {"brand": c}}
		if p := normalizePlate(f.Q); p != "" && p != f.Q {
			or = append(or, repository.Filter{"plate": repository.Contains(p)})
		}
		filter["$or"] = or
	}
	if f.InShop {
		orders, err := s.store.Orders.Find(ctx, repository.Filter{"deletedAt": nil, "status": repository.Filter{"$in": domain.PendingStatuses}}, "")
		if err != nil {
			return domain.List[domain.Vehicle]{}, err
		}
		ids := []string{}
		for _, o := range orders {
			ids = append(ids, o.VehicleID)
		}
		filter["_id"] = repository.Filter{"$in": ids}
	}
	return s.store.Vehicles.FindPage(ctx, filter, "plate", page)
}

func (s *Service) GetVehicle(ctx context.Context, id string) (domain.Vehicle, error) {
	return s.store.Vehicles.Get(ctx, id)
}

func normalizePlate(p string) string {
	return strings.NewReplacer("-", "", " ", "").Replace(strings.ToUpper(p))
}

func (s *Service) SaveVehicle(ctx context.Context, id string, v domain.Vehicle) (domain.Vehicle, error) {
	if err := clean(100, &v.Plate, &v.Model, &v.Brand, &v.Color); err != nil {
		return v, err
	}
	v.Plate = normalizePlate(v.Plate)
	switch {
	case v.Plate == "" && v.Model == "":
		return v, domain.Invalid("Preencha ao menos a placa ou o modelo")
	case len([]rune(v.Plate)) > 7:
		return v, domain.Invalid("Placa deve ter no máximo 7 caracteres")
	case v.Year < 0 || v.Year > 3000 || v.Mileage < 0:
		return v, domain.Invalid("Ano ou quilometragem inválidos")
	}
	if _, err := s.store.Clients.Get(ctx, v.ClientID); errors.Is(err, domain.ErrNotFound) {
		return v, domain.Invalid("Selecione um cliente válido")
	} else if err != nil {
		return v, err
	}
	v.UpdatedAt = s.now()
	if id == "" {
		v.ID, v.CreatedAt = s.newID(), v.UpdatedAt
		if err := s.store.Vehicles.Insert(ctx, v); err != nil {
			return v, err
		}
		s.audit(ctx, "vehicle", v.ID, "create", nil, nil)
		return v, nil
	}
	current, err := s.store.Vehicles.Get(ctx, id)
	if err != nil {
		return v, err
	}
	if current.ClientID != v.ClientID {
		n, err := s.store.Orders.Count(ctx, repository.Filter{"vehicleId": id, "deletedAt": nil})
		if err != nil {
			return v, err
		}
		if n > 0 {
			return v, domain.Conflict("Veículo com ordens de serviço não pode mudar de cliente")
		}
	}
	if err := s.store.Vehicles.Update(ctx, repository.Filter{"_id": id}, repository.Filter{
		"clientId": v.ClientID, "plate": v.Plate, "model": v.Model, "brand": v.Brand,
		"year": v.Year, "color": v.Color, "mileage": v.Mileage, "updatedAt": v.UpdatedAt,
	}); err != nil {
		return v, err
	}
	s.audit(ctx, "vehicle", id, "update", nil, nil)
	return s.store.Vehicles.Get(ctx, id)
}

func (s *Service) DeleteVehicle(ctx context.Context, id string) error {
	n, err := s.store.Orders.Count(ctx, repository.Filter{"vehicleId": id, "deletedAt": nil})
	if err != nil {
		return err
	}
	if n > 0 {
		return domain.Conflict("Veículo possui ordens de serviço e não pode ser excluído")
	}
	if err := s.store.Vehicles.Delete(ctx, id); err != nil {
		return err
	}
	s.audit(ctx, "vehicle", id, "delete", nil, nil)
	return nil
}

// ---- Produtos e estoque ----

type ProductFilter struct {
	Q        string
	GroupID  string
	LowStock bool
}

func (s *Service) ListProducts(ctx context.Context, f ProductFilter, page domain.Page) (domain.List[domain.Product], error) {
	filter := productSearch(f.Q)
	if f.GroupID != "" {
		// Filtrar pelo grupo principal inclui os subgrupos.
		children, err := s.store.Groups.Find(ctx, repository.Filter{"parentId": f.GroupID}, "")
		if err != nil {
			return domain.List[domain.Product]{}, err
		}
		ids := []string{f.GroupID}
		for _, g := range children {
			ids = append(ids, g.ID)
		}
		filter["groupId"] = repository.Filter{"$in": ids}
	}
	if f.LowStock {
		// A mesma regra de Product.LowStock, no banco para a contagem das páginas ser exata.
		filter["minStockQty"] = repository.Filter{"$gt": 0}
		filter["$expr"] = repository.Filter{"$lte": []string{"$stockQty", "$minStockQty"}}
	}
	return s.store.Products.FindPage(ctx, filter, "description", page)
}

func (s *Service) GetProduct(ctx context.Context, id string) (domain.Product, error) {
	return s.store.Products.Get(ctx, id)
}

func productSnapshot(p domain.Product) map[string]any {
	return map[string]any{"sku": p.SKU, "groupId": p.GroupID, "description": p.Description, "stockQty": p.StockQty, "minStockQty": p.MinStockQty,
		"costCents": p.CostCents, "salePriceCents": p.SalePriceCents}
}

// SaveProduct cria (id vazio) ou atualiza uma peça. O SKU vem do grupo. O estoque só é definido na criação;
// depois muda por movimentação, para que a edição não desfaça uma baixa concorrente.
func (s *Service) SaveProduct(ctx context.Context, id string, p domain.Product) (domain.Product, error) {
	if err := clean(200, &p.Code, &p.Description); err != nil {
		return p, err
	}
	switch {
	case p.Description == "":
		return p, domain.Invalid("Descrição é obrigatória")
	case p.SalePriceCents <= 0 || !domain.ValidMoney(p.SalePriceCents):
		return p, domain.Invalid("Preço de venda inválido")
	case !domain.ValidMoney(p.CostCents):
		return p, domain.Invalid("Preço de custo inválido")
	case !domain.ValidQuantity(p.StockQty) || !domain.ValidQuantity(p.MinStockQty) || p.MinStockQty < 0:
		return p, domain.Invalid("Quantidade de estoque inválida")
	}
	if err := s.assignSKU(ctx, id, &p); err != nil {
		return p, err
	}
	p.UpdatedAt = s.now()
	if id == "" {
		p.ID, p.CreatedAt = s.newID(), p.UpdatedAt
		if err := s.store.Products.Insert(ctx, p); err != nil {
			return p, err
		}
		s.audit(ctx, "product", p.ID, "create", nil, productSnapshot(p))
		return p, nil
	}
	err := s.store.WithTx(ctx, func(tx context.Context) error {
		before, err := s.store.Products.Get(tx, id)
		if err != nil {
			return err
		}
		if err := s.store.Products.Update(tx, repository.Filter{"_id": id}, repository.Filter{
			"sku": p.SKU, "groupId": p.GroupID,
			"code": p.Code, "description": p.Description, "minStockQty": p.MinStockQty,
			"costCents": p.CostCents, "salePriceCents": p.SalePriceCents, "updatedAt": p.UpdatedAt,
		}); err != nil {
			return err
		}
		p.StockQty = before.StockQty
		return s.store.Audit.Insert(tx, s.auditEntry(tx, "product", id, "update", productSnapshot(before), productSnapshot(p)))
	})
	if err != nil {
		return p, err
	}
	return s.store.Products.Get(ctx, id)
}

func (s *Service) DeleteProduct(ctx context.Context, id string) error {
	before, err := s.store.Products.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := s.store.Products.Delete(ctx, id); err != nil {
		return err
	}
	s.audit(ctx, "product", id, "delete", productSnapshot(before), nil)
	return nil
}

func (s *Service) StockMovements(ctx context.Context, productID string) ([]domain.StockMovement, error) {
	return s.store.Stock.Find(ctx, repository.Filter{"productId": productID}, "-createdAt")
}

// MoveStock registra uma entrada ou saída manual.
func (s *Service) MoveStock(ctx context.Context, productID, kind string, qty float64, reason string) (domain.Product, error) {
	if err := clean(200, &reason); err != nil {
		return domain.Product{}, err
	}
	if (kind != domain.StockIn && kind != domain.StockOut) || qty <= 0 || !domain.ValidQuantity(qty) {
		return domain.Product{}, domain.Invalid("Movimentação de estoque inválida")
	}
	delta := qty
	if kind == domain.StockOut {
		delta = -qty
	}
	err := s.store.WithTx(ctx, func(tx context.Context) error {
		if err := s.store.AdjustStock(tx, productID, delta, s.now()); err != nil {
			return err
		}
		if err := s.store.Stock.Insert(tx, domain.StockMovement{ID: s.newID(), ProductID: productID, Type: kind,
			Quantity: qty, Reason: reason, CreatedAt: s.now()}); err != nil {
			return err
		}
		return s.store.Audit.Insert(tx, s.auditEntry(tx, "product", productID, "stock_"+kind, nil, map[string]any{"quantity": qty}))
	})
	if err != nil {
		return domain.Product{}, err
	}
	return s.store.Products.Get(ctx, productID)
}

// ---- Serviços ----

func (s *Service) ListServices(ctx context.Context, q string, page domain.Page) (domain.List[domain.Service], error) {
	return s.store.Services.FindPage(ctx, repository.ContainsWords(q, "description"), "description", page)
}

func (s *Service) GetService(ctx context.Context, id string) (domain.Service, error) {
	return s.store.Services.Get(ctx, id)
}

func serviceSnapshot(v domain.Service) map[string]any {
	return map[string]any{"description": v.Description, "priceCents": v.PriceCents}
}

func (s *Service) SaveService(ctx context.Context, id string, v domain.Service) (domain.Service, error) {
	if err := clean(200, &v.Description); err != nil {
		return v, err
	}
	if v.Description == "" {
		return v, domain.Invalid("Descrição é obrigatória")
	}
	if !domain.ValidMoney(v.PriceCents) {
		return v, domain.Invalid("Valor inválido")
	}
	v.UpdatedAt = s.now()
	if id == "" {
		v.ID, v.CreatedAt = s.newID(), v.UpdatedAt
		if err := s.store.Services.Insert(ctx, v); err != nil {
			return v, err
		}
		s.audit(ctx, "service", v.ID, "create", nil, serviceSnapshot(v))
		return v, nil
	}
	before, err := s.store.Services.Get(ctx, id)
	if err != nil {
		return v, err
	}
	if err := s.store.Services.Update(ctx, repository.Filter{"_id": id}, repository.Filter{
		"description": v.Description, "priceCents": v.PriceCents, "updatedAt": v.UpdatedAt,
	}); err != nil {
		return v, err
	}
	s.audit(ctx, "service", id, "update", serviceSnapshot(before), serviceSnapshot(v))
	return s.store.Services.Get(ctx, id)
}

func (s *Service) DeleteService(ctx context.Context, id string) error {
	before, err := s.store.Services.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := s.store.Services.Delete(ctx, id); err != nil {
		return err
	}
	s.audit(ctx, "service", id, "delete", serviceSnapshot(before), nil)
	return nil
}
