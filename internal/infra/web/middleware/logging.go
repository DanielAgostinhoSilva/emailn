package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

// Logger registra cada requisição com o logger da aplicação. Deve vir depois de
// OpenTelemetry, para ter o trace no contexto, e antes do Recoverer do chi, que usa
// o mesmo formatador para registrar panics.
func Logger(logger *slog.Logger) func(http.Handler) http.Handler {
	return chimiddleware.RequestLogger(logFormatter{logger: logger})
}

type logFormatter struct {
	logger *slog.Logger
}

func (f logFormatter) NewLogEntry(r *http.Request) chimiddleware.LogEntry {
	return logEntry{logger: f.logger, request: r}
}

type logEntry struct {
	logger  *slog.Logger
	request *http.Request
}

func (e logEntry) Write(status, bytes int, _ http.Header, elapsed time.Duration, _ any) {
	if status == 0 {
		status = http.StatusOK // o handler não escreveu nada: o net/http responde 200
	}
	// Só o path: a query string pode conter dados sensíveis.
	e.logger.Log(e.request.Context(), levelFor(status), "request finished",
		"method", e.request.Method,
		"path", e.request.URL.Path,
		"status", status,
		"bytes", bytes,
		"duration", elapsed,
		"remote_addr", e.request.RemoteAddr,
	)
}

func (e logEntry) Panic(v any, stack []byte) {
	e.logger.ErrorContext(e.request.Context(), "request panicked",
		"panic", fmt.Sprint(v),
		"stack", string(stack),
	)
}

func levelFor(status int) slog.Level {
	switch {
	case status >= http.StatusInternalServerError:
		return slog.LevelError
	case status >= http.StatusBadRequest:
		return slog.LevelWarn
	default:
		return slog.LevelInfo
	}
}
