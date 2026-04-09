package domain

import "time"

// JobApplication é a candidatura de um usuário a uma vaga.
type JobApplication struct {
	ID        uint
	UserID    uint
	JobID     uint
	Job       *Job
	CreatedAt time.Time
}
