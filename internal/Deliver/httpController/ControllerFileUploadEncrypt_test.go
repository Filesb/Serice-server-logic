package httpController

import (
	"Kaban/internal/Drivers/Tokens"
	"Kaban/internal/Service/Application"
	"Kaban/internal/Service/Application/testFunctions"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUploadEncryptController_FileUploaderEncrypt(t *testing.T) {
	type fields struct {
		NewFileUploaderEncryptSession NewFileUploaderEncryptSession
		UploaderEncryptApplication    Application.UploaderEncryptApplication
	}
	type args struct {
		R *http.Request
	}

	defualtFields := fields{
		NewFileUploaderEncryptSession: NewFileUploaderEncryptSession{
			ReadSession: newSessionTest(0),
			Jwt:         Tokens.NewJwtToken(),
			Rf:          Tokens.NewRfToken(),
		},
		UploaderEncryptApplication: testFunctions.TestEncryptUploading(),
	}
	defaultBody := []byte("DatatDatatDatatDatatDatatDatatDatatDatatDatatDatatDatatDatatDatatDatatDatatDatatDatatDatatDatatDatat")
	tests := []struct {
		name      string
		fields    fields
		args      args
		wantError string
	}{
		{
			name:      "test1",
			fields:    defualtFields,
			args:      args{R: newEncryptedUploadRequest(defaultBody, "fileName.txt")},
			wantError: "",
		},
		{
			name: "test2",
			fields: fields{
				NewFileUploaderEncryptSession: NewFileUploaderEncryptSession{
					ReadSession: newSessionTest(0),
					Jwt:         defualtFields.NewFileUploaderEncryptSession.Jwt,
					Rf:          defualtFields.NewFileUploaderEncryptSession.Rf,
				},
				UploaderEncryptApplication: defualtFields.UploaderEncryptApplication,
			},
			args:      args{R: newEncryptedUploadRequest(defaultBody, "fileName.txt")},
			wantError: ErrorAuthExpired.Error(),
		},
		{
			name: "test3",
			fields: fields{
				NewFileUploaderEncryptSession: NewFileUploaderEncryptSession{
					ReadSession: defualtFields.NewFileUploaderEncryptSession.ReadSession,
					Jwt:         defualtFields.NewFileUploaderEncryptSession.Jwt,
					Rf:          defualtFields.NewFileUploaderEncryptSession.Rf,
				},
				UploaderEncryptApplication: defualtFields.UploaderEncryptApplication,
			},
			args: args{
				R: newFileUploadRequest("/uploadEncrypt/api", "file", "f", []byte("data")),
			},
			wantError: ErrorFile.Error(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			S := &UploadEncryptController{
				NewFileUploaderEncryptSession: tt.fields.NewFileUploaderEncryptSession,
				UploaderEncryptApplication:    tt.fields.UploaderEncryptApplication,
			}
			recorder := httptest.NewRecorder()
			S.FileUploaderEncrypt(recorder, tt.args.R)

			var answer AnswerUploadEncrypt
			if err := json.NewDecoder(recorder.Body).Decode(&answer); err != nil {
				t.Errorf("FileUploaderEncrypt() got error = %v", err)
				return
			}
			if answer.Error != tt.wantError {
				t.Errorf("FileUploaderEncrypt() error = %q, want %q", answer.Error, tt.wantError)
				return
			}
		})
	}
}

func newEncryptedUploadRequest(body []byte, fileName string) *http.Request {
	return newFileUploadRequest("/uploadEncrypt/api", "File", fileName, body)
}
