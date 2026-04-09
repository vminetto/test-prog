package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/KUMAKO55229/test-prog/backend/internal/domain"
	uc "github.com/KUMAKO55229/test-prog/backend/internal/usecase"
)

func TestAuth_Register_success(t *testing.T) {
	repo := newFakeUserRepo()
	a := uc.NewAuth(repo, fakeHasher{}, fakeTokens{})
	sess, err := a.Register(context.Background(), uc.RegisterInput{Email: " A@B.C ", Password: "secret12"})
	if err != nil {
		t.Fatal(err)
	}
	if sess.Token != "jwt-a@b.c" {
		t.Fatalf("token: %q", sess.Token)
	}
	if sess.User.Email != "a@b.c" || sess.User.ID != 1 {
		t.Fatalf("user: %+v", sess.User)
	}
}

func TestAuth_Register_weakPassword(t *testing.T) {
	a := uc.NewAuth(newFakeUserRepo(), fakeHasher{}, fakeTokens{})
	_, err := a.Register(context.Background(), uc.RegisterInput{Email: "a@b.c", Password: "12345"})
	if !errors.Is(err, domain.ErrWeakPassword) {
		t.Fatalf("got %v", err)
	}
}

func TestAuth_Register_duplicateEmail(t *testing.T) {
	repo := newFakeUserRepo()
	a := uc.NewAuth(repo, fakeHasher{}, fakeTokens{})
	_, _ = a.Register(context.Background(), uc.RegisterInput{Email: "a@b.c", Password: "secret12"})
	_, err := a.Register(context.Background(), uc.RegisterInput{Email: "a@b.c", Password: "otherpass1"})
	if !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("got %v", err)
	}
}

func TestAuth_Login_success(t *testing.T) {
	repo := newFakeUserRepo()
	a := uc.NewAuth(repo, fakeHasher{}, fakeTokens{})
	_, _ = a.Register(context.Background(), uc.RegisterInput{Email: "a@b.c", Password: "secret12"})
	sess, err := a.Login(context.Background(), uc.LoginInput{Email: "a@b.c", Password: "secret12"})
	if err != nil {
		t.Fatal(err)
	}
	if sess.User.ID != 1 || sess.Token == "" {
		t.Fatalf("sess: %+v", sess)
	}
}

func TestAuth_Login_wrongPassword(t *testing.T) {
	repo := newFakeUserRepo()
	a := uc.NewAuth(repo, fakeHasher{}, fakeTokens{})
	_, _ = a.Register(context.Background(), uc.RegisterInput{Email: "a@b.c", Password: "secret12"})
	_, err := a.Login(context.Background(), uc.LoginInput{Email: "a@b.c", Password: "wrongpass"})
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("got %v", err)
	}
}

func TestAuth_Login_unknownUser(t *testing.T) {
	a := uc.NewAuth(newFakeUserRepo(), fakeHasher{}, fakeTokens{})
	_, err := a.Login(context.Background(), uc.LoginInput{Email: "x@y.z", Password: "whatever1"})
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("got %v", err)
	}
}
