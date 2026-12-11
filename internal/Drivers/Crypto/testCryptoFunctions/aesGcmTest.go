package testCryptoFunctions

import (
	"Kaban/internal/DomainLevel"
	"Kaban/internal/Drivers/Crypto"
)

type AesGcmError struct{}

func NewAesGcmError() *AesGcmError {
	return &AesGcmError{}
}

func (a AesGcmError) Encrypt(bytes []byte) ([]byte, error) {
	return nil, Crypto.ErrorCrypto
}

func (a AesGcmError) Decrypt(bytes []byte) ([]byte, error) {
	return nil, nil
}

func (a AesGcmError) MakeCrypto(key []byte, ACD []byte) (DomainLevel.Crypto, error) {

	return a, nil
}

func (a AesGcmError) GetRequiredOverheadSize() int {
	return 16
}
