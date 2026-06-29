package handler

import (
	"net/http"

	"github.com/nastyazhadan/task-service/internal/service"
	"github.com/nastyazhadan/task-service/internal/transport/helper"
)

type handler struct {
	auth    *service.AuthService
	teams   *service.TeamService
	tasks   *service.TaskService
	reports *service.ReportService
}

func (h *handler) health(w http.ResponseWriter, _ *http.Request) {
	helper.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
