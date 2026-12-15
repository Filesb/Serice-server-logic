package httpController

import (
	"Kaban/internal/Service/Application"
	"Kaban/internal/Service/Application/testFunctions"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/mux"
)

func TestDownloadEncryptController_DownloadEncrypt(t *testing.T) {
	tests := []struct {
		name          string
		request       *http.Request
		makeApp       func([]byte) Application.DownloadEncryptApplication
		inputData     []byte
		wantError     string
		wantStatus    int
		wantOperation string
	}{
		{
			name:       "test1",
			request:    setTestRequest(""),
			makeApp:    testFunctions.DownloadEncryptTest,
			inputData:  []byte("it's example! !!"),
			wantError:  "",
			wantStatus: http.StatusOK,
		},
		{
			name:          "test2",
			request:       setTestRequest(""),
			makeApp:       testFunctions.DownloadEncryptBadRsa,
			inputData:     []byte("data"),
			wantError:     Application.ErrorDecryptFile.Error(),
			wantStatus:    http.StatusNotFound,
			wantOperation: NotStart,
		},
		{
			name:          "test3",
			request:       setContextRequest(),
			makeApp:       testFunctions.DownloadEncryptTest,
			inputData:     []byte("data"),
			wantError:     Application.ErrorDecryptFile.Error(),
			wantStatus:    http.StatusNotFound,
			wantOperation: NotStart,
		},
		{
			name:          "test4",
			request:       setContextRequest(),
			makeApp:       testFunctions.DownloadEncryptBadAesKey,
			inputData:     []byte("Data"),
			wantError:     Application.ErrorDecryptFile.Error(),
			wantStatus:    http.StatusNotFound,
			wantOperation: NotStart,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			controller := DownloadEncryptController{DownloadEncryptApplication: tt.makeApp(tt.inputData)}
			controller.DownloadEncrypt(recorder, tt.request)
			if recorder.Code != tt.wantStatus {
				t.Errorf("status code = %d, want %d", recorder.Code, tt.wantStatus)
			}

			if tt.wantOperation == "" {
				if got := recorder.Body.String(); got != "" {
					t.Errorf("download body = %q, want %q", got, "")
				}
				return
			}
			var answer AnswerFileDownloadEncrypt
			if err := json.NewDecoder(recorder.Body).Decode(&answer); err != nil {
				t.Fatalf("decode download response: %v", err)
			}
			if answer.StatusOperation != tt.wantOperation {
				t.Errorf("StatusOperation = %q, want %q", answer.StatusOperation, tt.wantOperation)
			}
			if answer.Error != tt.wantError {
				t.Errorf("download error = %q, want %q", answer.Error, tt.wantError)
			}
		})
	}
}

func setTestRequest(name string) *http.Request {
	if name == "" {
		const DefaultName = "example.txt"
		name = DefaultName
	}
	req := httptest.NewRequest(http.MethodGet, "/d2/"+name, nil)
	return mux.SetURLVars(req, map[string]string{"name": name})
}

func setContextRequest() *http.Request {

	ctx, _ := context.WithTimeout(context.Background(), 20*time.Millisecond)
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/d/example/", nil)
	req = mux.SetURLVars(req, map[string]string{
		"name": "example.txt",
	})

	return req
}
