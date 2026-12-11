package Application

import (
	"Kaban/internal/DomainLevel"
	"bytes"
	"context"
	"errors"
	"testing"

	"Kaban/internal/Drivers/Crypto"
	"Kaban/internal/Drivers/Crypto/testCryptoFunctions"
	"Kaban/internal/Drivers/DatabaseControl"
	"Kaban/internal/Drivers/Tokens"
)

func TestNewLogin_LoginApplication(t *testing.T) {
	app := NewLogin{
		ReaderDatabase: DatabaseControl.NewReaderTest(),
		Validate:       testCryptoFunctions.NewCheckingTest(),
		Rf:             Tokens.NewRfToken(),
		Jwt:            Tokens.NewJwtToken(),
	}
	input := InputLogin{Ctx: t.Context(), Email: "user@example.com", Password: []byte("password")}
	result := app.LoginApplication(input)
	if result.Err != nil || result.Jwt == "" || result.Rft == "" {
		t.Fatalf("expected login to issue both tokens, error = %v", result.Err)
	}
	if !bytes.Equal(input.Password, make([]byte, len(input.Password))) {
		t.Error("login retained the password")
	}

	app.Validate = testCryptoFunctions.NewCheckingTestError()
	input.Password = []byte("wrong")
	result = app.LoginApplication(input)
	if !errors.Is(result.Err, Crypto.ErrorPassword) || result.Jwt != "" || result.Rft != "" {
		t.Errorf("expected a password error and no tokens, error = %v", result.Err)
	}
}

func TestNewRegisterApplication_RegisterApplication(t *testing.T) {
	app := NewRegisterApplication{
		CheckingDb: DatabaseControl.NewCheckerTest(),
		WriterDb:   DatabaseControl.NewWriterTest(),
		Generator:  Crypto.GetNewGenerating(),
		Rft:        Tokens.NewRfToken(),
		Jwt:        Tokens.NewJwtToken(),
	}
	input := InputRegister{Ctx: t.Context(), Name: "User", Email: "user@example.com", Password: []byte("password")}
	result := app.RegisterApplication(input)
	if result.Err != nil || result.Jwt == "" || result.Rft == "" {
		t.Fatalf("expected registration to issue both tokens, error = %v", result.Err)
	}
	if !bytes.Equal(input.Password, make([]byte, len(input.Password))) {
		t.Error("registration retained the password")
	}

	app.CheckingDb = DatabaseControl.NewCheckerError()
	input.Password = []byte("password")
	result = app.RegisterApplication(input)
	if !errors.Is(result.Err, DatabaseControl.Errors{}) || result.Jwt != "" || result.Rft != "" {
		t.Errorf("expected the database check error and no tokens, error = %v", result.Err)
	}
}

type tokenIssuerStub struct {
	DomainLevel.AuthMaker
	DomainLevel.Auth
	makeErr, issueErr error
}

func (s tokenIssuerStub) Make() (DomainLevel.Auth, error) { return s, s.makeErr }

func (s tokenIssuerStub) GetAuthToken(id []byte) ([]byte, error) {
	return id, s.issueErr
}

func TestTokenFailures(t *testing.T) {
	failure := errors.New("token operation failed")
	for _, tc := range []struct {
		name         string
		refresh, jwt tokenIssuerStub
	}{
		{name: "make refresh", refresh: tokenIssuerStub{makeErr: failure}},
		{name: "issue refresh", refresh: tokenIssuerStub{issueErr: failure}},
		{name: "make JWT", jwt: tokenIssuerStub{makeErr: failure}},
		{name: "issue JWT", jwt: tokenIssuerStub{issueErr: failure}},
	} {
		t.Run(tc.name+"/login", func(t *testing.T) {
			app := NewLogin{
				ReaderDatabase: DatabaseControl.NewReaderTest(),
				Validate:       testCryptoFunctions.NewCheckingTest(),
				Rf:             tc.refresh,
				Jwt:            tc.jwt,
			}
			password := []byte("secret")
			got := app.LoginApplication(InputLogin{Ctx: t.Context(), Password: password})
			checkAuthFailure(t, got.Err, failure, got.Jwt, got.Rft, password)
		})
		t.Run(tc.name+"/register", func(t *testing.T) {
			app := NewRegisterApplication{
				CheckingDb: DatabaseControl.NewCheckerTest(),
				WriterDb:   DatabaseControl.NewWriterTest(),
				Generator:  Crypto.GetNewGenerating(),
				Rft:        tc.refresh,
				Jwt:        tc.jwt,
			}
			password := []byte("secret")
			got := app.RegisterApplication(InputRegister{Ctx: t.Context(), Password: password})
			checkAuthFailure(t, got.Err, failure, got.Jwt, got.Rft, password)
		})
	}
}

func checkAuthFailure(t *testing.T, got, want error, jwt, refresh string, password []byte) {
	t.Helper()
	if !errors.Is(got, want) || jwt != "" || refresh != "" {
		t.Errorf("expected %v and no tokens, got error %v (JWT present: %t, refresh present: %t)", want, got, jwt != "", refresh != "")
	}
	if !bytes.Equal(password, make([]byte, len(password))) {
		t.Error("password was retained after failure")
	}
}

type failedLoginLookup struct{ err error }

func (s failedLoginLookup) LoginData(context.Context, string) DomainLevel.OutComingLoginData {
	return DomainLevel.OutComingLoginData{Err: s.err}
}

func TestLoginLookupFailure(t *testing.T) {
	app := NewLogin{ReaderDatabase: failedLoginLookup{DatabaseControl.ErrorUserAccount}}
	password := []byte("secret")
	got := app.LoginApplication(InputLogin{Ctx: t.Context(), Password: password})
	checkAuthFailure(t, got.Err, DatabaseControl.ErrorUserAccount, got.Jwt, got.Rft, password)
}

func TestRegistrationStorageAndHashFailures(t *testing.T) {
	for _, tc := range []struct {
		name     string
		password []byte
		want     error
	}{
		{"password too long for bcrypt", bytes.Repeat([]byte("x"), 73), Crypto.ErrorMakeHash},
		{"create user", []byte("secret"), DatabaseControl.Errors{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := NewRegisterApplication{
				CheckingDb: DatabaseControl.NewCheckerTest(),
				Generator:  Crypto.GetNewGenerating(),
				WriterDb:   DatabaseControl.NewWriterError(),
			}
			got := app.RegisterApplication(InputRegister{Ctx: t.Context(), Password: tc.password})
			checkAuthFailure(t, got.Err, tc.want, got.Jwt, got.Rft, tc.password)
		})
	}
}
