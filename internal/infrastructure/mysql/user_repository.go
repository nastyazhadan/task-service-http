package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"

	domainerrors "github.com/nastyazhadan/task-service/internal/domain/errors"
	"github.com/nastyazhadan/task-service/internal/domain/models"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user models.User) (models.User, error) {
	const op = "UserRepository.Create"

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO users (id, email, password_hash, name)
		VALUES (?, ?, ?, ?)
	`, user.ID.String(), strings.ToLower(user.Email), user.PasswordHash, user.Name)
	if err != nil {
		var mysqlErr *mysqlDriver.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return models.User{}, fmt.Errorf("%s: %w", op, domainerrors.ErrConflict)
		}

		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	return r.ByID(ctx, user.ID)
}

func (r *UserRepository) ByEmail(ctx context.Context, email string) (models.User, error) {
	return r.scanOne(ctx, `
		SELECT id, email, password_hash, name, created_at
		FROM users
		WHERE email = ?
	`, strings.ToLower(email))
}

func (r *UserRepository) ByID(ctx context.Context, id uuid.UUID) (models.User, error) {
	return r.scanOne(ctx, `
		SELECT id, email, password_hash, name, created_at
		FROM users
		WHERE id = ?
	`, id.String())
}

func (r *UserRepository) scanOne(ctx context.Context, query string, args ...any) (models.User, error) {
	var user models.User

	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Name,
		&user.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, domainerrors.ErrNotFound
	}
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}
