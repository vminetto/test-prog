package models

import (
	"time"
)

type ApplicationStatus string

const (
	StatusPending  ApplicationStatus = "pending"
	StatusReviewed ApplicationStatus = "reviewed"
	StatusAccepted ApplicationStatus = "accepted"
	StatusRejected ApplicationStatus = "rejected"
)

type Application struct {
	ID        uint              `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID    uint              `json:"user_id" gorm:"not null"`
	JobID     uint              `json:"job_id" gorm:"not null"`
	Status    ApplicationStatus `json:"status" gorm:"default:'pending'"`
	Message   string            `json:"message"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`

	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Job  Job  `json:"job,omitempty" gorm:"foreignKey:JobID"`
}
