package etcd

import (
	"log/slog"
	"os"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

func GetConnectEtcd() (*clientv3.Client, error) {
	client, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{os.Getenv("etcd_ip")},
		DialTimeout: 10 * time.Second,
		Username:    os.Getenv("etcd_user"),
		Password:    os.Getenv("etcd_password"),
	})
	if err != nil {
		slog.Error("Error to connect to ETCD", "ERROR", err)
		return nil, err
	}
	return client, nil
}
