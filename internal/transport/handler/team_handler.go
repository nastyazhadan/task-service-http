package handler

import (
	"net/http"

	"github.com/nastyazhadan/task-service/internal/domain/errors"
	"github.com/nastyazhadan/task-service/internal/domain/models"
	"github.com/nastyazhadan/task-service/internal/service"
	"github.com/nastyazhadan/task-service/internal/transport/helper"
)

type createTeamRequest struct {
	Name string `json:"name"`
}

type inviteUserRequest struct {
	Email string          `json:"email"`
	Role  models.TeamRole `json:"role"`
}

func (h *handler) createTeam(w http.ResponseWriter, r *http.Request) {
	userID, err := helper.UserIDFromContext(r.Context())
	if err != nil {
		helper.WriteError(w, err)
		return
	}

	var req createTeamRequest
	if err = helper.DecodeJSON(r, &req); err != nil {
		helper.WriteError(w, err)
		return
	}

	team, err := h.teams.CreateTeam(r.Context(), userID, service.CreateTeamInput{
		Name: req.Name,
	})
	if err != nil {
		helper.WriteError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusCreated, team)
}

func (h *handler) listTeams(w http.ResponseWriter, r *http.Request) {
	userID, err := helper.UserIDFromContext(r.Context())
	if err != nil {
		helper.WriteError(w, err)
		return
	}

	teams, err := h.teams.ListTeams(r.Context(), userID)
	if err != nil {
		helper.WriteError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, teams)
}

func (h *handler) inviteUser(w http.ResponseWriter, r *http.Request) {
	teamID, ok := helper.ParseIDFromPath(r.URL.Path, "/api/v1/teams/", "/invite")
	if !ok {
		helper.WriteError(w, errors.ErrNotFound)
		return
	}

	userID, err := helper.UserIDFromContext(r.Context())
	if err != nil {
		helper.WriteError(w, err)
		return
	}

	var req inviteUserRequest
	if err = helper.DecodeJSON(r, &req); err != nil {
		helper.WriteError(w, err)
		return
	}

	err = h.teams.InviteUser(r.Context(), service.InviteUserInput{
		TeamID:       teamID,
		RequesterID:  userID,
		InviteeEmail: req.Email,
		Role:         req.Role,
	})
	if err != nil {
		helper.WriteError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, map[string]string{"status": "invited"})
}
