package testFunctions

import (
	"Kaban/internal/Drivers/Crypto"
	"Kaban/internal/Drivers/FileTransferring/testFileTransfering"
	"Kaban/internal/Drivers/Parsers"
	redisTests "Kaban/internal/Drivers/RedisInteration/tests"
	"Kaban/internal/Service/Application"
)

func TestUpload() Application.UploadApplication {
	u := Application.NewUpload{
		Generator: Crypto.GetNewGenerating(),
		Encode:    Parsers.GetNewParsing(),
		NewFileUploaderDelivery: Application.NewFileUploaderDelivery{
			Uploader:   testFileTransfering.GetNormalFlow().U,
			WriteRedis: redisTests.NewRedisWriteTest(),
		},
	}
	return &u
}
