package DomainLevel

import "context"

type EventWriter interface {
	SendKey(ctx context.Context, key []byte, payload []byte) error
	DeleteKey(ctx context.Context, key []byte) error
	KeepAlive(ctx context.Context, keyId int64) error
}
type EventRead interface {
	GetKey(ctx context.Context, key []byte) ([]byte, int64, error)
}
