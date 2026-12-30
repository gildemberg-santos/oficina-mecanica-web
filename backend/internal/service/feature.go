package service

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"sync"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
)

// Funcionalidades ligadas e desligadas pelo administrador (ADR 0013).

const (
	// featureCacheTTL é quanto outra instância demora para perceber a mudança da chave geral.
	featureCacheTTL      = 30 * time.Second
	featureSettingPrefix = "feature_"
	featureSettingOn     = "on"
	featureSettingOff    = "off"
)

// generalFeatures guarda as chaves gerais em memória: elas são consultadas a cada requisição e quase nunca mudam.
type generalFeatures struct {
	mu     sync.Mutex
	values map[string]bool
	until  time.Time
}

// FeatureStatus é a funcionalidade e a sua chave geral.
type FeatureStatus struct {
	domain.Feature
	Enabled bool `json:"enabled"`
}

func (s *Service) readFeatures(ctx context.Context) (map[string]bool, error) {
	ids := make([]string, len(domain.Features))
	for i, f := range domain.Features {
		ids[i] = featureSettingPrefix + f.Key
	}
	saved, err := s.store.Settings.Find(ctx, repository.Filter{"_id": repository.Filter{"$in": ids}}, "")
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, v := range saved {
		out[v.ID[len(featureSettingPrefix):]] = v.Value != featureSettingOff
	}
	return out, nil
}

// general devolve as chaves gerais. Se o banco falhar, vale o que já se sabia.
func (s *Service) general(ctx context.Context) map[string]bool {
	s.features.mu.Lock()
	defer s.features.mu.Unlock()
	if s.features.values != nil && time.Now().Before(s.features.until) {
		return s.features.values
	}
	values, err := s.readFeatures(ctx)
	if err != nil {
		slog.WarnContext(ctx, "features not read", "err", err)
		return s.features.values
	}
	s.features.values, s.features.until = values, time.Now().Add(featureCacheTTL)
	return values
}

// featureOn diz se a empresa pode usar a funcionalidade agora.
func (s *Service) featureOn(ctx context.Context, c domain.Company, key string) bool {
	return domain.FeatureOn(key, s.general(ctx), c.Features)
}

// companyFeatures é a situação de cada funcionalidade para a empresa; vai na conta de quem entra.
func (s *Service) companyFeatures(ctx context.Context, c domain.Company) map[string]bool {
	general, out := s.general(ctx), map[string]bool{}
	for _, f := range domain.Features {
		out[f.Key] = domain.FeatureOn(f.Key, general, c.Features)
	}
	return out
}

// ListFeatures traz as chaves gerais, direto do banco.
func (s *Service) ListFeatures(ctx context.Context) ([]FeatureStatus, error) {
	general, err := s.readFeatures(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]FeatureStatus, len(domain.Features))
	for i, f := range domain.Features {
		out[i] = FeatureStatus{f, domain.FeatureOn(f.Key, general, nil)}
	}
	return out, nil
}

// SetFeature muda a chave geral. As empresas com exceção não são afetadas.
func (s *Service) SetFeature(ctx context.Context, key string, on bool) error {
	if !domain.KnownFeature(key) {
		return domain.ErrNotFound
	}
	setting := domain.Setting{ID: featureSettingPrefix + key, Value: featureSettingOff}
	if on {
		setting.Value = featureSettingOn
	}
	update := func() error {
		return s.store.Settings.Update(ctx, repository.Filter{"_id": setting.ID}, repository.Filter{"value": setting.Value})
	}
	err := update()
	if errors.Is(err, domain.ErrNotFound) {
		// Duas primeiras gravações ao mesmo tempo: a segunda encontra a da outra.
		if err = s.store.Settings.Insert(ctx, setting); errors.Is(err, domain.ErrConflict) {
			err = update()
		}
	}
	if err != nil {
		return err
	}
	// Esta instância já responde pela chave nova.
	s.features.mu.Lock()
	s.features.until = time.Time{}
	s.features.mu.Unlock()
	// A auditoria é por empresa, e a chave geral não tem uma.
	slog.InfoContext(ctx, "feature changed", "feature", key, "enabled", on, "userId", domain.ActorFrom(ctx).ID)
	return nil
}

// SetCompanyFeatures troca as exceções da empresa. A chave ausente volta a seguir a geral.
func (s *Service) SetCompanyFeatures(ctx context.Context, companyID string, overrides map[string]bool) error {
	for key := range overrides {
		if !domain.KnownFeature(key) {
			return domain.Invalid("Funcionalidade desconhecida")
		}
	}
	if overrides == nil {
		overrides = map[string]bool{}
	}
	before, err := s.store.Companies.Get(ctx, companyID)
	if err != nil {
		return err
	}
	if maps.Equal(before.Features, overrides) {
		return nil
	}
	if err := s.store.Companies.Update(ctx, repository.Filter{"_id": companyID},
		repository.Filter{"features": overrides, "updatedAt": s.now()}); err != nil {
		return err
	}
	s.audit(inCompany(ctx, companyID), "company", companyID, "features", featureSnapshot(before.Features), featureSnapshot(overrides))
	return nil
}

func featureSnapshot(overrides map[string]bool) map[string]any {
	out := map[string]any{}
	for key, on := range overrides {
		out[key] = on
	}
	return out
}
