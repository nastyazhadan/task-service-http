package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	domainerrors "github.com/nastyazhadan/task-service/internal/domain/errors"
	"github.com/nastyazhadan/task-service/internal/domain/models"
)

type TaskRepository interface {
	Create(ctx context.Context, task models.Task) (models.Task, error)
	ByID(ctx context.Context, id uuid.UUID) (models.Task, error)
	List(ctx context.Context, filter models.TaskFilter) ([]models.Task, error)
	Update(ctx context.Context, id uuid.UUID, patch models.TaskPatch) (models.Task, error)
	AddHistory(ctx context.Context, records []models.TaskHistory) error
	History(ctx context.Context, taskID uuid.UUID) ([]models.TaskHistory, error)
}

type TaskCache interface {
	GetTeamTasks(ctx context.Context, teamID uuid.UUID, limit, offset int) ([]models.Task, error)
	SetTeamTasks(ctx context.Context, teamID uuid.UUID, limit, offset int, tasks []models.Task) error
	DeleteTeamTasks(ctx context.Context, teamID uuid.UUID) error
}

type TaskService struct {
	tasks TaskRepository
	teams TeamRepository
	cache TaskCache
}

type CreateTaskInput struct {
	TeamID      uuid.UUID
	Title       string
	Description *string
	Status      models.TaskStatus
	AssigneeID  *uuid.UUID
}

type UpdateTaskInput struct {
	TaskID      uuid.UUID
	RequesterID uuid.UUID
	Patch       models.TaskPatch
}

func NewTaskService(tasks TaskRepository, teams TeamRepository, cache TaskCache) *TaskService {
	return &TaskService{tasks: tasks, teams: teams, cache: cache}
}

func (s *TaskService) CreateTask(ctx context.Context, userID uuid.UUID, input CreateTaskInput) (models.Task, error) {
	const op = "TaskService.CreateTask"

	input = normalizeCreateTaskInput(input)
	if err := validateCreateTaskInput(input); err != nil {
		return models.Task{}, fmt.Errorf("%s: %w", op, err)
	}

	isMember, err := s.teams.IsMember(ctx, input.TeamID, userID)
	if err != nil {
		return models.Task{}, fmt.Errorf("%s: check requester membership: %w", op, err)
	}
	if !isMember {
		return models.Task{}, fmt.Errorf("%s: %w", op, domainerrors.ErrForbidden)
	}

	if input.AssigneeID != nil {
		ok, err := s.teams.IsMember(ctx, input.TeamID, *input.AssigneeID)
		if err != nil {
			return models.Task{}, fmt.Errorf("%s: check assignee membership: %w", op, err)
		}
		if !ok {
			return models.Task{}, fmt.Errorf("%s: assignee is not a team member: %w", op, domainerrors.ErrInvalidInput)
		}
	}

	created, err := s.tasks.Create(ctx, models.Task{
		ID:          uuid.New(),
		TeamID:      input.TeamID,
		Title:       strings.TrimSpace(input.Title),
		Description: input.Description,
		Status:      input.Status,
		AssigneeID:  input.AssigneeID,
		CreatedBy:   userID,
	})
	if err != nil {
		return models.Task{}, fmt.Errorf("%s: %w", op, err)
	}

	_ = s.tasks.AddHistory(ctx, []models.TaskHistory{
		{TaskID: created.ID, ChangedBy: userID, FieldName: "created", NewValue: strPtr("task created")},
	})
	_ = s.cache.DeleteTeamTasks(ctx, input.TeamID)

	return created, nil
}

func (s *TaskService) ListTasks(ctx context.Context, userID uuid.UUID, filter models.TaskFilter) ([]models.Task, error) {
	const op = "TaskService.ListTasks"

	if filter.TeamID == uuid.Nil {
		return nil, fmt.Errorf("%s: team_id is required: %w", op, domainerrors.ErrInvalidInput)
	}
	filter.Limit, filter.Offset = normalizePagination(filter.Limit, filter.Offset)

	ok, err := s.teams.IsMember(ctx, filter.TeamID, userID)
	if err != nil {
		return nil, fmt.Errorf("%s: check membership: %w", op, err)
	}
	if !ok {
		return nil, fmt.Errorf("%s: %w", op, domainerrors.ErrForbidden)
	}

	if filter.Status == nil && filter.AssigneeID == nil {
		cached, err := s.cache.GetTeamTasks(ctx, filter.TeamID, filter.Limit, filter.Offset)
		if err == nil {
			return cached, nil
		}
		if !errors.Is(err, domainerrors.ErrCacheNotFound) {
			_ = err
		}
	}

	result, err := s.tasks.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if filter.Status == nil && filter.AssigneeID == nil {
		_ = s.cache.SetTeamTasks(ctx, filter.TeamID, filter.Limit, filter.Offset, result)
	}

	return result, nil
}

func (s *TaskService) UpdateTask(ctx context.Context, input UpdateTaskInput) (models.Task, error) {
	const op = "TaskService.UpdateTask"

	oldTask, err := s.tasks.ByID(ctx, input.TaskID)
	if err != nil {
		return models.Task{}, fmt.Errorf("%s: %w", op, err)
	}

	role, err := s.teams.GetMemberRole(ctx, oldTask.TeamID, input.RequesterID)
	if err != nil {
		if errors.Is(err, domainerrors.ErrNotFound) {
			return models.Task{}, fmt.Errorf("%s: %w", op, domainerrors.ErrForbidden)
		}

		return models.Task{}, fmt.Errorf("%s: %w", op, err)
	}

	canUpdateAny := role == models.TeamRoleOwner || role == models.TeamRoleAdmin
	isAuthor := oldTask.CreatedBy == input.RequesterID
	isAssignee := oldTask.AssigneeID != nil && *oldTask.AssigneeID == input.RequesterID
	if !canUpdateAny && !isAuthor && !isAssignee {
		return models.Task{}, fmt.Errorf("%s: %w", op, domainerrors.ErrForbidden)
	}

	if err = validateTaskPatch(input.Patch); err != nil {
		return models.Task{}, fmt.Errorf("%s: %w", op, err)
	}

	if input.Patch.AssigneeID != nil {
		ok, err := s.teams.IsMember(ctx, oldTask.TeamID, *input.Patch.AssigneeID)
		if err != nil {
			return models.Task{}, fmt.Errorf("%s: check assignee membership: %w", op, err)
		}
		if !ok {
			return models.Task{}, fmt.Errorf("%s: assignee is not a team member: %w", op, domainerrors.ErrInvalidInput)
		}
	}

	updated, err := s.tasks.Update(ctx, input.TaskID, input.Patch)
	if err != nil {
		return models.Task{}, fmt.Errorf("%s: %w", op, err)
	}

	history := buildHistory(oldTask, updated, input.RequesterID)
	if len(history) > 0 {
		_ = s.tasks.AddHistory(ctx, history)
	}
	_ = s.cache.DeleteTeamTasks(ctx, oldTask.TeamID)

	return updated, nil
}

func (s *TaskService) History(ctx context.Context, userID, taskID uuid.UUID) ([]models.TaskHistory, error) {
	const op = "TaskService.History"

	task, err := s.tasks.ByID(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	ok, err := s.teams.IsMember(ctx, task.TeamID, userID)
	if err != nil {
		return nil, fmt.Errorf("%s: check membership: %w", op, err)
	}
	if !ok {
		return nil, fmt.Errorf("%s: %w", op, domainerrors.ErrForbidden)
	}

	items, err := s.tasks.History(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return items, nil
}

func normalizeCreateTaskInput(input CreateTaskInput) CreateTaskInput {
	if input.Status == "" {
		input.Status = models.TaskStatusTodo
	}

	return input
}

func validateCreateTaskInput(input CreateTaskInput) error {
	if input.TeamID == uuid.Nil {
		return domainerrors.ErrInvalidInput
	}
	if strings.TrimSpace(input.Title) == "" {
		return domainerrors.ErrInvalidInput
	}
	if !models.IsValidTaskStatus(input.Status) {
		return domainerrors.ErrInvalidInput
	}

	return nil
}

func validateTaskPatch(patch models.TaskPatch) error {
	if patch.Title != nil && strings.TrimSpace(*patch.Title) == "" {
		return domainerrors.ErrInvalidInput
	}
	if patch.Status != nil && !models.IsValidTaskStatus(*patch.Status) {
		return domainerrors.ErrInvalidInput
	}

	return nil
}

func normalizePagination(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	return limit, offset
}

func buildHistory(oldTask, updated models.Task, changedBy uuid.UUID) []models.TaskHistory {
	records := make([]models.TaskHistory, 0, 6)

	add := func(field string, oldValue, newValue *string) {
		oldStr, newStr := "", ""
		if oldValue != nil {
			oldStr = *oldValue
		}
		if newValue != nil {
			newStr = *newValue
		}
		if oldStr == newStr {
			return
		}

		records = append(records, models.TaskHistory{
			TaskID:    updated.ID,
			ChangedBy: changedBy,
			FieldName: field,
			OldValue:  oldValue,
			NewValue:  newValue,
		})
	}

	add("title", strPtr(oldTask.Title), strPtr(updated.Title))
	add("description", oldTask.Description, updated.Description)
	add("status", strPtr(string(oldTask.Status)), strPtr(string(updated.Status)))
	add("assignee_id", uuidPtrToString(oldTask.AssigneeID), uuidPtrToString(updated.AssigneeID))

	return records
}

func strPtr(v string) *string {
	return &v
}

func uuidPtrToString(v *uuid.UUID) *string {
	if v == nil {
		return nil
	}

	return strPtr(v.String())
}
