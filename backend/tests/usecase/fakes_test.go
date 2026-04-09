package usecase_test

import (
	"context"
	"errors"
	"time"

	"github.com/KUMAKO55229/test-prog/backend/internal/application/ports"
	"github.com/KUMAKO55229/test-prog/backend/internal/domain"
)

type fakeUserRepo struct {
	byEmail map[string]ports.UserCredential
	nextID  uint
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{byEmail: make(map[string]ports.UserCredential)}
}

func (f *fakeUserRepo) Create(ctx context.Context, email, passwordHash string) (*domain.User, error) {
	if _, ok := f.byEmail[email]; ok {
		return nil, domain.ErrEmailTaken
	}
	f.nextID++
	u := ports.UserCredential{ID: f.nextID, Email: email, PasswordHash: passwordHash}
	f.byEmail[email] = u
	return &domain.User{ID: u.ID, Email: u.Email}, nil
}

func (f *fakeUserRepo) FindByEmail(ctx context.Context, email string) (ports.UserCredential, error) {
	u, ok := f.byEmail[email]
	if !ok {
		return ports.UserCredential{}, domain.ErrUserNotFound
	}
	return u, nil
}

type fakeHasher struct{}

func (fakeHasher) Hash(plain string) (string, error) { return "h:" + plain, nil }

func (fakeHasher) Compare(hash, plain string) error {
	if hash != "h:"+plain {
		return errors.New("mismatch")
	}
	return nil
}

type fakeTokens struct{}

func (fakeTokens) Issue(userID uint, email string) (string, error) {
	return "jwt-" + email, nil
}

type fakeJobRepo struct {
	jobs   map[uint]domain.Job
	nextID uint
}

func newFakeJobRepo() *fakeJobRepo {
	return &fakeJobRepo{jobs: make(map[uint]domain.Job)}
}

func (f *fakeJobRepo) Create(ctx context.Context, ownerID uint, title, description string) (*domain.Job, error) {
	f.nextID++
	j := domain.Job{
		ID: f.nextID, Title: title, Description: description, OwnerID: ownerID,
		CreatedAt: time.Unix(0, 0).UTC(),
	}
	f.jobs[j.ID] = j
	return &j, nil
}

func (f *fakeJobRepo) FindByID(ctx context.Context, id uint) (*domain.Job, error) {
	j, ok := f.jobs[id]
	if !ok {
		return nil, domain.ErrJobNotFound
	}
	return &j, nil
}

func (f *fakeJobRepo) Search(ctx context.Context, query string) ([]domain.Job, error) {
	var out []domain.Job
	for _, j := range f.jobs {
		out = append(out, j)
	}
	return out, nil
}

func (f *fakeJobRepo) ListByOwner(ctx context.Context, ownerID uint) ([]domain.Job, error) {
	var out []domain.Job
	for _, j := range f.jobs {
		if j.OwnerID == ownerID {
			out = append(out, j)
		}
	}
	return out, nil
}

type fakeAppRepo struct {
	seen map[appPair]struct{}
	list []domain.JobApplication
}

type appPair struct{ u, j uint }

func newFakeAppRepo() *fakeAppRepo {
	return &fakeAppRepo{seen: make(map[appPair]struct{})}
}

func (f *fakeAppRepo) Create(ctx context.Context, userID, jobID uint) (*domain.JobApplication, error) {
	k := appPair{userID, jobID}
	if _, ok := f.seen[k]; ok {
		return nil, domain.ErrAlreadyApplied
	}
	f.seen[k] = struct{}{}
	app := domain.JobApplication{
		ID:        uint(len(f.list) + 1),
		UserID:    userID,
		JobID:     jobID,
		CreatedAt: time.Unix(0, 0).UTC(),
	}
	f.list = append(f.list, app)
	return &app, nil
}

func (f *fakeAppRepo) ListByUser(ctx context.Context, userID uint) ([]domain.JobApplication, error) {
	var out []domain.JobApplication
	for _, a := range f.list {
		if a.UserID == userID {
			out = append(out, a)
		}
	}
	return out, nil
}
