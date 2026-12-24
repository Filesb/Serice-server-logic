package testFunctions

import (
	"context"

	"golang.org/x/exp/slog"
)

type EtcdWriteTest struct {
	target int
	data   []byte
}

func NewEtcdWrite(target int, data []byte) *EtcdWriteTest {
	return &EtcdWriteTest{
		target: target,
		data:   data,
	}
}

func (e EtcdWriteTest) SendKey(ctx context.Context, key []byte, payload []byte) error {

	return nil
}

func (e EtcdWriteTest) DeleteKey(ctx context.Context, key []byte) error {
	return nil
}

func (e EtcdWriteTest) KeepAlive(ctx context.Context, keyId int64) error {

	switch e.target {
	case 1:
		select {
		case <-ctx.Done():
			slog.Info("TestKeepAlive: cancel got")

		}
	}
	return nil
}
