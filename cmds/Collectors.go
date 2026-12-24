//A collector layer is a collection of functions that build
//necessary modules. This layer is an entry point of a program
//Warning! Every name in the collector must follow this syntax - ModuleNameCollector for structs and functions

package cmds

import (
	"Kaban/internal/Deliver/httpController"
	"Kaban/internal/Drivers/Crypto"
	"Kaban/internal/Drivers/DatabaseControl"
	"Kaban/internal/Drivers/FileTransferring/TransferringHttpRepo"
	"Kaban/internal/Drivers/FileTransferring/s3Repo"
	grcRec "Kaban/internal/Drivers/Grpc/GrpcRequests"
	"Kaban/internal/Drivers/Parsers"
	"Kaban/internal/Drivers/RedisInteration"
	"Kaban/internal/Drivers/Tokens"
	"Kaban/internal/Drivers/etcd"

	grpcHub "Kaban/internal/Drivers/Grpc"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

type CryptoCollector struct {
	RsaRealization    Crypto.RsaEncryption
	AesGcmRealization Crypto.AesEncryption
	AesCtrRealization Crypto.AesCtrEncryption
	RsaSigns          Crypto.RsaSign
	Generate          Crypto.Generating
	CryptoCheck       Crypto.Checking
}

func GetCryptoCollector() CryptoCollector {
	return CryptoCollector{
		RsaRealization:    *Crypto.NewRsaEncryption(),
		AesGcmRealization: Crypto.NewAesGcmEncryption(),
		AesCtrRealization: *Crypto.NewAesCtr(),
		RsaSigns:          *Crypto.NewRsaSigner(),
		Generate:          Crypto.GetNewGenerating(),
		CryptoCheck:       *Crypto.GetNewChecking(),
	}
}

type DatabaseCollector struct {
	Check *DatabaseControl.CheckerDb
	Read  *DatabaseControl.Read
	Write *DatabaseControl.Writer
}

func GetDatabaseCollector(conn *pgxpool.Pool) DatabaseCollector {
	DatabaseControl.SetHub(conn)
	return DatabaseCollector{
		Check: DatabaseControl.NewCheckerDb(),
		Read:  DatabaseControl.NewRead(),
		Write: DatabaseControl.NewWriter(),
	}
}

type S3FileTransferringCollector struct {
	Upload   s3Repo.S3Upload
	Download s3Repo.S3Download
}
type HttpFileTransferringCollector struct {
	Upload TransferringHttpRepo.HttpUploader
}
type FileTransferringCollector struct {
	S3FileTransferringCollector
	HttpFileTransferringCollector
}

func GetFileTransferringCollector(connection *s3Repo.Connection) FileTransferringCollector {
	return FileTransferringCollector{
		S3FileTransferringCollector: S3FileTransferringCollector{
			Upload:   s3Repo.NewS3Upload(connection),
			Download: s3Repo.NewS3Downloader(connection),
		},
		HttpFileTransferringCollector: HttpFileTransferringCollector{
			Upload: *TransferringHttpRepo.NewHttpUploader(),
		},
	}
}

type GrpcCollector struct {
	Reqs grcRec.SetNewKeyRequest
}

func GetGrpcCollector(g *grpc.ClientConn) GrpcCollector {
	grpcHub.SetHub(g)
	return GrpcCollector{
		Reqs: grcRec.GetNewSetNewKeyRequest(),
	}
}

type ParsersCollector struct {
	Parser Parsers.Parsing
}

func GetParsersCollector() ParsersCollector {
	return ParsersCollector{
		Parser: Parsers.GetNewParsing(),
	}
}

type RedisCollector struct {
	Read   RedisInteration.RedisRead
	Write  RedisInteration.RedisWrite
	Check  RedisInteration.RedisCheck
	Delete RedisInteration.RedisDelete
}

func GetRedisCollector(r *redis.Client) RedisCollector {
	return RedisCollector{
		Read:   RedisInteration.NewRedisRead(r),
		Write:  *RedisInteration.NewRedisWrite(r),
		Check:  RedisInteration.NewRedisCheck(r),
		Delete: RedisInteration.NewRedisDelete(r),
	}
}

type TokensAuthCollector struct {
	Jwt Tokens.JwtToken
	Rf  Tokens.RfToken
}

func GetTokensAuthCollector() TokensAuthCollector {
	return TokensAuthCollector{
		Jwt: *Tokens.NewJwtToken(),
		Rf:  *Tokens.NewRfToken(),
	}
}

func GetSessionCollector() httpController.Session {
	return httpController.GetNewSessionConnect()
}

type EtcdCollector struct {
	Writer etcd.EtcdWriter
	Reader etcd.EtcdReader
}

func GetEtcdCollector(conn *Conns) EtcdCollector {

	return EtcdCollector{
		Writer: *etcd.NewEtcdWriter(conn.EtcdConn),
		Reader: *etcd.NewEtcdReader(conn.EtcdConn),
	}
}
