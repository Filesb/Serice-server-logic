//This module collects controllers and then returns it back
//It takes as input all necessary abstractions that controllers need and returns ready-to-use controllers

package cmds

import (
	"Kaban/internal/Deliver/httpController"

	"github.com/gorilla/mux"
)

type Controllers struct {
	Download        httpController.DownloadController
	EncryptDownload httpController.DownloadEncryptController
	Uploader        httpController.UploadController
	EncryptUpload   httpController.UploadEncryptController
	Login           httpController.LoginController
	Register        httpController.RegisterController
	UrlBuild        httpController.BuildUrlController
	CheckUser       httpController.CheckUserAuthController
}

type CollectorsController struct {
	Apps                AppBuilders
	AuthTokensCollector TokensAuthCollector
	SessionCollector    httpController.Session
	Router              *mux.Router
	ParserCollector     ParsersCollector
}

func CollectControllers(c CollectorsController) Controllers {
	controllerDownload := GetControllerDownloadBuilder(c.Apps.download)
	controllerEncryptDownload := GetControllerDownloadEncryptBuilder(&c.Apps.encryptDownload)
	controllerUploader := GetControllerFileUploadBuilder(ControllerFileUploadBuilder{
		Token:    &c.AuthTokensCollector.Rf,
		Sessions: c.SessionCollector,
		App:      &c.Apps.upload,
	})

	controllerUploadEncrypt := GetControllerFileUploadEncryptBuilder(ControllerFileUploadEncrypt{
		Token:    &c.AuthTokensCollector.Jwt,
		Sessions: c.SessionCollector,
		App:      c.Apps.encryptUpload,
	}, c.Router)
	controllerLogin := GetControllerLoginBuilder(ControllerLoginBuilder{
		Sessions: c.SessionCollector,
		Parser:   c.ParserCollector,
		App:      &c.Apps.login,
	})
	controllerRegister := GetControllerRegisterBuilder(RegisterController{
		Sessions: c.SessionCollector,
		App:      c.Apps.register,
		Parser:   c.ParserCollector,
	})
	controllerUrlBuild := GetControllerUrlBuildBuilder()
	controllerCheckUser := GetControllerCheckUserBuilder()
	return Controllers{
		Download:        controllerDownload,
		EncryptDownload: controllerEncryptDownload,
		Uploader:        controllerUploader,
		EncryptUpload:   controllerUploadEncrypt,
		Login:           controllerLogin,
		Register:        controllerRegister,
		UrlBuild:        controllerUrlBuild,
		CheckUser:       controllerCheckUser,
	}
}
