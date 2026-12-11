package Application

import (
	"Kaban/internal/DomainLevel"
	"bytes"
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"Kaban/internal/Drivers/Crypto"
	"Kaban/internal/Drivers/FileTransferring/TransferringHttpRepo"
	"Kaban/internal/Drivers/FileTransferring/testFileTransfering"
	"Kaban/internal/Drivers/Parsers"
	"Kaban/internal/Drivers/RedisInteration"
	redisTests "Kaban/internal/Drivers/RedisInteration/tests"
)

func TestNewDownload_DownloadApplication(t *testing.T) {
	const contents = "file contents"
	flow := testFileTransfering.GetTestFlow()
	src, err := flow.U.Make(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := src.Upload(strings.NewReader(contents)); err != nil {
		t.Fatal(err)
	}
	app := NewDownload{
		DownloadFileControl: DownloadFileControl{
			Downloader: flow.D, Uploader: TransferringHttpRepo.NewHttpUploader(),
			Deleter: flow.D_, Decoder: Parsers.GetNewParsing(),
		},
		Reader: redisTests.NewRedisTestDownloadEncrypt([]byte(`"report.txt"`)),
		Writer: redisTests.NewRedisWriteTest(),
	}
	dst := httptest.NewRecorder()
	if err := app.DownloadApplication(t.Context(), "file-id", dst); err != nil {
		t.Fatal(err)
	}
	if dst.Body.String() != contents {
		t.Errorf("downloaded %q, want %q", dst.Body.String(), contents)
	}

	app.Reader = redisTests.NewRedisReadTest(1)
	dst = httptest.NewRecorder()
	err = app.DownloadApplication(t.Context(), "missing-id", dst)
	if !errors.Is(err, RedisInteration.ErrorFindFileInfo) || dst.Body.Len() != 0 {
		t.Errorf("expected a lookup error and an empty response, got %v and %d bytes", err, dst.Body.Len())
	}
}

func TestDecryptFileInfo(t *testing.T) {
	key := make([]byte, 32)
	maker := Crypto.NewAesGcmEncryption()
	cipher, err := maker.MakeCrypto(key, nil)
	if err != nil {
		t.Fatal(err)
	}
	info := []byte("file metadata")
	encrypted, err := cipher.Encrypt(info)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decryptFileInfo(encrypted, maker, key)
	if err != nil || !bytes.Equal(got, info) {
		t.Fatalf("decryptFileInfo returned %q, %v; want %q", got, err, info)
	}
	if _, err := decryptFileInfo(nil, maker, key); !errors.Is(err, Crypto.ErrorInvalidData) {
		t.Errorf("empty ciphertext returned %v, want %v", err, Crypto.ErrorInvalidData)
	}
}

type failedDownloadSetup struct {
	DomainLevel.MakerDownloader
	err error
}

func (s failedDownloadSetup) SetName(string) DomainLevel.MakerDownloader         { return s }
func (s failedDownloadSetup) Make(context.Context) (DomainLevel.Download, error) { return nil, s.err }

type failedUploadSetup struct {
	DomainLevel.MakerUploader
	err error
}

func (s failedUploadSetup) SetName(string) DomainLevel.MakerUploader                { return s }
func (s failedUploadSetup) SetSize(int64) DomainLevel.MakerUploader                 { return s }
func (s failedUploadSetup) SetAdditionalWriter(io.Writer) DomainLevel.MakerUploader { return s }
func (s failedUploadSetup) Make(context.Context) (DomainLevel.Upload, error)        { return nil, s.err }

type failedDeleteSetup struct {
	DomainLevel.MakerDeleter
	err error
}

func (s failedDeleteSetup) SetName(string) DomainLevel.MakerDeleter          { return s }
func (s failedDeleteSetup) Make(context.Context) (DomainLevel.Delete, error) { return nil, s.err }

type timerRecorder struct {
	DomainLevel.WritingRedis
	name string
	ttl  float64
	err  error
}

func (s *timerRecorder) ContinueTimer(name []byte, ttl float64) error {
	s.name, s.ttl = string(name), ttl
	return s.err
}

func TestDownloadFailuresRestoreTimer(t *testing.T) {
	failure := errors.New("transfer failed")
	restoreErr := errors.New("restore timer failed")
	for _, tc := range []struct {
		name            string
		setup           func(*NewDownload)
		wantTransferErr bool
	}{
		{"prepare download", func(a *NewDownload) { a.Downloader = failedDownloadSetup{err: failure} }, true},
		{"prepare upload", func(a *NewDownload) { a.Uploader = failedUploadSetup{err: failure} }, true},
		{"read source", func(a *NewDownload) { a.Downloader = testFileTransfering.NewDownloadError(failure) }, true},
		{"write destination", func(a *NewDownload) { a.Uploader = testFileTransfering.NewErrorUpload(failure) }, true},
		{"prepare deletion", func(a *NewDownload) { a.Deleter = failedDeleteSetup{err: failure} }, true},
		{"delete source", func(a *NewDownload) { a.Deleter = testFileTransfering.NewDeleteError(failure) }, true},
		{"completed transfer", func(*NewDownload) {}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			flow := testFileTransfering.GetTestFlow()
			timer := &timerRecorder{err: restoreErr}
			app := NewDownload{DownloadFileControl: DownloadFileControl{Downloader: flow.D, Uploader: TransferringHttpRepo.NewHttpUploader(), Deleter: flow.D_, Decoder: Parsers.GetNewParsing()}, Reader: redisTests.NewRedisTestDownloadEncrypt([]byte(`"report.txt"`)), Writer: timer}
			tc.setup(&app)
			err := app.DownloadApplication(t.Context(), "file-id", httptest.NewRecorder())
			if !errors.Is(err, restoreErr) || errors.Is(err, failure) != tc.wantTransferErr {
				t.Errorf("unexpected errors returned: %v", err)
			}
			if timer.name != "file-id" || timer.ttl != 360 {
				t.Errorf("restored timer for %q with TTL %v, want file-id and 360 seconds", timer.name, timer.ttl)
			}
		})
	}
}

func TestDownloadInvalidMetadata(t *testing.T) {
	timer := &timerRecorder{}
	app := NewDownload{DownloadFileControl: DownloadFileControl{Decoder: Parsers.GetNewParsing()}, Reader: redisTests.NewRedisTestDownloadEncrypt([]byte("invalid json")), Writer: timer}
	dst := httptest.NewRecorder()
	err := app.DownloadApplication(t.Context(), "file-id", dst)
	if err == nil || err.Error() != DomainLevel.ErrorParseInfo || dst.Body.Len() != 0 || timer.name != "file-id" {
		t.Errorf("invalid metadata returned %v, wrote %d bytes, restored timer for %q", err, dst.Body.Len(), timer.name)
	}
}

func TestDecryptFileInfoInvalidKey(t *testing.T) {
	got, err := decryptFileInfo([]byte("file metadata"), Crypto.NewAesGcmEncryption(), []byte("short"))
	if !errors.Is(err, Crypto.ErrorStartEncryption) || got != nil {
		t.Fatalf("invalid key returned %q, %v; want nil and %v", got, err, Crypto.ErrorStartEncryption)
	}
}
