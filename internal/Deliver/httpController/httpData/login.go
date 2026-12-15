package httpData

import (
	"Kaban/internal/DomainLevel"
	"errors"

	"github.com/go-playground/validator/v10"
)

type LoginData struct {
	Email    string `validate:"email,required,min=1,max=40"`
	Password []byte `validate:"required,min=6,max=25"`
}

func (s *LoginData) ValidateData() error {
	validating := validator.New(validator.WithRequiredStructEnabled())

	err := validating.Struct(s)
	if err != nil {
		var validateErrs validator.ValidationErrors
		if errors.As(err, &validateErrs) {
			for _, e := range validateErrs {
				switch {
				case e.Field() == "Password":
					return s.getPasswordError(e.Tag())
				case e.Field() == "Email":
					return s.getEmailError(e.Tag())
				}
			}
		}
	}
	return nil
}

func (r *LoginData) getPasswordError(e string) error {

	if len(r.Password) == 0 {
		return errors.New(DomainLevel.PasswordEmpty)
	}
	if e == "min" {
		return errors.New(DomainLevel.PasswordSizeSmall)
	}
	if e == "max" {
		return errors.New(DomainLevel.PasswordSizeBig)
	}

	return errors.New(DomainLevel.NonIdentifyError)
}

func (r *LoginData) getEmailError(e string) error {

	if e == "max" {
		return errors.New(DomainLevel.EmailMaxSize)
	}
	if len(r.Email) == 0 {
		return errors.New(DomainLevel.EmailEmpty)

	}
	if e == "email" {
		return errors.New(DomainLevel.NotCorrectEmail)
	}

	return errors.New(DomainLevel.NonIdentifyError)
}
