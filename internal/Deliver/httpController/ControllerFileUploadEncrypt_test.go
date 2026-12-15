package httpController

import (
	"Kaban/internal/Drivers/Tokens"
	"Kaban/internal/Service/Application/testFunctions"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUploadEncryptController_FileUploaderEncrypt(t *testing.T) {
	type fields struct {
		app UploadEncryptController
	}
	type args struct {
		R     *http.Request
		Param AnswerUploadEncrypt
		Code  int
	}

	defaultFields := fields{
		app: UploadEncryptController{
			NewFileUploaderEncryptSession: NewFileUploaderEncryptSession{
				ReadSession: newSessionTest(0),
				Jwt:         Tokens.NewJwtToken(),
				Rf:          Tokens.NewRfToken(),
			},
			UploaderEncryptApplication: testFunctions.TestEncryptUploading(),
		},
	}
	defaultArgs := args{
		R: newEncryptedUploadRequest([]byte("TestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTestTest"), "example.txt"),
		Param: AnswerUploadEncrypt{
			StatusOperation: Success,
		},
		Code: http.StatusOK,
	}

	tests := []struct {
		name          string
		f             fields
		a             args
		expectedError string
	}{
		{
			name:          "test1",
			f:             defaultFields,
			a:             defaultArgs,
			expectedError: "",
		},
		{
			name: "test2",
			f: fields{
				app: UploadEncryptController{
					NewFileUploaderEncryptSession: NewFileUploaderEncryptSession{
						ReadSession: newSessionTest(2),
						Jwt:         defaultFields.app.Jwt,
						Rf:          defaultFields.app.Rf,
					},
					UploaderEncryptApplication: defaultFields.app,
				},
			},
			a: args{
				R: defaultArgs.R,
				Param: AnswerUploadEncrypt{
					StatusOperation: Break,
				},
				Code: http.StatusUnauthorized,
			},
			expectedError: ErrorAuthExpired.Error(),
		},
		{
			name: "test3",
			f:    defaultFields,
			a: args{
				R: httptest.NewRequest(http.MethodGet, "/d2", nil),
				Param: AnswerUploadEncrypt{
					StatusOperation: Break,
				},
				Code: http.StatusBadRequest,
			},
			expectedError: ErrorFile.Error(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			tt.f.app.FileUploaderEncrypt(recorder, tt.a.R)
			if recorder.Code != tt.a.Code {
				t.Errorf("status code = %d, want %d", recorder.Code, tt.a.Code)
			}
			var answer AnswerUploadEncrypt
			if err := json.NewDecoder(recorder.Body).Decode(&answer); err != nil {
				t.Errorf("FileUploaderEncrypt() got error = %v", err)
				return
			}
			if answer.Error != tt.expectedError {
				t.Errorf("FileUploaderEncrypt() error = %q, want %q", answer.Error, tt.expectedError)
				return
			}
			if answer.StatusOperation != tt.a.Param.StatusOperation {
				t.Errorf("FileUploaderEncrypt() error = %q, want %q", answer.StatusOperation, tt.a.Param.StatusOperation)
				return
			}
		})
	}
}

func newEncryptedUploadRequest(body []byte, fileName string) *http.Request {
	return newFileUploadRequest("/uploadEncrypt/api", "File", fileName, body)
}
