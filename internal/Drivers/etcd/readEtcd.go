package etcd

import (
	"context"
	"log/slog"

	clientv3 "go.etcd.io/etcd/client/v3"
)

type EtcdReader struct {
	conn *clientv3.Client
}

func NewEtcdReader(conn *clientv3.Client) *EtcdReader {
	return &EtcdReader{conn: conn}
}

func (e *EtcdReader) GetKey(ctx context.Context, key []byte) ([]byte, int64, error) {
	resp, err := e.conn.Get(ctx, string(key))
	if err != nil {
		slog.Error("GetKey Etcd: error to get a key", "ERROR", err)
		return nil, 0, ErrorGet
	}
	if len(resp.Kvs) == 0 {
		slog.Error("GetKey Etcd: key not found")
		return nil, 0, ErrorKey
	}
	if resp.Kvs[0].Lease == 0 {
		slog.Error("GetKey Etcd: lease's id is 0")
		return nil, 0, ErrorGet
	}
	value := resp.Kvs[0].Value

	oldLeaseTime, err := e.conn.TimeToLive(ctx, clientv3.LeaseID(resp.Kvs[0].Lease))
	if err != nil {
		slog.Error("GetKey etcd : error to get time", "ERROR", err)
		return nil, 0, ErrorGet
	}
	if oldLeaseTime.TTL < 0 {
		slog.Error("GetKey etcd: lease's time is <0")
		return nil, 0, ErrorTime
	}
	newLease, err := e.conn.Grant(ctx, oldLeaseTime.TTL)
	if err != nil {
		slog.Error("GetKey Etcd: error to make a new lease", "ERROR", err)
		return nil, 0, ErrorGet
	}

	_, err = e.conn.Put(ctx, string(key), "", clientv3.WithIgnoreValue(), clientv3.WithLease(newLease.ID))

	if err != nil {
		slog.Error("GetKey Etcd: error to make re-assign a key", "ERROR", err)
		return nil, 0, ErrorGet
	}

	return value, int64(newLease.ID), nil
}
