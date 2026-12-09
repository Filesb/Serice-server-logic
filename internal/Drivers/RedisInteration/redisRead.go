package RedisInteration

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisRead struct {
	client *redis.Client
}

func NewRedisRead(client *redis.Client) RedisRead {
	return RedisRead{client: client}
}

func (d RedisRead) GetFileInfo(ctx context.Context, key []byte) ([]byte, float64, error) {
	name := string(key)
	info, err := d.client.Get(ctx, name).Bytes()

	if err != nil {
		return nil, 0, ErrorFindFileInfo
	}

	ttl, err := d.client.PTTL(ctx, name).Result()
	if err != nil || ttl == -2 {
		return nil, 0, ErrorFindFileInfo
	}
	if ttl == -1 {
		return info, -1, nil
	}
	extended, err := d.client.PExpire(ctx, name, ttl+14*time.Minute).Result()
	if err != nil || !extended {
		return nil, 0, ErrorFindFileInfo
	}
	return info, ttl.Seconds(), nil
}

func (d RedisRead) GetKey(Ctx context.Context) ([]byte, error) {
	sec := 1
	ctx, cancel := context.WithTimeout(Ctx, time.Second*10)
	defer cancel()
	for count := range 20 {
		err := d.client.Get(ctx, os.Getenv("serverName")).Err()

		if err != nil {
			sec++
			slog.Group("Redis GetFileInfo:Retry again", slog.Int("Counts:", count), slog.Int("Sec", sec))
			time.Sleep(time.Duration(sec) * time.Second)
			continue
		}
		var data []byte
		err = d.client.Get(ctx, os.Getenv("serverName")).Scan(&data)
		if err != nil {
			slog.Error("GetPacketData; error to read data", "ERROR", err)
			return nil, ErrorRead
		}

		err = d.client.Del(ctx, os.Getenv("serverName")).Err()
		if err != nil {
			slog.Error("GetPacketData; error to delete file info", "ERROR", err)
			return nil, ErrorDeleteInfo
		}
		return data, nil

	}
	return nil, ErrorReadTimeout
}
