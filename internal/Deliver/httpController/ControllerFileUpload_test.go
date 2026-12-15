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
		r *http.Request
	}
	tests := []struct {
		name          string
		fields        fields
		args          args
		wantError     string
		wantStatus    int
		wantOperation string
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
				r: newFileUploadRequest("/data", "File", "example.txt", []byte("Hello!")),
			},
			wantError:     "",
			wantStatus:    http.StatusCreated,
			wantOperation: Success,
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
				r: newFileUploadRequest("/data", "File", "example.txt", []byte("Hello!")),
			},
			wantError:     ErrorAuthExpired.Error(),
			wantStatus:    http.StatusUnauthorized,
			wantOperation: Break,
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
				r: newFileUploadRequest("/data", "File", "example.txt", []byte("Hello!")),
			},
			wantError:     ErrorAuthExpired.Error(),
			wantStatus:    http.StatusUnauthorized,
			wantOperation: Break,
		},
		{
			name: "test4",
			fields: fields{
				FileUploaderSessions: FileUploaderSessions{
					Rf:       Tokens.NewRfToken(),
					Jwt:      Tokens.NewJwtToken(),
					Sessions: newSessionTest(0),
				},
				UploadApplication: testFunctions.TestUpload(),
			},
			args:          args{r: httptest.NewRequest(http.MethodPost, "/data", nil)},
			wantError:     ErrorFile.Error(),
			wantStatus:    http.StatusBadRequest,
			wantOperation: Break,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := &UploadController{
				FileUploaderSessions: tt.fields.FileUploaderSessions,
				UploadApplication:    tt.fields.UploadApplication,
			}
			recorder := httptest.NewRecorder()
			d.FileUploader(recorder, tt.args.r)
			if recorder.Code != tt.wantStatus {
				t.Errorf("status code = %d, want %d", recorder.Code, tt.wantStatus)
			}

			var answer AnswerUploaderFileNoEncrypt
			if err := json.NewDecoder(recorder.Body).Decode(&answer); err != nil {
				t.Fatalf("FileUploader() can't parse the answer: %v", err)
			}
			if answer.StatusOperation != tt.wantOperation {
				t.Errorf("StatusOperation = %q, want %q", answer.StatusOperation, tt.wantOperation)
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
