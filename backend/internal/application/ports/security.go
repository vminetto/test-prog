package ports

// PasswordHasher abstrai o algoritmo de hash de senha (ex.: bcrypt).
type PasswordHasher interface {
	Hash(plain string) (string, error)
	Compare(hash, plain string) error
}

// TokenIssuer emite tokens de sessão (ex.: JWT).
type TokenIssuer interface {
	Issue(userID uint, email string) (string, error)
}
