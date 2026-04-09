package usecase

import (
	"context"
	"errors"

	"github.com/KUMAKO55229/test-prog/backend/internal/application/ports"
	"github.com/KUMAKO55229/test-prog/backend/internal/domain"
)

// Candidacies candidatar-se e listar candidaturas do usuário.
type Candidacies struct {
	jobs ports.JobRepository
	apps ports.JobApplicationRepository
}

func NewCandidacies(jobs ports.JobRepository, apps ports.JobApplicationRepository) *Candidacies {
	return &Candidacies{jobs: jobs, apps: apps}
}

func (c *Candidacies) Apply(ctx context.Context, in ApplyInput) (*domain.JobApplication, error) {
	job, err := c.jobs.FindByID(ctx, in.JobID)
	if err != nil {
		if errors.Is(err, domain.ErrJobNotFound) {
			return nil, domain.ErrJobNotFound
		}
		return nil, domain.ErrInternal
	}
	if job.OwnerID == in.UserID {
		return nil, domain.ErrCannotApplyOwnJob
	}
	app, err := c.apps.Create(ctx, in.UserID, in.JobID)
	if err != nil {
		if errors.Is(err, domain.ErrAlreadyApplied) {
			return nil, domain.ErrAlreadyApplied
		}
		return nil, domain.ErrInternal
	}
	return app, nil
}

func (c *Candidacies) ListMine(ctx context.Context, in ListMyApplicationsInput) ([]domain.JobApplication, error) {
	return c.apps.ListByUser(ctx, in.UserID)
}
