package testCryptoFunctions

import (
	"Kaban/internal/DomainLevel"
	"Kaban/internal/Drivers/Crypto"
	"crypto/aes"
	mrand "math/rand/v2"
)

type NewAesCtrError struct {
}

var encryptErrors = []error{
	Crypto.ErrorCrypto,
}

func (n NewAesCtrError) Encrypt(i []byte) ([]byte, error) {
	return nil, encryptErrors[mrand.IntN(len(encryptErrors))]
}

func (n NewAesCtrError) Decrypt(i []byte) ([]byte, error) {
	return nil, encryptErrors[mrand.IntN(len(encryptErrors))]
}

func (n NewAesCtrError) MakeCrypto(key []byte, ACD []byte) (DomainLevel.Crypto, error) {
	return n, nil
}

func (n NewAesCtrError) GetRequiredOverheadSize() int {
	return aes.BlockSize
}
