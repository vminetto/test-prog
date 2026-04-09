package httpapi

import (
	"time"

	"github.com/KUMAKO55229/test-prog/backend/internal/domain"
)

type ownerDTO struct {
	ID    uint   `json:"id"`
	Email string `json:"email"`
}

type jobDTO struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	UserID      uint      `json:"user_id"`
	Owner       *ownerDTO `json:"owner,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type jobApplicationDTO struct {
	ID        uint    `json:"id"`
	UserID    uint    `json:"user_id"`
	JobID     uint    `json:"job_id"`
	Job       *jobDTO `json:"job,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func jobToDTO(j domain.Job) jobDTO {
	d := jobDTO{
		ID:          j.ID,
		Title:       j.Title,
		Description: j.Description,
		UserID:      j.OwnerID,
		CreatedAt:   j.CreatedAt,
	}
	if j.OwnerEmail != "" {
		d.Owner = &ownerDTO{ID: j.OwnerID, Email: j.OwnerEmail}
	}
	return d
}

func jobsToDTO(jobs []domain.Job) []jobDTO {
	out := make([]jobDTO, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, jobToDTO(j))
	}
	return out
}

func applicationToDTO(a domain.JobApplication) jobApplicationDTO {
	d := jobApplicationDTO{
		ID:        a.ID,
		UserID:    a.UserID,
		JobID:     a.JobID,
		CreatedAt: a.CreatedAt,
	}
	if a.Job != nil {
		j := jobToDTO(*a.Job)
		d.Job = &j
	}
	return d
}

func applicationsToDTO(apps []domain.JobApplication) []jobApplicationDTO {
	out := make([]jobApplicationDTO, 0, len(apps))
	for _, a := range apps {
		out = append(out, applicationToDTO(a))
	}
	return out
}
