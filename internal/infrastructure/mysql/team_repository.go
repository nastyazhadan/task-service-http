package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"

	domainerrors "github.com/nastyazhadan/task-service/internal/domain/errors"
	"github.com/nastyazhadan/task-service/internal/domain/models"
)

const dbErrorNumber = 1062

type TeamRepository struct {
	db *sql.DB
}

func NewTeamRepository(db *sql.DB) *TeamRepository {
	return &TeamRepository{db: db}
}

func (r *TeamRepository) Create(ctx context.Context, team models.Team) (models.Team, error) {
	const op = "TeamRepository.Create"

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO teams (id, name, created_by)
		VALUES (?, ?, ?)
	`, team.ID.String(), team.Name, team.CreatedBy.String())
	if err != nil {
		return models.Team{}, fmt.Errorf("%s: %w", op, err)
	}

	return r.byID(ctx, team.ID)
}

func (r *TeamRepository) CreateWithOwner(ctx context.Context, team models.Team, ownerID uuid.UUID) (models.Team, error) {
	const op = "TeamRepository.CreateWithOwner"

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Team{}, fmt.Errorf("%s: begin tx: %w", op, err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO teams (id, name, created_by)
		VALUES (?, ?, ?)
	`, team.ID.String(), team.Name, team.CreatedBy.String())
	if err != nil {
		return models.Team{}, fmt.Errorf("%s: insert team: %w", op, err)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO team_members (team_id, user_id, role)
		VALUES (?, ?, ?)
	`, team.ID.String(), ownerID.String(), models.TeamRoleOwner)
	if err != nil {
		return models.Team{}, fmt.Errorf("%s: insert owner: %w", op, err)
	}

	if err = tx.Commit(); err != nil {
		return models.Team{}, fmt.Errorf("%s: commit tx: %w", op, err)
	}

	return r.byID(ctx, team.ID)
}

func (r *TeamRepository) AddMember(ctx context.Context, member models.TeamMember) error {
	const op = "TeamRepository.AddMember"

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO team_members (team_id, user_id, role)
		VALUES (?, ?, ?)
	`, member.TeamID.String(), member.UserID.String(), member.Role)
	if err != nil {
		var mysqlErr *mysqlDriver.MySQLError

		if errors.As(err, &mysqlErr) && mysqlErr.Number == dbErrorNumber {
			return fmt.Errorf("%s: %w", op, domainerrors.ErrConflict)
		}

		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *TeamRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]models.Team, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.name, t.created_by, t.created_at
		FROM teams t
		JOIN team_members tm ON tm.team_id = t.id
		WHERE tm.user_id = ?
		ORDER BY t.created_at DESC, t.id DESC
	`, userID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	teams := make([]models.Team, 0)
	for rows.Next() {
		var team models.Team
		if err = rows.Scan(&team.ID, &team.Name, &team.CreatedBy, &team.CreatedAt); err != nil {
			return nil, err
		}

		teams = append(teams, team)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return teams, nil
}

func (r *TeamRepository) GetMemberRole(ctx context.Context, teamID, userID uuid.UUID) (models.TeamRole, error) {
	var role models.TeamRole

	err := r.db.QueryRowContext(ctx, `
		SELECT role
		FROM team_members
		WHERE team_id = ? AND user_id = ?
	`, teamID.String(), userID.String()).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domainerrors.ErrNotFound
	}
	if err != nil {
		return "", err
	}

	return role, nil
}

func (r *TeamRepository) IsMember(ctx context.Context, teamID, userID uuid.UUID) (bool, error) {
	var exists bool

	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM team_members
			WHERE team_id = ? AND user_id = ?
		)
	`, teamID.String(), userID.String()).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func (r *TeamRepository) byID(ctx context.Context, id uuid.UUID) (models.Team, error) {
	var team models.Team

	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, created_by, created_at
		FROM teams
		WHERE id = ?
	`, id.String()).Scan(&team.ID, &team.Name, &team.CreatedBy, &team.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Team{}, domainerrors.ErrNotFound
	}
	if err != nil {
		return models.Team{}, err
	}

	return team, nil
}
