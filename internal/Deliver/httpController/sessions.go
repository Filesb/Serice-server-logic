//This file contains functions that can work with users' sessions (save or modify it)

package httpController

import (
	"Kaban/internal/Drivers/Tokens"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/gorilla/sessions"
)

const RTCookieName = "RTCookie"
const JwtCookieName = "JWTCookie"
const TokenName = "token6"

var store *sessions.CookieStore

func SetSessions() error {
	if os.Getenv("session_key") == "" {
		return errors.New("the session key wasn't set up")
	}
	keyIntoBytes, err := hex.DecodeString(os.Getenv("session_key"))
	if err != nil {
		return err
	}
	store = sessions.NewCookieStore(keyIntoBytes)
	store.Options = &sessions.Options{
		Path:     "",
		MaxAge:   86400 * 14,
		Secure:   os.Getenv("app_product") == "product",
		HttpOnly: true,
		SameSite: http.SameSiteDefaultMode,
	}
	return nil
}

type Session interface {
	GetSessionData(data IncomingSessionData) ReturnedSessionKey
	SetNewSession(data IncomingSessionData) ReturnedSessionKey
}
type ReturnedSessionKey struct {
	Rft   string
	Jwt   string
	Error error
}

type SessionConnect struct{}

func GetNewSessionConnect() SessionConnect {
	return SessionConnect{}
}

type IncomingSessionData struct {
	Writer  http.ResponseWriter
	Request *http.Request
	Jwt     string
	Rt      string
}

func (s SessionConnect) GetSessionData(data IncomingSessionData) ReturnedSessionKey {
	connect, err := store.Get(data.Request, TokenName)
	if err != nil {
		slog.Error("GetSessionData: error to get an active connect", "error", err)
		return ReturnedSessionKey{
			Error: ErrorGetCookie,
		}
	}
	if connect.Options.MaxAge == 0 {
		return ReturnedSessionKey{Error: ErrorAuthExpired}
	}
	rtToken, isKeyExist := connect.Values[RTCookieName].(string)
	if !isKeyExist {
		return ReturnedSessionKey{Error: ErrorAuthExpired}
	}
	jwts, isKeyExist := connect.Values[JwtCookieName].(string)
	if !isKeyExist {
		return ReturnedSessionKey{Error: ErrorAuthExpired}
	}
	return ReturnedSessionKey{
		Rft: rtToken,
		Jwt: jwts,
	}
}
func (s SessionConnect) SetNewSession(data IncomingSessionData) ReturnedSessionKey {
	connect, err := store.Get(data.Request, TokenName)
	if err != nil {
		return ReturnedSessionKey{Error: ErrorGetCookie}
	}
	if connect.Options.MaxAge == 0 {
		return ReturnedSessionKey{Error: ErrorAuthExpired}
	}

	if data.Jwt != "" {
		connect.Values[JwtCookieName] = data.Jwt
	}
	if data.Rt != "" {
		connect.Values[RTCookieName] = data.Rt
	}
	if err = store.Save(data.Request, data.Writer, connect); err != nil {
		slog.Error("SetNewSession: error to save data", "ERROR", err)
		return ReturnedSessionKey{Error: ErrorSaveCookie}
	}
	return ReturnedSessionKey{
		Rft:   "",
		Jwt:   "",
		Error: nil,
	}
}

type sessionTest struct {
	goal int
}

func newSessionTest(i int) *sessionTest {
	var d sessionTest
	d.goal = i
	return &d
}

func (s sessionTest) GetSessionData(data IncomingSessionData) ReturnedSessionKey {

	switch s.goal {

	case 2:
		rf, _ := Tokens.NewTestTokensBadTime().Make()
		jwt, _ := Tokens.NewTestTokensBadTime().Make()

		rfToken, _ := rf.GetAuthToken(nil)
		jwtToken, _ := jwt.GetAuthToken(nil)
		return ReturnedSessionKey{
			Rft:   string(rfToken),
			Jwt:   string(jwtToken),
			Error: nil,
		}

	case 3:
		rf, _ := Tokens.NewTestTokensBadTime().Make()
		jwt, _ := Tokens.NewTestTokensBadTime().Make()
		jwtToken, _ := jwt.GetAuthToken(nil)
		rfToken, _ := rf.GetAuthToken(nil)
		return ReturnedSessionKey{
			Rft:   string(rfToken),
			Jwt:   string(jwtToken),
			Error: nil,
		}
	default:
		rf, _ := Tokens.NewRfToken().Make()
		jwt, _ := Tokens.NewJwtToken().Make()
		jwtToken, _ := jwt.GetAuthToken(nil)
		rfToken, _ := rf.GetAuthToken(nil)
		return ReturnedSessionKey{
			Rft:   string(rfToken),
			Jwt:   string(jwtToken),
			Error: nil,
		}
	}
}

func (s sessionTest) SetNewSession(data IncomingSessionData) ReturnedSessionKey {
	switch s.goal {
	case 4:

		return ReturnedSessionKey{
			Rft:   "",
			Jwt:   "",
			Error: ErrorSaveCookie,
		}

	}
	//default case
	return ReturnedSessionKey{}
}
