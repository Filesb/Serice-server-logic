package Application

import (
	"Kaban/internal/DomainLevel"
	"Kaban/internal/Drivers/Crypto"
	"Kaban/internal/Drivers/FileTransferring/testFileTransfering"
	"Kaban/internal/Drivers/Parsers"
	redisTests "Kaban/internal/Drivers/RedisInteration/tests"
	"Kaban/internal/Drivers/RepoEncrypterKeys"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"testing"
)

func TestNewUpload_UploadApplication(t *testing.T) {
	rsaK, _ := rsa.GenerateKey(rand.Reader, 2048)

	DomainLevel.GetCryptoKeys = RepoEncrypterKeys.NewTestEncrypterKeys(x509.MarshalPKCS1PrivateKey(rsaK))
	type args struct {
		r UploadIncomeData
	}

	inputData := bytes.NewReader([]byte("Hello!"))
	defaultFields := NewUpload{
		Generator: Crypto.GetNewGenerating(),
		Encode:    Parsers.GetNewParsing(),
		NewFileUploaderDelivery: NewFileUploaderDelivery{
			Uploader:   testFileTransfering.GetTestFlow().U,
			WriteRedis: redisTests.NewRedisWriteTest(),
		},
	}
	defaultParams := args{
		UploadIncomeData{
			File: inputData,
			Name: "12345",
			Size: 100,
			Ctx:  context.Background(),
		},
	}
	tests := []struct {
		name    string
		fields  NewUpload
		args    args
		wantErr bool
	}{
		{
			name:    "test1",
			fields:  defaultFields,
			args:    defaultParams,
			wantErr: false,
		},
		{
			name:   "test2",
			fields: defaultFields,
			args: args{
				r: UploadIncomeData{
					File: defaultParams.r.File,
					Name: defaultParams.r.Name,
					Size: 700 * 1024 * 1024,
					Ctx:  defaultParams.r.Ctx,
				},
			},
			wantErr: true,
		},
		{
			name: "test3",
			fields: NewUpload{
				Generator: defaultFields.Generator,
				Encode:    defaultFields.Encode,
				NewFileUploaderDelivery: NewFileUploaderDelivery{
					Uploader:   testFileTransfering.GetTestErrorFlow().U,
					WriteRedis: redisTests.NewRedisWriteTest(),
				},
			},
			args:    defaultParams,
			wantErr: true,
		},
		{
			name: "test4",
			fields: NewUpload{
				Generator:               defaultFields.Generator,
				Encode:                  Parsers.GetParseError(),
				NewFileUploaderDelivery: defaultFields.NewFileUploaderDelivery,
			},
			args:    defaultParams,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.fields.UploadApplication(tt.args.r)
			if (err != nil) != tt.wantErr {
				t.Errorf("UploadApplication() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

		})
	}
}
