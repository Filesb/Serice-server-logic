package Application

import (
	"Kaban/internal/DomainLevel"
	"context"
	"errors"
	"io"

	"golang.org/x/sync/errgroup"
)

type DownloadFileControl struct {
	Downloader DomainLevel.MakerDownloader
	Uploader   DomainLevel.MakerUploader
	Deleter    DomainLevel.MakerDeleter
	Decoder    DomainLevel.Decoder
}

type NewDownload struct {
	DownloadFileControl
	Reader DomainLevel.ReadingRedis
	Writer DomainLevel.WritingRedis
}

func (sa *NewDownload) DownloadApplication(IncomeContext context.Context, name string, dst io.Writer) (err error) {
	fileNameInBytes, ttl, err := sa.Reader.GetFileInfo(IncomeContext, []byte(name))
	if err != nil {
		return err
	}
	defer func() {
		if restoreErr := sa.Writer.ContinueTimer([]byte(name), ttl); restoreErr != nil {
			err = errors.Join(err, restoreErr)
		}
	}()
	g, _ := errgroup.WithContext(IncomeContext)
	var trueFileName string
	err = sa.Decoder.Decode(&trueFileName, fileNameInBytes)
	if err != nil {
		return err
	}

	downloaderObject, err := sa.Downloader.SetName(trueFileName).Make(IncomeContext)
	if err != nil {
		return err
	}
	uploaded, err := sa.Uploader.SetName(trueFileName).SetSize(sa.Downloader.GetFileSize()).SetAdditionalWriter(dst).Make(IncomeContext)
	if err != nil {
		return err
	}
	defer uploaded.CloseSource()
	g.Go(func() error {
		dow, err := downloaderObject.Downloader()
		if err != nil {
			return err
		}
		err = uploaded.Upload(dow)
		if err != nil {
			return err
		}
		deletedObj, err := sa.Deleter.SetName(trueFileName).Make(IncomeContext)
		if err != nil {
			return err
		}
		err = deletedObj.Deleter()
		if err != nil {
			return err
		}
		return err
	})

	if err = g.Wait(); err != nil {
		return err
	}
	return nil
}
