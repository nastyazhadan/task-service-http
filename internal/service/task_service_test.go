package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	domainerrors "github.com/nastyazhadan/task-service/internal/domain/errors"
	"github.com/nastyazhadan/task-service/internal/domain/models"
	"github.com/nastyazhadan/task-service/internal/service/mock"
)

func TestTaskService_CreateTaskRequiresTeamMember(t *testing.T) {
	userID := uuid.New()
	teamID := uuid.New()

	teamRepo := &mock.TeamRepoMock{Members: map[uuid.UUID]map[uuid.UUID]models.TeamRole{}}
	taskRepo := &mock.TaskRepoMock{}
	cache := &mock.TaskCacheMock{}
	service := NewTaskService(taskRepo, teamRepo, cache)

	_, err := service.CreateTask(context.Background(), userID, CreateTaskInput{
		TeamID: teamID,
		Title:  "Test task",
	})
	if !errors.Is(err, domainerrors.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestTaskService_CreateTaskRejectsAssigneeOutsideTeam(t *testing.T) {
	userID := uuid.New()
	teamID := uuid.New()
	assigneeID := uuid.New()

	teamRepo := &mock.TeamRepoMock{Members: map[uuid.UUID]map[uuid.UUID]models.TeamRole{
		teamID: {userID: models.TeamRoleMember},
	}}
	taskRepo := &mock.TaskRepoMock{}
	cache := &mock.TaskCacheMock{}
	service := NewTaskService(taskRepo, teamRepo, cache)

	_, err := service.CreateTask(context.Background(), userID, CreateTaskInput{
		TeamID:     teamID,
		Title:      "Test task",
		AssigneeID: &assigneeID,
	})
	if !errors.Is(err, domainerrors.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestTaskService_CreateTaskWritesHistoryAndInvalidatesCache(t *testing.T) {
	userID := uuid.New()
	teamID := uuid.New()

	teamRepo := &mock.TeamRepoMock{Members: map[uuid.UUID]map[uuid.UUID]models.TeamRole{
		teamID: {userID: models.TeamRoleMember},
	}}
	taskRepo := &mock.TaskRepoMock{}
	cache := &mock.TaskCacheMock{}
	service := NewTaskService(taskRepo, teamRepo, cache)

	created, err := service.CreateTask(context.Background(), userID, CreateTaskInput{
		TeamID: teamID,
		Title:  "Test task",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if created.ID == uuid.Nil {
		t.Fatalf("expected generated task id")
	}
	if created.Status != models.TaskStatusTodo {
		t.Fatalf("expected default todo status, got %s", created.Status)
	}
	if len(taskRepo.TaskHistory) != 1 {
		t.Fatalf("expected 1 history record, got %d", len(taskRepo.TaskHistory))
	}
	if cache.DeletedTeamID != teamID {
		t.Fatalf("expected cache invalidation for team %s, got %s", teamID, cache.DeletedTeamID)
	}
}

func TestTaskService_ListTasksUsesCacheForUnfilteredList(t *testing.T) {
	userID := uuid.New()
	teamID := uuid.New()
	task := models.Task{ID: uuid.New(), TeamID: teamID, Title: "Cached", Status: models.TaskStatusTodo, CreatedBy: userID}

	teamRepo := &mock.TeamRepoMock{Members: map[uuid.UUID]map[uuid.UUID]models.TeamRole{
		teamID: {userID: models.TeamRoleMember},
	}}
	taskRepo := &mock.TaskRepoMock{}
	cache := &mock.TaskCacheMock{
		HasCached: true,
		Cached:    []models.Task{task},
	}
	service := NewTaskService(taskRepo, teamRepo, cache)

	items, err := service.ListTasks(context.Background(), userID, models.TaskFilter{TeamID: teamID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 || items[0].ID != task.ID {
		t.Fatalf("unexpected tasks: %+v", items)
	}
	if !cache.GetCalled {
		t.Fatalf("expected cache lookup")
	}
	if taskRepo.ListCalled != 0 {
		t.Fatalf("expected repository not to be called on cache hit")
	}
}

func TestTaskService_ListTasksRejectsNonMember(t *testing.T) {
	userID := uuid.New()
	teamID := uuid.New()

	service := NewTaskService(&mock.TaskRepoMock{}, &mock.TeamRepoMock{}, &mock.TaskCacheMock{})

	_, err := service.ListTasks(context.Background(), userID, models.TaskFilter{TeamID: teamID})
	if !errors.Is(err, domainerrors.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestTaskService_UpdateTaskWritesHistoryAndInvalidatesCache(t *testing.T) {
	teamID := uuid.New()
	requesterID := uuid.New()
	creatorID := uuid.New()

	old := models.Task{
		ID:        uuid.New(),
		TeamID:    teamID,
		Title:     "Old title",
		Status:    models.TaskStatusTodo,
		CreatedBy: creatorID,
	}

	teamRepo := &mock.TeamRepoMock{Members: map[uuid.UUID]map[uuid.UUID]models.TeamRole{
		teamID: {requesterID: models.TeamRoleMember, creatorID: models.TeamRoleOwner},
	}}
	taskRepo := &mock.TaskRepoMock{Task: old}
	cache := &mock.TaskCacheMock{}
	service := NewTaskService(taskRepo, teamRepo, cache)

	newTitle := "New title"
	status := models.TaskStatusInProgress
	updated, err := service.UpdateTask(context.Background(), UpdateTaskInput{
		TaskID:      old.ID,
		RequesterID: creatorID,
		Patch: models.TaskPatch{
			Title:  &newTitle,
			Status: &status,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Title != newTitle || updated.Status != status {
		t.Fatalf("unexpected updated task: %+v", updated)
	}
	if len(taskRepo.TaskHistory) != 2 {
		t.Fatalf("expected 2 history records, got %d", len(taskRepo.TaskHistory))
	}
	if cache.DeletedTeamID != teamID {
		t.Fatalf("expected cache invalidation for team %s, got %s", teamID, cache.DeletedTeamID)
	}
}

func TestTaskService_UpdateTaskRejectsUserWithoutRights(t *testing.T) {
	teamID := uuid.New()
	requesterID := uuid.New()
	creatorID := uuid.New()

	old := models.Task{
		ID:        uuid.New(),
		TeamID:    teamID,
		Title:     "Old title",
		Status:    models.TaskStatusTodo,
		CreatedBy: creatorID,
	}

	teamRepo := &mock.TeamRepoMock{Members: map[uuid.UUID]map[uuid.UUID]models.TeamRole{
		teamID: {requesterID: models.TeamRoleMember},
	}}
	taskRepo := &mock.TaskRepoMock{Task: old}
	service := NewTaskService(taskRepo, teamRepo, &mock.TaskCacheMock{})

	newTitle := "New title"
	_, err := service.UpdateTask(context.Background(), UpdateTaskInput{
		TaskID:      old.ID,
		RequesterID: requesterID,
		Patch:       models.TaskPatch{Title: &newTitle},
	})
	if !errors.Is(err, domainerrors.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestTaskService_HistoryRequiresTeamMember(t *testing.T) {
	userID := uuid.New()
	teamID := uuid.New()

	task := models.Task{
		ID:        uuid.New(),
		TeamID:    teamID,
		Title:     "Task",
		Status:    models.TaskStatusTodo,
		CreatedBy: uuid.New(),
	}

	taskRepo := &mock.TaskRepoMock{Task: task}
	service := NewTaskService(taskRepo, &mock.TeamRepoMock{}, &mock.TaskCacheMock{})

	_, err := service.History(context.Background(), userID, task.ID)
	if !errors.Is(err, domainerrors.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}
