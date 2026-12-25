package main

import (
	"Kaban/cmds"
	"Kaban/internal/Drivers/RepoEncrypterKeys"
	"Kaban/internal/Protocol/receive"
	"context"
	"errors"
	"log/slog"
	"runtime"
	"sync"
	"time"

	"github.com/awnumar/memguard"
	"github.com/gorilla/mux"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		slog.Error("Error to load env", "ERROR", err)
	}
	err = cmds.SetEnvironments()
	if err != nil {
		slog.Error("Error to set environments", "ERROR", err)
		return
	}
	cmds.SettingSlog()
	memguard.CatchInterrupt()
	defer memguard.Purge()
	connections, err := cmds.GetConnections()
	if err != nil {
		return
	}
	defer func() {
		recover()
		connections.CloseConnections()

	}()
	RepoEncrypterKeys.SetKeys()
	grpcCollector := cmds.GetGrpcCollector(connections.GrpcConn)
	router := mux.NewRouter()
	cryptoCollector := cmds.GetCryptoCollector()
	databaseCollector := cmds.GetDatabaseCollector(connections.DbConn)
	fileTransferringCollector := cmds.GetFileTransferringCollector(connections.S3Conn)
	parserCollector := cmds.GetParsersCollector()
	redisCollector := cmds.GetRedisCollector(connections.RedisConn)
	authTokensCollector := cmds.GetTokensAuthCollector()
	sessionCollector := cmds.GetSessionCollector()
	etcdCollector := cmds.GetEtcdCollector(&connections)

	apps := cmds.CollectApplicationBuilders(cmds.CollectorsApp{
		FileTransferringCollector: fileTransferringCollector,
		RedisCollector:            redisCollector,
		ParserCollector:           parserCollector,
		CryptoCollector:           cryptoCollector,
		DatabaseCollector:         databaseCollector,
		AuthTokensCollector:       authTokensCollector,
		EtcdCollector:             etcdCollector,
	})

	controllers := cmds.CollectControllers(cmds.CollectorsController{
		Apps:                apps,
		AuthTokensCollector: authTokensCollector,
		SessionCollector:    sessionCollector,
		Router:              router,
		ParserCollector:     parserCollector,
	})
	protocolFirst := cmds.GetEncryptedPacketBuilder(cmds.IncomeEncryptedPacketBuilder{
		CryptoGraph: cryptoCollector,
		Parser:      parserCollector.Parser,
	})

	preparingData, err := protocolFirst.GetEncryptedPacket()
	if err != nil {
		slog.Error("Error to get an encrypted packet", "ERROR", err)
		return
	}
	grpcMaker, err := grpcCollector.Reqs.Make(context.Background())
	if err != nil {
		return
	}
	data, err := grpcMaker.SetNewKeyRequest(preparingData)
	if err != nil {
		return
	}
	GetPacketData := cmds.GetCheckPacketBuilder(cmds.IncomeCheckPacketBuilder{
		Parser:      parserCollector.Parser,
		CryptoGraph: cryptoCollector,
	})

	timeDuration, err := GetPacketData.GetPacketData(data)
	if err != nil {
		slog.Error("Error to get a packet", "ERROR", err)
		return
	}
	ticker := time.NewTicker(timeDuration)
	defer ticker.Stop()

	var wg sync.WaitGroup
	wg.Go(func() {
		for _ = range ticker.C {
			exchangeTime, err := tryPacket(redisCollector, GetPacketData)
			if err != nil {
				slog.Error("Error to get a packet", "ERROR", err)
				return
			}
			ticker = time.NewTicker(exchangeTime)
		}
	})

	var serverConfig = cmds.ServerConfig(router)
	cmds.SetRouters(router, &controllers)
	runtime.GC()

	wg.Go(func() {
		slog.Info("The server started at", "Configure", serverConfig.Addr)
		if err = serverConfig.ListenAndServe(); err != nil {
			slog.Error("Server couldn't start", "Error", err)
			return

		}
	})
	wg.Wait()
}

var (
	ErrorGetPacket     = errors.New("error to get a new packet")
	ErrorDecryptPacket = errors.New("error to decrypt a packet")
)

func tryPacket(redisCollector cmds.RedisCollector, GetPacketData receive.GetNewKey) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()
	slog.Info("start the plan exchange", slog.Time("Time", time.Now()))
	packet, err := redisCollector.Read.GetKey(ctx)
	if err != nil {
		return 0, ErrorGetPacket
	}
	exchangeTime, err := GetPacketData.GetPacketData(packet)
	if err != nil {
		return 0, ErrorDecryptPacket
	}
	return exchangeTime, nil
}
