package usecase

import (
	"context"
	"errors"
	"strings"

	"github.com/KUMAKO55229/test-prog/backend/internal/application/ports"
	"github.com/KUMAKO55229/test-prog/backend/internal/domain"
)

// Auth orquestra cadastro e login (casos de uso).
type Auth struct {
	users   ports.UserRepository
	hasher  ports.PasswordHasher
	tokens  ports.TokenIssuer
	minPass int
}

func NewAuth(users ports.UserRepository, hasher ports.PasswordHasher, tokens ports.TokenIssuer) *Auth {
	return &Auth{users: users, hasher: hasher, tokens: tokens, minPass: 6}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (a *Auth) Register(ctx context.Context, in RegisterInput) (AuthSession, error) {
	if len(in.Password) < a.minPass {
		return AuthSession{}, domain.ErrWeakPassword
	}
	hash, err := a.hasher.Hash(in.Password)
	if err != nil {
		return AuthSession{}, domain.ErrInternal
	}
	u, err := a.users.Create(ctx, normalizeEmail(in.Email), hash)
	if err != nil {
		if errors.Is(err, domain.ErrEmailTaken) {
			return AuthSession{}, domain.ErrEmailTaken
		}
		return AuthSession{}, domain.ErrInternal
	}
	token, err := a.tokens.Issue(u.ID, u.Email)
	if err != nil {
		return AuthSession{}, domain.ErrInternal
	}
	return AuthSession{Token: token, User: *u}, nil
}

func (a *Auth) Login(ctx context.Context, in LoginInput) (AuthSession, error) {
	rec, err := a.users.FindByEmail(ctx, normalizeEmail(in.Email))
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return AuthSession{}, domain.ErrInvalidCredentials
		}
		return AuthSession{}, domain.ErrInternal
	}
	if a.hasher.Compare(rec.PasswordHash, in.Password) != nil {
		return AuthSession{}, domain.ErrInvalidCredentials
	}
	token, err := a.tokens.Issue(rec.ID, rec.Email)
	if err != nil {
		return AuthSession{}, domain.ErrInternal
	}
	return AuthSession{
		Token: token,
		User:  domain.User{ID: rec.ID, Email: rec.Email},
	}, nil
}
