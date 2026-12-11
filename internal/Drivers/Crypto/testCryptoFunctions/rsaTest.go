package testCryptoFunctions

import (
	"Kaban/internal/DomainLevel"
	"crypto/rsa"
	mrand "math/rand/v2"
)

type RsaError struct {
}

func NewRsaError() *RsaError {
	return &RsaError{}
}

func (r RsaError) Encrypt(i []byte) ([]byte, error) {
	return nil, encryptErrors[mrand.IntN(len(encryptErrors))]
}

func (r RsaError) Decrypt(i []byte) ([]byte, error) {
	return nil, encryptErrors[mrand.IntN(len(encryptErrors))]
}

func (r RsaError) MakeCrypto(key []byte, ACD []byte) (DomainLevel.Crypto, error) {
	return r, nil
}

func (r RsaError) GetRequiredOverheadSize() int {
	return 0
}

type RsaBadDecrypt struct{}

func NewRsaBadDecrypt() *RsaBadDecrypt {
	return &RsaBadDecrypt{}
}

func (r RsaBadDecrypt) Encrypt(bytes []byte) ([]byte, error) {

	return nil, nil
}

func (r RsaBadDecrypt) Decrypt(bytes []byte) ([]byte, error) {

	return nil, rsa.ErrMessageTooLong
}

func (r RsaBadDecrypt) MakeCrypto(key []byte, ACD []byte) (DomainLevel.Crypto, error) {

	return r, nil
}

func (r RsaBadDecrypt) GetRequiredOverheadSize() int {
	return 0
}
