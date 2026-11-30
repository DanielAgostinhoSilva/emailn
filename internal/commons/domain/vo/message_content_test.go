package vo

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type MessageContentSuite struct {
	suite.Suite
}

func (s *MessageContentSuite) TestMessageContentIsValid() {
	content, err := NewMessageContent("Hello, world!")
	s.Require().NoError(err)
	s.Require().NotNil(content)
	s.Equal("Hello, world!", content.Value())
}

func (s *MessageContentSuite) TestMessageContentIsEmpty() {
	content, err := NewMessageContent("")
	s.Require().Error(err)
	s.Nil(content)
	s.EqualError(err, "email content is required")
}

func TestMessageContentSuite(t *testing.T) {
	suite.Run(t, new(MessageContentSuite))
}