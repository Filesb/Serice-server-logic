package Application

import (
	"Kaban/internal/DomainLevel"
	"bytes"
	"context"
	"crypto/rsa"
	"errors"
	"io"
	"log/slog"

	"github.com/awnumar/memguard"
	"golang.org/x/sync/errgroup"
)

type NewDownloadEncryptFileControl struct {
	Uploader   DomainLevel.MakerUploader
	Downloader DomainLevel.MakerDownloader
}
type NewDownloadEncryptDelivery struct {
	//ReaderRedis  DomainLevel.ReadingRedis
	DeleterRedis DomainLevel.DeleterRedis
	WriterRedis  DomainLevel.WritingRedis
	EventReader  DomainLevel.EventRead
	EventWriter  DomainLevel.EventWriter
}

type NewDownloadEncryptCrypto struct {
	Aes DomainLevel.CryptoMaker
	Rsa DomainLevel.CryptoMaker
}
type DownloadEncrypt struct {
	NewDownloadEncryptDelivery
	NewDownloadEncryptCrypto
	NewDownloadEncryptFileControl
	Decoder DomainLevel.Decoder
}

type DownloadEncryptIncomeData struct {
	dst           io.Writer
	Ctx           context.Context
	EncryptedName string
}

func (s *DownloadEncrypt) DownloadEncryptApplication(data DownloadEncryptIncomeData) (err error) {

	g, ctx := errgroup.WithContext(data.Ctx)
	CancelCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	fileInfoInBytes, Id, err := s.EventReader.GetKey(data.Ctx, []byte(data.EncryptedName))
	if err != nil {
		return err
	}
	g.Go(func() error {
		return s.EventWriter.KeepAlive(CancelCtx, Id)
	})
	key, fileName, err := s.getFileData(fileInfoInBytes)
	if err != nil {
		return err
	}
	defer func() {
		key.Destroy()
		fileName.Destroy()

	}()
	downloadedObject, err := s.Downloader.SetName(data.EncryptedName).Make(data.Ctx)
	if err != nil {
		return err
	}
	defer downloadedObject.CloseSource()

	g.Go(func() error {
		select {
		case <-data.Ctx.Done():
			return ErrorDecryptFile
		default:
		}
		uploadedObject, err := s.Uploader.SetName(fileName.String()).SetAdditionalWriter(data.dst).SetSize(s.Downloader.GetFileSize()).Make(data.Ctx)
		if err != nil {
			return err
		}
		defer uploadedObject.CloseSource()
		err = s.decryptFile(key.Bytes(), downloadedObject, uploadedObject)
		if err != nil {
			return err
		}
		cancel()
		return nil
	})
	if err = g.Wait(); err != nil {
		return err
	}
	err = s.EventWriter.DeleteKey(data.Ctx, []byte(data.EncryptedName))
	if err != nil {
		return err
	}
	return nil
}

func (s *DownloadEncrypt) decryptFile(AesKey []byte, src DomainLevel.Download, dst DomainLevel.Upload) error {
	download, err := src.Downloader()

	if err != nil {
		return err
	}

	nonce, err := memguard.NewBufferFromReader(download, s.Aes.GetRequiredOverheadSize())
	if err != nil {
		slog.Error("decryptFile; there is error to generate a nonce", "ERROR", err.Error())
		return ErrorDecryptFile
	}
	decrBlock, err := s.Aes.MakeCrypto(AesKey[s.Aes.GetRequiredOverheadSize():], nonce.Bytes())
	if err != nil {
		return err
	}
	plainText := memguard.NewBuffer(ChunkSize)
	defer plainText.Destroy()
	for {
		n, err := download.Read(plainText.Bytes())
		if n > 0 {
			decrData, err := decrBlock.Decrypt(plainText.Bytes()[:n])
			if err != nil {
				slog.Error("decryptFile: error to write into a stream", "ERROR", err)
				return ErrorDecryptFile
			}
			err = dst.Upload(bytes.NewReader(decrData))
			if err != nil {
				slog.Error("decryptFile: error to write into a stream", "ERROR", err)
				memguard.WipeBytes(decrData)
				return ErrorDecryptFile
			}
			memguard.WipeBytes(decrData)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			slog.Error("decryptFile; error to read a File", "ERROR", err.Error())
			return ErrorDecryptFile
		}

	}
	return nil
}

func (s *DownloadEncrypt) getFileData(fileInfo []byte) (*memguard.LockedBuffer, *memguard.LockedBuffer, error) {
	outputData := &memguard.LockedBuffer{}
	defer outputData.Destroy()

	metaData, err := decryptFileInfo(fileInfo, s.Rsa, DomainLevel.GetCryptoKeys.GetKey())
	switch {
	case errors.Is(err, rsa.ErrDecryption):
		metaDataOld, err := decryptFileInfo(fileInfo, s.Rsa, DomainLevel.GetCryptoKeys.GetOldKey())
		if err != nil {
			return nil, nil, ErrorDecryptFile
		}
		outputData = memguard.NewBufferFromBytes(metaDataOld)
	case err != nil:
		return nil, nil, ErrorDecryptFile
	default:
		outputData = memguard.NewBufferFromBytes(metaData)
	}

	var fileData DomainLevel.FileLabelsBytes
	err = s.Decoder.Decode(&fileData, outputData.Bytes())
	if err != nil {
		return nil, nil, err
	}
	key := memguard.NewBufferFromBytes(fileData.AesKey)
	fileName := memguard.NewBufferFromBytes(fileData.FileName)
	return key, fileName, nil
}

func decryptFileInfo(fileInfoInBytes []byte, cr DomainLevel.CryptoMaker, key []byte) ([]byte, error) {
	_cr, err := cr.MakeCrypto(key, []byte(""))
	if err != nil {
		return nil, err
	}
	return _cr.Decrypt(fileInfoInBytes)
}
