package etcd

import (
	"context"
	"log/slog"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

type EtcdWriter struct {
	conn *clientv3.Client
}

func NewEtcdWriter(conn *clientv3.Client) *EtcdWriter {
	return &EtcdWriter{conn: conn}
}

func (e *EtcdWriter) KeepAlive(ctx context.Context, keyId int64) error {
	alive, err := e.conn.KeepAlive(ctx, clientv3.LeaseID(keyId))
	if err != nil {
		slog.Error("KeepAlive(etcd): can't start holding", "ERROR", err)
		return ErrorHolder
	}
	for ch := range alive {
		slog.Info("Alive items", slog.Group("Alive items", slog.Any("ID:", ch.ID)))
	}

	return nil
}

func (e *EtcdWriter) DeleteKey(ctx context.Context, key []byte) error {

	_, err := e.conn.Delete(ctx, string(key))
	if err != nil {
		slog.Error("Delete key(etcd): can't delete a key", "ERROR", err)
		return ErrorDelete
	}
	return nil
}

func (e *EtcdWriter) SendKey(ctx context.Context, key []byte, payload []byte) error {
	lease, err := e.conn.Grant(ctx, int64(6*time.Minute.Seconds()))
	if err != nil {
		slog.Error("SendKey: error to make Grant object", "ERROR", err)
		return ErrorSendKey
	}
	_, err = e.conn.Put(ctx, string(key), string(payload), clientv3.WithLease(lease.ID))
	if err != nil {
		slog.Error("SendKey:Error to send a key", "ERROR", err)
		return ErrorSendKey
	}

	return nil
}
