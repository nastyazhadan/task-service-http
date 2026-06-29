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

func TestTeamService_CreateTeamAddsOwner(t *testing.T) {
	ownerID := uuid.New()

	teamRepo := &mock.TeamRepoMock{}
	userRepo := &mock.UserRepoMock{}
	email := &mock.EmailMock{}
	service := NewTeamService(teamRepo, userRepo, email)

	team, err := service.CreateTeam(context.Background(), ownerID, CreateTeamInput{Name: "Core"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if team.ID == uuid.Nil {
		t.Fatalf("expected generated team id")
	}
	if team.Name != "Core" {
		t.Fatalf("unexpected team: %+v", team)
	}

	role, err := teamRepo.GetMemberRole(context.Background(), team.ID, ownerID)
	if err != nil || role != models.TeamRoleOwner {
		t.Fatalf("expected owner member, role=%s, err=%v", role, err)
	}
}

func TestTeamService_CreateTeamRejectsEmptyName(t *testing.T) {
	service := NewTeamService(&mock.TeamRepoMock{}, &mock.UserRepoMock{}, &mock.EmailMock{})

	_, err := service.CreateTeam(context.Background(), uuid.New(), CreateTeamInput{Name: "   "})
	if !errors.Is(err, domainerrors.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestTeamService_InviteRequiresOwnerOrAdmin(t *testing.T) {
	teamID := uuid.New()
	requesterID := uuid.New()
	inviteeID := uuid.New()

	teamRepo := &mock.TeamRepoMock{Members: map[uuid.UUID]map[uuid.UUID]models.TeamRole{
		teamID: {requesterID: models.TeamRoleMember},
	}}
	userRepo := &mock.UserRepoMock{UsersByEmail: map[string]models.User{
		"invitee@example.com": {ID: inviteeID, Email: "invitee@example.com", Name: "Invitee"},
	}}
	email := &mock.EmailMock{}
	service := NewTeamService(teamRepo, userRepo, email)

	err := service.InviteUser(context.Background(), InviteUserInput{
		TeamID:       teamID,
		RequesterID:  requesterID,
		InviteeEmail: "invitee@example.com",
		Role:         models.TeamRoleMember,
	})
	if !errors.Is(err, domainerrors.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestTeamService_InviteRejectsOwnerRole(t *testing.T) {
	service := NewTeamService(&mock.TeamRepoMock{}, &mock.UserRepoMock{}, &mock.EmailMock{})

	err := service.InviteUser(context.Background(), InviteUserInput{
		TeamID:       uuid.New(),
		RequesterID:  uuid.New(),
		InviteeEmail: "invitee@example.com",
		Role:         models.TeamRoleOwner,
	})
	if !errors.Is(err, domainerrors.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestTeamService_InviteAddsMemberAndSendsEmail(t *testing.T) {
	teamID := uuid.New()
	requesterID := uuid.New()
	inviteeID := uuid.New()

	teamRepo := &mock.TeamRepoMock{
		Members: map[uuid.UUID]map[uuid.UUID]models.TeamRole{
			teamID: {requesterID: models.TeamRoleAdmin},
		},
		Teams: map[uuid.UUID]models.Team{
			teamID: {ID: teamID, Name: "Core", CreatedBy: requesterID},
		},
	}
	userRepo := &mock.UserRepoMock{UsersByEmail: map[string]models.User{
		"invitee@example.com": {ID: inviteeID, Email: "invitee@example.com", Name: "Invitee"},
	}}
	email := &mock.EmailMock{}
	service := NewTeamService(teamRepo, userRepo, email)

	err := service.InviteUser(context.Background(), InviteUserInput{
		TeamID:       teamID,
		RequesterID:  requesterID,
		InviteeEmail: "invitee@example.com",
		Role:         models.TeamRoleMember,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !email.Sent {
		t.Fatalf("expected invite email")
	}
	if email.To != "invitee@example.com" {
		t.Fatalf("unexpected email recipient: %s", email.To)
	}
	if email.Team != "Core" {
		t.Fatalf("unexpected team name: %s", email.Team)
	}

	role, err := teamRepo.GetMemberRole(context.Background(), teamID, inviteeID)
	if err != nil || role != models.TeamRoleMember {
		t.Fatalf("expected member role, role=%s err=%v", role, err)
	}
}
