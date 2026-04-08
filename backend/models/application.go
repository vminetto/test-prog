package models

import "time"

type Application struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null" json:"user_id"`
	JobID     uint      `gorm:"not null" json:"job_id"`
	AppliedAt time.Time `gorm:"autoCreateTime" json:"applied_at"`
}
