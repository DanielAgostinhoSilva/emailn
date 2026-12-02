package main

import (
	"emailn/internal/infra/web"
	"log/slog"
	"os"
)

func main() {
	if err := web.Initialize(); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
