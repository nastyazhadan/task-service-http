package helper

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/nastyazhadan/task-service/internal/auth"
	domainerrors "github.com/nastyazhadan/task-service/internal/domain/errors"
)

func AuthMiddleware(jwt *auth.Manager, public map[string]bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if public[r.Method+" "+r.URL.Path] || strings.HasPrefix(r.URL.Path, "/metrics") || r.URL.Path == "/health" {
				next.ServeHTTP(w, r)
				return
			}

			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				WriteError(w, domainerrors.ErrUnauthorized)
				return
			}

			claims, err := jwt.ParseAccessToken(strings.TrimPrefix(header, "Bearer "))
			if err != nil {
				WriteError(w, err)
				return
			}

			next.ServeHTTP(w, r.WithContext(withUserID(r.Context(), claims.UserID)))
		})
	}
}

func RateLimitMiddleware(limiter interface {
	Allow(ctx context.Context, userID uuid.UUID) error
}) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, err := UserIDFromContext(r.Context())
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			if err = limiter.Allow(r.Context(), userID); err != nil {
				if errors.Is(err, domainerrors.ErrRateLimitExceeded) {
					WriteError(w, err)
					return
				}
				WriteError(w, err)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
