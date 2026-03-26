package dto

import (
	jobsdto "recruitment-api/internal/jobs/dto"
	"time"
)

type ApplicationResponse struct {
	ID          uint                `json:"id"`
	JobID       uint                `json:"job_id"`
	Job         jobsdto.JobResponse `json:"job"`
	ApplicantID uint                `json:"applicant_id"`
	CoverLetter string              `json:"cover_letter"`
	Status      string              `json:"status"`
	CreatedAt   time.Time           `json:"created_at"`
}
