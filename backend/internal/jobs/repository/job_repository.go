package repository

import (
	"recruitment-api/internal/jobs"

	"gorm.io/gorm"
)

type jobRepository struct {
	db *gorm.DB
}

func New(db *gorm.DB) jobs.Repository {
	return &jobRepository{db: db}
}

func (r *jobRepository) Create(job *jobs.Job) error {
	return r.db.Create(job).Error
}

func (r *jobRepository) Update(job *jobs.Job) error {
	return r.db.Save(job).Error
}

func (r *jobRepository) Delete(id uint) error {
	return r.db.Delete(&jobs.Job{}, id).Error
}

func (r *jobRepository) FindByID(id uint) (*jobs.Job, error) {
	var job jobs.Job
	if err := r.db.Preload("Creator").First(&job, id).Error; err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *jobRepository) List(search string, page, pageSize int) ([]jobs.Job, int64, error) {
	var list []jobs.Job
	var total int64

	query := r.db.Model(&jobs.Job{}).Preload("Creator")
	if search != "" {
		like := "%" + search + "%"
		query = query.Where("title ILIKE ? OR company ILIKE ? OR location ILIKE ?", like, like, like)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (r *jobRepository) FindByCreatorID(creatorID uint) ([]jobs.Job, error) {
	var list []jobs.Job
	if err := r.db.Where("creator_id = ?", creatorID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
