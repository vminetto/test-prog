package persistence

import (
	"context"
	"errors"
	"strings"

	"github.com/KUMAKO55229/test-prog/backend/internal/application/ports"
	"github.com/KUMAKO55229/test-prog/backend/internal/domain"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, email, passwordHash string) (*domain.User, error) {
	m := UserModel{Email: email, PasswordHash: passwordHash}
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return nil, domain.ErrEmailTaken
		}
		return nil, err
	}
	return &domain.User{ID: m.ID, Email: m.Email}, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (ports.UserCredential, error) {
	var m UserModel
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ports.UserCredential{}, domain.ErrUserNotFound
		}
		return ports.UserCredential{}, err
	}
	return ports.UserCredential{ID: m.ID, Email: m.Email, PasswordHash: m.PasswordHash}, nil
}
