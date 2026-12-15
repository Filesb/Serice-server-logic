package httpController

import (
	"Kaban/internal/Deliver/httpController/httpData"
	"Kaban/internal/DomainLevel"
	"Kaban/internal/Drivers/Parsers"
	"Kaban/internal/Service/Application/testFunctions"
	"bytes"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoginController_LoginController(t *testing.T) {
	type fields struct {
		field LoginController
	}
	type args struct {
		Data   httpData.LoginData
		Code   int
		Answer AnswerLogin
	}
	defaultFields := fields{
		field: LoginController{
			Sess:   newSessionTest(0),
			Parses: Parsers.GetNewParsing(),
			App:    testFunctions.NewTestLogin(0),
		},
	}
	defaultArgs := args{
		Data: httpData.LoginData{Email: "user@example.com", Password: []byte("password")},
		Code: http.StatusOK,
		Answer: AnswerLogin{
			StatusOfOperation: Success,
		},
	}

	tests := []struct {
		name        string
		f           fields
		a           args
		wantedError string
	}{
		{
			name:        "test1",
			f:           defaultFields,
			a:           defaultArgs,
			wantedError: "",
		},
		{
			name: "test2",
			f:    defaultFields,
			a: args{
				Data: httpData.LoginData{
					Email:    "",
					Password: []byte("123456789"),
				},
				Code: http.StatusBadRequest,
				Answer: AnswerLogin{
					StatusOfOperation: NotStart,
				},
			},
			wantedError: DomainLevel.EmailEmpty,
		},
		{
			name: "test3",
			f:    defaultFields,
			a: args{
				Data: httpData.LoginData{
					Email:    strings.Repeat("data", 100) + "@gmail.com",
					Password: []byte("123456789"),
				},
				Code: http.StatusBadRequest,
				Answer: AnswerLogin{
					StatusOfOperation: NotStart,
					UrlToRedirect:     "",
					ErrorMessage:      "",
				},
			},
			wantedError: DomainLevel.EmailMaxSize,
		},
		{
			name: "test4",
			f:    defaultFields,
			a: args{
				Data: httpData.LoginData{
					Email:    "12321gmail.com",
					Password: []byte("12321gmailom"),
				},
				Code: http.StatusBadRequest,
				Answer: AnswerLogin{
					StatusOfOperation: NotStart,
					UrlToRedirect:     "",
					ErrorMessage:      "",
				},
			},
			wantedError: DomainLevel.NotCorrectEmail,
		},
		{
			name: "test5",
			f:    defaultFields,
			a: args{
				Data: httpData.LoginData{
					Email:    "123@gmail.com",
					Password: []byte(""),
				},
				Code: http.StatusBadRequest,
				Answer: AnswerLogin{
					StatusOfOperation: NotStart,
					UrlToRedirect:     "",
					ErrorMessage:      "",
				},
			},
			wantedError: DomainLevel.PasswordEmpty,
		},
		{
			name: "test6",
			f:    defaultFields,
			a: args{
				Data: httpData.LoginData{
					Email:    "123@gmail.com",
					Password: []byte(strings.Repeat(rand.Text(), 100)),
				},
				Code: http.StatusBadRequest,
				Answer: AnswerLogin{
					StatusOfOperation: NotStart,
					UrlToRedirect:     "",
					ErrorMessage:      "",
				},
			},
			wantedError: DomainLevel.PasswordSizeBig,
		},
		{
			name: "test7",
			f:    defaultFields,
			a: args{
				Data: httpData.LoginData{
					Email:    "123@gmail.com",
					Password: []byte("1"),
				},
				Code: http.StatusBadRequest,
				Answer: AnswerLogin{
					StatusOfOperation: NotStart,
					UrlToRedirect:     "",
					ErrorMessage:      "",
				},
			},
			wantedError: DomainLevel.PasswordSizeSmall,
		},

		{
			name: "test8",
			f: fields{
				field: LoginController{
					Sess:   newSessionTest(4),
					Parses: defaultFields.field.Parses,
					App:    defaultFields.field.App,
				},
			},
			a: args{
				Data: defaultArgs.Data,
				Code: http.StatusBadRequest,
				Answer: AnswerLogin{
					StatusOfOperation: Break,
					UrlToRedirect:     "",
					ErrorMessage:      "",
				},
			},
			wantedError: ErrorSaveCookie.Error(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			tt.f.field.LoginController(recorder, newLoginRequest(tt.a.Data))
			var answer AnswerLogin
			if err := json.NewDecoder(recorder.Body).Decode(&answer); err != nil {
				t.Errorf("Error %v", err)
				return
			}
			if answer.ErrorMessage != tt.wantedError {
				t.Errorf("LoginController() error = %q, want %q", answer.ErrorMessage, tt.wantedError)
				return
			}
			if answer.StatusOfOperation != tt.a.Answer.StatusOfOperation {
				t.Errorf("LoginController() error = %q, want %q", answer.StatusOfOperation, tt.a.Answer.StatusOfOperation)
				return
			}
			if recorder.Code != tt.a.Code {
				t.Errorf("LoginController() HTTP status = %v, want %v", recorder.Code, tt.a.Code)
				return
			}
		})
	}

}

func newLoginRequest(data httpData.LoginData) *http.Request {
	body, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/login/api", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}
