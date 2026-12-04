package middleware

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

const (
	// TraceparentHeader é o cabeçalho padrão W3C Trace Context.
	TraceparentHeader = "traceparent"
	// TraceResponseHeader devolve ao cliente o trace da requisição (W3C Trace Context Level 2).
	TraceResponseHeader = "traceresponse"
	// Cabeçalhos antigos, aceitos quando a requisição não traz traceparent.
	CorrelationIDHeader = "X-Correlation-ID"
	RequestIDHeader     = "X-Request-ID"
)

var traceContext = propagation.TraceContext{}

// OpenTelemetry cria um span para cada requisição, com o otelhttp. O trace vem do
// traceparent recebido; sem ele, de X-Correlation-ID ou X-Request-ID; sem nenhum,
// um trace novo é criado. O trace fica no contexto (o logger lê trace_id de lá) e é
// devolvido no cabeçalho traceresponse.
func OpenTelemetry(next http.Handler) http.Handler {
	traced := otelhttp.NewMiddleware("http.server",
		otelhttp.WithPropagators(traceContext),
		otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string { return spanName(r) }),
	)(withTraceResponse(next))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		adaptLegacyHeaders(r)
		traced.ServeHTTP(w, r)
	})
}

// adaptLegacyHeaders converte X-Correlation-ID ou X-Request-ID em traceparent,
// para que o otelhttp continue o mesmo trace.
func adaptLegacyHeaders(r *http.Request) {
	if hasValidTraceparent(r) {
		return
	}
	for _, header := range []string{CorrelationIDHeader, RequestIDHeader} {
		if id := r.Header.Get(header); id != "" {
			r.Header.Set(TraceparentHeader, fmt.Sprintf("00-%s-%s-01", traceIDFrom(id), newSpanID()))
			return
		}
	}
}

func hasValidTraceparent(r *http.Request) bool {
	ctx := traceContext.Extract(context.Background(), propagation.HeaderCarrier(r.Header))
	return trace.SpanContextFromContext(ctx).IsValid()
}

// traceIDFrom usa o id diretamente quando ele já tem o formato de um trace id
// (32 caracteres hexadecimais, como um UUID). Senão, deriva um trace id do hash
// do id: o mesmo id recebido gera sempre o mesmo trace id.
func traceIDFrom(id string) trace.TraceID {
	hex := strings.ToLower(strings.ReplaceAll(id, "-", ""))
	if traceID, err := trace.TraceIDFromHex(hex); err == nil {
		return traceID
	}
	var traceID trace.TraceID
	sum := sha256.Sum256([]byte(id))
	copy(traceID[:], sum[:])
	return traceID
}

func newSpanID() trace.SpanID {
	var spanID trace.SpanID
	for !spanID.IsValid() {
		_, _ = rand.Read(spanID[:])
	}
	return spanID
}

// withTraceResponse devolve o trace no cabeçalho traceresponse e, depois que o chi
// escolhe a rota, dá ao span o nome dela (ex.: "POST /campaigns").
func withTraceResponse(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if sc := trace.SpanContextFromContext(r.Context()); sc.IsValid() {
			w.Header().Set(TraceResponseHeader,
				fmt.Sprintf("00-%s-%s-%s", sc.TraceID(), sc.SpanID(), sc.TraceFlags()))
		}

		next.ServeHTTP(w, r)

		if pattern := routePattern(r); pattern != "" {
			span := trace.SpanFromContext(r.Context())
			span.SetName(spanName(r))
			span.SetAttributes(attribute.String("http.route", pattern))
		}
	})
}

// spanName segue a convenção do OpenTelemetry: "MÉTODO /rota", ou só o método
// quando a rota não é conhecida (ex.: 404).
func spanName(r *http.Request) string {
	if pattern := routePattern(r); pattern != "" {
		return r.Method + " " + pattern
	}
	return r.Method
}

func routePattern(r *http.Request) string {
	if rctx := chi.RouteContext(r.Context()); rctx != nil {
		return rctx.RoutePattern()
	}
	return ""
}
