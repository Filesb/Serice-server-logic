package RedisInteration

import (
	"context"
	"log/slog"

	"github.com/redis/go-redis/v9"
)

type RedisCheck struct {
	client *redis.Client
}

func NewRedisCheck(client *redis.Client) RedisCheck {
	return RedisCheck{client: client}
}

func (d *RedisCheck) CheckFileInfoExists(FileName string, ctx context.Context) bool {

	c, err := d.client.Exists(ctx, FileName).Result()
	if err != nil {
		slog.Error("CheckExistFileInfo error:", "Error", err)
		return false
	}

	if c > 0 {
		return true
	}
	return false
}
