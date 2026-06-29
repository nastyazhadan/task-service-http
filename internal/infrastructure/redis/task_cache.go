package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"

	domainerrors "github.com/nastyazhadan/task-service/internal/domain/errors"
	"github.com/nastyazhadan/task-service/internal/domain/models"
)

type TaskCache struct {
	client *goredis.Client
	ttl    time.Duration
}

func NewTaskCache(client *goredis.Client, ttl time.Duration) *TaskCache {
	return &TaskCache{client: client, ttl: ttl}
}

func (c *TaskCache) GetTeamTasks(ctx context.Context, teamID uuid.UUID, limit, offset int) ([]models.Task, error) {
	data, err := c.client.Get(ctx, c.key(teamID, limit, offset)).Bytes()
	if errors.Is(err, goredis.Nil) {
		return nil, domainerrors.ErrCacheNotFound
	}
	if err != nil {
		return nil, err
	}

	var tasks []models.Task
	if err = json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (c *TaskCache) SetTeamTasks(ctx context.Context, teamID uuid.UUID, limit, offset int, tasks []models.Task) error {
	data, err := json.Marshal(tasks)
	if err != nil {
		return err
	}

	return c.client.Set(ctx, c.key(teamID, limit, offset), data, c.ttl).Err()
}

func (c *TaskCache) DeleteTeamTasks(ctx context.Context, teamID uuid.UUID) error {
	pattern := fmt.Sprintf("tasks:team:%s:*", teamID.String())

	var cursor uint64
	for {
		keys, next, err := c.client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return err
		}

		if len(keys) > 0 {
			if err = c.client.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}

		cursor = next
		if cursor == 0 {
			break
		}
	}

	return nil
}

func (c *TaskCache) key(teamID uuid.UUID, limit, offset int) string {
	return fmt.Sprintf("tasks:team:%s:limit:%d:offset:%d", teamID.String(), limit, offset)
}
