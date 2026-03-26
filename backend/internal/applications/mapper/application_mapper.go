package mapper

import (
	"recruitment-api/internal/applications"
	appsdto "recruitment-api/internal/applications/dto"
	"recruitment-api/internal/jobs/mapper"
)

func ToResponse(a applications.Application) appsdto.ApplicationResponse {
	return appsdto.ApplicationResponse{
		ID:          a.ID,
		JobID:       a.JobID,
		Job:         mapper.ToResponse(a.Job),
		ApplicantID: a.ApplicantID,
		CoverLetter: a.CoverLetter,
		Status:      string(a.Status),
		CreatedAt:   a.CreatedAt,
	}
}

func ToResponseList(list []applications.Application) []appsdto.ApplicationResponse {
	out := make([]appsdto.ApplicationResponse, len(list))
	for i, a := range list {
		out[i] = ToResponse(a)
	}
	return out
}
