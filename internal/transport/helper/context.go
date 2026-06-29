package helper

import (
	"context"

	"github.com/google/uuid"
	"github.com/nastyazhadan/task-service/internal/domain/errors"
)

type userIDKey struct{}

func withUserID(ctx context.Context, userID uuid.UUID) context.Context {
	return context.WithValue(ctx, userIDKey{}, userID)
}

func UserIDFromContext(ctx context.Context) (uuid.UUID, error) {
	userID, ok := ctx.Value(userIDKey{}).(uuid.UUID)
	if !ok || userID.String() == "" {
		return uuid.UUID{}, errors.ErrUnauthorized
	}

	return userID, nil
}
