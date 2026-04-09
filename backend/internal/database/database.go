package database

import (
	"github.com/KUMAKO55229/test-prog/backend/internal/adapter/persistence"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Open(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&persistence.UserModel{},
		&persistence.JobModel{},
		&persistence.ApplicationModel{},
	)
}
