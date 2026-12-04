// Package telemetry configura o OpenTelemetry da aplicação.
package telemetry

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// Setup registra o TracerProvider e o propagador W3C Trace Context (traceparent)
// globais. Chame Shutdown ao encerrar a aplicação.
//
// Ainda não há exporter: os spans geram trace_id e span_id para os logs, mas não
// são enviados a nenhuma ferramenta. Para enviá-los (Jaeger, Grafana, Datadog...),
// adicione um exporter com sdktrace.WithBatcher.
func Setup() (shutdown func(context.Context) error) {
	provider := sdktrace.NewTracerProvider()
	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	return provider.Shutdown
}
