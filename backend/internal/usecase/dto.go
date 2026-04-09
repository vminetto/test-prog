package usecase

import "github.com/KUMAKO55229/test-prog/backend/internal/domain"

// Entradas e saídas explícitas dos casos de uso (API interna da aplicação).

type RegisterInput struct {
	Email    string
	Password string
}

type LoginInput struct {
	Email    string
	Password string
}

// AuthSession resultado de login/registro (token + usuário autenticado).
type AuthSession struct {
	Token string
	User  domain.User
}

type CreateJobInput struct {
	OwnerID     uint
	Title       string
	Description string
}

type SearchJobsInput struct {
	Query string
}

type ListMyJobsInput struct {
	OwnerID uint
}

type ApplyInput struct {
	UserID uint
	JobID  uint
}

type ListMyApplicationsInput struct {
	UserID uint
}
