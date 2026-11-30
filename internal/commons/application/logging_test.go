package application

import (
	"bytes"
	"context"
	"emailn/internal/commons/domain"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
)

type testInput struct {
	Name   string
	Secret string
}

// Esconde o Secret dos logs, como os inputs reais devem fazer com dados sensíveis
func (in testInput) LogValue() slog.Value {
	return slog.GroupValue(slog.String("name", in.Name))
}

type testOutput struct {
	ID string
}

type LoggingSuite struct {
	suite.Suite
	ctx    context.Context
	logs   *bytes.Buffer
	logger *slog.Logger
}

func (s *LoggingSuite) SetupTest() {
	s.ctx = context.Background()
	s.logs = new(bytes.Buffer)
	s.logger = slog.New(slog.NewJSONHandler(s.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

func (s *LoggingSuite) decorate(output testOutput, err error) Executor[testInput, testOutput] {
	next := ExecutorFunc[testInput, testOutput](func(context.Context, testInput) (testOutput, error) {
		return output, err
	})
	return WithLogging("TestUseCase", next, s.logger)
}

func (s *LoggingSuite) logEntries() []map[string]any {
	var entries []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(s.logs.String()), "\n") {
		if line == "" {
			continue
		}
		var entry map[string]any
		s.Require().NoError(json.Unmarshal([]byte(line), &entry))
		entries = append(entries, entry)
	}
	return entries
}

func (s *LoggingSuite) TestSuccessLogsStartAndFinishInDebug() {
	useCase := s.decorate(testOutput{ID: "123"}, nil)

	output, err := useCase.Execute(s.ctx, testInput{Name: "A", Secret: "s3cr3t"})

	s.Require().NoError(err)
	s.Equal("123", output.ID)
	entries := s.logEntries()
	s.Require().Len(entries, 2)

	started, finished := entries[0], entries[1]
	s.Equal("DEBUG", started["level"])
	s.Equal("execute started", started["msg"])
	s.Equal("TestUseCase", started["use_case"])
	s.Equal(map[string]any{"name": "A"}, started["input"])

	s.Equal("DEBUG", finished["level"])
	s.Equal("execute finished", finished["msg"])
	s.Equal("TestUseCase", finished["use_case"])
	s.Equal(map[string]any{"ID": "123"}, finished["output"])
	s.Contains(finished, "duration")
}

func (s *LoggingSuite) TestInputLogValueHidesSensitiveFields() {
	useCase := s.decorate(testOutput{}, nil)

	_, err := useCase.Execute(s.ctx, testInput{Name: "A", Secret: "s3cr3t"})

	s.Require().NoError(err)
	s.NotContains(s.logs.String(), "s3cr3t")
}

func (s *LoggingSuite) TestDomainErrorLogsWarn() {
	domainErr := domain.NewValidationError("name is required")
	useCase := s.decorate(testOutput{}, domainErr)

	_, err := useCase.Execute(s.ctx, testInput{})

	s.Require().Same(domainErr, err)
	entries := s.logEntries()
	s.Require().Len(entries, 2)
	s.Equal("WARN", entries[1]["level"])
	s.Equal("execute rejected", entries[1]["msg"])
	s.Equal("name is required", entries[1]["error"])
	s.Contains(entries[1], "duration")
}

func (s *LoggingSuite) TestInfrastructureErrorLogsError() {
	infraErr := NewInfrastructureError(errors.New("database unavailable"))
	useCase := s.decorate(testOutput{}, infraErr)

	_, err := useCase.Execute(s.ctx, testInput{})

	s.Require().Same(infraErr, err)
	entries := s.logEntries()
	s.Require().Len(entries, 2)
	s.Equal("ERROR", entries[1]["level"])
	s.Equal("execute failed", entries[1]["msg"])
	s.Equal("database unavailable", entries[1]["error"])
}

func (s *LoggingSuite) TestUncategorizedErrorLogsError() {
	useCase := s.decorate(testOutput{}, errors.New("unexpected"))

	_, err := useCase.Execute(s.ctx, testInput{})

	s.Require().Error(err)
	s.Equal("ERROR", s.logEntries()[1]["level"])
}

func (s *LoggingSuite) TestInfoLevelHidesDebugButKeepsErrors() {
	s.logger = slog.New(slog.NewJSONHandler(s.logs, &slog.HandlerOptions{Level: slog.LevelInfo}))

	_, _ = s.decorate(testOutput{}, nil).Execute(s.ctx, testInput{})
	s.Empty(s.logs.String())

	_, _ = s.decorate(testOutput{}, errors.New("unexpected")).Execute(s.ctx, testInput{})
	s.Len(s.logEntries(), 1)
}

func (s *LoggingSuite) TestWithLoggingPanicsOnNilDependencies() {
	next := ExecutorFunc[testInput, testOutput](func(context.Context, testInput) (testOutput, error) {
		return testOutput{}, nil
	})

	s.Panics(func() { WithLogging[testInput, testOutput]("X", nil, s.logger) })
	s.Panics(func() { WithLogging("X", next, nil) })
}

func TestLoggingSuite(t *testing.T) {
	suite.Run(t, new(LoggingSuite))
}
