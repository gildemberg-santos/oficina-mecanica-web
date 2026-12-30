package service

import (
	"context"
	"errors"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
)

// Casos de uso do administrador da plataforma. Ele só entra nos dados de uma empresa pelo
// acesso de suporte (impersonate.go).

const maxCardFeeBps = 5000

type CompanyInput struct {
	Name     string `json:"name"`
	Document string `json:"document"`
	Phone    string `json:"phone"`
	Address  string `json:"address"`
}

type NewCompanyInput struct {
	CompanyInput
	OwnerName     string `json:"ownerName"`
	OwnerEmail    string `json:"ownerEmail"`
	OwnerPassword string `json:"ownerPassword"`
}

type UpdateCompanyInput struct {
	CompanyInput
	Active *bool `json:"active"`
}

func (in *CompanyInput) validate() error {
	if err := clean(200, &in.Name, &in.Document, &in.Phone, &in.Address); err != nil {
		return err
	}
	if in.Name == "" {
		return domain.Invalid("Nome da empresa é obrigatório")
	}
	return nil
}

// inCompany faz a operação (e sua auditoria) valer para a empresa informada.
func inCompany(ctx context.Context, companyID string) context.Context {
	actor := domain.ActorFrom(ctx)
	actor.CompanyID = companyID
	return domain.WithActor(ctx, actor)
}

// CompanyOverview é a empresa na lista do administrador, com o resumo da equipe.
type CompanyOverview struct {
	domain.Company
	// OwnerEmail é o e-mail do primeiro owner, usado para redefinir a senha.
	OwnerEmail   string     `json:"ownerEmail"`
	Users        int        `json:"users"`
	LastAccessAt *time.Time `json:"lastAccessAt,omitempty"`
	// FeatureOverrides são as exceções às chaves gerais das funcionalidades.
	FeatureOverrides map[string]bool `json:"featureOverrides"`
}

func (s *Service) ListCompanies(ctx context.Context) ([]CompanyOverview, error) {
	companies, err := s.store.Companies.Find(ctx, repository.Filter{}, "name")
	if err != nil {
		return nil, err
	}
	users, err := s.store.Users.Find(ctx, repository.Filter{"role": repository.Filter{"$ne": domain.RoleAdmin}}, "createdAt")
	if err != nil {
		return nil, err
	}
	byCompany := map[string]*CompanyOverview{}
	out := make([]CompanyOverview, len(companies))
	for i, c := range companies {
		out[i] = CompanyOverview{Company: c, FeatureOverrides: c.Features}
		if c.Features == nil {
			out[i].FeatureOverrides = map[string]bool{}
		}
		byCompany[c.ID] = &out[i]
	}
	for _, u := range users {
		o := byCompany[u.CompanyID]
		if o == nil {
			continue
		}
		o.Users++
		if u.Role == domain.RoleOwner && o.OwnerEmail == "" {
			o.OwnerEmail = u.Email
		}
		if u.LastLoginAt != nil && (o.LastAccessAt == nil || u.LastLoginAt.After(*o.LastAccessAt)) {
			o.LastAccessAt = u.LastLoginAt
		}
	}
	return out, nil
}

// CreateCompany cria a empresa e o seu primeiro owner, tudo ou nada.
func (s *Service) CreateCompany(ctx context.Context, in NewCompanyInput) (domain.Company, error) {
	if err := in.validate(); err != nil {
		return domain.Company{}, err
	}
	owner, err := s.newUser(UserInput{Name: in.OwnerName, Email: in.OwnerEmail, Password: in.OwnerPassword, Role: domain.RoleOwner})
	if err != nil {
		return domain.Company{}, err
	}
	now := s.now()
	company := domain.Company{ID: s.newID(), Name: in.Name, Document: in.Document, Phone: in.Phone, Address: in.Address,
		Active: true, CreatedAt: now, UpdatedAt: now}
	err = s.store.WithTx(inCompany(ctx, company.ID), func(tx context.Context) error {
		if err := s.store.Companies.Insert(tx, company); err != nil {
			return err
		}
		if err := s.store.Members.Insert(tx, owner); err != nil {
			return emailTaken(err)
		}
		return s.store.Audit.Insert(tx, s.auditEntry(tx, "company", company.ID, "create", nil, nil))
	})
	return company, err
}

// UpdateCompany altera o cadastro. Desativar impede o acesso de todos os usuários.
func (s *Service) UpdateCompany(ctx context.Context, id string, in UpdateCompanyInput) (domain.Company, error) {
	if err := in.validate(); err != nil {
		return domain.Company{}, err
	}
	if in.Active == nil {
		return domain.Company{}, domain.Invalid("Situação é obrigatória")
	}
	if err := s.store.Companies.Update(ctx, repository.Filter{"_id": id}, repository.Filter{
		"name": in.Name, "document": in.Document, "phone": in.Phone, "address": in.Address,
		"active": *in.Active, "updatedAt": s.now(),
	}); err != nil {
		return domain.Company{}, err
	}
	ctx = inCompany(ctx, id)
	if !*in.Active {
		users, err := s.store.Members.Find(ctx, repository.Filter{}, "")
		if err != nil {
			return domain.Company{}, err
		}
		ids := []string{}
		for _, u := range users {
			ids = append(ids, u.ID)
		}
		if err := s.store.Sessions.DeleteMany(ctx, repository.Filter{"userId": repository.Filter{"$in": ids}}); err != nil {
			return domain.Company{}, err
		}
	}
	s.audit(ctx, "company", id, "update", nil, map[string]any{"active": *in.Active})
	return s.store.Companies.Get(ctx, id)
}

// SetCardFees altera as taxas da empresa do usuário; valem para os próximos recebimentos.
func (s *Service) SetCardFees(ctx context.Context, fees domain.CardFees) (domain.Company, error) {
	for _, bps := range []int64{fees.CreditBps, fees.DebitBps} {
		if bps < 0 || bps > maxCardFeeBps {
			return domain.Company{}, domain.Invalid("A taxa deve ficar entre 0%% e 50%%")
		}
	}
	id := domain.ActorFrom(ctx).CompanyID
	before, err := s.store.Companies.Get(ctx, id)
	if err != nil {
		return before, err
	}
	if err := s.store.Companies.Update(ctx, repository.Filter{"_id": id}, repository.Filter{"cardFees": fees, "updatedAt": s.now()}); err != nil {
		return before, err
	}
	snapshot := func(f domain.CardFees) map[string]any {
		return map[string]any{"creditBps": f.CreditBps, "debitBps": f.DebitBps}
	}
	s.audit(ctx, "company", id, "card_fees", snapshot(before.CardFees), snapshot(fees))
	return s.store.Companies.Get(ctx, id)
}

// ResetOwnerPassword atende o dono que perdeu o acesso.
func (s *Service) ResetOwnerPassword(ctx context.Context, companyID, email, pass string) error {
	ctx = inCompany(ctx, companyID)
	owner, err := s.store.Members.FindOne(ctx, repository.Filter{"email": normalizeEmail(email), "role": domain.RoleOwner})
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Invalid("Não há owner com esse e-mail nesta empresa")
	} else if err != nil {
		return err
	}
	hash, err := hashPassword(pass)
	if err != nil {
		return err
	}
	if err := s.store.Members.Update(ctx, repository.Filter{"_id": owner.ID},
		repository.Filter{"passwordHash": hash, "active": true, "updatedAt": s.now()}); err != nil {
		return err
	}
	if err := s.store.Sessions.DeleteMany(ctx, repository.Filter{"userId": owner.ID}); err != nil {
		return err
	}
	s.audit(ctx, "user", owner.ID, "password_reset", nil, nil)
	return nil
}
