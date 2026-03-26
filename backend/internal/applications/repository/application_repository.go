package repository

import (
	"recruitment-api/internal/applications"

	"gorm.io/gorm"
)

type applicationRepository struct {
	db *gorm.DB
}

func New(db *gorm.DB) applications.Repository {
	return &applicationRepository{db: db}
}

func (r *applicationRepository) Create(app *applications.Application) error {
	return r.db.Create(app).Error
}

func (r *applicationRepository) FindByJobID(jobID uint) ([]applications.Application, error) {
	var list []applications.Application
	if err := r.db.Preload("Applicant").Where("job_id = ?", jobID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *applicationRepository) FindByApplicantID(applicantID uint) ([]applications.Application, error) {
	var list []applications.Application
	if err := r.db.Preload("Job").Where("applicant_id = ?", applicantID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *applicationRepository) ExistsByJobAndApplicant(jobID, applicantID uint) (bool, error) {
	var count int64
	err := r.db.Model(&applications.Application{}).
		Where("job_id = ? AND applicant_id = ?", jobID, applicantID).
		Count(&count).Error
	return count > 0, err
}
