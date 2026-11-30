package application

import (
	"context"
	"emailn/internal/commons/domain"
	"errors"
	"log/slog"
	"time"
)

// Executor é a forma comum dos casos de uso. Existe para permitir decorators
// genéricos (log, métricas, transação) que envolvem qualquer caso de uso.
type Executor[I, O any] interface {
	Execute(ctx context.Context, input I) (O, error)
}

// ExecutorFunc adapta uma função a Executor, como http.HandlerFunc faz com http.Handler.
type ExecutorFunc[I, O any] func(ctx context.Context, input I) (O, error)

func (f ExecutorFunc[I, O]) Execute(ctx context.Context, input I) (O, error) {
	return f(ctx, input)
}

type loggingDecorator[I, O any] struct {
	next   Executor[I, O]
	logger *slog.Logger
}

// WithLogging envolve um caso de uso com logs técnicos:
//
//   - debug: início (com o input), fim (com o output) e duração;
//   - warn: erro de domínio (ErrDomain) — regra violada, o cliente corrige o input;
//   - error: qualquer outro erro (ErrInfrastructure ou não categorizado).
//
// O erro é registrado aqui uma única vez; as camadas de cima só o traduzem.
// Input e output são registrados por inteiro: implemente slog.LogValuer neles para
// esconder dados pessoais ou campos grandes.
func WithLogging[I, O any](name string, next Executor[I, O], logger *slog.Logger) Executor[I, O] {
	if next == nil || logger == nil {
		panic("application.WithLogging: next and logger are required")
	}
	return &loggingDecorator[I, O]{next: next, logger: logger.With("use_case", name)}
}

func (d *loggingDecorator[I, O]) Execute(ctx context.Context, input I) (O, error) {
	start := time.Now()
	d.logger.DebugContext(ctx, "execute started", "input", input)

	output, err := d.next.Execute(ctx, input)

	duration := time.Since(start)
	switch {
	case err == nil:
		d.logger.DebugContext(ctx, "execute finished", "duration", duration, "output", output)
	case errors.Is(err, domain.ErrDomain):
		d.logger.WarnContext(ctx, "execute rejected", "duration", duration, "error", err)
	default:
		d.logger.ErrorContext(ctx, "execute failed", "duration", duration, "error", err)
	}
	return output, err
}
