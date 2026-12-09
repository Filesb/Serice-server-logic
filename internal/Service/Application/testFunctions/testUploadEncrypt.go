package testFunctions

import (
	"Kaban/internal/DomainLevel"
	"Kaban/internal/Drivers/Crypto"
	"Kaban/internal/Drivers/FileTransferring/testFileTransfering"
	"Kaban/internal/Drivers/Parsers"
	redisTests "Kaban/internal/Drivers/RedisInteration/tests"
	"Kaban/internal/Drivers/RepoEncrypterKeys"
	"Kaban/internal/Service/Application"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
)

func TestEncryptUploading() Application.UploaderEncryptApplication {
	rsaK, _ := rsa.GenerateKey(rand.Reader, 2048)
	DomainLevel.GetCryptoKeys = RepoEncrypterKeys.NewTestEncrypterKeys(x509.MarshalPKCS1PrivateKey(rsaK))

	var fl = testFileTransfering.GetTestFlow()
	upload := Application.UploadEncrypt{
		NewUploadEncryptDataManage: Application.NewUploadEncryptDataManage{
			Encode: Parsers.GetNewParsing(),
		},
		NewUploadEncryptCrypto: Application.NewUploadEncryptCrypto{
			Generate: Crypto.GetNewGenerating(),
			Aes:      Crypto.NewAesGcmEncryption(),
			Rsa:      Crypto.NewRsaEncryption(),
		},
		NewUploadEncryptDelivery: Application.NewUploadEncryptDelivery{
			Uploader:    fl.U,
			RedisWriter: redisTests.NewRedisWriteTest(),
		},
	}
	return &upload
}
