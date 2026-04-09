package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/KUMAKO55229/test-prog/backend/internal/domain"
	uc "github.com/KUMAKO55229/test-prog/backend/internal/usecase"
)

func TestJobs_Create_requiresTitle(t *testing.T) {
	j := uc.NewJobs(newFakeJobRepo())
	_, err := j.Create(context.Background(), uc.CreateJobInput{OwnerID: 1, Title: "  ", Description: "x"})
	if !errors.Is(err, domain.ErrJobTitleRequired) {
		t.Fatalf("got %v", err)
	}
}

func TestJobs_Create_success(t *testing.T) {
	repo := newFakeJobRepo()
	j := uc.NewJobs(repo)
	job, err := j.Create(context.Background(), uc.CreateJobInput{OwnerID: 7, Title: " Dev ", Description: " Go "})
	if err != nil {
		t.Fatal(err)
	}
	if job.Title != "Dev" || job.Description != "Go" || job.OwnerID != 7 {
		t.Fatalf("%+v", job)
	}
}

func TestJobs_ListMine(t *testing.T) {
	repo := newFakeJobRepo()
	j := uc.NewJobs(repo)
	_, _ = j.Create(context.Background(), uc.CreateJobInput{OwnerID: 1, Title: "A"})
	_, _ = j.Create(context.Background(), uc.CreateJobInput{OwnerID: 2, Title: "B"})
	list, err := j.ListMine(context.Background(), uc.ListMyJobsInput{OwnerID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Title != "A" {
		t.Fatalf("%+v", list)
	}
}
