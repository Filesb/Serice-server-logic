package httpController

import (
	"Kaban/internal/Service/Application/testFunctions"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func getRequest(method string, url string, b []byte, fileName string) *http.Request {
	req, _ := http.NewRequest(method, url, bytes.NewReader(b))
	return mux.SetURLVars(req, map[string]string{"name": fileName})
}
func TestDownloadController_Download(t *testing.T) {

	type fields struct {
		d DownloadController
	}
	type args struct {
		W *httptest.ResponseRecorder
		R *http.Request
	}

	defaultFields := fields{
		DownloadController{
			DownloadApplication: testFunctions.GetDownloadTest(bytes.NewReader([]byte("example"))),
		},
	}

	defaultArgs := args{
		W: httptest.NewRecorder(),
		R: getRequest(http.MethodGet, "/d2/name.txt", nil, "name.txt"),
	}

	type test struct {
		name      string
		f         DownloadController
		args      args
		wantError string
	}

	tests := []test{
		{
			name:      "test1",
			f:         defaultFields.d,
			args:      defaultArgs,
			wantError: "",
		},
		{
			name: "test2",
			f:    defaultFields.d,
			args: args{
				W: defaultArgs.W,
				R: getRequest(http.MethodGet, "/d2/", nil, ""),
			},
			wantError: ErrorCantGetFileName.Error(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.f.Download(tt.args.W, tt.args.R)
			var d AnswerDownloadNoEncrypt
			json.NewDecoder(tt.args.W.Body).Decode(&d)
			if d.Error != tt.wantError {
				t.Errorf("Want = %v but got = %v", tt.wantError, d.Error)
			}
		})
	}
}
