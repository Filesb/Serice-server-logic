package Tokens

import (
	"errors"
	"os"

	"github.com/awnumar/memguard"
)

var (
	Key *memguard.LockedBuffer
)

var ErrorTokenKey = errors.New("the token key wasn't found")
var ErrorMakeToken = errors.New("the token can't be created")
var ErrorParseToken = errors.New("can't parse a token")
var ErrorTokenAuthFail = errors.New("token's auth is failed")
var ErrorTokenFail = errors.New("a token isn't correct")
var ErrorTokenExpired = errors.New("the token is expired")

func SetCookie() error {
	if os.Getenv("KEY_FOR_JWT") == "" {
		return errors.New("the cookie key wasn't set up")
	}
	Key = memguard.NewBufferFromBytes([]byte(os.Getenv("KEY_FOR_JWT")))
	return nil
}
