package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/nastyazhadan/task-service/internal/auth"
	domainerrors "github.com/nastyazhadan/task-service/internal/domain/errors"
	"github.com/nastyazhadan/task-service/internal/domain/models"
	"github.com/nastyazhadan/task-service/internal/service/mock"
)

func TestAuthService_RegisterSuccess(t *testing.T) {
	users := &mock.UserRepoMock{}
	hasher := &mock.PasswordHasherMock{PasswordHash: "hash"}
	jwtManager := auth.NewManager("secret", time.Hour)
	service := NewAuthService(users, hasher, jwtManager)

	result, err := service.Register(context.Background(), RegisterInput{
		Email:    "USER@Example.com",
		Password: "password123",
		Name:     "User",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.User.ID == uuid.Nil {
		t.Fatalf("expected generated user id")
	}
	if result.User.Email != "user@example.com" {
		t.Fatalf("expected normalized email, got %s", result.User.Email)
	}
	if result.AccessToken == "" {
		t.Fatalf("expected access token")
	}
}

func TestAuthService_RegisterRejectsWeakPassword(t *testing.T) {
	service := NewAuthService(&mock.UserRepoMock{}, &mock.PasswordHasherMock{}, auth.NewManager("secret", time.Hour))

	_, err := service.Register(context.Background(), RegisterInput{
		Email:    "user@example.com",
		Password: "short",
		Name:     "User",
	})
	if !errors.Is(err, domainerrors.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestAuthService_RegisterRejectsInvalidEmail(t *testing.T) {
	service := NewAuthService(&mock.UserRepoMock{}, &mock.PasswordHasherMock{}, auth.NewManager("secret", time.Hour))

	_, err := service.Register(context.Background(), RegisterInput{
		Email:    "bad-email",
		Password: "password123",
		Name:     "User",
	})
	if !errors.Is(err, domainerrors.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestAuthService_LoginSuccess(t *testing.T) {
	userID := uuid.New()
	users := &mock.UserRepoMock{UsersByEmail: map[string]models.User{
		"user@example.com": {
			ID:           userID,
			Email:        "user@example.com",
			Name:         "User",
			PasswordHash: "hash",
		},
	}}
	hasher := &mock.PasswordHasherMock{}
	service := NewAuthService(users, hasher, auth.NewManager("secret", time.Hour))

	result, err := service.Login(context.Background(), LoginInput{
		Email:    "USER@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.User.ID != userID {
		t.Fatalf("unexpected user id: %s", result.User.ID)
	}
	if result.AccessToken == "" {
		t.Fatalf("expected access token")
	}
}

func TestAuthService_LoginInvalidCredentials(t *testing.T) {
	users := &mock.UserRepoMock{UsersByEmail: map[string]models.User{
		"user@example.com": {
			ID:           uuid.New(),
			Email:        "user@example.com",
			Name:         "User",
			PasswordHash: "hash",
		},
	}}
	hasher := &mock.PasswordHasherMock{CompareErr: errors.New("invalid password")}
	service := NewAuthService(users, hasher, auth.NewManager("secret", time.Hour))

	_, err := service.Login(context.Background(), LoginInput{
		Email:    "user@example.com",
		Password: "wrong",
	})
	if !errors.Is(err, domainerrors.ErrInvalidCredentials) {
		t.Fatalf("expected invalid credentials, got %v", err)
	}
}
