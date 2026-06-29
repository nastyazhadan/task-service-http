package handler

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"github.com/nastyazhadan/task-service/internal/domain/errors"
	"github.com/nastyazhadan/task-service/internal/domain/models"
	"github.com/nastyazhadan/task-service/internal/service"
	"github.com/nastyazhadan/task-service/internal/transport/helper"
)

type createTaskRequest struct {
	TeamID      uuid.UUID         `json:"team_id"`
	Title       string            `json:"title"`
	Description *string           `json:"description"`
	Status      models.TaskStatus `json:"status"`
	AssigneeID  *uuid.UUID        `json:"assignee_id"`
}

func (h *handler) createTask(w http.ResponseWriter, r *http.Request) {
	userID, err := helper.UserIDFromContext(r.Context())
	if err != nil {
		helper.WriteError(w, err)
		return
	}

	var req createTaskRequest
	if err = helper.DecodeJSON(r, &req); err != nil {
		helper.WriteError(w, err)
		return
	}

	task, err := h.tasks.CreateTask(r.Context(), userID, service.CreateTaskInput{
		TeamID:      req.TeamID,
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
		AssigneeID:  req.AssigneeID,
	})
	if err != nil {
		helper.WriteError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusCreated, task)
}

func (h *handler) listTasks(w http.ResponseWriter, r *http.Request) {
	userID, err := helper.UserIDFromContext(r.Context())
	if err != nil {
		helper.WriteError(w, err)
		return
	}

	filter, err := parseTaskFilter(r)
	if err != nil {
		helper.WriteError(w, err)
		return
	}

	tasks, err := h.tasks.ListTasks(r.Context(), userID, filter)
	if err != nil {
		helper.WriteError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, tasks)
}

func parseTaskFilter(r *http.Request) (models.TaskFilter, error) {
	query := r.URL.Query()

	teamIDRaw := query.Get("team_id")
	teamID, err := uuid.Parse(teamIDRaw)
	if err != nil {
		return models.TaskFilter{}, errors.ErrInvalidInput
	}

	filter := models.TaskFilter{
		TeamID: teamID,
	}

	if value := query.Get("status"); value != "" {
		status := models.TaskStatus(value)
		if !models.IsValidTaskStatus(status) {
			return models.TaskFilter{}, errors.ErrInvalidInput
		}

		filter.Status = &status
	}

	if value := query.Get("assignee_id"); value != "" {
		assigneeID, parseError := uuid.Parse(value)
		if parseError != nil {
			return models.TaskFilter{}, errors.ErrInvalidInput
		}

		filter.AssigneeID = &assigneeID
	}

	if value := query.Get("limit"); value != "" {
		limit, convError := strconv.Atoi(value)
		if convError != nil || limit < 0 {
			return models.TaskFilter{}, errors.ErrInvalidInput
		}

		filter.Limit = limit
	}

	if value := query.Get("offset"); value != "" {
		offset, convError := strconv.Atoi(value)
		if convError != nil || offset < 0 {
			return models.TaskFilter{}, errors.ErrInvalidInput
		}

		filter.Offset = offset
	}

	return filter, nil
}

func (h *handler) updateTask(w http.ResponseWriter, r *http.Request) {
	taskID, ok := helper.ParseIDFromPath(r.URL.Path, "/api/v1/tasks/", "")
	if !ok {
		helper.WriteError(w, errors.ErrNotFound)
		return
	}

	userID, err := helper.UserIDFromContext(r.Context())
	if err != nil {
		helper.WriteError(w, err)
		return
	}

	var patch models.TaskPatch
	if err = helper.DecodeJSON(r, &patch); err != nil {
		helper.WriteError(w, err)
		return
	}

	task, err := h.tasks.UpdateTask(r.Context(), service.UpdateTaskInput{
		TaskID:      taskID,
		RequesterID: userID,
		Patch:       patch,
	})
	if err != nil {
		helper.WriteError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, task)
}

func (h *handler) taskHistory(w http.ResponseWriter, r *http.Request) {
	taskID, ok := helper.ParseIDFromPath(r.URL.Path, "/api/v1/tasks/", "/history")
	if !ok {
		helper.WriteError(w, errors.ErrNotFound)
		return
	}

	userID, err := helper.UserIDFromContext(r.Context())
	if err != nil {
		helper.WriteError(w, err)
		return
	}

	history, err := h.tasks.History(r.Context(), userID, taskID)
	if err != nil {
		helper.WriteError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, history)
}
