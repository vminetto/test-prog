package service

import (
	"recruitment-api/internal/applications"
	"recruitment-api/internal/applications/dto"
	"recruitment-api/internal/jobs"
	"recruitment-api/pkg/apperr"
)

type applicationService struct {
	repo    applications.Repository
	jobRepo jobs.Repository
}

func New(repo applications.Repository, jobRepo jobs.Repository) applications.Service {
	return &applicationService{repo: repo, jobRepo: jobRepo}
}

func (s *applicationService) Apply(applicantID, jobID uint, req dto.ApplyRequest) (*applications.Application, error) {
	job, err := s.jobRepo.FindByID(jobID)
	if err != nil {
		return nil, apperr.ErrNotFound
	}
	if job.Status != jobs.StatusOpen {
		return nil, apperr.ErrBadRequest
	}
	if job.CreatorID == applicantID {
		return nil, apperr.ErrForbidden
	}

	exists, err := s.repo.ExistsByJobAndApplicant(jobID, applicantID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperr.ErrConflict
	}

	app := &applications.Application{
		JobID:       jobID,
		ApplicantID: applicantID,
		CoverLetter: req.CoverLetter,
		Status:      applications.StatusPending,
	}
	if err := s.repo.Create(app); err != nil {
		return nil, err
	}
	return app, nil
}

func (s *applicationService) GetMine(applicantID uint) ([]applications.Application, error) {
	return s.repo.FindByApplicantID(applicantID)
}

func (s *applicationService) GetByJob(callerID, jobID uint) ([]applications.Application, error) {
	job, err := s.jobRepo.FindByID(jobID)
	if err != nil {
		return nil, apperr.ErrNotFound
	}
	if job.CreatorID != callerID {
		return nil, apperr.ErrForbidden
	}
	return s.repo.FindByJobID(jobID)
}
