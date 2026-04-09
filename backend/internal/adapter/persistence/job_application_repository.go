package persistence

import (
	"context"
	"errors"
	"strings"

	"github.com/KUMAKO55229/test-prog/backend/internal/domain"
	"gorm.io/gorm"
)

type JobApplicationRepository struct {
	db *gorm.DB
}

func NewJobApplicationRepository(db *gorm.DB) *JobApplicationRepository {
	return &JobApplicationRepository{db: db}
}

func (r *JobApplicationRepository) Create(ctx context.Context, userID, jobID uint) (*domain.JobApplication, error) {
	m := ApplicationModel{UserID: userID, JobID: jobID}
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return nil, domain.ErrAlreadyApplied
		}
		return nil, err
	}
	if err := r.db.WithContext(ctx).Preload("Job").Preload("Job.User", func(db *gorm.DB) *gorm.DB {
		return db.Select("id", "email")
	}).First(&m, m.ID).Error; err != nil {
		return nil, err
	}
	return applicationModelToDomain(&m), nil
}

func (r *JobApplicationRepository) ListByUser(ctx context.Context, userID uint) ([]domain.JobApplication, error) {
	var rows []ApplicationModel
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Preload("Job").Order("created_at desc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domain.JobApplication, 0, len(rows))
	for i := range rows {
		out = append(out, *applicationModelToDomain(&rows[i]))
	}
	return out, nil
}

func applicationModelToDomain(m *ApplicationModel) *domain.JobApplication {
	app := &domain.JobApplication{
		ID:        m.ID,
		UserID:    m.UserID,
		JobID:     m.JobID,
		CreatedAt: m.CreatedAt,
	}
	if m.Job.ID != 0 {
		j := jobModelToDomain(&m.Job)
		app.Job = &j
	}
	return app
}
