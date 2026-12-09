package RedisInteration

import (
	"context"
	"log/slog"

	"github.com/redis/go-redis/v9"
)

type RedisDelete struct {
	client *redis.Client
}

func NewRedisDelete(client *redis.Client) RedisDelete {
	return RedisDelete{client: client}
}

func (d RedisDelete) DeleteFileInfo(fileInfo string, ctx context.Context) error {

	err := d.client.Del(ctx, fileInfo).Err()
	if err != nil {
		slog.Error("File info's already been deleted", "ERROR", err)
		return ErrorDeleteInfo
	}
	return nil
}
