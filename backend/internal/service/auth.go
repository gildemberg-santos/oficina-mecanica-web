package service

import (
	"context"
	"crypto/subtle"
	"errors"
	"log/slog"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/platform/password"
	"github.com/oficina-mecanica/web/internal/platform/token"
	"github.com/oficina-mecanica/web/internal/repository"
)

// minPasswordLength vale para senhas novas; as antigas continuam entrando.
const minPasswordLength = 12

// SessionPolicy define a duração absoluta e a ociosidade máxima da sessão.
type SessionPolicy struct{ TTL, Idle time.Duration }

type LoginResult struct {
	Token, CSRF string
	ExpiresAt   time.Time
	Account     Account
}

// Account é o usuário autenticado e sua empresa (nula para o administrador).
type Account struct {
	domain.Actor
	Company *domain.Company `json:"company"`
	// Features diz, para cada funcionalidade opcional, se a empresa pode usá-la.
	Features map[string]bool `json:"features"`
}

// account monta a conta e bloqueia usuários de empresa inativa.
func (s *Service) account(ctx context.Context, u domain.User) (Account, error) {
	a := Account{Actor: domain.Actor{ID: u.ID, Name: u.Name, Email: u.Email, Role: u.Role, CompanyID: u.CompanyID}}
	if u.Role == domain.RoleAdmin {
		a.CompanyID = ""
		return a, nil
	}
	company, err := s.store.Companies.Get(ctx, u.CompanyID)
	if errors.Is(err, domain.ErrNotFound) || (err == nil && !company.Active) {
		return a, domain.ErrUnauthorized
	}
	a.Company = &company
	a.Features = s.companyFeatures(ctx, company)
	return a, err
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
	account, err := s.account(ctx, u)
	if err != nil {
		return LoginResult{}, err
	}
	res, err := s.startSession(ctx, domain.Session{UserID: u.ID}, policy, account)
	if err != nil {
		return res, err
	}
	_ = s.store.Users.Update(ctx, repository.Filter{"_id": u.ID}, repository.Filter{"lastLoginAt": s.now()})
	return res, nil
}

// startSession grava a sessão com tokens novos e prazos da política.
func (s *Service) startSession(ctx context.Context, session domain.Session, policy SessionPolicy, account Account) (LoginResult, error) {
	plain, hash, err := token.New()
	if err != nil {
		return LoginResult{}, err
	}
	csrf, csrfHash, err := token.New()
	if err != nil {
		return LoginResult{}, err
	}
	now := s.now()
	session.ID, session.TokenHash, session.CSRFHash, session.CreatedAt = s.newID(), hash, csrfHash, now
	session.ExpiresAt, session.IdleExpiresAt = now.Add(policy.TTL), now.Add(policy.Idle)
	if err := s.store.Sessions.Insert(ctx, session); err != nil {
		return LoginResult{}, err
	}
	return LoginResult{Token: plain, CSRF: csrf, ExpiresAt: session.ExpiresAt, Account: account}, nil
}

// Authenticate valida o token e renova a ociosidade.
func (s *Service) Authenticate(ctx context.Context, raw string, policy SessionPolicy) (Account, domain.Session, error) {
	session, err := s.store.Sessions.FindOne(ctx, repository.Filter{"tokenHash": token.Hash(raw)})
	if errors.Is(err, domain.ErrNotFound) {
		return Account{}, session, domain.ErrUnauthorized
	} else if err != nil {
		return Account{}, session, err
	}
	now := s.now()
	if now.After(session.ExpiresAt) || now.After(session.IdleExpiresAt) {
		return Account{}, session, domain.ErrUnauthorized
	}
	u, err := s.store.Users.Get(ctx, session.UserID)
	if errors.Is(err, domain.ErrNotFound) || (err == nil && !u.Active) {
		return Account{}, session, domain.ErrUnauthorized
	} else if err != nil {
		return Account{}, session, err
	}
	var account Account
	if session.ActingCompanyID != "" {
		account, err = s.actingAccount(ctx, u, session.ActingCompanyID)
	} else {
		account, err = s.account(ctx, u)
	}
	if err != nil {
		return Account{}, session, err
	}
	_ = s.store.Sessions.Update(ctx, repository.Filter{"_id": session.ID}, repository.Filter{"idleExpiresAt": now.Add(policy.Idle)})
	return account, session, nil
}

// ValidCSRF compara o token do cabeçalho com o da sessão.
func ValidCSRF(session domain.Session, raw string) bool {
	return raw != "" && subtle.ConstantTimeCompare([]byte(token.Hash(raw)), []byte(session.CSRFHash)) == 1
}

func (s *Service) Logout(ctx context.Context, raw string) error {
	return s.store.Sessions.DeleteMany(ctx, repository.Filter{"tokenHash": token.Hash(raw)})
}

// ErrWrongPassword indica que a senha atual não confere.
var ErrWrongPassword = domain.Invalid("Senha atual incorreta")

// ChangePassword troca a senha do próprio usuário e encerra as outras sessões
// dele. rawSession é o token da sessão em uso, que continua valendo.
func (s *Service) ChangePassword(ctx context.Context, rawSession, current, next string) error {
	if domain.ActorFrom(ctx).Impersonating {
		return ErrImpersonating
	}
	u, err := s.store.Users.Get(ctx, domain.ActorFrom(ctx).ID)
	if err != nil {
		return err
	}
	if ok, err := password.Verify(current, u.PasswordHash); err != nil {
		return err
	} else if !ok {
		return ErrWrongPassword
	}
	if current == next {
		return domain.Invalid("A nova senha deve ser diferente da atual")
	}
	hash, err := hashPassword(next)
	if err != nil {
		return err
	}
	if err := s.store.Users.Update(ctx, repository.Filter{"_id": u.ID}, repository.Filter{"passwordHash": hash, "updatedAt": s.now()}); err != nil {
		return err
	}
	if err := s.store.Sessions.DeleteMany(ctx, repository.Filter{"userId": u.ID, "tokenHash": repository.Filter{"$ne": token.Hash(rawSession)}}); err != nil {
		return err
	}
	if u.Role == domain.RoleAdmin {
		// A auditoria é por empresa, e o administrador não tem uma.
		slog.InfoContext(ctx, "platform admin changed own password", "userId", u.ID)
		return nil
	}
	s.audit(ctx, "user", u.ID, "password_change", nil, nil)
	return nil
}

type UserInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
	Active   *bool  `json:"active"`
}

func (s *Service) ListUsers(ctx context.Context) ([]domain.User, error) {
	return s.store.Members.Find(ctx, repository.Filter{}, "name")
}

// newUser valida os dados e monta um usuário, sem gravar.
func (s *Service) newUser(in UserInput) (domain.User, error) {
	if err := clean(200, &in.Name); err != nil {
		return domain.User{}, err
	}
	email := normalizeEmail(in.Email)
	if _, err := mail.ParseAddress(email); err != nil || in.Name == "" {
		return domain.User{}, domain.Invalid("Nome e e-mail válidos são obrigatórios")
	}
	hash, err := hashPassword(in.Password)
	if err != nil {
		return domain.User{}, err
	}
	now := s.now()
	return domain.User{ID: s.newID(), Name: in.Name, Email: email, PasswordHash: hash, Role: in.Role, Active: true,
		CreatedAt: now, UpdatedAt: now}, nil
}

func hashPassword(plain string) (string, error) {
	if utf8.RuneCountInString(plain) < minPasswordLength {
		return "", domain.Invalid("A senha deve ter ao menos %d caracteres", minPasswordLength)
	}
	return password.Hash(plain)
}

func emailTaken(err error) error {
	if errors.Is(err, domain.ErrConflict) {
		return domain.Conflict("E-mail já cadastrado")
	}
	return err
}

func companyRole(role string) bool { return role == domain.RoleOwner || role == domain.RoleOperator }

// CreateUser cria um usuário na empresa do contexto.
func (s *Service) CreateUser(ctx context.Context, in UserInput) (domain.User, error) {
	if !companyRole(in.Role) {
		return domain.User{}, domain.Invalid("Perfil inválido")
	}
	u, err := s.newUser(in)
	if err != nil {
		return u, err
	}
	if err := s.store.Members.Insert(ctx, u); err != nil {
		return u, emailTaken(err)
	}
	s.audit(ctx, "user", u.ID, "create", nil, map[string]any{"role": u.Role})
	return u, nil
}

// UpdateUser altera nome, perfil, situação e, se informada, a senha.
func (s *Service) UpdateUser(ctx context.Context, id string, in UserInput) (domain.User, error) {
	u, err := s.store.Members.Get(ctx, id)
	if err != nil {
		return u, err
	}
	if err := clean(200, &in.Name); err != nil {
		return u, err
	}
	if in.Name == "" || !companyRole(in.Role) || in.Active == nil {
		return u, domain.Invalid("Nome, perfil e situação são obrigatórios")
	}
	// Como ninguém rebaixa ou desativa a si mesmo, sempre resta um owner ativo.
	if domain.ActorFrom(ctx).ID == id && (in.Role != u.Role || !*in.Active) {
		return u, domain.Conflict("Você não pode mudar o próprio perfil nem se desativar")
	}
	set := repository.Filter{"name": in.Name, "role": in.Role, "active": *in.Active, "updatedAt": s.now()}
	if in.Password != "" {
		if set["passwordHash"], err = hashPassword(in.Password); err != nil {
			return u, err
		}
	}
	if err := s.store.Members.Update(ctx, repository.Filter{"_id": id}, set); err != nil {
		return u, err
	}
	if in.Password != "" || !*in.Active {
		if err := s.store.Sessions.DeleteMany(ctx, repository.Filter{"userId": id}); err != nil {
			return u, err
		}
	}
	s.audit(ctx, "user", id, "update", map[string]any{"role": u.Role, "active": u.Active},
		map[string]any{"role": in.Role, "active": *in.Active, "passwordChanged": in.Password != ""})
	return s.store.Members.Get(ctx, id)
}

// BootstrapAdmin cria o administrador da plataforma quando não há nenhum.
func (s *Service) BootstrapAdmin(ctx context.Context, name, email, pass string) error {
	n, err := s.store.Users.Count(ctx, repository.Filter{"role": domain.RoleAdmin})
	if err != nil || n > 0 || name == "" || email == "" || pass == "" {
		return err
	}
	u, err := s.newUser(UserInput{Name: name, Email: email, Password: pass, Role: domain.RoleAdmin})
	if err != nil {
		return err
	}
	if err := s.store.Users.Insert(ctx, u); errors.Is(err, domain.ErrConflict) {
		// Caso de instalação migrada: o e-mail já é o do dono da oficina.
		slog.Warn("platform admin not created: ADMIN_BOOTSTRAP_EMAIL already belongs to a company user; use another e-mail")
		return nil
	} else if err != nil {
		return err
	}
	return nil
}
