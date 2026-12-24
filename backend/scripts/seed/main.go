// Command seed popula um banco de desenvolvimento com dados fictícios.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"

	"github.com/oficina-mecanica/web/internal/config"
	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
	"github.com/oficina-mecanica/web/internal/service"
)

func main() {
	if err := run(context.Background()); err != nil {
		slog.Error("seed failed", "err", err)
		os.Exit(1)
	}
}

const ownerEmail = "dono@exemplo.com"

// allowed impede o seed fora de bancos de desenvolvimento ou teste.
func allowed(cfg config.Config) bool {
	return cfg.AppEnv != "production" && (strings.HasSuffix(cfg.MongoDB, "_dev") || strings.HasSuffix(cfg.MongoDB, "_test"))
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if !allowed(cfg) {
		return errors.New("seed só roda em bancos terminados em _dev ou _test")
	}
	db, closeDB, err := repository.Connect(ctx, cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		return err
	}
	defer func() { _ = closeDB(ctx) }()
	store := repository.NewStore(db)
	if err := store.EnsureIndexes(ctx); err != nil {
		return err
	}
	svc := service.New(store)
	if err := svc.BootstrapAdmin(ctx, cfg.BootstrapName, cfg.BootstrapEmail, cfg.BootstrapPassword); err != nil {
		return err
	}
	if n, err := store.Companies.Count(ctx, repository.Filter{}); err != nil || n > 0 {
		return err
	}
	// Empresa fictícia; o dono usa a mesma senha inicial do administrador.
	company, err := svc.CreateCompany(ctx, service.NewCompanyInput{
		CompanyInput: service.CompanyInput{Name: "Oficina Exemplo"},
		OwnerName:    "Dono Exemplo", OwnerEmail: ownerEmail, OwnerPassword: cfg.BootstrapPassword,
	})
	if err != nil {
		return err
	}
	ctx = domain.WithActor(ctx, domain.Actor{CompanyID: company.ID})
	client, err := svc.SaveClient(ctx, "", domain.Client{Name: "Cliente Exemplo", Phone: "(00) 90000-0000"})
	if err != nil {
		return err
	}
	if _, err := svc.SaveVehicle(ctx, "", domain.Vehicle{ClientID: client.ID, Plate: "ABC1D23", Brand: "Marca", Model: "Modelo", Year: 2020}); err != nil {
		return err
	}
	group, err := svc.SaveProductGroup(ctx, "", domain.ProductGroup{Name: "Filtros", Prefix: "FIL"})
	if err != nil {
		return err
	}
	group, err = svc.SaveProductGroup(ctx, "", domain.ProductGroup{Name: "Óleo", Prefix: "OLE", ParentID: group.ID})
	if err != nil {
		return err
	}
	if _, err := svc.SaveProduct(ctx, "", domain.Product{GroupID: group.ID, Code: "PEC-001", Description: "Filtro de óleo", StockQty: 10, MinStockQty: 2, CostCents: 1500, SalePriceCents: 3500}); err != nil {
		return err
	}
	_, err = svc.SaveService(ctx, "", domain.Service{Description: "Troca de óleo", PriceCents: 8000})
	return err
}
