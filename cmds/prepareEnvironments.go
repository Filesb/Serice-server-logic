package cmds

import (
	"Kaban/internal/Deliver/httpController"
	"Kaban/internal/DomainLevel"
	"Kaban/internal/Drivers/Tokens"
)

func SetEnvironments() error {
	err := DomainLevel.SetCryptoKeys()
	if err != nil {
		return err
	}
	err = Tokens.SetCookie()
	if err != nil {
		return err
	}

	err = httpController.SetSessions()
	if err != nil {
		return err
	}
	return nil
}
