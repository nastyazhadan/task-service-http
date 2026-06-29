package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/google/uuid"

	"github.com/nastyazhadan/task-service/internal/auth"
	domainerrors "github.com/nastyazhadan/task-service/internal/domain/errors"
	"github.com/nastyazhadan/task-service/internal/domain/models"
)

type UserRepository interface {
	Create(ctx context.Context, user models.User) (models.User, error)
	ByEmail(ctx context.Context, email string) (models.User, error)
	ByID(ctx context.Context, id uuid.UUID) (models.User, error)
}

type AuthService struct {
	users  UserRepository
	hasher PasswordHasher
	jwt    *auth.Manager
}

type RegisterInput struct {
	Email    string
	Password string
	Name     string
}

type LoginInput struct {
	Email    string
	Password string
}

type AuthResult struct {
	User        models.User `json:"user"`
	AccessToken string      `json:"access_token"`
}

func NewAuthService(users UserRepository, hasher PasswordHasher, jwt *auth.Manager) *AuthService {
	return &AuthService{users: users, hasher: hasher, jwt: jwt}
}

func (s *AuthService) Register(ctx context.Context, input RegisterInput) (AuthResult, error) {
	const op = "AuthService.Register"

	input.Email = strings.TrimSpace(strings.ToLower(input.Email))
	input.Name = strings.TrimSpace(input.Name)

	if _, err := mail.ParseAddress(input.Email); err != nil {
		return AuthResult{}, fmt.Errorf("%s: %w", op, domainerrors.ErrInvalidInput)
	}
	if len(input.Password) < 8 {
		return AuthResult{}, fmt.Errorf("%s: password must contain at least 8 chars: %w", op, domainerrors.ErrInvalidInput)
	}
	if input.Name == "" {
		return AuthResult{}, fmt.Errorf("%s: empty user name: %w", op, domainerrors.ErrInvalidInput)
	}

	hash, err := s.hasher.Hash(input.Password)
	if err != nil {
		return AuthResult{}, fmt.Errorf("%s: hash password: %w", op, err)
	}

	user, err := s.users.Create(ctx, models.User{
		ID:           uuid.New(),
		Email:        input.Email,
		PasswordHash: hash,
		Name:         input.Name,
	})
	if err != nil {
		return AuthResult{}, fmt.Errorf("%s: %w", op, err)
	}

	token, err := s.jwt.GenerateAccessToken(user.ID)
	if err != nil {
		return AuthResult{}, fmt.Errorf("%s: %w", op, err)
	}

	return AuthResult{User: user, AccessToken: token}, nil
}

func (s *AuthService) Login(ctx context.Context, input LoginInput) (AuthResult, error) {
	const op = "AuthService.Login"

	email := strings.TrimSpace(strings.ToLower(input.Email))
	user, err := s.users.ByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domainerrors.ErrNotFound) {
			return AuthResult{}, fmt.Errorf("%s: %w", op, domainerrors.ErrInvalidCredentials)
		}

		return AuthResult{}, fmt.Errorf("%s: %w", op, err)
	}

	if err = s.hasher.Compare(user.PasswordHash, input.Password); err != nil {
		return AuthResult{}, fmt.Errorf("%s: %w", op, domainerrors.ErrInvalidCredentials)
	}

	token, err := s.jwt.GenerateAccessToken(user.ID)
	if err != nil {
		return AuthResult{}, fmt.Errorf("%s: %w", op, err)
	}

	return AuthResult{User: user, AccessToken: token}, nil
}
