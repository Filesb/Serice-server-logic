package DomainLevel

import (
	"context"
)

const (
	RedisPassword = "REDIS_PASSWORD"
	RedisHost     = "REDIS_HOST"
	RedisServer   = "REDIS_SERVER"
)

type DeleterRedis interface {
	DeleteFileInfo(string, context.Context) error
}

type WriteDataIncomeData struct {
	FileName string
	Ctx      context.Context
	Info     []byte
}

type WritingRedis interface {
	WriteData(WriteDataIncomeData) error
	ContinueTimer(InfoName []byte, TTL float64) error
}

type ReadingRedis interface {
	GetKey(context.Context) ([]byte, error)
	GetFileInfo(ctx context.Context, Key []byte) (info []byte, TTL float64, err error)
}
