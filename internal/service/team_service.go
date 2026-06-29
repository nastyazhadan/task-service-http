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

type TeamRepository interface {
	Create(ctx context.Context, team models.Team) (models.Team, error)
	CreateWithOwner(ctx context.Context, team models.Team, ownerID uuid.UUID) (models.Team, error)
	AddMember(ctx context.Context, member models.TeamMember) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]models.Team, error)
	GetMemberRole(ctx context.Context, teamID, userID uuid.UUID) (models.TeamRole, error)
	IsMember(ctx context.Context, teamID, userID uuid.UUID) (bool, error)
}

type EmailClient interface {
	SendInvite(ctx context.Context, to string, teamName string) error
}

type TeamService struct {
	teams TeamRepository
	users UserRepository
	email EmailClient
}

type CreateTeamInput struct {
	Name string
}

type InviteUserInput struct {
	TeamID       uuid.UUID
	RequesterID  uuid.UUID
	InviteeEmail string
	Role         models.TeamRole
}

func NewTeamService(teams TeamRepository, users UserRepository, email EmailClient) *TeamService {
	return &TeamService{teams: teams, users: users, email: email}
}

func (s *TeamService) CreateTeam(ctx context.Context, userID uuid.UUID, input CreateTeamInput) (models.Team, error) {
	const op = "TeamService.CreateTeam"

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return models.Team{}, fmt.Errorf("%s: empty team name: %w", op, domainerrors.ErrInvalidInput)
	}

	team, err := s.teams.CreateWithOwner(ctx, models.Team{
		ID:        uuid.New(),
		Name:      name,
		CreatedBy: userID,
	}, userID)
	if err != nil {
		return models.Team{}, fmt.Errorf("%s: %w", op, err)
	}

	return team, nil
}

func (s *TeamService) ListTeams(ctx context.Context, userID uuid.UUID) ([]models.Team, error) {
	teams, err := s.teams.ListByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("TeamService.ListTeams: %w", err)
	}

	return teams, nil
}

func (s *TeamService) InviteUser(ctx context.Context, input InviteUserInput) error {
	const op = "TeamService.InviteUser"

	if input.TeamID == uuid.Nil || input.RequesterID == uuid.Nil {
		return fmt.Errorf("%s: invalid ids: %w", op, domainerrors.ErrInvalidInput)
	}

	input.InviteeEmail = strings.TrimSpace(strings.ToLower(input.InviteeEmail))
	if input.InviteeEmail == "" {
		return fmt.Errorf("%s: empty invitee email: %w", op, domainerrors.ErrInvalidInput)
	}
	if input.Role == "" {
		input.Role = models.TeamRoleMember
	}
	if !models.IsValidTeamRole(input.Role) || input.Role == models.TeamRoleOwner {
		return fmt.Errorf("%s: invalid invite role: %w", op, domainerrors.ErrInvalidInput)
	}

	requesterRole, err := s.teams.GetMemberRole(ctx, input.TeamID, input.RequesterID)
	if err != nil {
		if errors.Is(err, domainerrors.ErrNotFound) {
			return fmt.Errorf("%s: %w", op, domainerrors.ErrForbidden)
		}

		return fmt.Errorf("%s: %w", op, err)
	}
	if !requesterRole.CanInvite() {
		return fmt.Errorf("%s: %w", op, domainerrors.ErrForbidden)
	}

	invitee, err := s.users.ByEmail(ctx, input.InviteeEmail)
	if err != nil {
		return fmt.Errorf("%s: find invitee: %w", op, err)
	}

	if err = s.teams.AddMember(ctx, models.TeamMember{
		TeamID: input.TeamID,
		UserID: invitee.ID,
		Role:   input.Role,
	}); err != nil {
		return fmt.Errorf("%s: add member: %w", op, err)
	}

	teams, err := s.teams.ListByUser(ctx, input.RequesterID)
	if err != nil {
		return fmt.Errorf("%s: list requester teams: %w", op, err)
	}

	teamName := "team"
	for _, team := range teams {
		if team.ID == input.TeamID {
			teamName = team.Name
			break
		}
	}

	if err = s.email.SendInvite(ctx, invitee.Email, teamName); err != nil {
		return fmt.Errorf("%s: send invite email: %w", op, err)
	}

	return nil
}
