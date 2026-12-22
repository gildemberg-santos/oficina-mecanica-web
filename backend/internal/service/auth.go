package service

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/platform/password"
	"github.com/oficina-mecanica/web/internal/platform/token"
	"github.com/oficina-mecanica/web/internal/repository"
)

const minPasswordLength = 8

// SessionPolicy define a duração absoluta e a ociosidade máxima da sessão.
type SessionPolicy struct{ TTL, Idle time.Duration }

type LoginResult struct {
	Token, CSRF string
	ExpiresAt   time.Time
	User        domain.User
}

func normalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

// dummyHash equaliza o tempo de resposta quando o e-mail não existe.
var dummyHash, _ = password.Hash("senha-inexistente")

func (s *Service) Login(ctx context.Context, email, pass string, policy SessionPolicy) (LoginResult, error) {
	u, err := s.store.Users.FindOne(ctx, repository.Filter{"email": normalizeEmail(email)})
	if errors.Is(err, domain.ErrNotFound) {
		_, _ = password.Verify(pass, dummyHash)
		return LoginResult{}, domain.ErrUnauthorized
	} else if err != nil {
		return LoginResult{}, err
	}
	ok, err := password.Verify(pass, u.PasswordHash)
	if err != nil || !ok || !u.Active {
		return LoginResult{}, domain.ErrUnauthorized
	}
	plain, hash, err := token.New()
	if err != nil {
		return LoginResult{}, err
	}
	csrf, csrfHash, err := token.New()
	if err != nil {
		return LoginResult{}, err
	}
	now := s.now()
	session := domain.Session{ID: s.newID(), UserID: u.ID, TokenHash: hash, CSRFHash: csrfHash, CreatedAt: now,
		ExpiresAt: now.Add(policy.TTL), IdleExpiresAt: now.Add(policy.Idle)}
	if err := s.store.Sessions.Insert(ctx, session); err != nil {
		return LoginResult{}, err
	}
	_ = s.store.Users.Update(ctx, repository.Filter{"_id": u.ID}, repository.Filter{"lastLoginAt": now})
	return LoginResult{Token: plain, CSRF: csrf, ExpiresAt: session.ExpiresAt, User: u}, nil
}

// Authenticate valida o token e renova a ociosidade.
func (s *Service) Authenticate(ctx context.Context, raw string, policy SessionPolicy) (domain.User, domain.Session, error) {
	session, err := s.store.Sessions.FindOne(ctx, repository.Filter{"tokenHash": token.Hash(raw)})
	if errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, session, domain.ErrUnauthorized
	} else if err != nil {
		return domain.User{}, session, err
	}
	now := s.now()
	if now.After(session.ExpiresAt) || now.After(session.IdleExpiresAt) {
		return domain.User{}, session, domain.ErrUnauthorized
	}
	u, err := s.store.Users.Get(ctx, session.UserID)
	if errors.Is(err, domain.ErrNotFound) || (err == nil && !u.Active) {
		return domain.User{}, session, domain.ErrUnauthorized
	} else if err != nil {
		return domain.User{}, session, err
	}
	_ = s.store.Sessions.Update(ctx, repository.Filter{"_id": session.ID}, repository.Filter{"idleExpiresAt": now.Add(policy.Idle)})
	return u, session, nil
}

// ValidCSRF compara o token do cabeçalho com o da sessão.
func ValidCSRF(session domain.Session, raw string) bool {
	return raw != "" && subtle.ConstantTimeCompare([]byte(token.Hash(raw)), []byte(session.CSRFHash)) == 1
}

func (s *Service) Logout(ctx context.Context, raw string) error {
	return s.store.Sessions.DeleteMany(ctx, repository.Filter{"tokenHash": token.Hash(raw)})
}

type UserInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
	Active   *bool  `json:"active"`
}

func (s *Service) ListUsers(ctx context.Context) ([]domain.User, error) {
	return s.store.Users.Find(ctx, repository.Filter{}, "name")
}

func (s *Service) CreateUser(ctx context.Context, in UserInput) (domain.User, error) {
	if err := clean(200, &in.Name); err != nil {
		return domain.User{}, err
	}
	email := normalizeEmail(in.Email)
	if _, err := mail.ParseAddress(email); err != nil || in.Name == "" {
		return domain.User{}, domain.Invalid("Nome e e-mail válidos são obrigatórios")
	}
	if len(in.Password) < minPasswordLength {
		return domain.User{}, domain.Invalid("A senha deve ter ao menos %d caracteres", minPasswordLength)
	}
	if in.Role != domain.RoleOwner && in.Role != domain.RoleOperator {
		return domain.User{}, domain.Invalid("Perfil inválido")
	}
	hash, err := password.Hash(in.Password)
	if err != nil {
		return domain.User{}, err
	}
	now := s.now()
	u := domain.User{ID: s.newID(), Name: in.Name, Email: email, PasswordHash: hash, Role: in.Role, Active: true, CreatedAt: now, UpdatedAt: now}
	if err := s.store.Users.Insert(ctx, u); errors.Is(err, domain.ErrConflict) {
		return u, domain.Conflict("E-mail já cadastrado")
	} else if err != nil {
		return u, err
	}
	s.audit(ctx, "user", u.ID, "create", nil, map[string]any{"role": u.Role})
	return u, nil
}

// UpdateUser altera nome, perfil, situação e, se informada, a senha.
func (s *Service) UpdateUser(ctx context.Context, id string, in UserInput) (domain.User, error) {
	u, err := s.store.Users.Get(ctx, id)
	if err != nil {
		return u, err
	}
	if err := clean(200, &in.Name); err != nil {
		return u, err
	}
	if in.Name == "" || (in.Role != domain.RoleOwner && in.Role != domain.RoleOperator) || in.Active == nil {
		return u, domain.Invalid("Nome, perfil e situação são obrigatórios")
	}
	// Como ninguém rebaixa ou desativa a si mesmo, sempre resta um owner ativo.
	if domain.ActorFrom(ctx).ID == id && (in.Role != u.Role || !*in.Active) {
		return u, domain.Conflict("Você não pode mudar o próprio perfil nem se desativar")
	}
	set := repository.Filter{"name": in.Name, "role": in.Role, "active": *in.Active, "updatedAt": s.now()}
	if in.Password != "" {
		if len(in.Password) < minPasswordLength {
			return u, domain.Invalid("A senha deve ter ao menos %d caracteres", minPasswordLength)
		}
		if set["passwordHash"], err = password.Hash(in.Password); err != nil {
			return u, err
		}
	}
	if err := s.store.Users.Update(ctx, repository.Filter{"_id": id}, set); err != nil {
		return u, err
	}
	if in.Password != "" || !*in.Active {
		if err := s.store.Sessions.DeleteMany(ctx, repository.Filter{"userId": id}); err != nil {
			return u, err
		}
	}
	s.audit(ctx, "user", id, "update", map[string]any{"role": u.Role, "active": u.Active},
		map[string]any{"role": in.Role, "active": *in.Active, "passwordChanged": in.Password != ""})
	return s.store.Users.Get(ctx, id)
}

// BootstrapOwner cria o primeiro owner quando não há usuários.
func (s *Service) BootstrapOwner(ctx context.Context, name, email, pass string) error {
	n, err := s.store.Users.Count(ctx, repository.Filter{})
	if err != nil || n > 0 || name == "" || email == "" || pass == "" {
		return err
	}
	_, err = s.CreateUser(ctx, UserInput{Name: name, Email: email, Password: pass, Role: domain.RoleOwner})
	return err
}
