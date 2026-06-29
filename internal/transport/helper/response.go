package helper

import (
	"encoding/json"
	"errors"
	"net/http"

	domainerrros "github.com/nastyazhadan/task-service/internal/domain/errors"
)

type errorResponse struct {
	Error string `json:"error"`
}

func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func WriteError(w http.ResponseWriter, err error) {
	status := statusFromError(err)
	WriteJSON(w, status, errorResponse{Error: err.Error()})
}

func statusFromError(err error) int {
	switch {
	case errors.Is(err, domainerrros.ErrUnauthorized), errors.Is(err, domainerrros.ErrInvalidCredentials):
		return http.StatusUnauthorized
	case errors.Is(err, domainerrros.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, domainerrros.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, domainerrros.ErrConflict):
		return http.StatusConflict
	case errors.Is(err, domainerrros.ErrInvalidInput):
		return http.StatusBadRequest
	case errors.Is(err, domainerrros.ErrRateLimitExceeded):
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}

func DecodeJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}
