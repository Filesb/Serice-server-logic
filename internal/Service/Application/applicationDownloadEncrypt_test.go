package Application

import (
	"Kaban/internal/DomainLevel"
	"Kaban/internal/Drivers/Crypto"
	"Kaban/internal/Drivers/Crypto/testCryptoFunctions"
	"Kaban/internal/Drivers/FileTransferring/testFileTransfering"
	"Kaban/internal/Drivers/Parsers"
	redisTests "Kaban/internal/Drivers/RedisInteration/tests"
	"Kaban/internal/Drivers/RepoEncrypterKeys"
	"Kaban/internal/Drivers/etcd/testFunctions"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"io"
	"testing"
)

const downloadTestContents = "Hello! It's an example"

func PrepareData() ([]byte, []byte) {
	text := []byte(downloadTestContents)
	data := make([]byte, 32)
	io.ReadFull(rand.Reader, data)
	aes, _ := Crypto.NewAesGcmEncryption().MakeCrypto(data, nil)
	cipherText, _ := aes.Encrypt(text)
	rsaK, _ := rsa.GenerateKey(rand.Reader, 2048)

	da, err := Parsers.GetNewParsing().Encode(DomainLevel.FileLabelsBytes{
		FileName: []byte("Hello!"),
		AesKey:   data,
	})
	if err != nil {
		panic(err)
	}

	DomainLevel.GetCryptoKeys = RepoEncrypterKeys.NewTestEncrypterKeys(x509.MarshalPKCS1PrivateKey(rsaK))

	rsaC, _ := Crypto.NewRsaEncryption().MakeCrypto(x509.MarshalPKCS1PrivateKey(rsaK), nil)
	labels, _ := rsaC.Encrypt(da)

	return labels, cipherText
}

func TestDownloadEncrypt_DownloadEncryptApplication(t *testing.T) {
	type fields struct {
		NewDownloadEncryptDelivery    NewDownloadEncryptDelivery
		NewDownloadEncryptCrypto      NewDownloadEncryptCrypto
		NewDownloadEncryptFileControl NewDownloadEncryptFileControl
		Decoder                       DomainLevel.Decoder
		downloadFails                 bool
	}

	type args struct {
		data DownloadEncryptIncomeData
	}

	defaultArgs := func() args {

		return args{
			data: DownloadEncryptIncomeData{
				dst:           io.MultiWriter(),
				Ctx:           context.Background(),
				EncryptedName: "12345",
			},
		}
	}
	previousKeys := DomainLevel.GetCryptoKeys
	t.Cleanup(func() { DomainLevel.GetCryptoKeys = previousKeys })
	label, cipherText := PrepareData()
	defaultfields := fields{
		NewDownloadEncryptDelivery: NewDownloadEncryptDelivery{
			DeleterRedis: redisTests.NewRedisDeleteTest(),
			WriterRedis:  redisTests.NewRedisWriteTest(),
			EventReader:  testFunctions.NewEtcdReadTest(0, label),
			EventWriter:  testFunctions.NewEtcdWrite(0, label),
		},
		NewDownloadEncryptCrypto: NewDownloadEncryptCrypto{
			Aes: Crypto.NewAesGcmEncryption(),
			Rsa: Crypto.NewRsaEncryption(),
		},
		NewDownloadEncryptFileControl: NewDownloadEncryptFileControl{
			Uploader:   nil,
			Downloader: nil,
		},
		Decoder: Parsers.GetNewParsing(),
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name:    "test1",
			fields:  defaultfields,
			args:    defaultArgs(),
			wantErr: false,
		},
		{
			name: "test2",
			fields: fields{
				NewDownloadEncryptDelivery: defaultfields.NewDownloadEncryptDelivery,
				NewDownloadEncryptCrypto: NewDownloadEncryptCrypto{
					Aes: testCryptoFunctions.NewAesCtrError{},
					Rsa: defaultfields.NewDownloadEncryptCrypto.Rsa,
				},
				NewDownloadEncryptFileControl: defaultfields.NewDownloadEncryptFileControl,
				Decoder:                       Parsers.GetNewParsing(),
			},
			args:    defaultArgs(),
			wantErr: true,
		},
		{
			name: "test3",
			fields: fields{
				NewDownloadEncryptDelivery:    defaultfields.NewDownloadEncryptDelivery,
				NewDownloadEncryptCrypto:      defaultfields.NewDownloadEncryptCrypto,
				NewDownloadEncryptFileControl: NewDownloadEncryptFileControl{},
				Decoder:                       Parsers.GetNewParsing(),
				downloadFails:                 true,
			},
			args: args{
				data: DownloadEncryptIncomeData{
					dst:           io.MultiWriter(),
					Ctx:           context.Background(),
					EncryptedName: "12345",
				},
			},
			wantErr: true,
		},
		{
			name: "test4",
			fields: fields{
				NewDownloadEncryptDelivery: NewDownloadEncryptDelivery{
					DeleterRedis: defaultfields.NewDownloadEncryptDelivery.DeleterRedis,
					WriterRedis:  defaultfields.NewDownloadEncryptDelivery.WriterRedis,
					EventReader:  testFunctions.NewEtcdReadTest(0, label),
					EventWriter:  testFunctions.NewEtcdWrite(1, label),
				},
				NewDownloadEncryptCrypto:      defaultfields.NewDownloadEncryptCrypto,
				NewDownloadEncryptFileControl: defaultfields.NewDownloadEncryptFileControl,
				Decoder:                       defaultfields.Decoder,
			},
			args:    defaultArgs(),
			wantErr: false,
		},
		{
			name: "test5",
			fields: fields{
				NewDownloadEncryptDelivery: NewDownloadEncryptDelivery{
					DeleterRedis: defaultfields.NewDownloadEncryptDelivery.DeleterRedis,
					WriterRedis:  defaultfields.NewDownloadEncryptDelivery.WriterRedis,
					EventReader:  defaultfields.NewDownloadEncryptDelivery.EventReader,
					EventWriter:  testFunctions.NewEtcdWrite(1, label),
				},
				NewDownloadEncryptCrypto: NewDownloadEncryptCrypto{
					Aes: testCryptoFunctions.NewAesGcmError(),
					Rsa: testCryptoFunctions.NewRsaError(),
				},
				NewDownloadEncryptFileControl: defaultfields.NewDownloadEncryptFileControl,
				Decoder:                       defaultfields.Decoder,
			},
			args:    defaultArgs(),
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := testFileTransfering.GetTestFlow()
			destination := testFileTransfering.GetTestFlow()
			seed, err := source.U.Make(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if err := seed.Upload(bytes.NewReader(cipherText)); err != nil {
				t.Fatal(err)
			}
			tt.fields.NewDownloadEncryptFileControl.Downloader = source.D
			if tt.fields.downloadFails {
				tt.fields.NewDownloadEncryptFileControl.Downloader = testFileTransfering.GetTestErrorFlow().D
			}
			tt.fields.NewDownloadEncryptFileControl.Uploader = destination.U
			s := &DownloadEncrypt{
				NewDownloadEncryptDelivery:    tt.fields.NewDownloadEncryptDelivery,
				NewDownloadEncryptCrypto:      tt.fields.NewDownloadEncryptCrypto,
				NewDownloadEncryptFileControl: tt.fields.NewDownloadEncryptFileControl,
				Decoder:                       tt.fields.Decoder,
			}
			if err := s.DownloadEncryptApplication(tt.args.data); (err != nil) != tt.wantErr {
				t.Errorf("DownloadEncryptApplication() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && string(destination.Check()) != downloadTestContents {
				t.Errorf("downloaded %q, want %q", destination.Check(), downloadTestContents)
			}
		})
	}
}

type encryptedFileData struct {
	cipherNew       []byte
	cipherOld       []byte
	cipherUndefined []byte
}

func getFileDataPrepareData() encryptedFileData {
	d, _ := Parsers.GetNewParsing().Encode(DomainLevel.FileLabelsBytes{
		FileName: []byte("test"),
		AesKey:   []byte("test"),
	})

	rsaKeyNew, _ := rsa.GenerateKey(rand.Reader, 2048)
	rsaKeyOld, _ := rsa.GenerateKey(rand.Reader, 2048)
	rsaKeyUndefined, _ := rsa.GenerateKey(rand.Reader, 2048)

	DomainLevel.GetCryptoKeys = RepoEncrypterKeys.NewTestGetFileData()
	DomainLevel.GetCryptoKeys.UpdateOldKey(x509.MarshalPKCS1PrivateKey(rsaKeyOld))
	DomainLevel.GetCryptoKeys.UpdateNewKey(x509.MarshalPKCS1PrivateKey(rsaKeyNew))

	rsaNewKey, _ := Crypto.NewRsaEncryption().MakeCrypto(x509.MarshalPKCS1PrivateKey(rsaKeyNew), nil)
	cipherNew, _ := rsaNewKey.Encrypt(d)
	rsaOld, _ := Crypto.NewRsaEncryption().MakeCrypto(x509.MarshalPKCS1PrivateKey(rsaKeyOld), nil)
	cipherOld, _ := rsaOld.Encrypt(d)

	rsaUndefined, _ := Crypto.NewRsaEncryption().MakeCrypto(x509.MarshalPKCS1PrivateKey(rsaKeyUndefined), nil)
	cipherUndefined, _ := rsaUndefined.Encrypt(d)

	return encryptedFileData{
		cipherNew:       cipherNew,
		cipherOld:       cipherOld,
		cipherUndefined: cipherUndefined,
	}
}
func TestDownloadEncrypt_getFileData(t *testing.T) {
	previousKeys := DomainLevel.GetCryptoKeys
	t.Cleanup(func() { DomainLevel.GetCryptoKeys = previousKeys })
	data := getFileDataPrepareData()
	type fields struct {
		NewDownloadEncryptDelivery    NewDownloadEncryptDelivery
		NewDownloadEncryptCrypto      NewDownloadEncryptCrypto
		NewDownloadEncryptFileControl NewDownloadEncryptFileControl
		Decoder                       DomainLevel.Decoder
	}
	type args struct {
		fileInfoInBytes []byte
	}
	defaultFields := fields{
		NewDownloadEncryptCrypto: NewDownloadEncryptCrypto{
			Rsa: Crypto.NewRsaEncryption(),
		},
		Decoder: Parsers.GetNewParsing(),
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name:   "test1",
			fields: defaultFields,
			args: args{
				fileInfoInBytes: data.cipherNew,
			},
			wantErr: false,
		},
		{
			name:   "test2",
			fields: defaultFields,
			args: args{
				fileInfoInBytes: data.cipherOld,
			},
			wantErr: false,
		},
		{
			name:   "test3",
			fields: defaultFields,
			args: args{
				fileInfoInBytes: data.cipherUndefined,
			},
			wantErr: true,
		},
		{
			name: "test4",
			fields: fields{
				NewDownloadEncryptDelivery: defaultFields.NewDownloadEncryptDelivery,
				NewDownloadEncryptCrypto: NewDownloadEncryptCrypto{
					Aes: defaultFields.NewDownloadEncryptCrypto.Aes,
					Rsa: testCryptoFunctions.NewRsaBadDecrypt(),
				},
				NewDownloadEncryptFileControl: defaultFields.NewDownloadEncryptFileControl,
				Decoder:                       defaultFields.Decoder,
			},
			args: args{
				fileInfoInBytes: data.cipherNew,
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &DownloadEncrypt{
				NewDownloadEncryptDelivery:    tt.fields.NewDownloadEncryptDelivery,
				NewDownloadEncryptCrypto:      tt.fields.NewDownloadEncryptCrypto,
				NewDownloadEncryptFileControl: tt.fields.NewDownloadEncryptFileControl,
				Decoder:                       tt.fields.Decoder,
			}
			d1, d2, err := s.getFileData(tt.args.fileInfoInBytes)
			if (err != nil) != tt.wantErr {
				t.Errorf("getFileData() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if d1 == nil != tt.wantErr {
				t.Errorf("getFileData() a first key is nil %v", d1)
				return
			}
			if d2 == nil != tt.wantErr {
				t.Errorf("getFileData() a first key is nil %v", d2)
			}
		})
	}
}

func TestDownloadEncrypt_decryptFile(t *testing.T) {

	prepareDataNormal := func(inputData []byte) ([]byte, []byte) {

		key := make([]byte, 32)
		io.ReadFull(rand.Reader, key)
		_crypto, _ := Crypto.NewAesGcmEncryption().MakeCrypto(key, nil)
		cipherText, _ := _crypto.Encrypt(key)

		return cipherText, key
	}
	prepareDataError := func(inputData []byte) ([]byte, []byte) {
		key := make([]byte, 32)
		io.ReadFull(rand.Reader, key)
		_crypto, _ := Crypto.NewAesGcmEncryption().MakeCrypto(key, nil)
		cipherText, _ := _crypto.Encrypt(key)
		return cipherText, make([]byte, 32)
	}
	type fields struct {
		NewDownloadEncryptCrypto NewDownloadEncryptCrypto
	}
	type args struct {
		AesKey []byte
		src    DomainLevel.Download
		dst    DomainLevel.Upload
	}
	defaultFields := fields{
		NewDownloadEncryptCrypto: NewDownloadEncryptCrypto{
			Aes: Crypto.NewAesGcmEncryption(),
		},
	}
	tests := []struct {
		name      string
		fields    fields
		args      args
		inputData []byte
		flow      testFileTransfering.TestDecryptFile
		data      func(inputData []byte) ([]byte, []byte)
		wantErr   bool
	}{
		{
			name:      "test1",
			fields:    defaultFields,
			args:      args{},
			inputData: []byte("Hello!Hello!Hello!Hello!Hello!Hello!Hello!Hello!Hello!Hello!Hello!Hello!Hello!Hello!Hello!Hello!"),
			flow:      testFileTransfering.GetNormalFlow(),
			data:      prepareDataNormal,
			wantErr:   false,
		},
		{
			name:      "test2",
			fields:    defaultFields,
			args:      args{},
			inputData: []byte("Hello!"),
			flow:      testFileTransfering.GetNormalFlow(),
			data:      prepareDataError,
			wantErr:   true,
		},
		{
			name:      "test3",
			fields:    defaultFields,
			args:      args{},
			inputData: []byte("TestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTest"),
			flow:      testFileTransfering.GetTestErrorFlowErrorDecryptFile(),
			data:      prepareDataNormal,
			wantErr:   true,
		},
		{
			name: "test4",
			fields: fields{
				NewDownloadEncryptCrypto: NewDownloadEncryptCrypto{
					Aes: testCryptoFunctions.NewAesCtrError{},
				},
			},
			args:      args{},
			inputData: []byte("TestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTest"),
			flow:      testFileTransfering.GetNormalFlow(),
			data:      prepareDataNormal,
			wantErr:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &DownloadEncrypt{
				NewDownloadEncryptCrypto: tt.fields.NewDownloadEncryptCrypto,
			}
			cipherText, key := tt.data(tt.inputData)

			tt.flow.SetCipherText(cipherText)
			tt.args.AesKey = key
			_u, _ := tt.flow.U.Make(nil)
			tt.args.dst = _u
			_d, _ := tt.flow.D.Make(nil)
			tt.args.src = _d
			if err := s.decryptFile(tt.args.AesKey, tt.args.src, tt.args.dst); (err != nil) != tt.wantErr {
				t.Errorf("decryptFile() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			tt.flow.Reset()

		})
	}
}
