package handler

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/nastyazhadan/task-service/internal/auth"
	"github.com/nastyazhadan/task-service/internal/metrics"
	"github.com/nastyazhadan/task-service/internal/service"
	"github.com/nastyazhadan/task-service/internal/transport/helper"
)

type RouterDeps struct {
	AuthService *service.AuthService
	TeamService *service.TeamService
	TaskService *service.TaskService
	JWT         *auth.Manager
	RateLimiter interface {
		Allow(ctx context.Context, userID uuid.UUID) error
	}
	Metrics *metrics.HTTPMetrics
}

func NewRouter(deps RouterDeps) http.Handler {
	h := &handler{
		auth:  deps.AuthService,
		teams: deps.TeamService,
		tasks: deps.TaskService,
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", h.health)

	mux.HandleFunc("POST /api/v1/register", h.register)
	mux.HandleFunc("POST /api/v1/login", h.login)

	mux.HandleFunc("POST /api/v1/teams", h.createTeam)
	mux.HandleFunc("GET /api/v1/teams", h.listTeams)
	mux.HandleFunc("POST /api/v1/teams/{id}/invite", h.inviteUser)

	mux.HandleFunc("POST /api/v1/tasks", h.createTask)
	mux.HandleFunc("GET /api/v1/tasks", h.listTasks)
	mux.HandleFunc("PUT /api/v1/tasks/{id}", h.updateTask)
	mux.HandleFunc("GET /api/v1/tasks/{id}/history", h.taskHistory)

	public := map[string]bool{
		"GET /health":           true,
		"POST /api/v1/register": true,
		"POST /api/v1/login":    true,
	}

	result := http.Handler(mux)

	if deps.RateLimiter != nil {
		result = helper.RateLimitMiddleware(deps.RateLimiter)(result)
	}
	if deps.JWT != nil {
		result = helper.AuthMiddleware(deps.JWT, public)(result)
	}
	if deps.Metrics != nil {
		result = deps.Metrics.Middleware(result)
	}

	return result
}
