// Package web contém o servidor HTTP e sua inicialização.
package web

import (
	"context"
	middleware2 "emailn/internal/infra/web/middleware"
	"emailn/internal/infra/web/router"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const shutdownTimeout = 10 * time.Second

// RouteRegistrar é implementado por quem tem rotas para registrar no servidor.
type RouteRegistrar interface {
	RegisterRoutes(r router.Router)
}

type Server struct {
	http   *http.Server
	logger *slog.Logger
}

// NewServer cria o servidor. addr segue o formato do net/http, ex.: ":8080".
func NewServer(addr string, logger *slog.Logger, registrars ...RouteRegistrar) *Server {
	mux := chi.NewRouter()
	// O chi exige que os middlewares venham antes das rotas.
	// A ordem importa: Logger usa o trace criado por OpenTelemetry, e Recoverer usa o Logger.
	mux.Use(middleware2.OpenTelemetry, middleware2.Logger(logger), middleware.Recoverer)

	for _, registrar := range registrars {
		registrar.RegisterRoutes(router.New(mux))
	}

	return &Server{
		logger: logger,
		http: &http.Server{
			Addr:              addr,
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
	}
}

// Start abre a porta e bloqueia até o servidor parar. Ao receber Ctrl+C ou SIGTERM,
// espera as requisições em andamento terminarem, até shutdownTimeout.
func (s *Server) Start() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// Depois do primeiro sinal volta ao padrão: um segundo Ctrl+C encerra na hora.
	context.AfterFunc(ctx, stop)

	listener, err := net.Listen("tcp", s.http.Addr)
	if err != nil {
		return err
	}
	s.logger.Info("server started", "addr", listener.Addr().String())
	return s.serve(ctx, listener)
}

// serve atende requisições até ctx ser cancelado.
func (s *Server) serve(ctx context.Context, listener net.Listener) error {
	serveErr := make(chan error, 1)
	go func() { serveErr <- s.http.Serve(listener) }()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	s.logger.Info("server stopping")
	// ctx já foi cancelado: o limite do desligamento precisa de um contexto novo.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return s.http.Shutdown(shutdownCtx)
}
