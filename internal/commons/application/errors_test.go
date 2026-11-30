package application

import (
	"emailn/internal/commons/domain"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"
)

type ErrorsSuite struct {
	suite.Suite
}

func (s *ErrorsSuite) TestNewInfrastructureErrorKeepsMessageAndCause() {
	cause := errors.New("database unavailable")

	err := NewInfrastructureError(cause)

	s.EqualError(err, "database unavailable")
	s.ErrorIs(err, ErrInfrastructure)
	s.ErrorIs(err, cause)
	s.NotErrorIs(err, domain.ErrDomain)
}

func (s *ErrorsSuite) TestCategorySurvivesWrapping() {
	err := fmt.Errorf("saving campaign: %w", NewInfrastructureError(errors.New("database unavailable")))

	s.EqualError(err, "saving campaign: database unavailable")
	s.ErrorIs(err, ErrInfrastructure)
}

func (s *ErrorsSuite) TestDomainErrorIsNotMarkedAsInfrastructure() {
	domainErr := domain.NewNotFoundError("campaign not found")

	err := NewInfrastructureError(domainErr)

	s.Same(domainErr, err)
	s.ErrorIs(err, domain.ErrDomain)
	s.NotErrorIs(err, ErrInfrastructure)
}

func (s *ErrorsSuite) TestNilStaysNil() {
	s.NoError(NewInfrastructureError(nil))
}

func TestErrorsSuite(t *testing.T) {
	suite.Run(t, new(ErrorsSuite))
}
