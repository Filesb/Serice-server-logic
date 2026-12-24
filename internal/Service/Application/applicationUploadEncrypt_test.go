package Application

import (
	"Kaban/internal/DomainLevel"
	"Kaban/internal/Drivers/Crypto"
	"Kaban/internal/Drivers/Crypto/testCryptoFunctions"
	"Kaban/internal/Drivers/FileTransferring/testFileTransfering"
	"Kaban/internal/Drivers/Parsers"
	"Kaban/internal/Drivers/RepoEncrypterKeys"
	etcdTests "Kaban/internal/Drivers/etcd/testFunctions"
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"testing"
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

type uploadEventRecorder struct {
	etcdTests.EtcdWriteTest
	key     string
	payload []byte
	calls   int
	err     error
}

func (w *uploadEventRecorder) SendKey(ctx context.Context, key, payload []byte) error {
	w.calls++
	w.key = string(key)
	w.payload = bytes.Clone(payload)
	if err := ctx.Err(); err != nil {
		return err
	}
	return w.err
}

func TestUploadEncrypt_UploadEncryptApplication(t *testing.T) {
	previousKeys := DomainLevel.GetCryptoKeys
	DomainLevel.GetCryptoKeys = RepoEncrypterKeys.NewNormalKeyTest()
	t.Cleanup(func() { DomainLevel.GetCryptoKeys = previousKeys })

	writeErr := errors.New("etcd write failed")
	const contents = "example file contents"
	for _, tc := range []struct {
		name       string
		size       int64
		aes, rsa   DomainLevel.CryptoMaker
		writeErr   error
		wantErr    bool
		wantWrites int
	}{
		{name: "stores metadata", wantWrites: 1},
		{name: "file too large", size: FileMaxSize, wantErr: true},
		{name: "file encryption fails", aes: testCryptoFunctions.NewAesGcmError(), wantErr: true},
		{name: "metadata encryption fails", rsa: testCryptoFunctions.NewRsaError(), wantErr: true},
		{name: "etcd write fails", writeErr: writeErr, wantErr: true, wantWrites: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writer := &uploadEventRecorder{err: tc.writeErr}
			app := UploadEncrypt{
				NewUploadEncryptDataManage: NewUploadEncryptDataManage{Encode: Parsers.GetNewParsing()},
				NewUploadEncryptCrypto: NewUploadEncryptCrypto{
					Generate: Crypto.GetNewGenerating(),
					Aes:      Crypto.NewAesGcmEncryption(),
					Rsa:      Crypto.NewRsaEncryption(),
				},
				NewUploadEncryptDelivery: NewUploadEncryptDelivery{
					Uploader:   testFileTransfering.GetTestFlow().U,
					EvenWriter: writer,
				},
			}
			if tc.aes != nil {
				app.Aes = tc.aes
			}
			if tc.rsa != nil {
				app.Rsa = tc.rsa
			}
			size := int64(len(contents))
			if tc.size != 0 {
				size = tc.size
			}
			name, err := app.UploadEncryptApplication(UploadEncryptIncomeData{
				File: bytes.NewBufferString(contents), Name: []byte("report.txt"), Ctx: t.Context(), Size: size,
			})
			if (err != nil) != tc.wantErr || (tc.writeErr != nil && !errors.Is(err, tc.writeErr)) {
				t.Fatalf("UploadEncryptApplication returned %v", err)
			}
			if writer.calls != tc.wantWrites {
				t.Fatalf("SendKey called %d times, want %d", writer.calls, tc.wantWrites)
			}
			if err != nil {
				if name != "" {
					t.Errorf("failed upload returned name %q", name)
				}
				return
			}
			if name == "" || writer.key != name || len(writer.payload) == 0 {
				t.Errorf("upload returned %q, stored key %q with %d bytes of metadata", name, writer.key, len(writer.payload))
			}
		})
	}
}
