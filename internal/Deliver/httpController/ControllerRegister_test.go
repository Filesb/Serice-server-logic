package httpController

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"Kaban/internal/Deliver/httpController/httpData"
	"Kaban/internal/DomainLevel"
	"Kaban/internal/Drivers/Parsers"
	"Kaban/internal/Service/Application/testFunctions"
)

func TestRegisterController_Register(t *testing.T) {
	defaultController := RegisterController{
		Session: newSessionTest(0),
		Decoder: Parsers.GetNewParsing(),
		App:     testFunctions.GetTestRegister(),
	}
	const validName = "Mark"
	const validEmail = "user@example.com"
	validPassword := []byte("password")
	success := AnswerRegister{StatusOfOperation: Success, UrlToRedirect: MainPageUrl}
	invalid := func(message string) AnswerRegister {
		return AnswerRegister{StatusOfOperation: NotStart, Error: message}
	}

	tests := []struct {
		name       string
		controller RegisterController
		data       httpData.RegisterData
		wantCode   int
		wantAnswer AnswerRegister
	}{
		{
			name:       "minimum name and password lengths",
			controller: defaultController,
			data:       httpData.RegisterData{Name: "Al", Email: validEmail, Password: []byte("123456")},
			wantCode:   http.StatusOK,
			wantAnswer: success,
		},
		{
			name:       "maximum field lengths",
			controller: defaultController,
			data:       httpData.RegisterData{Name: strings.Repeat("a", 20), Email: strings.Repeat("a", 28) + "@example.com", Password: bytes.Repeat([]byte("p"), 25)},
			wantCode:   http.StatusOK,
			wantAnswer: success,
		},
		{
			name:       "empty name",
			controller: defaultController,
			data:       httpData.RegisterData{Name: "", Email: validEmail, Password: validPassword},
			wantCode:   http.StatusNotFound,
			wantAnswer: invalid(DomainLevel.NameEmpty),
		},
		{
			name:       "one-character name",
			controller: defaultController,
			data:       httpData.RegisterData{Name: "A", Email: validEmail, Password: validPassword},
			wantCode:   http.StatusNotFound,
			wantAnswer: invalid(DomainLevel.NameMinSize),
		},
		{
			name:       "21-character name",
			controller: defaultController,
			data:       httpData.RegisterData{Name: strings.Repeat("a", 21), Email: validEmail, Password: validPassword},
			wantCode:   http.StatusNotFound,
			wantAnswer: invalid(DomainLevel.NameMaxSize),
		},
		{
			name:       "empty email",
			controller: defaultController,
			data:       httpData.RegisterData{Name: validName, Email: "", Password: validPassword},
			wantCode:   http.StatusNotFound,
			wantAnswer: invalid(DomainLevel.EmailEmpty),
		},
		{
			name:       "invalid email format",
			controller: defaultController,
			data:       httpData.RegisterData{Name: validName, Email: "user.example.com", Password: validPassword},
			wantCode:   http.StatusNotFound,
			wantAnswer: invalid(DomainLevel.NotCorrectEmail),
		},
		{
			name:       "41-character email",
			controller: defaultController,
			data:       httpData.RegisterData{Name: validName, Email: strings.Repeat("a", 29) + "@example.com", Password: validPassword},
			wantCode:   http.StatusNotFound,
			wantAnswer: invalid(DomainLevel.EmailMaxSize),
		},
		{
			name:       "nil password",
			controller: defaultController,
			data:       httpData.RegisterData{Name: validName, Email: validEmail, Password: nil},
			wantCode:   http.StatusNotFound,
			wantAnswer: invalid(DomainLevel.PasswordEmpty),
		},
		{
			name:       "empty password",
			controller: defaultController,
			data:       httpData.RegisterData{Name: validName, Email: validEmail, Password: []byte{}},
			wantCode:   http.StatusNotFound,
			wantAnswer: invalid(DomainLevel.PasswordEmpty),
		},
		{
			name:       "five-byte password",
			controller: defaultController,
			data:       httpData.RegisterData{Name: validName, Email: validEmail, Password: []byte("12345")},
			wantCode:   http.StatusNotFound,
			wantAnswer: invalid(DomainLevel.PasswordSizeSmall),
		},
		{
			name:       "26-byte password",
			controller: defaultController,
			data:       httpData.RegisterData{Name: validName, Email: validEmail, Password: bytes.Repeat([]byte("p"), 26)},
			wantCode:   http.StatusNotFound,
			wantAnswer: invalid(DomainLevel.PasswordSizeBig),
		},
		{
			name: "registration application fails",
			controller: RegisterController{
				Session: defaultController.Session,
				Decoder: defaultController.Decoder,
				App:     testFunctions.GetRegisterError(),
			},
			data:       httpData.RegisterData{Name: validName, Email: validEmail, Password: validPassword},
			wantCode:   http.StatusAlreadyReported,
			wantAnswer: AnswerRegister{StatusOfOperation: Break, Error: "error"},
		},
		{
			name: "saving session fails",
			controller: RegisterController{
				Session: newSessionTest(4),
				Decoder: defaultController.Decoder,
				App:     defaultController.App,
			},
			data:       httpData.RegisterData{Name: validName, Email: validEmail, Password: validPassword},
			wantCode:   http.StatusConflict,
			wantAnswer: AnswerRegister{StatusOfOperation: Break, Error: ErrorSaveCookie.Error()},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			tt.controller.Register(recorder, newRegisterRequest(tt.data))
			if recorder.Code != tt.wantCode {
				t.Errorf("HTTP status = %d, want %d", recorder.Code, tt.wantCode)
			}
			var answer AnswerRegister
			if err := json.NewDecoder(recorder.Body).Decode(&answer); err != nil {
				t.Fatalf("decode register response: %v", err)
			}
			if answer != tt.wantAnswer {
				t.Errorf("register response = %+v, want %+v", answer, tt.wantAnswer)
			}
		})
	}
}

func newRegisterRequest(data httpData.RegisterData) *http.Request {
	body, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/register/api", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}
