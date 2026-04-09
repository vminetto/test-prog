package domain

import "time"

// Job é a vaga no domínio (independente de ORM ou JSON).
type Job struct {
	ID          uint
	Title       string
	Description string
	OwnerID     uint
	OwnerEmail  string
	CreatedAt   time.Time
}
