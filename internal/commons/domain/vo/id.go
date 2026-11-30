package vo

import "emailn/internal/commons/domain"

type ID struct {
	value string
}

func (I ID) Value() string {
	return I.value
}

func NewID(value string) (*ID, error) {
	if value == "" {
		return nil, domain.NewValidationError("id is required")
	}
	return &ID{value: value}, nil
}
