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
		R *http.Request
	}

	defaultFields := fields{
		DownloadController{
			DownloadApplication: testFunctions.GetDownloadTest(bytes.NewReader([]byte("example"))),
		},
	}

	defaultArgs := args{
		R: getRequest(http.MethodGet, "/d2/name.txt", nil, "name.txt"),
	}

	type test struct {
		name          string
		f             DownloadController
		args          args
		wantError     string
		wantStatus    int
		wantOperation string
	}

	tests := []test{
		{
			name:       "test1",
			f:          defaultFields.d,
			args:       defaultArgs,
			wantError:  "",
			wantStatus: http.StatusOK,
		},
		{
			name: "test2",
			f:    defaultFields.d,
			args: args{
				R: getRequest(http.MethodGet, "/d2/", nil, ""),
			},
			wantError:     ErrorCantGetFileName.Error(),
			wantStatus:    http.StatusBadRequest,
			wantOperation: Break,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			tt.f.Download(recorder, tt.args.R)
			if recorder.Code != tt.wantStatus {
				t.Errorf("status code = %d, want %d", recorder.Code, tt.wantStatus)
			}
			if tt.wantOperation == "" {
				if got := recorder.Body.String(); got != "example" {
					t.Errorf("download body = %q, want %q", got, "example")
				}
				return
			}
			var d AnswerDownloadNoEncrypt
			if err := json.NewDecoder(recorder.Body).Decode(&d); err != nil {
				t.Fatalf("decode download response: %v", err)
			}
			if d.StatusOperation != tt.wantOperation {
				t.Errorf("StatusOperation = %q, want %q", d.StatusOperation, tt.wantOperation)
			}
			if d.Error != tt.wantError {
				t.Errorf("Want = %v but got = %v", tt.wantError, d.Error)
			}
		})
	}
}
