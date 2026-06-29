package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"

	"github.com/nastyazhadan/task-service/internal/domain/errors"
)

const (
	dateFormat = "200601021504"
	ttl        = time.Minute + 5*time.Second
)

type RateLimiter struct {
	client *goredis.Client
	limit  int
}

func NewRateLimiter(client *goredis.Client, limit int) *RateLimiter {
	return &RateLimiter{client: client, limit: limit}
}

func (l *RateLimiter) Allow(ctx context.Context, userID uuid.UUID) error {
	if userID.String() == "" {
		return nil
	}

	now := time.Now().UTC()
	key := fmt.Sprintf("rate:user:%s:%s", userID.String(), now.Format(dateFormat))

	pipe := l.client.TxPipeline()
	countCmd := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, ttl)
	if _, err := pipe.Exec(ctx); err != nil {
		return err
	}

	if countCmd.Val() > int64(l.limit) {
		return errors.ErrRateLimitExceeded
	}

	return nil
}
