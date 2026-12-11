package httpController

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"Kaban/internal/Deliver/httpController/httpData"
	"Kaban/internal/DomainLevel"
	"Kaban/internal/Drivers/Crypto"
	"Kaban/internal/Drivers/Parsers"
	"Kaban/internal/Service/Application"
)

type loginAppFunc func(Application.InputLogin) DomainLevel.LoginApplicationOutComingData

func (f loginAppFunc) LoginApplication(input Application.InputLogin) DomainLevel.LoginApplicationOutComingData {
	return f(input)
}

type loginSessionStub struct {
	sessionTest
	save func(IncomingSessionData) ReturnedSessionKey
}

func (s loginSessionStub) SetNewSession(data IncomingSessionData) ReturnedSessionKey {
	return s.save(data)
}

func TestLoginController_LoginController(t *testing.T) {
	credentials := httpData.LoginData{Email: "user@example.com", Password: []byte("password")}
	body, err := json.Marshal(credentials)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name                                string
		body                                []byte
		appErr, sessionErr                  error
		wantLogin, wantSession              bool
		wantCode                            int
		wantStatus, wantRedirect, wantError string
	}{
		{name: "success", body: body, wantLogin: true, wantSession: true, wantCode: http.StatusOK, wantStatus: Success, wantRedirect: MainPageUrl},
		{name: "malformed JSON", body: []byte("{"), wantCode: http.StatusBadRequest, wantStatus: NotStart, wantError: DomainLevel.ErrorParseInfo},
		{name: "invalid email", body: []byte(`{"Email":"invalid"}`), wantCode: http.StatusNotFound, wantStatus: NotStart, wantError: DomainLevel.NotCorrectEmail},
		{name: "login rejected", body: body, appErr: Crypto.ErrorPassword, wantLogin: true, wantCode: http.StatusUnauthorized, wantStatus: Break, wantError: Crypto.ErrorPassword.Error()},
		{name: "session save failed", body: body, sessionErr: ErrorSaveCookie, wantLogin: true, wantSession: true, wantCode: http.StatusBadRequest, wantStatus: Break, wantError: ErrorSaveCookie.Error()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/login/api", bytes.NewReader(tt.body))
			recorder := httptest.NewRecorder()
			var loggedIn, savedSession bool
			controller := LoginController{
				Parses: Parsers.GetNewParsing(),
				App: loginAppFunc(func(input Application.InputLogin) DomainLevel.LoginApplicationOutComingData {
					loggedIn = true
					if input.Ctx != req.Context() || input.Email != credentials.Email || !bytes.Equal(input.Password, credentials.Password) {
						t.Error("login received incorrect credentials or request context")
					}
					return DomainLevel.LoginApplicationOutComingData{Jwt: "access-token", Rft: "refresh-token", Err: tt.appErr}
				}),
				Sess: loginSessionStub{save: func(data IncomingSessionData) ReturnedSessionKey {
					savedSession = true
					if data.Request != req || data.Writer != recorder || data.Jwt != "access-token" || data.Rt != "refresh-token" {
						t.Error("session received incorrect request, writer, or tokens")
					}
					return ReturnedSessionKey{Error: tt.sessionErr}
				}},
			}
			controller.LoginController(recorder, req)
			if loggedIn != tt.wantLogin || savedSession != tt.wantSession {
				t.Errorf("login called = %t, session called = %t; want %t, %t", loggedIn, savedSession, tt.wantLogin, tt.wantSession)
			}
			if recorder.Code != tt.wantCode {
				t.Errorf("HTTP status = %d, want %d", recorder.Code, tt.wantCode)
			}
			var got AnswerLogin
			if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
				t.Fatal(err)
			}
			want := AnswerLogin{StatusOfOperation: tt.wantStatus, UrlToRedirect: tt.wantRedirect, ErrorMessage: tt.wantError}
			if got != want {
				t.Errorf("login response = %+v, want %+v", got, want)
			}
		})
	}
}
