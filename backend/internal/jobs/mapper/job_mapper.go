package mapper

import (
	"recruitment-api/internal/jobs"
	"recruitment-api/internal/jobs/dto"
)

func ToResponse(j jobs.Job) dto.JobResponse {
	return dto.JobResponse{
		ID:          j.ID,
		Title:       j.Title,
		Description: j.Description,
		Company:     j.Company,
		Location:    j.Location,
		Salary:      j.Salary,
		Status:      string(j.Status),
		CreatorID:   j.CreatorID,
		CreatedAt:   j.CreatedAt,
	}
}

func ToResponseList(list []jobs.Job) []dto.JobResponse {
	out := make([]dto.JobResponse, len(list))
	for i, j := range list {
		out[i] = ToResponse(j)
	}
	return out
}
