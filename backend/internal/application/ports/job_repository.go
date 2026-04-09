package ports

import (
	"context"

	"github.com/KUMAKO55229/test-prog/backend/internal/domain"
)

// JobRepository acesso a vagas.
type JobRepository interface {
	Create(ctx context.Context, ownerID uint, title, description string) (*domain.Job, error)
	FindByID(ctx context.Context, id uint) (*domain.Job, error)
	Search(ctx context.Context, query string) ([]domain.Job, error)
	ListByOwner(ctx context.Context, ownerID uint) ([]domain.Job, error)
}
