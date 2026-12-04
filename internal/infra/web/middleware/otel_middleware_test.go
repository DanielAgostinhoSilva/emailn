package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/suite"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

const (
	incomingTraceID = "4bf92f3577b34da6a3ce929d0e0e4736"
	incomingSpanID  = "00f067aa0ba902b7"
	traceparent     = "00-" + incomingTraceID + "-" + incomingSpanID + "-01"
)

type OpenTelemetrySuite struct {
	suite.Suite
	spans  *tracetest.SpanRecorder
	router chi.Router
}

func (s *OpenTelemetrySuite) SetupTest() {
	s.spans = tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(s.spans)))

	s.router = chi.NewRouter()
	s.router.Use(OpenTelemetry)
	s.router.Get("/campaigns/{id}", func(w http.ResponseWriter, r *http.Request) {
		// devolve o trace id visto pelo handler, para comparar com o do cabeçalho
		_, _ = w.Write([]byte(trace.SpanContextFromContext(r.Context()).TraceID().String()))
	})
}

func (s *OpenTelemetrySuite) TearDownTest() {
	otel.SetTracerProvider(noop.NewTracerProvider())
}

// request devolve o trace id visto pelo handler e o span criado.
func (s *OpenTelemetrySuite) request(path string, headers map[string]string) (string, sdktrace.ReadOnlySpan) {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	rec := httptest.NewRecorder()

	s.router.ServeHTTP(rec, req)

	traceID := rec.Body.String()
	s.Require().Len(s.spans.Ended(), 1)
	span := s.spans.Ended()[0]
	s.Equal("00-"+span.SpanContext().TraceID().String()+"-"+span.SpanContext().SpanID().String()+"-01",
		rec.Header().Get(TraceResponseHeader))
	return traceID, span
}

func (s *OpenTelemetrySuite) TestCreatesTraceWithoutHeaders() {
	traceID, span := s.request("/campaigns/1", nil)

	s.True(span.SpanContext().IsValid())
	s.Equal(span.SpanContext().TraceID().String(), traceID)
	s.False(span.Parent().IsValid())
}

func (s *OpenTelemetrySuite) TestContinuesTraceparent() {
	traceID, span := s.request("/campaigns/1", map[string]string{
		TraceparentHeader:   traceparent,
		CorrelationIDHeader: "ignored",
	})

	s.Equal(incomingTraceID, traceID)
	s.Equal(incomingSpanID, span.Parent().SpanID().String())
}

func (s *OpenTelemetrySuite) TestUsesUUIDFromLegacyHeadersAsTraceID() {
	for _, header := range []string{CorrelationIDHeader, RequestIDHeader} {
		s.Run(header, func() {
			s.spans = tracetest.NewSpanRecorder()
			otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(s.spans)))

			traceID, _ := s.request("/campaigns/1", map[string]string{header: "4BF92F35-77B3-4DA6-A3CE-929D0E0E4736"})

			s.Equal(incomingTraceID, traceID)
		})
	}
}

func (s *OpenTelemetrySuite) TestCorrelationIDWinsOverRequestID() {
	traceID, _ := s.request("/campaigns/1", map[string]string{
		CorrelationIDHeader: incomingTraceID,
		RequestIDHeader:     strings.Repeat("a", 32),
	})

	s.Equal(incomingTraceID, traceID)
}

func (s *OpenTelemetrySuite) TestOtherLegacyIDsAlwaysBecomeSameTraceID() {
	first, _ := s.request("/campaigns/1", map[string]string{RequestIDHeader: "meu-pc/Ab3dEf-000042"})
	s.spans = tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(s.spans)))

	second, _ := s.request("/campaigns/1", map[string]string{RequestIDHeader: "meu-pc/Ab3dEf-000042"})

	s.Len(first, 32)
	s.Equal(first, second)
}

func (s *OpenTelemetrySuite) TestInvalidTraceparentFallsBackToLegacyHeader() {
	traceID, _ := s.request("/campaigns/1", map[string]string{
		TraceparentHeader:   "invalid",
		CorrelationIDHeader: incomingTraceID,
	})

	s.Equal(incomingTraceID, traceID)
}

func (s *OpenTelemetrySuite) TestSpanIsNamedAfterRoute() {
	_, span := s.request("/campaigns/42", nil)

	s.Equal("GET /campaigns/{id}", span.Name())
	s.Contains(span.Attributes(), attribute.String("http.route", "/campaigns/{id}"))
}

func (s *OpenTelemetrySuite) TestUnknownRouteUsesOnlyMethod() {
	req := httptest.NewRequest(http.MethodGet, "/nada", nil)

	s.router.ServeHTTP(httptest.NewRecorder(), req)

	s.Require().Len(s.spans.Ended(), 1)
	s.Equal("GET", s.spans.Ended()[0].Name())
}

func TestOpenTelemetrySuite(t *testing.T) {
	suite.Run(t, new(OpenTelemetrySuite))
}
