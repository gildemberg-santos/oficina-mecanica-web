package service

import (
	"bytes"
	"context"
	"image/png"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
)

// maxLogoSide limita largura e altura da logo, em pixels, para não decodificar imagens enormes.
const maxLogoSide = 1000

func validLogo(data []byte) error {
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return domain.Invalid("A logo deve ser uma imagem PNG")
	}
	if cfg.Width > maxLogoSide || cfg.Height > maxLogoSide {
		return domain.Invalid("A logo deve ter até %d pixels de largura e de altura", maxLogoSide)
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		return domain.Invalid("A imagem da logo está corrompida")
	}
	return nil
}

// Logo devolve a logo da empresa do usuário.
func (s *Service) Logo(ctx context.Context) (domain.CompanyLogo, error) {
	return s.store.Logos.FindOne(ctx, repository.Filter{})
}

// SetLogo troca a logo da empresa do usuário.
func (s *Service) SetLogo(ctx context.Context, data []byte) (domain.Company, error) {
	if err := validLogo(data); err != nil {
		return domain.Company{}, err
	}
	return s.replaceLogo(ctx, &domain.CompanyLogo{ID: s.newID(), Data: data, CreatedAt: s.now()})
}

func (s *Service) DeleteLogo(ctx context.Context) (domain.Company, error) {
	return s.replaceLogo(ctx, nil)
}

// replaceLogo remove a logo atual e grava a nova, se houver, tudo ou nada.
func (s *Service) replaceLogo(ctx context.Context, logo *domain.CompanyLogo) (domain.Company, error) {
	companyID := domain.ActorFrom(ctx).CompanyID
	logoID, action := "", "logo_delete"
	if logo != nil {
		logoID, action = logo.ID, "logo_update"
	}
	err := s.store.WithTx(ctx, func(tx context.Context) error {
		// A empresa vem primeiro: envios simultâneos esperam aqui em vez de colidir no índice.
		if err := s.store.Companies.Update(tx, repository.Filter{"_id": companyID},
			repository.Filter{"logoId": logoID, "updatedAt": s.now()}); err != nil {
			return err
		}
		if err := s.store.Logos.DeleteMany(tx, repository.Filter{}); err != nil {
			return err
		}
		if logo != nil {
			if err := s.store.Logos.Insert(tx, *logo); err != nil {
				return err
			}
		}
		return s.store.Audit.Insert(tx, s.auditEntry(tx, "company", companyID, action, nil, nil))
	})
	if err != nil {
		return domain.Company{}, err
	}
	return s.store.Companies.Get(ctx, companyID)
}
