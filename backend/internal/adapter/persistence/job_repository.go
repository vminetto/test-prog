package persistence

import (
	"context"
	"errors"
	"strings"

	"github.com/KUMAKO55229/test-prog/backend/internal/domain"
	"gorm.io/gorm"
)

type JobRepository struct {
	db *gorm.DB
}

func NewJobRepository(db *gorm.DB) *JobRepository {
	return &JobRepository{db: db}
}

func jobModelToDomain(m *JobModel) domain.Job {
	j := domain.Job{
		ID:          m.ID,
		Title:       m.Title,
		Description: m.Description,
		OwnerID:     m.UserID,
		CreatedAt:   m.CreatedAt,
	}
	if m.User.ID != 0 {
		j.OwnerEmail = m.User.Email
	}
	return j
}

func (r *JobRepository) Create(ctx context.Context, ownerID uint, title, description string) (*domain.Job, error) {
	m := JobModel{Title: title, Description: description, UserID: ownerID}
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return nil, err
	}
	return &domain.Job{
		ID: m.ID, Title: m.Title, Description: m.Description, OwnerID: m.UserID, CreatedAt: m.CreatedAt,
	}, nil
}

func (r *JobRepository) FindByID(ctx context.Context, id uint) (*domain.Job, error) {
	var m JobModel
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrJobNotFound
		}
		return nil, err
	}
	return &domain.Job{
		ID: m.ID, Title: m.Title, Description: m.Description, OwnerID: m.UserID, CreatedAt: m.CreatedAt,
	}, nil
}

func (r *JobRepository) Search(ctx context.Context, query string) ([]domain.Job, error) {
	tx := r.db.WithContext(ctx).Model(&JobModel{}).Order("created_at desc").Preload("User", func(db *gorm.DB) *gorm.DB {
		return db.Select("id", "email")
	})
	if q := strings.TrimSpace(query); q != "" {
		pattern := "%" + strings.ToLower(q) + "%"
		tx = tx.Where("LOWER(title) LIKE ? OR LOWER(description) LIKE ?", pattern, pattern)
	}
	var rows []JobModel
	if err := tx.Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domain.Job, 0, len(rows))
	for i := range rows {
		out = append(out, jobModelToDomain(&rows[i]))
	}
	return out, nil
}

func (r *JobRepository) ListByOwner(ctx context.Context, ownerID uint) ([]domain.Job, error) {
	var rows []JobModel
	if err := r.db.WithContext(ctx).Where("user_id = ?", ownerID).Order("created_at desc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domain.Job, 0, len(rows))
	for i := range rows {
		out = append(out, jobModelToDomain(&rows[i]))
	}
	return out, nil
}
