package middleware

import (
	"bytes"
	"emailn/internal/infra/logger"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/stretchr/testify/suite"
)

type LoggerSuite struct {
	suite.Suite
}

// logsFor executa o handler e devolve as linhas de log geradas.
func (s *LoggerSuite) logsFor(handler http.HandlerFunc) []map[string]any {
	var output bytes.Buffer
	log, err := logger.New(logger.Config{Env: logger.EnvProduction, Output: &output})
	s.Require().NoError(err)
	req := httptest.NewRequest(http.MethodGet, "/items?token=secret", nil)
	req.Header.Set(CorrelationIDHeader, "abc-123")

	CorrelationID(Logger(log)(chimiddleware.Recoverer(handler))).ServeHTTP(httptest.NewRecorder(), req)

	s.NotContains(output.String(), "secret")
	var lines []map[string]any
	for _, line := range bytes.Split(bytes.TrimSpace(output.Bytes()), []byte("\n")) {
		var entry map[string]any
		s.Require().NoError(json.Unmarshal(line, &entry))
		s.Equal("abc-123", entry["correlation_id"])
		lines = append(lines, entry)
	}
	return lines
}

func (s *LoggerSuite) TestLevelFollowsStatus() {
	tests := []struct {
		name   string
		status int
		level  string
	}{
		{"ok", http.StatusOK, "INFO"},
		{"client error", http.StatusConflict, "WARN"},
		{"server error", http.StatusInternalServerError, "ERROR"},
	}
	for _, tt := range tests {
		s.Run(tt.name, func() {
			lines := s.logsFor(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(tt.status) })

			s.Require().Len(lines, 1)
			s.Equal(tt.level, lines[0]["level"])
			s.EqualValues(tt.status, lines[0]["status"])
			s.Equal("/items", lines[0]["path"])
		})
	}
}

func (s *LoggerSuite) TestEmptyResponseIsLoggedAs200() {
	lines := s.logsFor(func(http.ResponseWriter, *http.Request) {})

	s.Require().Len(lines, 1)
	s.EqualValues(http.StatusOK, lines[0]["status"])
}

func (s *LoggerSuite) TestPanicIsLogged() {
	lines := s.logsFor(func(http.ResponseWriter, *http.Request) { panic("boom") })

	s.Require().Len(lines, 2)
	s.Equal("request panicked", lines[0]["msg"])
	s.Equal("boom", lines[0]["panic"])
	s.NotEmpty(lines[0]["stack"])
	s.EqualValues(http.StatusInternalServerError, lines[1]["status"])
}

func TestLoggerSuite(t *testing.T) {
	suite.Run(t, new(LoggerSuite))
}
