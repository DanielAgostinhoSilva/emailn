package domain

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"
)

type ErrorsSuite struct {
	suite.Suite
}

func (s *ErrorsSuite) TestConstructorsBelongToTheirCategoryAndToErrDomain() {
	tests := []struct {
		name     string
		err      error
		message  string
		kind     error
		notKinds []error
	}{
		{"validation", NewValidationError("name is required"), "name is required", ErrValidation, []error{ErrNotFound, ErrConflict}},
		{"not found", NewNotFoundError("campaign not found"), "campaign not found", ErrNotFound, []error{ErrValidation, ErrConflict}},
		{"conflict", NewConflictError("campaign already sent"), "campaign already sent", ErrConflict, []error{ErrValidation, ErrNotFound}},
	}
	for _, test := range tests {
		s.Run(test.name, func() {
			s.EqualError(test.err, test.message)
			s.ErrorIs(test.err, ErrDomain)
			s.ErrorIs(test.err, test.kind)
			for _, notKind := range test.notKinds {
				s.NotErrorIs(test.err, notKind)
			}
		})
	}
}

func (s *ErrorsSuite) TestCategorySurvivesWrapping() {
	err := fmt.Errorf("creating campaign: %w", fmt.Errorf("campaign.name: %w", NewValidationError("name is required")))

	s.EqualError(err, "creating campaign: campaign.name: name is required")
	s.ErrorIs(err, ErrDomain)
	s.ErrorIs(err, ErrValidation)
}

func (s *ErrorsSuite) TestPlainErrorIsNotDomain() {
	err := errors.New("database unavailable")

	s.NotErrorIs(err, ErrDomain)
	s.NotErrorIs(err, ErrValidation)
}

func TestErrorsSuite(t *testing.T) {
	suite.Run(t, new(ErrorsSuite))
}
