package Application

import (
	"Kaban/internal/DomainLevel"
	"Kaban/internal/Drivers/Crypto"
	"Kaban/internal/Drivers/Crypto/testCryptoFunctions"
	"Kaban/internal/Drivers/FileTransferring/testFileTransfering"
	"Kaban/internal/Drivers/Parsers"
	redisTests "Kaban/internal/Drivers/RedisInteration/tests"
	"Kaban/internal/Drivers/RepoEncrypterKeys"
	"bytes"
	"context"
	"crypto/rand"
	"io"
	"testing"
	"time"
)

func TestUploadEncrypt_encryptFile(t *testing.T) {
	type fields struct {
		NewUploadEncryptDataManage NewUploadEncryptDataManage
		NewUploadEncryptCrypto     NewUploadEncryptCrypto
	}
	type args struct {
		data []byte
		ctx  context.Context
	}

	defaultFields := fields{
		NewUploadEncryptDataManage: NewUploadEncryptDataManage{
			Encode: Parsers.GetNewParsing(),
		},
		NewUploadEncryptCrypto: NewUploadEncryptCrypto{
			Generate: Crypto.GetNewGenerating(),
			Aes:      Crypto.NewAesGcmEncryption(),
			Rsa:      Crypto.NewRsaEncryption(),
		},
	}
	defaultArgs := args{
		data: func() []byte {
			data := make([]byte, defaultFields.NewUploadEncryptCrypto.Aes.GetRequiredOverheadSize()+32)
			io.ReadFull(rand.Reader, data)
			return data
		}(),
		ctx: context.Background(),
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name:    "test1",
			fields:  defaultFields,
			args:    defaultArgs,
			wantErr: false,
		},
		{
			name:   "test2",
			fields: defaultFields,
			args: args{

				data: func() []byte {
					data := make([]byte, 32+16)
					io.ReadFull(rand.Reader, data)
					return data
				}(),
				ctx: defaultArgs.ctx,
			},
			wantErr: true,
		},
		{
			name: "test3",
			fields: fields{
				NewUploadEncryptDataManage: defaultFields.NewUploadEncryptDataManage,
				NewUploadEncryptCrypto: NewUploadEncryptCrypto{
					Aes: Crypto.NewAesCtr(),
				},
			},
			args: args{

				data: func() []byte {
					data := make([]byte, 32+12)
					io.ReadFull(rand.Reader, data)
					return data
				}(),
				ctx: defaultArgs.ctx,
			},
			wantErr: true,
		},
		{
			name:   "test4",
			fields: defaultFields,
			args: args{

				data: nil,
				ctx:  context.Background(),
			},
			wantErr: true,
		},
		{
			name: "test5",
			fields: fields{
				NewUploadEncryptDataManage: defaultFields.NewUploadEncryptDataManage,
				NewUploadEncryptCrypto: NewUploadEncryptCrypto{
					Generate: Crypto.GetNewGenerating(),
					Aes:      Crypto.NewAesCtr(),
					Rsa:      defaultFields.NewUploadEncryptCrypto.Rsa,
				},
			},
			args: args{

				data: nil,
				ctx:  defaultArgs.ctx,
			},
			wantErr: true,
		},
		{
			name: "encryption error with nonempty input",
			fields: fields{
				NewUploadEncryptDataManage: defaultFields.NewUploadEncryptDataManage,
				NewUploadEncryptCrypto: NewUploadEncryptCrypto{
					Generate: defaultFields.NewUploadEncryptCrypto.Generate,
					Aes:      testCryptoFunctions.NewAesGcmError(),
				},
			},
			args: args{

				data: func() []byte {
					key := make([]byte, 32+defaultFields.NewUploadEncryptCrypto.Aes.GetRequiredOverheadSize())
					io.ReadFull(rand.Reader, key)
					return key
				}(),
				ctx: defaultArgs.ctx,
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sa := &UploadEncrypt{
				NewUploadEncryptDataManage: tt.fields.NewUploadEncryptDataManage,
				NewUploadEncryptCrypto:     tt.fields.NewUploadEncryptCrypto,
			}
			src := bytes.NewReader([]byte("Example data!"))
			dst, err := testFileTransfering.GetTestFlow().U.Make(tt.args.ctx)
			if err != nil {
				t.Fatal(err)
			}
			if err := sa.encryptFile(tt.args.ctx, src, dst, tt.args.data); (err != nil) != tt.wantErr {
				t.Errorf("encryptFile() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
func TestUploadEncrypt_UploadEncryptApplication(t *testing.T) {
	type fields struct {
		NewUploadEncryptDataManage NewUploadEncryptDataManage
		NewUploadEncryptCrypto     NewUploadEncryptCrypto
		Keys                       DomainLevel.CryptoKeys
		NewUploadEncryptDelivery   NewUploadEncryptDelivery
	}
	type args struct {
		makeArgs func() args
		data     UploadEncryptIncomeData
	}

	defaultFields := fields{
		NewUploadEncryptDataManage: NewUploadEncryptDataManage{
			Encode: Parsers.GetNewParsing(),
		},
		NewUploadEncryptCrypto: NewUploadEncryptCrypto{
			Generate: Crypto.GetNewGenerating(),
			Aes:      Crypto.NewAesGcmEncryption(),
			Rsa:      Crypto.NewRsaEncryption(),
		},
		Keys: func() DomainLevel.CryptoKeys {
			DomainLevel.GetCryptoKeys = RepoEncrypterKeys.NewNormalKeyTest()
			return DomainLevel.GetCryptoKeys
		}(),
		NewUploadEncryptDelivery: func() NewUploadEncryptDelivery {
			flow := testFileTransfering.GetTestFlow()
			d := NewUploadEncryptDelivery{
				Uploader:    flow.U,
				RedisWriter: redisTests.NewRedisWriteTest(),
			}
			return d
		}(),
	}

	defaultArgs := args{
		makeArgs: func() args {
			d := UploadEncryptIncomeData{
				File: bytes.NewReader([]byte("Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!Hello!!")),
				Name: []byte("Hello"),
				Ctx:  context.Background(),
				Size: 100,
			}
			return args{
				data: d,
			}
		},
	}

	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name:    "test1",
			fields:  defaultFields,
			args:    defaultArgs.makeArgs(),
			wantErr: false,
		},
		{
			name:   "test2",
			fields: defaultFields,
			args: args{
				data: UploadEncryptIncomeData{
					File: defaultArgs.data.File,
					Name: defaultArgs.data.Name,
					Ctx:  defaultArgs.data.Ctx,
					Size: 1000 * 1024 * 1024,
				},
			},
			wantErr: true,
		},
		{
			name: "test3",
			fields: fields{
				NewUploadEncryptDataManage: defaultFields.NewUploadEncryptDataManage,
				NewUploadEncryptCrypto: NewUploadEncryptCrypto{
					Generate: defaultFields.NewUploadEncryptCrypto.Generate,
					Aes:      testCryptoFunctions.NewAesGcmError(),
					Rsa:      defaultFields.NewUploadEncryptCrypto.Rsa,
				},
				Keys:                     defaultFields.Keys,
				NewUploadEncryptDelivery: defaultFields.NewUploadEncryptDelivery,
			},
			args:    defaultArgs.makeArgs(),
			wantErr: true,
		},
		{
			name: "test4",
			fields: fields{
				NewUploadEncryptDataManage: defaultFields.NewUploadEncryptDataManage,
				NewUploadEncryptCrypto: NewUploadEncryptCrypto{
					Generate: defaultFields.NewUploadEncryptCrypto.Generate,
					Aes:      defaultFields.NewUploadEncryptCrypto.Aes,
					Rsa:      testCryptoFunctions.NewRsaError(),
				},
				Keys:                     defaultFields.Keys,
				NewUploadEncryptDelivery: defaultFields.NewUploadEncryptDelivery,
			},
			args:    defaultArgs.makeArgs(),
			wantErr: true,
		},
		{
			name: "test5",
			fields: fields{
				NewUploadEncryptDataManage: defaultFields.NewUploadEncryptDataManage,
				NewUploadEncryptCrypto:     defaultFields.NewUploadEncryptCrypto,
				Keys:                       defaultFields.Keys,
				NewUploadEncryptDelivery: NewUploadEncryptDelivery{
					Uploader:    defaultFields.NewUploadEncryptDelivery.Uploader,
					RedisWriter: redisTests.NewRedisWriteTest(1),
				},
			},
			args:    defaultArgs.makeArgs(),
			wantErr: true,
		},
		{
			name: "test6",
			fields: fields{
				NewUploadEncryptDataManage: defaultFields.NewUploadEncryptDataManage,
				NewUploadEncryptCrypto:     defaultFields.NewUploadEncryptCrypto,
				Keys:                       defaultFields.Keys,
				NewUploadEncryptDelivery: NewUploadEncryptDelivery{
					Uploader:    defaultFields.NewUploadEncryptDelivery.Uploader,
					RedisWriter: redisTests.NewRedisWriteTest(1),
				},
			},
			args:    defaultArgs.makeArgs(),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := &UploadEncrypt{
				NewUploadEncryptDataManage: tt.fields.NewUploadEncryptDataManage,
				NewUploadEncryptCrypto:     tt.fields.NewUploadEncryptCrypto,
				NewUploadEncryptDelivery:   tt.fields.NewUploadEncryptDelivery,
			}
			_, err := u.UploadEncryptApplication(tt.args.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("UploadEncryptApplication() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			time.Sleep(10 * time.Millisecond)
		})
	}
}
