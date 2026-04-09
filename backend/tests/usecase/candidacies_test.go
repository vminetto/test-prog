package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/KUMAKO55229/test-prog/backend/internal/domain"
	uc "github.com/KUMAKO55229/test-prog/backend/internal/usecase"
)

func TestCandidacies_cannotApplyOwnJob(t *testing.T) {
	jobs := newFakeJobRepo()
	_, _ = jobs.Create(context.Background(), 5, "mine", "")
	c := uc.NewCandidacies(jobs, newFakeAppRepo())
	_, err := c.Apply(context.Background(), uc.ApplyInput{UserID: 5, JobID: 1})
	if !errors.Is(err, domain.ErrCannotApplyOwnJob) {
		t.Fatalf("got %v", err)
	}
}

func TestCandidacies_applySuccess(t *testing.T) {
	jobs := newFakeJobRepo()
	_, _ = jobs.Create(context.Background(), 1, "other", "")
	c := uc.NewCandidacies(jobs, newFakeAppRepo())
	app, err := c.Apply(context.Background(), uc.ApplyInput{UserID: 2, JobID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if app.UserID != 2 || app.JobID != 1 {
		t.Fatalf("%+v", app)
	}
}

func TestCandidacies_duplicateApply(t *testing.T) {
	jobs := newFakeJobRepo()
	_, _ = jobs.Create(context.Background(), 1, "other", "")
	apps := newFakeAppRepo()
	c := uc.NewCandidacies(jobs, apps)
	_, _ = c.Apply(context.Background(), uc.ApplyInput{UserID: 2, JobID: 1})
	_, err := c.Apply(context.Background(), uc.ApplyInput{UserID: 2, JobID: 1})
	if !errors.Is(err, domain.ErrAlreadyApplied) {
		t.Fatalf("got %v", err)
	}
}

func TestCandidacies_jobNotFound(t *testing.T) {
	c := uc.NewCandidacies(newFakeJobRepo(), newFakeAppRepo())
	_, err := c.Apply(context.Background(), uc.ApplyInput{UserID: 2, JobID: 99})
	if !errors.Is(err, domain.ErrJobNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestCandidacies_ListMine(t *testing.T) {
	jobs := newFakeJobRepo()
	_, _ = jobs.Create(context.Background(), 1, "x", "")
	apps := newFakeAppRepo()
	c := uc.NewCandidacies(jobs, apps)
	_, _ = c.Apply(context.Background(), uc.ApplyInput{UserID: 2, JobID: 1})
	got, err := c.ListMine(context.Background(), uc.ListMyApplicationsInput{UserID: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].JobID != 1 {
		t.Fatalf("%+v", got)
	}
}
