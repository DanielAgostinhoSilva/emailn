package worker

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"
)

type WorkerSuite struct {
	suite.Suite
}

func (s *WorkerSuite) TestWithNameStoresName() {
	ctx := WithName(context.Background(), "worker-1")

	name, ok := Name(ctx)

	s.True(ok)
	s.Equal("worker-1", name)
}

func (s *WorkerSuite) TestNameIsAbsentByDefault() {
	name, ok := Name(context.Background())

	s.False(ok)
	s.Empty(name)
}

func (s *WorkerSuite) TestEmptyNameIsTreatedAsAbsent() {
	_, ok := Name(WithName(context.Background(), ""))

	s.False(ok)
}

func (s *WorkerSuite) TestNilContextIsTreatedAsAbsent() {
	var ctx context.Context // nil: Name não pode entrar em panic

	_, ok := Name(ctx)

	s.False(ok)
}

func TestWorkerSuite(t *testing.T) {
	suite.Run(t, new(WorkerSuite))
}
