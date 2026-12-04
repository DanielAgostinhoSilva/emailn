package logger

import (
	"context"
	"emailn/internal/commons/worker"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"go.opentelemetry.io/otel/trace"
)

// Formato de cada linha:
//
//	HH:MM:SS [trace-id] [worker] LEVEL mensagem chave=valor ...
//
// Os trechos [trace-id] e [worker] só aparecem quando o contexto do log
// tem esses valores (trace do OpenTelemetry e pacote worker).
const textTimeFormat = "15:04:05"

const (
	ansiReset   = "\x1b[0m"
	ansiFaint   = "\x1b[2m"
	ansiRed     = "\x1b[91m"
	ansiGreen   = "\x1b[92m"
	ansiYellow  = "\x1b[93m"
	ansiMagenta = "\x1b[95m"
	ansiCyan    = "\x1b[96m"
)

// textHandler é um slog.Handler de texto legível para desenvolvimento, com cores opcionais.
type textHandler struct {
	w       io.Writer
	mu      *sync.Mutex // compartilhado entre as cópias criadas por WithAttrs/WithGroup
	level   slog.Leveler
	noColor bool
	attrs   string // atributos de logger.With(...) já formatados
	group   string // prefixo de logger.WithGroup(...), ex.: "input."
}

func newTextHandler(w io.Writer, level slog.Leveler, noColor bool) *textHandler {
	return &textHandler{w: w, mu: new(sync.Mutex), level: level, noColor: noColor}
}

func (h *textHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level.Level()
}

func (h *textHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if len(attrs) == 0 {
		return h
	}
	var b strings.Builder
	b.WriteString(h.attrs)
	for _, a := range attrs {
		h.appendAttr(&b, h.group, a)
	}
	clone := *h
	clone.attrs = b.String()
	return &clone
}

func (h *textHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	clone := *h
	clone.group = h.group + name + "."
	return &clone
}

func (h *textHandler) Handle(ctx context.Context, r slog.Record) error {
	var b strings.Builder
	if !r.Time.IsZero() {
		b.WriteString(h.colorize(ansiFaint, r.Time.Format(textTimeFormat)))
		b.WriteByte(' ')
	}
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		b.WriteString(h.colorize(ansiCyan, "["+sc.TraceID().String()+"]"))
		b.WriteByte(' ')
	}
	if name, ok := worker.Name(ctx); ok {
		b.WriteString(h.colorize(ansiMagenta, "["+name+"]"))
		b.WriteByte(' ')
	}
	b.WriteString(h.levelText(r.Level))
	b.WriteByte(' ')
	b.WriteString(r.Message)
	b.WriteString(h.attrs)
	r.Attrs(func(a slog.Attr) bool {
		h.appendAttr(&b, h.group, a)
		return true
	})
	b.WriteByte('\n')

	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := io.WriteString(h.w, b.String())
	return err
}

func (h *textHandler) levelText(level slog.Level) string {
	text := fmt.Sprintf("%-5s", level.String())
	switch {
	case level >= slog.LevelError:
		return h.colorize(ansiRed, text)
	case level >= slog.LevelWarn:
		return h.colorize(ansiYellow, text)
	case level >= slog.LevelInfo:
		return h.colorize(ansiGreen, text)
	default:
		return h.colorize(ansiFaint, text)
	}
}

// appendAttr escreve " chave=valor", resolvendo slog.LogValuer e achatando grupos
// com prefixo (ex.: input.name=...).
func (h *textHandler) appendAttr(b *strings.Builder, prefix string, a slog.Attr) {
	a.Value = a.Value.Resolve()
	if a.Equal(slog.Attr{}) {
		return
	}
	if a.Value.Kind() == slog.KindGroup {
		if a.Key != "" {
			prefix += a.Key + "."
		}
		for _, groupAttr := range a.Value.Group() {
			h.appendAttr(b, prefix, groupAttr)
		}
		return
	}
	b.WriteByte(' ')
	b.WriteString(h.colorize(ansiFaint, prefix+a.Key+"="))
	value := formatValue(a.Value)
	if _, isError := a.Value.Any().(error); isError {
		value = h.colorize(ansiRed, value)
	}
	b.WriteString(value)
}

func (h *textHandler) colorize(color, text string) string {
	if h.noColor {
		return text
	}
	return color + text + ansiReset
}

func formatValue(v slog.Value) string {
	var text string
	switch v.Kind() {
	case slog.KindTime:
		text = v.Time().Format(time.RFC3339)
	case slog.KindAny:
		if err, ok := v.Any().(error); ok {
			text = err.Error()
		} else {
			text = fmt.Sprintf("%+v", v.Any())
		}
	default:
		text = v.String()
	}
	if needsQuoting(text) {
		return strconv.Quote(text)
	}
	return text
}

func needsQuoting(text string) bool {
	if text == "" {
		return true
	}
	for _, r := range text {
		if unicode.IsSpace(r) || r == '"' || r == '=' || !unicode.IsPrint(r) {
			return true
		}
	}
	return false
}

// contextHandler adiciona a outro handler os atributos que vêm do contexto
// (trace_id, span_id e worker, quando existirem). Usado no JSON de produção.
type contextHandler struct {
	slog.Handler
}

func (h contextHandler) Handle(ctx context.Context, r slog.Record) error {
	sc := trace.SpanContextFromContext(ctx)
	hasTrace := sc.IsValid()
	name, hasName := worker.Name(ctx)
	if hasTrace || hasName {
		r = r.Clone()
		if hasTrace {
			r.AddAttrs(slog.String("trace_id", sc.TraceID().String()), slog.String("span_id", sc.SpanID().String()))
		}
		if hasName {
			r.AddAttrs(slog.String("worker", name))
		}
	}
	return h.Handler.Handle(ctx, r)
}

func (h contextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return contextHandler{h.Handler.WithAttrs(attrs)}
}

func (h contextHandler) WithGroup(name string) slog.Handler {
	return contextHandler{h.Handler.WithGroup(name)}
}
