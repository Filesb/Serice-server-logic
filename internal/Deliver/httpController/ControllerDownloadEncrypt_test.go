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
		name      string
		request   *http.Request
		makeApp   func([]byte) Application.DownloadEncryptApplication
		inputData []byte
		wantError string
	}{
		{
			name:      "test1",
			request:   setTestRequest(""),
			makeApp:   testFunctions.DownloadEncryptTest,
			inputData: []byte("it's example! !!"),
			wantError: "",
		},
		{
			name:      "test2",
			request:   setTestRequest(""),
			makeApp:   testFunctions.DownloadEncryptBadRsa,
			inputData: []byte("data"),
			wantError: Application.ErrorDecryptFile.Error(),
		},
		{
			name:      "test3",
			request:   setContextRequest(),
			makeApp:   testFunctions.DownloadEncryptTest,
			inputData: []byte("data"),
			wantError: Application.ErrorDecryptFile.Error(),
		},
		{
			name:      "test4",
			request:   setContextRequest(),
			makeApp:   testFunctions.DownloadEncryptBadAesKey,
			inputData: []byte("Data"),
			wantError: Application.ErrorDecryptFile.Error(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			controller := DownloadEncryptController{DownloadEncryptApplication: tt.makeApp(tt.inputData)}
			controller.DownloadEncrypt(recorder, tt.request)

			var answer AnswerFileDownloadEncrypt
			json.NewDecoder(recorder.Body).Decode(&answer)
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
