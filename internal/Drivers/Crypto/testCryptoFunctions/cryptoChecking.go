package testCryptoFunctions

import "Kaban/internal/Drivers/Crypto"

type CheckingTest struct {
}

func NewCheckingTest() *CheckingTest {
	return &CheckingTest{}
}

func (c CheckingTest) PasswordVerify(bytes []byte, bytes2 []byte) error {
	return nil
}

type CheckingTestError struct {
}

func NewCheckingTestError() *CheckingTestError {
	return &CheckingTestError{}
}

func (c CheckingTestError) PasswordVerify(bytes []byte, bytes2 []byte) error {

	return Crypto.ErrorPassword
}
