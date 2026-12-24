package service

import (
	"context"
	"errors"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
)

// groupError troca o erro de índice único por uma mensagem que diz o que se repetiu.
func groupError(err error, code string) error {
	if errors.Is(err, domain.ErrConflict) {
		return domain.Conflict("Já existe um grupo com o código %s", code)
	}
	return err
}

func (s *Service) ListProductGroups(ctx context.Context, q string, page domain.Page) (domain.List[domain.ProductGroup], error) {
	return s.store.Groups.FindPage(ctx, repository.ContainsWords(q, "name", "code"), "code", page)
}

func (s *Service) GetProductGroup(ctx context.Context, id string) (domain.ProductGroup, error) {
	return s.store.Groups.Get(ctx, id)
}

func groupSnapshot(g domain.ProductGroup) map[string]any {
	return map[string]any{"name": g.Name, "code": g.Code}
}

// groupInUse informa se há subgrupos ou peças que dependem do código do grupo.
func (s *Service) groupInUse(ctx context.Context, id string) (bool, error) {
	children, err := s.store.Groups.Count(ctx, repository.Filter{"parentId": id})
	if err != nil || children > 0 {
		return children > 0, err
	}
	products, err := s.store.Products.Count(ctx, repository.Filter{"groupId": id})
	return products > 0, err
}

// SaveProductGroup cria (id vazio) ou atualiza um grupo. O código só muda enquanto nada
// depende dele, para que o SKU sempre mostre o caminho até a peça.
func (s *Service) SaveProductGroup(ctx context.Context, id string, g domain.ProductGroup) (domain.ProductGroup, error) {
	if err := clean(100, &g.Name); err != nil {
		return g, err
	}
	var before domain.ProductGroup
	if id != "" {
		var err error
		if before, err = s.store.Groups.Get(ctx, id); err != nil {
			return g, err
		}
	}
	g.Prefix = domain.NormalizeSKU(g.Prefix)
	switch {
	case g.Name == "":
		return g, domain.Invalid("Nome é obrigatório")
	case !domain.ValidSKUPrefix(g.Prefix):
		return g, domain.Invalid("A sigla deve ter de 2 a 5 letras ou números, sem acento")
	}
	g.Code = g.Prefix
	if g.ParentID != "" {
		parent, err := s.store.Groups.Get(ctx, g.ParentID)
		if errors.Is(err, domain.ErrNotFound) {
			return g, domain.Invalid("Grupo principal não encontrado")
		} else if err != nil {
			return g, err
		}
		if parent.ParentID != "" || parent.ID == id {
			return g, domain.Invalid("Um subgrupo precisa ficar dentro de um grupo principal")
		}
		g.Code = parent.Code + "-" + g.Prefix
	}
	g.UpdatedAt = s.now()
	if id == "" {
		g.ID, g.CreatedAt = s.newID(), g.UpdatedAt
		if err := s.store.Groups.Insert(ctx, g); err != nil {
			return g, groupError(err, g.Code)
		}
		s.audit(ctx, "product_group", g.ID, "create", nil, groupSnapshot(g))
		return g, nil
	}
	if g.ParentID != before.ParentID || g.Code != before.Code {
		if used, err := s.groupInUse(ctx, id); err != nil {
			return g, err
		} else if used {
			return g, domain.Conflict("O grupo possui peças ou subgrupos: só o nome pode mudar")
		}
	}
	if err := s.store.Groups.Update(ctx, repository.Filter{"_id": id}, repository.Filter{
		"name": g.Name, "parentId": g.ParentID, "prefix": g.Prefix, "code": g.Code, "updatedAt": g.UpdatedAt,
	}); err != nil {
		return g, groupError(err, g.Code)
	}
	s.audit(ctx, "product_group", id, "update", groupSnapshot(before), groupSnapshot(g))
	return s.store.Groups.Get(ctx, id)
}

func (s *Service) DeleteProductGroup(ctx context.Context, id string) error {
	before, err := s.store.Groups.Get(ctx, id)
	if err != nil {
		return err
	}
	if used, err := s.groupInUse(ctx, id); err != nil {
		return err
	} else if used {
		return domain.Conflict("O grupo possui peças ou subgrupos e não pode ser excluído")
	}
	if err := s.store.Groups.Delete(ctx, id); err != nil {
		return err
	}
	s.audit(ctx, "product_group", id, "delete", groupSnapshot(before), nil)
	return nil
}

// assignSKU define o SKU pelo grupo da peça. Ele só muda quando a peça troca de grupo.
func (s *Service) assignSKU(ctx context.Context, id string, p *domain.Product) error {
	var before domain.Product
	if id != "" {
		var err error
		if before, err = s.store.Products.Get(ctx, id); err != nil {
			return err
		}
	}
	if p.GroupID == "" {
		return domain.Invalid("Escolha o grupo da peça")
	}
	g, err := s.store.Groups.Get(ctx, p.GroupID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Invalid("Grupo não encontrado")
	} else if err != nil {
		return err
	}
	if before.SKU != "" && before.GroupID == p.GroupID {
		p.SKU = before.SKU
		return nil
	}
	// A numeração segue o código, e não o id: um grupo recriado não repete SKUs que já
	// estão em etiquetas e em OS.
	n, err := s.store.NextNumber(ctx, "sku:"+g.Code)
	p.SKU = domain.FormatSKU(g.Code, n)
	return err
}

func productSearch(q string) repository.Filter {
	return repository.ContainsWords(q, "description", "sku", "code")
}

// CatalogItem é uma peça ou serviço que pode ser lançado na OS.
type CatalogItem struct {
	Type           string            `json:"type"`
	RefID          string            `json:"refId"`
	SKU            string            `json:"sku"`
	Code           string            `json:"code"`
	Description    string            `json:"description"`
	UnitPriceCents domain.MoneyCents `json:"unitPriceCents"`
	// StockQty só existe em peças.
	StockQty *float64 `json:"stockQty,omitempty"`
}

// searchLimit é o máximo de peças e o de serviços em uma busca de itens.
const searchLimit = 10

// SearchItems busca peças e serviços para a OS. Peças com o SKU ou o código exatamente
// igual ao texto vêm primeiro.
func (s *Service) SearchItems(ctx context.Context, q string) ([]CatalogItem, error) {
	if err := clean(100, &q); err != nil {
		return nil, err
	}
	first := domain.Page{Number: 1, Size: searchLimit}
	products := []domain.Product{}
	if q != "" {
		exact, err := s.store.Products.FindPage(ctx, repository.Filter{"$or": []repository.Filter{
			{"sku": domain.NormalizeSKU(q)}, {"code": repository.EqualFold(q)}}}, "description", first)
		if err != nil {
			return nil, err
		}
		products = exact.Items
	}
	found, err := s.store.Products.FindPage(ctx, productSearch(q), "description", first)
	if err != nil {
		return nil, err
	}
	services, err := s.ListServices(ctx, q, first)
	if err != nil {
		return nil, err
	}
	out, seen := []CatalogItem{}, map[string]bool{}
	for _, p := range append(products, found.Items...) {
		if seen[p.ID] {
			continue
		}
		seen[p.ID] = true
		out = append(out, CatalogItem{Type: domain.ItemProduct, RefID: p.ID, SKU: p.SKU, Code: p.Code,
			Description: p.Description, UnitPriceCents: p.SalePriceCents, StockQty: &p.StockQty})
	}
	for _, v := range services.Items {
		out = append(out, CatalogItem{Type: domain.ItemService, RefID: v.ID, Description: v.Description, UnitPriceCents: v.PriceCents})
	}
	return out, nil
}
