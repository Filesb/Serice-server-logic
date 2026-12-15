package httpController

import (
	"Kaban/internal/DomainLevel"
	"log/slog"
	"net/http"
)

type BuildUrlController struct {
	Url func(r *http.Request) OutComingUrlData
}

func (d *BuildUrlController) SetUrl(W http.ResponseWriter, R *http.Request) {
	name := R.URL.Query().Get(FileUrlName)
	boolParametric := R.URL.Query().Get(TypeFile)
	if name == "" {
		slog.Error("UrlUploader name file empty", slog.Group("Request details", slog.String("URL", R.RequestURI)))
		SetAnswer(InputAnswerData{
			W: W,
			Data: AnswerUrlBuilder{
				StatusOperation: NotStart,
				ErrorMessage:    ErrorFileNameEmpty.Error(),
			},
		})
		return
	}
	switch {
	case boolParametric == "true":
		SetAnswer(InputAnswerData{
			W:    W,
			Code: http.StatusOK,
			Data: AnswerUrlBuilder{

				StatusOperation: Success,
				Url:             EncryptURLDownload + name,
				ErrorMessage:    "",
			},
		})

		return

	case boolParametric == "false":
		SetAnswer(InputAnswerData{
			W:    W,
			Code: http.StatusOK,

			Data: AnswerUrlBuilder{
				StatusOperation: Success,
				Url:             UrlDownload,
			},
		})
		return
	}

	SetAnswer(InputAnswerData{
		W:    W,
		Code: http.StatusBadRequest,
		Data: AnswerUrlBuilder{
			ErrorMessage: DomainLevel.NonIdentifyError,
		},
	})
}
