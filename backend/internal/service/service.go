// Package service contém as regras de negócio e os casos de uso.
package service

import (
	"context"
	"log/slog"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/platform/ids"
	"github.com/oficina-mecanica/web/internal/repository"
)

// Location é o fuso da operação.
var Location = mustLocation("America/Fortaleza")

func mustLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// Service agrupa os casos de uso.
type Service struct {
	store *repository.Store
	now   func() time.Time
	// messenger faz o envio automático de messengerCompany; nil mantém só o link.
	messenger        Messenger
	messengerCompany string
	features         generalFeatures
}

func New(store *repository.Store) *Service {
	// MongoDB guarda milissegundos; truncar mantém respostas e leituras iguais.
	return &Service{store: store, now: func() time.Time { return time.Now().UTC().Truncate(time.Millisecond) }}
}

func (s *Service) newID() string { return ids.New() }

func (s *Service) auditEntry(ctx context.Context, entity, id, action string, before, after map[string]any) domain.AuditLog {
	actor := domain.ActorFrom(ctx)
	return domain.AuditLog{
		ID: s.newID(), Entity: entity, EntityID: id, Action: action, ActorID: actor.ID,
		ByAdmin: actor.Role == domain.RoleAdmin || actor.Impersonating,
		Before:  before, After: after, CreatedAt: s.now(),
	}
}

// audit registra uma trilha fora de transação. Falhas não desfazem a operação.
func (s *Service) audit(ctx context.Context, entity, id, action string, before, after map[string]any) {
	if err := s.store.Audit.Insert(ctx, s.auditEntry(ctx, entity, id, action, before, after)); err != nil {
		slog.ErrorContext(ctx, "audit failed", "entity", entity, "entityId", id, "action", action, "err", err)
	}
}

func (s *Service) AuditLogs(ctx context.Context, entity string) ([]domain.AuditLog, error) {
	filter := repository.Filter{}
	if entity != "" {
		filter["entity"] = entity
	}
	logs, err := s.store.Audit.FindPage(ctx, filter, "-createdAt", domain.Page{Number: 1, Size: 500})
	return logs.Items, err
}

// Migrate converte um banco anterior às empresas e informa se havia dados.
func (s *Service) Migrate(ctx context.Context) (bool, error) {
	now := s.now()
	return s.store.MigrateToCompanies(ctx, domain.Company{ID: s.newID(), Name: "Minha Oficina", Active: true, CreatedAt: now, UpdatedAt: now})
}

// clean apara espaços e limita o tamanho de textos livres.
func clean(max int, fields ...*string) error {
	for _, f := range fields {
		*f = strings.TrimSpace(*f)
		if len([]rune(*f)) > max {
			return domain.Invalid("Texto acima do limite de %d caracteres", max)
		}
	}
	return nil
}
