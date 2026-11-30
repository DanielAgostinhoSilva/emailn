package correlation

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"
)

type CorrelationSuite struct {
	suite.Suite
}

func (s *CorrelationSuite) TestWithIDStoresID() {
	ctx := WithID(context.Background(), "abc-123")

	id, ok := ID(ctx)

	s.True(ok)
	s.Equal("abc-123", id)
}

func (s *CorrelationSuite) TestIDIsAbsentByDefault() {
	id, ok := ID(context.Background())

	s.False(ok)
	s.Empty(id)
}

func (s *CorrelationSuite) TestEmptyIDIsTreatedAsAbsent() {
	_, ok := ID(WithID(context.Background(), ""))

	s.False(ok)
}

func (s *CorrelationSuite) TestNilContextIsTreatedAsAbsent() {
	var ctx context.Context // nil: ID não pode entrar em panic

	_, ok := ID(ctx)

	s.False(ok)
}

func TestCorrelationSuite(t *testing.T) {
	suite.Run(t, new(CorrelationSuite))
}
