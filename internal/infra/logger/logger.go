// Package logger configura o *slog.Logger da aplicação.
//
// Em produção os logs saem em JSON (para ferramentas como Datadog, Loki, ELK).
// Nos demais ambientes saem em texto colorido, no formato:
//
//	HH:MM:SS [correlation-id] [worker] LEVEL mensagem chave=valor ...
//
// Nos dois formatos o correlation id e o nome do worker (pacotes correlation e
// worker) são incluídos automaticamente quando existirem no contexto.
package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
)

const EnvProduction = "production"

type Config struct {
	// Env define o formato: EnvProduction gera JSON; qualquer outro valor gera texto colorido.
	Env string
	// Level é o nível mínimo: "debug", "info", "warn" ou "error". Vazio equivale a "info".
	Level string
	// Output é o destino dos logs. Nil equivale a os.Stdout.
	Output io.Writer
	// NoColor desliga as cores no modo texto (ex.: cmd.exe antigo ou saída redirecionada).
	NoColor bool
}

// New cria o logger a partir da configuração. Retorna erro se o nível for inválido.
func New(cfg Config) (*slog.Logger, error) {
	level, err := parseLevel(cfg.Level)
	if err != nil {
		return nil, err
	}

	output := cfg.Output
	if output == nil {
		output = os.Stdout
	}

	if cfg.Env == EnvProduction {
		return slog.New(contextHandler{slog.NewJSONHandler(output, &slog.HandlerOptions{Level: level})}), nil
	}
	return slog.New(newTextHandler(output, level, cfg.NoColor)), nil
}

func parseLevel(value string) (slog.Level, error) {
	if value == "" {
		return slog.LevelInfo, nil
	}
	var level slog.Level
	if err := level.UnmarshalText([]byte(strings.ToLower(value))); err != nil {
		return 0, fmt.Errorf("logger: invalid level %q: use debug, info, warn or error", value)
	}
	return level, nil
}
