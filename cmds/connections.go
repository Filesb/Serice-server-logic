package cmds

import (
	"Kaban/internal/Drivers/DatabaseControl"
	"Kaban/internal/Drivers/FileTransferring/s3Repo"
	"Kaban/internal/Drivers/Grpc"
	"Kaban/internal/Drivers/RedisInteration"
	"Kaban/internal/Drivers/etcd"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	clientv3 "go.etcd.io/etcd/client/v3"
	"google.golang.org/grpc"
)

type Conns struct {
	S3Conn    *s3Repo.Connection
	RedisConn *redis.Client
	DbConn    *pgxpool.Pool
	GrpcConn  *grpc.ClientConn
	EtcdConn  *clientv3.Client
}

func (c *Conns) CloseConnections() {
	c.GrpcConn.Close()
	c.RedisConn.Close()
	c.DbConn.Close()
	c.S3Conn.CloseIdleConnections()
	c.EtcdConn.Close()
}

func GetConnections() (Conns, error) {
	s3Conn, err := s3Repo.GenerateS3()
	if err != nil {

		return Conns{}, err
	}
	conn := RedisInteration.GetRedisConn()
	db, err := DatabaseControl.Connect()
	if err != nil {
		return Conns{}, err
	}
	grpcConnect, err := Grpc.MakeGrpcConn()
	if err != nil {
		return Conns{}, err
	}

	etcdConn, err := etcd.GetConnectEtcd()
	if err != nil {
		return Conns{}, err
	}
	return Conns{
		S3Conn:    s3Conn,
		RedisConn: conn,
		DbConn:    db,
		GrpcConn:  grpcConnect,
		EtcdConn:  etcdConn,
	}, nil
}
