package httpController

import (
	"Kaban/internal/Drivers/Tokens"
	"Kaban/internal/Service/Application"
	"Kaban/internal/Service/Application/testFunctions"
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUploadController_FileUploader(t *testing.T) {
	type fields struct {
		FileUploaderSessions FileUploaderSessions
		UploadApplication    Application.UploadApplication
	}
	type args struct {
		w *httptest.ResponseRecorder
		r *http.Request
	}
	tests := []struct {
		name      string
		fields    fields
		args      args
		wantError string
	}{
		{
			name: "test1",
			fields: fields{
				FileUploaderSessions: FileUploaderSessions{
					Rf:       Tokens.NewRfToken(),
					Jwt:      Tokens.NewJwtToken(),
					Sessions: newSessionTest(0),
				},
				UploadApplication: testFunctions.TestUpload(),
			},
			args: args{
				w: httptest.NewRecorder(),
				r: newFileUploadRequest("/data", "File", "example.txt", []byte("Hello!")),
			},
			wantError: "",
		},
		{
			name: "test2",
			fields: fields{
				FileUploaderSessions: FileUploaderSessions{
					Rf:       Tokens.NewRfToken(),
					Jwt:      Tokens.NewJwtToken(),
					Sessions: newSessionTest(2),
				},
				UploadApplication: testFunctions.TestUpload(),
			},
			args: args{
				w: httptest.NewRecorder(),
				r: newFileUploadRequest("/data", "File", "example.txt", []byte("Hello!")),
			},
			wantError: ErrorAuthExpired.Error(),
		},
		{
			name: "test3",
			fields: fields{
				FileUploaderSessions: FileUploaderSessions{
					Rf:       Tokens.NewRfToken(),
					Jwt:      Tokens.NewJwtToken(),
					Sessions: newSessionTest(3),
				},
				UploadApplication: testFunctions.TestUpload(),
			},
			args: args{
				w: httptest.NewRecorder(),
				r: newFileUploadRequest("/data", "File", "example.txt", []byte("Hello!")),
			},
			wantError: ErrorAuthExpired.Error(),
		},
		{
			name: "test4",
			fields: fields{
				FileUploaderSessions: FileUploaderSessions{
					Rf:       Tokens.NewRfToken(),
					Jwt:      Tokens.NewJwtToken(),
					Sessions: newSessionTest(3),
				},
				UploadApplication: testFunctions.TestUpload(),
			},
			args:      args{},
			wantError: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := &UploadController{
				FileUploaderSessions: tt.fields.FileUploaderSessions,
				UploadApplication:    tt.fields.UploadApplication,
			}
			d.FileUploader(tt.args.w, tt.args.r)

			var answer AnswerUploaderFileNoEncrypt
			if err := json.NewDecoder(tt.args.w.Body).Decode(&answer); err != nil {
				t.Fatalf("FileUploader() can't parse the answer: %v", err)
			}
			if answer.Error != tt.wantError {
				t.Errorf("FileUploader() error = %q, want %q", answer.Error, tt.wantError)
			}
		})
	}
}
func newFileUploadRequest(url, fieldName, fileName string, content []byte) *http.Request {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, _ := writer.CreateFormFile(fieldName, fileName)
	part.Write(content)
	writer.Close()
	req := httptest.NewRequest(http.MethodPost, url, body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}
