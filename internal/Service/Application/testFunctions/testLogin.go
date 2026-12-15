package testFunctions

import (
	"Kaban/internal/Drivers/Crypto/testCryptoFunctions"
	"Kaban/internal/Drivers/DatabaseControl"
	"Kaban/internal/Drivers/Tokens"
	"Kaban/internal/Service/Application"
)

func NewTestLogin(i int) Application.LoginApplication {

	switch i {

	case 1:

	}

	return &Application.NewLogin{
		ReaderDatabase: DatabaseControl.NewReaderTest(),
		Validate:       testCryptoFunctions.NewCheckingTest(),
		Rf:             Tokens.NewRfToken(),
		Jwt:            Tokens.NewJwtToken(),
	}
}
