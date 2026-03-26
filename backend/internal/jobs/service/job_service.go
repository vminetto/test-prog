package service

import (
	"recruitment-api/internal/jobs"
	"recruitment-api/internal/jobs/dto"
	"recruitment-api/pkg/apperr"
)

type jobService struct {
	repo jobs.Repository
}

func New(repo jobs.Repository) jobs.Service {
	return &jobService{repo: repo}
}

func (s *jobService) Create(creatorID uint, req dto.CreateRequest) (*jobs.Job, error) {
	job := &jobs.Job{
		Title:       req.Title,
		Description: req.Description,
		Company:     req.Company,
		Location:    req.Location,
		Salary:      req.Salary,
		CreatorID:   creatorID,
		Status:      jobs.StatusOpen,
	}
	if err := s.repo.Create(job); err != nil {
		return nil, err
	}
	return job, nil
}

func (s *jobService) Update(callerID, jobID uint, req dto.UpdateRequest) (*jobs.Job, error) {
	job, err := s.repo.FindByID(jobID)
	if err != nil {
		return nil, apperr.ErrNotFound
	}
	if job.CreatorID != callerID {
		return nil, apperr.ErrForbidden
	}

	if req.Title != nil {
		job.Title = *req.Title
	}
	if req.Description != nil {
		job.Description = *req.Description
	}
	if req.Company != nil {
		job.Company = *req.Company
	}
	if req.Location != nil {
		job.Location = *req.Location
	}
	if req.Salary != nil {
		job.Salary = *req.Salary
	}
	if req.Status != nil {
		job.Status = jobs.Status(*req.Status)
	}

	if err := s.repo.Update(job); err != nil {
		return nil, err
	}
	return job, nil
}

func (s *jobService) Delete(callerID, jobID uint) error {
	job, err := s.repo.FindByID(jobID)
	if err != nil {
		return apperr.ErrNotFound
	}
	if job.CreatorID != callerID {
		return apperr.ErrForbidden
	}
	return s.repo.Delete(jobID)
}

func (s *jobService) GetByID(id uint) (*jobs.Job, error) {
	job, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperr.ErrNotFound
	}
	return job, nil
}

func (s *jobService) List(search string, page, pageSize int) ([]jobs.Job, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 1000 {
		pageSize = 100
	}
	return s.repo.List(search, page, pageSize)
}

func (s *jobService) GetMine(creatorID uint) ([]jobs.Job, error) {
	return s.repo.FindByCreatorID(creatorID)
}
