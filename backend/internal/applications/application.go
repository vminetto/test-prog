package applications

import (
	"recruitment-api/internal/applications/dto"
	"recruitment-api/internal/auth"
	"recruitment-api/internal/jobs"
	"time"
)

type Status string

const (
	StatusPending  Status = "pending"
	StatusReviewed Status = "reviewed"
	StatusRejected Status = "rejected"
)

type Application struct {
	ID          uint      `gorm:"primaryKey"`
	JobID       uint      `gorm:"not null;index"`
	Job         jobs.Job  `gorm:"foreignKey:JobID;constraint:OnDelete:CASCADE"`
	ApplicantID uint      `gorm:"not null;index"`
	Applicant   auth.User `gorm:"foreignKey:ApplicantID"`
	CoverLetter string    `gorm:"type:text"`
	Status      Status    `gorm:"default:'pending'"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Repository interface {
	Create(app *Application) error
	FindByJobID(jobID uint) ([]Application, error)
	FindByApplicantID(applicantID uint) ([]Application, error)
	ExistsByJobAndApplicant(jobID, applicantID uint) (bool, error)
}

type Service interface {
	Apply(applicantID, jobID uint, req dto.ApplyRequest) (*Application, error)
	GetMine(applicantID uint) ([]Application, error)
	GetByJob(callerID, jobID uint) ([]Application, error)
}
