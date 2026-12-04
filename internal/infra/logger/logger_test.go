package logger

import (
	"bytes"
	"context"
	"emailn/internal/commons/worker"
	"encoding/json"
	"errors"
	"log/slog"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"go.opentelemetry.io/otel/trace"
)

type LoggerSuite struct {
	suite.Suite
	output *bytes.Buffer
}

func (s *LoggerSuite) SetupTest() {
	s.output = new(bytes.Buffer)
}

// textLogger cria um logger de texto sem cores, para comparar a saída exata
func (s *LoggerSuite) textLogger(level string) *slog.Logger {
	log, err := New(Config{Env: "development", Level: level, Output: s.output, NoColor: true})
	s.Require().NoError(err)
	return log
}

// line devolve a saída sem o horário inicial (HH:MM:SS), que muda a cada execução
func (s *LoggerSuite) line() string {
	out := strings.TrimSuffix(s.output.String(), "\n")
	s.Require().Regexp(`^\d{2}:\d{2}:\d{2} `, out)
	return out[len("15:04:05 "):]
}

func (s *LoggerSuite) TestProductionWritesJSON() {
	log, err := New(Config{Env: EnvProduction, Output: s.output})
	s.Require().NoError(err)

	log.Info("campaign created", "campaign_id", "123")

	var entry map[string]any
	s.Require().NoError(json.Unmarshal(s.output.Bytes(), &entry))
	s.Equal("INFO", entry["level"])
	s.Equal("campaign created", entry["msg"])
	s.Equal("123", entry["campaign_id"])
	s.NotContains(entry, "trace_id")
}

func (s *LoggerSuite) TestProductionIncludesTraceID() {
	log, err := New(Config{Env: EnvProduction, Output: s.output})
	s.Require().NoError(err)
	ctx := withTrace(context.Background())

	log.With("use_case", "X").InfoContext(ctx, "campaign created")

	var entry map[string]any
	s.Require().NoError(json.Unmarshal(s.output.Bytes(), &entry))
	s.Equal(testTraceID, entry["trace_id"])
	s.Equal(testSpanID, entry["span_id"])
	s.Equal("X", entry["use_case"])
}

func (s *LoggerSuite) TestTextFormatWithoutTraceID() {
	s.textLogger("debug").Warn("slow query", "duration_ms", 1200)

	s.Equal("WARN  slow query duration_ms=1200", s.line())
}

func (s *LoggerSuite) TestTextFormatWithTraceID() {
	ctx := withTrace(context.Background())

	s.textLogger("debug").InfoContext(ctx, "campaign created", "campaign_id", "42")

	s.Equal("["+testTraceID+"] INFO  campaign created campaign_id=42", s.line())
}

func (s *LoggerSuite) TestTextFormatWithTraceIDAndWorker() {
	ctx := worker.WithName(withTrace(context.Background()), "worker-1")

	s.textLogger("debug").InfoContext(ctx, "sending email")

	s.Equal("["+testTraceID+"] [worker-1] INFO  sending email", s.line())
}

func (s *LoggerSuite) TestTextFormatWithWorkerOnly() {
	ctx := worker.WithName(context.Background(), "worker-2")

	s.textLogger("debug").InfoContext(ctx, "idle")

	s.Equal("[worker-2] INFO  idle", s.line())
}

func (s *LoggerSuite) TestProductionIncludesWorker() {
	log, err := New(Config{Env: EnvProduction, Output: s.output})
	s.Require().NoError(err)
	ctx := worker.WithName(withTrace(context.Background()), "worker-1")

	log.InfoContext(ctx, "sending email")

	var entry map[string]any
	s.Require().NoError(json.Unmarshal(s.output.Bytes(), &entry))
	s.Equal(testTraceID, entry["trace_id"])
	s.Equal("worker-1", entry["worker"])
}

func (s *LoggerSuite) TestTextFormatStartsWithTime() {
	s.textLogger("debug").Info("hello")

	s.Regexp(regexp.MustCompile(`^\d{2}:\d{2}:\d{2} INFO  hello\n$`), s.output.String())
}

func (s *LoggerSuite) TestTextFormatsLevelsWithFixedWidth() {
	log := s.textLogger("debug")

	log.Debug("d")
	log.Info("i")
	log.Warn("w")
	log.Error("e")

	var levels []string
	for _, line := range strings.Split(strings.TrimSpace(s.output.String()), "\n") {
		levels = append(levels, line[len("15:04:05 "):len("15:04:05 ")+6])
	}
	s.Equal([]string{"DEBUG ", "INFO  ", "WARN  ", "ERROR "}, levels)
}

func (s *LoggerSuite) TestTextFormatsAttrsGroupsAndLogValuer() {
	log := s.textLogger("debug").With("use_case", "CreateCampaign").WithGroup("req")

	log.Info("msg",
		"input", slog.GroupValue(slog.String("name", "Black Friday"), slog.Int("count", 2)),
		"duration", 1500*time.Millisecond,
		"error", errors.New("database unavailable"),
	)

	s.Equal(`INFO  msg use_case=CreateCampaign req.input.name="Black Friday" req.input.count=2 req.duration=1.5s req.error="database unavailable"`, s.line())
}

func (s *LoggerSuite) TestTextQuotesEmptyAndSpecialValues() {
	s.textLogger("debug").Info("msg", "empty", "", "eq", "a=b", "quote", `say "hi"`)

	s.Equal(`INFO  msg empty="" eq="a=b" quote="say \"hi\""`, s.line())
}

func (s *LoggerSuite) TestTextWritesColorsByDefault() {
	log, err := New(Config{Output: s.output})
	s.Require().NoError(err)

	ctx := worker.WithName(withTrace(context.Background()), "worker-1")
	log.ErrorContext(ctx, "saving campaign failed", "error", errors.New("boom"))

	out := s.output.String()
	s.Contains(out, ansiRed+"ERROR"+ansiReset)
	s.Contains(out, ansiCyan+"["+testTraceID+"]"+ansiReset)
	s.Contains(out, ansiMagenta+"[worker-1]"+ansiReset)
	s.Contains(out, ansiRed+"boom"+ansiReset)
}

func (s *LoggerSuite) TestLevelFiltersLowerMessages() {
	log, err := New(Config{Env: EnvProduction, Level: "warn", Output: s.output})
	s.Require().NoError(err)

	log.Info("ignored")
	log.Warn("kept")

	s.NotContains(s.output.String(), "ignored")
	s.Contains(s.output.String(), "kept")
}

func (s *LoggerSuite) TestTextLevelFiltersLowerMessages() {
	log := s.textLogger("info")

	log.Debug("ignored")
	log.Info("kept")

	s.NotContains(s.output.String(), "ignored")
	s.Contains(s.output.String(), "kept")
}

func (s *LoggerSuite) TestEmptyLevelDefaultsToInfo() {
	log, err := New(Config{Env: EnvProduction, Output: s.output})
	s.Require().NoError(err)

	log.Debug("ignored")
	log.Info("kept")

	s.NotContains(s.output.String(), "ignored")
	s.Contains(s.output.String(), "kept")
}

func (s *LoggerSuite) TestLevelIsCaseInsensitive() {
	_, err := New(Config{Level: "DEBUG", Output: s.output})

	s.NoError(err)
}

func (s *LoggerSuite) TestInvalidLevelReturnsError() {
	log, err := New(Config{Level: "verbose", Output: s.output})

	s.Nil(log)
	s.EqualError(err, `logger: invalid level "verbose": use debug, info, warn or error`)
}

func TestLoggerSuite(t *testing.T) {
	suite.Run(t, new(LoggerSuite))
}

const (
	testTraceID = "4bf92f3577b34da6a3ce929d0e0e4736"
	testSpanID  = "00f067aa0ba902b7"
)

// withTrace devolve um contexto com um span, como o criado pelo middleware HTTP.
func withTrace(ctx context.Context) context.Context {
	traceID, _ := trace.TraceIDFromHex(testTraceID)
	spanID, _ := trace.SpanIDFromHex(testSpanID)
	return trace.ContextWithSpanContext(ctx, trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: traceID,
		SpanID:  spanID,
	}))
}
