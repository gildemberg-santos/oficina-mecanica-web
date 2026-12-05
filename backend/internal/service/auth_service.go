package service

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/platform/password"
	"github.com/oficina-mecanica/web/internal/platform/token"
	"github.com/oficina-mecanica/web/internal/repository"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type AuthService struct {
	users *repository.UserRepository
}

func NewAuthService(users *repository.UserRepository) *AuthService {
	return &AuthService{users: users}
}

func (s *AuthService) BootstrapOwner(ctx context.Context) error {
	count, err := s.users.Count(ctx)
	if err != nil || count > 0 {
		return err
	}
	name := os.Getenv("ADMIN_BOOTSTRAP_NAME")
	email := strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_BOOTSTRAP_EMAIL")))
	pass := os.Getenv("ADMIN_BOOTSTRAP_PASSWORD")
	if name == "" || email == "" || pass == "" {
		return nil
	}
	hash, err := password.Hash(pass)
	if err != nil {
		return err
	}
	_, err = s.users.Create(ctx, repository.User{Name: name, Email: email, PasswordHash: hash, Role: string(domain.RoleOwner), Active: true})
	return err
}

type LoginResult struct {
	Token string
	User  repository.User
}

func (s *AuthService) Login(ctx context.Context, email, pass, userAgent string) (LoginResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	u, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return LoginResult{}, domain.ErrUnauthorized
		}
		return LoginResult{}, err
	}
	if !u.Active {
		return LoginResult{}, domain.ErrUnauthorized
	}
	ok, err := password.Verify(pass, u.PasswordHash)
	if err != nil || !ok {
		return LoginResult{}, domain.ErrUnauthorized
	}
	plain, hash, err := token.New()
	if err != nil {
		return LoginResult{}, err
	}
	now := time.Now().UTC()
	sess := repository.Session{UserID: u.ID, TokenHash: hash, CreatedAt: now, ExpiresAt: now.Add(12 * time.Hour), IdleExpiresAt: now.Add(60 * time.Minute), UserAgent: userAgent}
	if err := s.users.CreateSession(ctx, sess); err != nil {
		return LoginResult{}, err
	}
	_ = s.users.UpdateLogin(ctx, u.ID)
	return LoginResult{Token: plain, User: u}, nil
}

func (s *AuthService) Logout(ctx context.Context, rawToken string) error {
	return s.users.RevokeSession(ctx, token.Hash(rawToken))
}

func (s *AuthService) Me(ctx context.Context, rawToken string) (repository.User, error) {
	sess, err := s.users.FindSessionByHash(ctx, token.Hash(rawToken))
	if err != nil {
		return repository.User{}, domain.ErrUnauthorized
	}
	now := time.Now().UTC()
	if sess.RevokedAt != nil || now.After(sess.ExpiresAt) || now.After(sess.IdleExpiresAt) {
		return repository.User{}, domain.ErrUnauthorized
	}
	u, err := s.users.FindByID(ctx, sess.UserID)
	if err != nil {
		return repository.User{}, domain.ErrUnauthorized
	}
	_ = s.users.TouchSession(ctx, sess.TokenHash, now.Add(60*time.Minute))
	return u, nil
}

func (s *AuthService) CreateUser(ctx context.Context, name, email, pass, role string) (repository.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if name == "" || email == "" || pass == "" {
		return repository.User{}, domain.ErrValidation
	}
	if role != string(domain.RoleOwner) && role != string(domain.RoleOperator) {
		role = string(domain.RoleOperator)
	}
	hash, err := password.Hash(pass)
	if err != nil {
		return repository.User{}, err
	}
	u, err := s.users.Create(ctx, repository.User{Name: name, Email: email, PasswordHash: hash, Role: role, Active: true})
	if mongo.IsDuplicateKeyError(err) {
		return repository.User{}, domain.ErrConflict
	}
	return u, err
}

func (s *AuthService) ListUsers(ctx context.Context) ([]repository.User, error) {
	return s.users.List(ctx)
}

func ParseObjectID(id string) (bson.ObjectID, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return bson.ObjectID{}, domain.ErrValidation
	}
	return oid, nil
}
