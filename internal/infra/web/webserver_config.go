package web

import (
	"emailn/internal/infra/logger"
	"emailn/internal/infra/web/routes"
	"log/slog"
	"os"
)

const addr = ":8080"

// Initialize cria as dependências do servidor, registra as rotas e inicia o servidor.
// Bloqueia até o servidor parar.
func Initialize() error {
	log, err := logger.New(logger.Config{Env: os.Getenv("APP_ENV"), Level: os.Getenv("LOG_LEVEL")})
	if err != nil {
		return err
	}
	slog.SetDefault(log)

	return NewServer(addr, log, initializeRoutes()...).Start()
}

// initializeRoutes cria todas as rotas. Adicione as novas aqui.
func initializeRoutes() []RouteRegistrar {
	return []RouteRegistrar{
		routes.HelloRoutes{},
	}
}
