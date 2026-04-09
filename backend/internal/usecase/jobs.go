package usecase

import (
	"context"
	"strings"

	"github.com/KUMAKO55229/test-prog/backend/internal/application/ports"
	"github.com/KUMAKO55229/test-prog/backend/internal/domain"
)

// Jobs casos de uso de vagas.
type Jobs struct {
	repo ports.JobRepository
}

func NewJobs(repo ports.JobRepository) *Jobs {
	return &Jobs{repo: repo}
}

func (j *Jobs) Create(ctx context.Context, in CreateJobInput) (*domain.Job, error) {
	t := strings.TrimSpace(in.Title)
	if t == "" {
		return nil, domain.ErrJobTitleRequired
	}
	return j.repo.Create(ctx, in.OwnerID, t, strings.TrimSpace(in.Description))
}

func (j *Jobs) Search(ctx context.Context, in SearchJobsInput) ([]domain.Job, error) {
	return j.repo.Search(ctx, strings.TrimSpace(in.Query))
}

func (j *Jobs) ListMine(ctx context.Context, in ListMyJobsInput) ([]domain.Job, error) {
	return j.repo.ListByOwner(ctx, in.OwnerID)
}
