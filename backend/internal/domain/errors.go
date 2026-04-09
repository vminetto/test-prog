package domain

import "errors"

var (
	ErrWeakPassword       = errors.New("senha deve ter pelo menos 6 caracteres")
	ErrInvalidCredentials = errors.New("credenciais inválidas")
	ErrEmailTaken         = errors.New("email já cadastrado")
	ErrUserNotFound       = errors.New("usuário não encontrado")
	ErrJobNotFound        = errors.New("vaga não encontrada")
	ErrJobTitleRequired   = errors.New("título é obrigatório")
	ErrCannotApplyOwnJob  = errors.New("não é possível candidatar-se à própria vaga")
	ErrAlreadyApplied     = errors.New("já candidatou a esta vaga")
	ErrInternal           = errors.New("erro interno")
)
