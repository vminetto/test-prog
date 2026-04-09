package persistence

import (
	"time"

	"gorm.io/gorm"
)

// Modelos GORM (detalhe de infraestrutura; não são entidades de domínio).

type UserModel struct {
	ID           uint           `gorm:"primaryKey"`
	Email        string         `gorm:"uniqueIndex;not null"`
	PasswordHash string         `gorm:"not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

func (UserModel) TableName() string { return "users" }

type JobModel struct {
	ID          uint           `gorm:"primaryKey"`
	Title       string         `gorm:"not null"`
	Description string         `gorm:"type:text"`
	UserID      uint           `gorm:"not null;index"`
	User        UserModel      `gorm:"foreignKey:UserID"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

func (JobModel) TableName() string { return "jobs" }

type ApplicationModel struct {
	ID        uint           `gorm:"primaryKey"`
	UserID    uint           `gorm:"not null;uniqueIndex:idx_app_user_job"`
	JobID     uint           `gorm:"not null;uniqueIndex:idx_app_user_job"`
	User      UserModel      `gorm:"foreignKey:UserID"`
	Job       JobModel       `gorm:"foreignKey:JobID"`
	CreatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (ApplicationModel) TableName() string { return "applications" }
