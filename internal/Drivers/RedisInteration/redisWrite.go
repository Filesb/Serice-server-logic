package RedisInteration

import (
	"Kaban/internal/DomainLevel"
	"context"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisWrite struct {
	client *redis.Client
}

func NewRedisWrite(client *redis.Client) *RedisWrite {
	return &RedisWrite{client: client}
}

func (s *RedisWrite) ContinueTimer(infoName []byte, ttl float64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	//
	if ttl == -1 {
		//If ttl was not configured, just set the default expired time
		ttl = 5 * time.Minute.Seconds()
	}
	ok, err := s.client.PExpire(ctx, string(infoName), time.Duration(ttl*float64(time.Second))).Result()
	if err != nil {
		slog.Error("ContinueTime: error to continue the time", "ERROR", err)
		return err
	}
	if !ok {
		return ErrorFindFileInfo
	}
	return nil
}

func (s *RedisWrite) WriteData(data DomainLevel.WriteDataIncomeData) error {
	err := s.client.Set(data.Ctx, data.FileName, data.Info, 6*time.Minute).Err()
	if err != nil {
		slog.Error("WriteData;Redis WriteData; error to write data", "ERROR", err)
		return ErrorWrite
	}
	return nil

}
