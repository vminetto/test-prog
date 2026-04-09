package ports

import (
	"context"

	"github.com/KUMAKO55229/test-prog/backend/internal/domain"
)

// JobApplicationRepository candidaturas.
type JobApplicationRepository interface {
	Create(ctx context.Context, userID, jobID uint) (*domain.JobApplication, error)
	ListByUser(ctx context.Context, userID uint) ([]domain.JobApplication, error)
}
