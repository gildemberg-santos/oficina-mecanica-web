package service

import (
	"context"
	"errors"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/platform/token"
	"github.com/oficina-mecanica/web/internal/repository"
)

// O administrador da plataforma acessa uma empresa como owner para dar suporte (ADR 0012).
// O acesso usa uma sessão própria e curta, fica na auditoria da empresa e não troca a senha
// de ninguém.

// MaxImpersonationTTL limita o acesso a uma empresa, mesmo com sessões longas.
const MaxImpersonationTTL = 2 * time.Hour

// ErrImpersonating recusa o que só o próprio dono da conta pode fazer.
var ErrImpersonating error = &domain.Error{Kind: domain.ErrForbidden, Message: "Indisponível enquanto o administrador acessa a empresa"}

// actingAccount monta a conta do administrador dentro da empresa, com o papel de owner.
func (s *Service) actingAccount(ctx context.Context, u domain.User, companyID string) (Account, error) {
	if u.Role != domain.RoleAdmin {
		return Account{}, domain.ErrUnauthorized
	}
	company, err := s.store.Companies.Get(ctx, companyID)
	if errors.Is(err, domain.ErrNotFound) || (err == nil && !company.Active) {
		return Account{}, domain.ErrUnauthorized
	} else if err != nil {
		return Account{}, err
	}
	return Account{
		Actor: domain.Actor{ID: u.ID, Name: u.Name, Email: u.Email, Role: domain.RoleOwner, CompanyID: company.ID,
			Impersonating: true},
		Company:  &company,
		Features: s.companyFeatures(ctx, company),
	}, nil
}

// AccessCompany abre a sessão do administrador dentro da empresa. rawSession, a sessão de
// administrador em uso, é encerrada: ao sair da empresa ele recebe outra.
func (s *Service) AccessCompany(ctx context.Context, rawSession, companyID string, policy SessionPolicy) (LoginResult, error) {
	admin := domain.ActorFrom(ctx)
	u, err := s.store.Users.Get(ctx, admin.ID)
	if err != nil {
		return LoginResult{}, err
	}
	company, err := s.store.Companies.Get(ctx, companyID)
	if err != nil {
		return LoginResult{}, err
	}
	if !company.Active {
		return LoginResult{}, domain.Invalid("Ative a empresa para acessá-la")
	}
	account, err := s.actingAccount(ctx, u, company.ID)
	if err != nil {
		return LoginResult{}, err
	}
	policy.TTL = min(policy.TTL, MaxImpersonationTTL)
	res, err := s.startSession(ctx, domain.Session{UserID: u.ID, ActingCompanyID: company.ID}, policy, account)
	if err != nil {
		return res, err
	}
	_ = s.Logout(ctx, rawSession)
	s.audit(inCompany(ctx, company.ID), "company", company.ID, "admin_access_start", nil, nil)
	return res, nil
}

// LeaveCompany encerra o acesso à empresa e devolve uma sessão de administrador.
func (s *Service) LeaveCompany(ctx context.Context, rawSession string, policy SessionPolicy) (LoginResult, error) {
	actor := domain.ActorFrom(ctx)
	if !actor.Impersonating {
		return LoginResult{}, domain.Invalid("Não há acesso a empresa para encerrar")
	}
	u, err := s.store.Users.Get(ctx, actor.ID)
	if err != nil {
		return LoginResult{}, err
	}
	if err := s.store.Sessions.DeleteMany(ctx, repository.Filter{"tokenHash": token.Hash(rawSession)}); err != nil {
		return LoginResult{}, err
	}
	s.audit(ctx, "company", actor.CompanyID, "admin_access_end", nil, nil)
	account, err := s.account(ctx, u)
	if err != nil {
		return LoginResult{}, err
	}
	return s.startSession(ctx, domain.Session{UserID: u.ID}, policy, account)
}
