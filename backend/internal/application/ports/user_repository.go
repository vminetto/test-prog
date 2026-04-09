package ports

import (
	"context"

	"github.com/KUMAKO55229/test-prog/backend/internal/domain"
)

// UserCredential dados persistidos para autenticação (camada interna, não exposta na API).
type UserCredential struct {
	ID           uint
	Email        string
	PasswordHash string
}

// UserRepository acesso a usuários (implementado pelo adapter de persistência).
type UserRepository interface {
	Create(ctx context.Context, email, passwordHash string) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (UserCredential, error)
}
