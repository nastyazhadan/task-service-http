package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	domainerrors "github.com/nastyazhadan/task-service/internal/domain/errors"
	"github.com/nastyazhadan/task-service/internal/domain/models"
)

type TaskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(ctx context.Context, task models.Task) (models.Task, error) {
	const op = "TaskRepository.Create"

	var doneAt any
	if task.Status == models.TaskStatusDone {
		doneAt = time.Now().UTC()
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO tasks (id, team_id, title, description, status, assignee_id, created_by, done_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, task.ID.String(), task.TeamID.String(), task.Title, task.Description, task.Status, uuidPtrValue(task.AssigneeID), task.CreatedBy.String(), doneAt)
	if err != nil {
		return models.Task{}, fmt.Errorf("%s: %w", op, err)
	}

	return r.ByID(ctx, task.ID)
}

func (r *TaskRepository) ByID(ctx context.Context, id uuid.UUID) (models.Task, error) {
	task, err := scanTask(r.db.QueryRowContext(ctx, `
		SELECT id, team_id, title, description, status, assignee_id, created_by, done_at, created_at, updated_at
		FROM tasks
		WHERE id = ?
	`, id.String()))
	if errors.Is(err, sql.ErrNoRows) {
		return models.Task{}, domainerrors.ErrNotFound
	}
	if err != nil {
		return models.Task{}, err
	}

	return task, nil
}

func (r *TaskRepository) List(ctx context.Context, filter models.TaskFilter) ([]models.Task, error) {
	query := strings.Builder{}
	args := make([]any, 0, 5)

	query.WriteString(`
		SELECT id, team_id, title, description, status, assignee_id, created_by, done_at, created_at, updated_at
		FROM tasks
		WHERE team_id = ?
	`)
	args = append(args, filter.TeamID.String())

	if filter.Status != nil {
		query.WriteString(" AND status = ?")
		args = append(args, *filter.Status)
	}
	if filter.AssigneeID != nil {
		query.WriteString(" AND assignee_id = ?")
		args = append(args, filter.AssigneeID.String())
	}

	query.WriteString(" ORDER BY updated_at DESC, id DESC LIMIT ? OFFSET ?")
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]models.Task, 0)
	for rows.Next() {
		task, scanError := scanTask(rows)
		if scanError != nil {
			return nil, scanError
		}

		result = append(result, task)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (r *TaskRepository) Update(ctx context.Context, id uuid.UUID, patch models.TaskPatch) (models.Task, error) {
	const op = "TaskRepository.Update"

	setParts := make([]string, 0, 7)
	args := make([]any, 0, 8)

	if patch.Title != nil {
		setParts = append(setParts, "title = ?")
		args = append(args, strings.TrimSpace(*patch.Title))
	}
	if patch.Description != nil {
		setParts = append(setParts, "description = ?")
		args = append(args, *patch.Description)
	}
	if patch.Status != nil {
		setParts = append(setParts, "status = ?")
		args = append(args, *patch.Status)

		if *patch.Status == models.TaskStatusDone {
			setParts = append(setParts, "done_at = COALESCE(done_at, UTC_TIMESTAMP())")
		} else {
			setParts = append(setParts, "done_at = NULL")
		}
	}
	if patch.AssigneeID != nil {
		setParts = append(setParts, "assignee_id = ?")
		args = append(args, patch.AssigneeID.String())
	}

	if len(setParts) == 0 {
		return r.ByID(ctx, id)
	}

	setParts = append(setParts, "updated_at = UTC_TIMESTAMP()")
	args = append(args, id.String())

	query := fmt.Sprintf("UPDATE tasks SET %s WHERE id = ?", strings.Join(setParts, ", "))
	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return models.Task{}, fmt.Errorf("%s: %w", op, err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return models.Task{}, fmt.Errorf("%s: rows affected: %w", op, err)
	}
	if affected == 0 {
		return models.Task{}, fmt.Errorf("%s: %w", op, domainerrors.ErrNotFound)
	}

	return r.ByID(ctx, id)
}

func (r *TaskRepository) AddHistory(ctx context.Context, records []models.TaskHistory) error {
	if len(records) == 0 {
		return nil
	}

	query := strings.Builder{}
	args := make([]any, 0, len(records)*6)
	query.WriteString("INSERT INTO task_history (id, task_id, changed_by, field_name, old_value, new_value) VALUES ")

	for i, record := range records {
		if i > 0 {
			query.WriteString(",")
		}

		id := record.ID
		if id == uuid.Nil {
			id = uuid.New()
		}

		query.WriteString("(?, ?, ?, ?, ?, ?)")
		args = append(args, id.String(), record.TaskID.String(), record.ChangedBy.String(), record.FieldName, record.OldValue, record.NewValue)
	}

	_, err := r.db.ExecContext(ctx, query.String(), args...)
	return err
}

func (r *TaskRepository) History(ctx context.Context, taskID uuid.UUID) ([]models.TaskHistory, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, task_id, changed_by, field_name, old_value, new_value, created_at
		FROM task_history
		WHERE task_id = ?
		ORDER BY created_at DESC, id DESC
	`, taskID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.TaskHistory, 0)
	for rows.Next() {
		var item models.TaskHistory
		if err = rows.Scan(&item.ID, &item.TaskID, &item.ChangedBy, &item.FieldName, &item.OldValue, &item.NewValue, &item.CreatedAt); err != nil {
			return nil, err
		}

		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (models.Task, error) {
	var task models.Task
	var description sql.NullString
	var assigneeID sql.NullString
	var doneAt sql.NullTime

	err := scanner.Scan(
		&task.ID,
		&task.TeamID,
		&task.Title,
		&description,
		&task.Status,
		&assigneeID,
		&task.CreatedBy,
		&doneAt,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		return models.Task{}, err
	}

	if description.Valid {
		task.Description = &description.String
	}
	if assigneeID.Valid {
		parsed, parseError := uuid.Parse(assigneeID.String)
		if parseError != nil {
			return models.Task{}, parseError
		}

		task.AssigneeID = &parsed
	}
	if doneAt.Valid {
		task.DoneAt = &doneAt.Time
	}

	return task, nil
}

func uuidPtrValue(id *uuid.UUID) any {
	if id == nil {
		return nil
	}

	return id.String()
}
