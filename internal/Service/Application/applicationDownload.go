package Application

import (
	"Kaban/internal/DomainLevel"
	"context"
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

func (sa *NewDownload) DownloadApplication(ctx context.Context, name string, dst io.Writer) (err error) {
	fileNameInBytes, _, err := sa.Reader.GetFileInfo(ctx, []byte(name))
	if err != nil {
		return err
	}
	g, _ := errgroup.WithContext(ctx)
	var trueFileName string
	err = sa.Decoder.Decode(&trueFileName, fileNameInBytes)
	if err != nil {
		return err
	}
	downloaderObject, err := sa.Downloader.SetName(trueFileName).Make(ctx)
	if err != nil {
		return err
	}
	uploaded, err := sa.Uploader.SetName(trueFileName).SetSize(sa.Downloader.GetFileSize()).SetAdditionalWriter(dst).Make(ctx)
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
		return err
	})

	if err = g.Wait(); err != nil {
		return err
	}
	return nil
}
