package models

import (
	"time"
)

type Job struct {
	ID          uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Title       string    `json:"title" gorm:"not null"`
	Description string    `json:"description" gorm:"not null"`
	Company     string    `json:"company" gorm:"not null"`
	Location    string    `json:"location"`
	Salary      string    `json:"salary"`
	UserID      uint      `json:"user_id" gorm:"not null"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	User         User          `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Applications []Application `json:"applications,omitempty" gorm:"foreignKey:JobID"`
}
