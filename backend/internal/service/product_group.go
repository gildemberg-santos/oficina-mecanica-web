package service

import (
	"context"
	"errors"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
)

// duplicated troca o erro de índice único por uma mensagem que diz o que se repetiu.
func duplicated(err error, format string, args ...any) error {
	if errors.Is(err, domain.ErrConflict) {
		return domain.Conflict(format, args...)
	}
	return err
}

func (s *Service) ListProductGroups(ctx context.Context, q string, page domain.Page) (domain.List[domain.ProductGroup], error) {
	return s.store.Groups.FindPage(ctx, repository.ContainsWords(q, "name", "prefix"), "name", page)
}

func (s *Service) GetProductGroup(ctx context.Context, id string) (domain.ProductGroup, error) {
	return s.store.Groups.Get(ctx, id)
}

func groupSnapshot(g domain.ProductGroup) map[string]any {
	return map[string]any{"name": g.Name, "prefix": g.Prefix}
}

// SaveProductGroup cria (id vazio) ou atualiza um grupo. Mudar o prefixo só afeta os
// próximos SKUs: os já gerados podem estar em etiquetas e em OS.
func (s *Service) SaveProductGroup(ctx context.Context, id string, g domain.ProductGroup) (domain.ProductGroup, error) {
	if err := clean(100, &g.Name); err != nil {
		return g, err
	}
	g.Prefix = domain.NormalizeSKU(g.Prefix)
	switch {
	case g.Name == "":
		return g, domain.Invalid("Nome é obrigatório")
	case !domain.ValidSKUPrefix(g.Prefix):
		return g, domain.Invalid("O prefixo deve ter de 2 a 5 letras ou números, sem acento")
	case g.Prefix == domain.DefaultSKUPrefix:
		return g, domain.Invalid("O prefixo %s é usado nas peças sem grupo", domain.DefaultSKUPrefix)
	}
	g.UpdatedAt = s.now()
	if id == "" {
		g.ID, g.CreatedAt = s.newID(), g.UpdatedAt
		if err := s.store.Groups.Insert(ctx, g); err != nil {
			return g, duplicated(err, "Já existe um grupo com o prefixo %s", g.Prefix)
		}
		s.audit(ctx, "product_group", g.ID, "create", nil, groupSnapshot(g))
		return g, nil
	}
	before, err := s.store.Groups.Get(ctx, id)
	if err != nil {
		return g, err
	}
	if err := s.store.Groups.Update(ctx, repository.Filter{"_id": id}, repository.Filter{
		"name": g.Name, "prefix": g.Prefix, "updatedAt": g.UpdatedAt,
	}); err != nil {
		return g, duplicated(err, "Já existe um grupo com o prefixo %s", g.Prefix)
	}
	s.audit(ctx, "product_group", id, "update", groupSnapshot(before), groupSnapshot(g))
	return s.store.Groups.Get(ctx, id)
}

func (s *Service) DeleteProductGroup(ctx context.Context, id string) error {
	before, err := s.store.Groups.Get(ctx, id)
	if err != nil {
		return err
	}
	n, err := s.store.Products.Count(ctx, repository.Filter{"groupId": id})
	if err != nil {
		return err
	}
	if n > 0 {
		return domain.Conflict("O grupo possui peças e não pode ser excluído")
	}
	if err := s.store.Groups.Delete(ctx, id); err != nil {
		return err
	}
	s.audit(ctx, "product_group", id, "delete", groupSnapshot(before), nil)
	return nil
}

// assignSKU valida o grupo e o SKU informado. Sem SKU, mantém o atual da peça ou gera um
// com o prefixo do grupo.
func (s *Service) assignSKU(ctx context.Context, id string, p *domain.Product) error {
	prefix := domain.DefaultSKUPrefix
	if p.GroupID != "" {
		g, err := s.store.Groups.Get(ctx, p.GroupID)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Invalid("Grupo não encontrado")
		} else if err != nil {
			return err
		}
		prefix = g.Prefix
	}
	if p.SKU = domain.NormalizeSKU(p.SKU); p.SKU == "" && id != "" {
		before, err := s.store.Products.Get(ctx, id)
		if err != nil {
			return err
		}
		p.SKU = before.SKU
	}
	if p.SKU != "" {
		if !domain.ValidSKU(p.SKU) {
			return domain.Invalid("SKU inválido: use até 30 letras sem acento, números, hífen, ponto, barra ou sublinhado")
		}
		return nil
	}
	for {
		n, err := s.store.NextNumber(ctx, "sku:"+prefix)
		if err != nil {
			return err
		}
		p.SKU = domain.FormatSKU(prefix, n)
		// Pula números já usados em SKUs digitados.
		used, err := s.store.Products.Count(ctx, repository.Filter{"sku": p.SKU})
		if err != nil || used == 0 {
			return err
		}
	}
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
