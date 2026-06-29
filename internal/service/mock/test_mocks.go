package mock

import (
	"context"
	"time"

	"github.com/google/uuid"

	domainerrors "github.com/nastyazhadan/task-service/internal/domain/errors"
	"github.com/nastyazhadan/task-service/internal/domain/models"
)

type PasswordHasherMock struct {
	PasswordHash string
	CompareErr   error
}

type UserRepoMock struct {
	UsersByEmail map[string]models.User
	usersByID    map[uuid.UUID]models.User
}

type TeamRepoMock struct {
	created []models.Team
	Members map[uuid.UUID]map[uuid.UUID]models.TeamRole
	Teams   map[uuid.UUID]models.Team
}

type TaskRepoMock struct {
	Task        models.Task
	tasks       []models.Task
	TaskHistory []models.TaskHistory
	ListCalled  int
}

type TaskCacheMock struct {
	HasCached     bool
	Cached        []models.Task
	getErr        error
	GetCalled     bool
	setCalled     bool
	DeletedTeamID uuid.UUID
}

type EmailMock struct {
	Sent bool
	To   string
	Team string
}

type ReportRepoMock struct {
	Summary          []models.TeamSummary
	topCreators      []models.TopTaskCreator
	invalidAssignees []models.InvalidTaskAssignee
	Err              error
}

func (m *PasswordHasherMock) Hash(_ string) (string, error) {
	if m.PasswordHash == "" {
		return "hash", nil
	}

	return m.PasswordHash, nil
}

func (m *PasswordHasherMock) Compare(_, _ string) error {
	return m.CompareErr
}

func (m *UserRepoMock) Create(_ context.Context, user models.User) (models.User, error) {
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}
	if user.CreatedAt.IsZero() {
		user.CreatedAt = time.Now()
	}

	if m.UsersByEmail == nil {
		m.UsersByEmail = make(map[string]models.User)
	}
	if m.usersByID == nil {
		m.usersByID = make(map[uuid.UUID]models.User)
	}

	m.UsersByEmail[user.Email] = user
	m.usersByID[user.ID] = user

	return user, nil
}

func (m *UserRepoMock) ByEmail(_ context.Context, email string) (models.User, error) {
	if user, ok := m.UsersByEmail[email]; ok {
		return user, nil
	}

	return models.User{}, domainerrors.ErrNotFound
}

func (m *UserRepoMock) ByID(_ context.Context, id uuid.UUID) (models.User, error) {
	if user, ok := m.usersByID[id]; ok {
		return user, nil
	}

	return models.User{}, domainerrors.ErrNotFound
}

func (m *TeamRepoMock) Create(_ context.Context, team models.Team) (models.Team, error) {
	if team.ID == uuid.Nil {
		team.ID = uuid.New()
	}
	if team.CreatedAt.IsZero() {
		team.CreatedAt = time.Now()
	}

	m.created = append(m.created, team)

	if m.Teams == nil {
		m.Teams = make(map[uuid.UUID]models.Team)
	}
	m.Teams[team.ID] = team

	return team, nil
}

func (m *TeamRepoMock) CreateWithOwner(ctx context.Context, team models.Team, ownerID uuid.UUID) (models.Team, error) {
	created, err := m.Create(ctx, team)
	if err != nil {
		return models.Team{}, err
	}

	if err = m.AddMember(ctx, models.TeamMember{
		TeamID: created.ID,
		UserID: ownerID,
		Role:   models.TeamRoleOwner,
	}); err != nil {
		return models.Team{}, err
	}

	return created, nil
}

func (m *TeamRepoMock) AddMember(_ context.Context, member models.TeamMember) error {
	if m.Members == nil {
		m.Members = make(map[uuid.UUID]map[uuid.UUID]models.TeamRole)
	}
	if m.Members[member.TeamID] == nil {
		m.Members[member.TeamID] = make(map[uuid.UUID]models.TeamRole)
	}
	if _, exists := m.Members[member.TeamID][member.UserID]; exists {
		return domainerrors.ErrConflict
	}

	m.Members[member.TeamID][member.UserID] = member.Role
	return nil
}

func (m *TeamRepoMock) ListByUser(_ context.Context, userID uuid.UUID) ([]models.Team, error) {
	result := make([]models.Team, 0)

	for teamID, members := range m.Members {
		if _, ok := members[userID]; ok {
			if team, exists := m.Teams[teamID]; exists {
				result = append(result, team)
			}
		}
	}

	return result, nil
}

func (m *TeamRepoMock) GetMemberRole(_ context.Context, teamID, userID uuid.UUID) (models.TeamRole, error) {
	if members, ok := m.Members[teamID]; ok {
		if role, ok := members[userID]; ok {
			return role, nil
		}
	}

	return "", domainerrors.ErrNotFound
}

func (m *TeamRepoMock) IsMember(_ context.Context, teamID, userID uuid.UUID) (bool, error) {
	if members, ok := m.Members[teamID]; ok {
		_, exists := members[userID]
		return exists, nil
	}

	return false, nil
}

func (m *TaskRepoMock) Create(_ context.Context, task models.Task) (models.Task, error) {
	if task.ID == uuid.Nil {
		task.ID = uuid.New()
	}
	if task.CreatedAt.IsZero() {
		task.CreatedAt = time.Now()
	}
	if task.UpdatedAt.IsZero() {
		task.UpdatedAt = task.CreatedAt
	}

	m.Task = task
	m.tasks = append(m.tasks, task)

	return task, nil
}

func (m *TaskRepoMock) ByID(_ context.Context, id uuid.UUID) (models.Task, error) {
	if m.Task.ID != id {
		return models.Task{}, domainerrors.ErrNotFound
	}

	return m.Task, nil
}

func (m *TaskRepoMock) List(_ context.Context, _ models.TaskFilter) ([]models.Task, error) {
	m.ListCalled++

	if len(m.tasks) > 0 {
		return m.tasks, nil
	}
	if m.Task.ID != uuid.Nil {
		return []models.Task{m.Task}, nil
	}

	return []models.Task{}, nil
}

func (m *TaskRepoMock) Update(_ context.Context, id uuid.UUID, patch models.TaskPatch) (models.Task, error) {
	if m.Task.ID != id {
		return models.Task{}, domainerrors.ErrNotFound
	}

	if patch.Title != nil {
		m.Task.Title = *patch.Title
	}
	if patch.Description != nil {
		m.Task.Description = patch.Description
	}
	if patch.Status != nil {
		m.Task.Status = *patch.Status
	}
	if patch.AssigneeID != nil {
		m.Task.AssigneeID = patch.AssigneeID
	}

	m.Task.UpdatedAt = time.Now()

	return m.Task, nil
}

func (m *TaskRepoMock) AddHistory(_ context.Context, records []models.TaskHistory) error {
	m.TaskHistory = append(m.TaskHistory, records...)
	return nil
}

func (m *TaskRepoMock) History(_ context.Context, _ uuid.UUID) ([]models.TaskHistory, error) {
	return m.TaskHistory, nil
}

func (m *TaskCacheMock) GetTeamTasks(_ context.Context, _ uuid.UUID, _, _ int) ([]models.Task, error) {
	m.GetCalled = true

	if m.getErr != nil {
		return nil, m.getErr
	}
	if m.HasCached {
		return m.Cached, nil
	}

	return nil, domainerrors.ErrCacheNotFound
}

func (m *TaskCacheMock) SetTeamTasks(_ context.Context, _ uuid.UUID, _, _ int, _ []models.Task) error {
	m.setCalled = true
	return nil
}

func (m *TaskCacheMock) DeleteTeamTasks(_ context.Context, teamID uuid.UUID) error {
	m.DeletedTeamID = teamID
	return nil
}

func (m *EmailMock) SendInvite(_ context.Context, to string, teamName string) error {
	m.Sent = true
	m.To = to
	m.Team = teamName
	return nil
}

func (m *ReportRepoMock) TeamSummary(_ context.Context) ([]models.TeamSummary, error) {
	if m.Err != nil {
		return nil, m.Err
	}

	return m.Summary, nil
}

func (m *ReportRepoMock) TopTaskCreatorsByTeam(_ context.Context) ([]models.TopTaskCreator, error) {
	if m.Err != nil {
		return nil, m.Err
	}

	return m.topCreators, nil
}

func (m *ReportRepoMock) FindTasksWithInvalidAssignees(_ context.Context) ([]models.InvalidTaskAssignee, error) {
	if m.Err != nil {
		return nil, m.Err
	}

	return m.invalidAssignees, nil
}
