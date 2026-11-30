package vo

import "emailn/internal/commons/domain"

type MessageContent struct {
	value string
}

func (e MessageContent) Value() string {
	return e.value
}

func NewMessageContent(value string) (*MessageContent, error) {
	if value == "" {
		return nil, domain.NewValidationError("email content is required")
	}

	return &MessageContent{value: value}, nil
}
