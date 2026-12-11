package cmds

import (
	"Kaban/internal/Drivers/DatabaseControl"
	"Kaban/internal/Drivers/FileTransferring/s3Repo"
	"Kaban/internal/Drivers/Grpc"
	"Kaban/internal/Drivers/RedisInteration"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

type Conns struct {
	S3          *s3Repo.Connection
	Conn        *redis.Client
	Db          *pgxpool.Pool
	GrpcConnect *grpc.ClientConn
}

func (c *Conns) CloseConnections() {
	c.GrpcConnect.Close()
	c.Conn.Close()
	c.Db.Close()
	c.S3.CloseIdleConnections()
}

func GetConnections() Conns {
	s3Conn, err := s3Repo.GenerateS3()
	if err != nil {
		panic(err)
	}
	conn := RedisInteration.GetRedisConn()

	db, err := DatabaseControl.Connect()
	if err != nil {
		panic(err)
	}
	grpcConnect, err := Grpc.MakeGrpcConn()
	if err != nil {
		panic(err)
	}

	return Conns{
		S3:          s3Conn,
		Conn:        conn,
		Db:          db,
		GrpcConnect: grpcConnect,
	}
}
