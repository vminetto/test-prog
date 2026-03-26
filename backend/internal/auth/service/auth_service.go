package service

import (
	"errors"
	"recruitment-api/internal/auth"
	"recruitment-api/internal/auth/dto"
	"recruitment-api/pkg/apperr"
	"recruitment-api/pkg/config"
	jwtpkg "recruitment-api/pkg/jwt"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type authService struct {
	repo auth.Repository
	cfg  *config.Config
}

func New(repo auth.Repository, cfg *config.Config) auth.Service {
	return &authService{repo: repo, cfg: cfg}
}

func (s *authService) Register(req dto.RegisterRequest) (*dto.LoginResponse, error) {
	req.Email = strings.ToLower(req.Email)

	existing, err := s.repo.FindByEmail(req.Email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, apperr.ErrConflict
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &auth.User{Email: req.Email, PasswordHash: string(hash)}
	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	return s.tokenResponse(user)
}

func (s *authService) Login(req dto.LoginRequest) (*dto.LoginResponse, error) {
	req.Email = strings.ToLower(req.Email)
	user, err := s.repo.FindByEmail(req.Email)
	if err != nil {
		return nil, apperr.ErrBadRequest
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, apperr.ErrBadRequest
	}
	return s.tokenResponse(user)
}

func (s *authService) GetByID(id uint) (*dto.UserDTO, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperr.ErrNotFound
	}
	return &dto.UserDTO{ID: user.ID, Email: user.Email}, nil
}

func (s *authService) tokenResponse(user *auth.User) (*dto.LoginResponse, error) {
	token, err := jwtpkg.GenerateToken(user.ID, s.cfg.JWTSecret, s.cfg.JWTTTLHours)
	if err != nil {
		return nil, err
	}
	return &dto.LoginResponse{
		Token: token,
		User:  dto.UserDTO{ID: user.ID, Email: user.Email},
	}, nil
}
