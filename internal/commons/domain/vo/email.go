package vo

import (
	"emailn/internal/commons/domain"
	"net/mail"
)

type Email struct {
	value string
}

func (e Email) Value() string {
	return e.value
}

func NewEmail(value string) (*Email, error) {
	address, err := mail.ParseAddress(value)
	if err != nil || address.Address != value {
		return nil, domain.NewValidationError("contact must be a valid email address")
	}

	return &Email{value: value}, nil
}
