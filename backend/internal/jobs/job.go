package jobs

import (
	"recruitment-api/internal/auth"
	"recruitment-api/internal/jobs/dto"
	"time"
)

type Status string

const (
	StatusOpen   Status = "open"
	StatusClosed Status = "closed"
)

type Job struct {
	ID          uint      `gorm:"primaryKey"`
	Title       string    `gorm:"not null"`
	Description string    `gorm:"type:text"`
	Company     string    `gorm:"not null"`
	Location    string
	Salary      float64   `gorm:"default:0"`
	Status      Status    `gorm:"default:'open'"`
	CreatorID   uint      `gorm:"not null;index"`
	Creator     auth.User `gorm:"foreignKey:CreatorID"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Repository interface {
	Create(job *Job) error
	Update(job *Job) error
	Delete(id uint) error
	FindByID(id uint) (*Job, error)
	List(search string, page, pageSize int) ([]Job, int64, error)
	FindByCreatorID(creatorID uint) ([]Job, error)
}

type Service interface {
	Create(creatorID uint, req dto.CreateRequest) (*Job, error)
	Update(callerID, jobID uint, req dto.UpdateRequest) (*Job, error)
	Delete(callerID, jobID uint) error
	GetByID(id uint) (*Job, error)
	List(search string, page, pageSize int) ([]Job, int64, error)
	GetMine(creatorID uint) ([]Job, error)
}
