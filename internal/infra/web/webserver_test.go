package web

import (
	"context"
	"emailn/internal/commons/domain"
	"emailn/internal/infra/web/middleware"
	"emailn/internal/infra/web/router"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

type fakeRoutes struct {
	started chan struct{}
	release chan struct{}
}

func (f *fakeRoutes) RegisterRoutes(r router.Router) {
	r.Get("/items", func(w http.ResponseWriter, r *http.Request) error {
		id := trace.SpanContextFromContext(r.Context()).TraceID().String()
		_, err := io.WriteString(w, id)
		return err
	})
	r.Post("/items", func(w http.ResponseWriter, _ *http.Request) error {
		w.WriteHeader(http.StatusCreated)
		return nil
	})
	r.Get("/panic", func(http.ResponseWriter, *http.Request) error { panic("boom") })
	r.Get("/slow", func(http.ResponseWriter, *http.Request) error {
		close(f.started)
		<-f.release
		return nil
	})

	fail := func(http.ResponseWriter, *http.Request) error { return domain.NewConflictError("conflict") }
	r.Route("/fail", func(r router.Router) {
		r.Use(testHeader("X-Use"))
		r.Get("/", fail)
		r.Post("/", fail)
		r.Put("/", fail)
		r.Patch("/", fail)
		r.Delete("/", fail)
		r.With(testHeader("X-With")).Get("/with", fail)
	})
}

func testHeader(name string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(name, "yes")
			next.ServeHTTP(w, r)
		})
	}
}

type ServerSuite struct {
	suite.Suite
	routes *fakeRoutes
	server *Server
}

func (s *ServerSuite) SetupSuite() {
	otel.SetTracerProvider(sdktrace.NewTracerProvider())
}

func (s *ServerSuite) TearDownSuite() {
	otel.SetTracerProvider(noop.NewTracerProvider())
}

func (s *ServerSuite) SetupTest() {
	s.routes = &fakeRoutes{started: make(chan struct{}), release: make(chan struct{})}
	s.server = NewServer("127.0.0.1:0", slog.New(slog.DiscardHandler), s.routes)
}

func (s *ServerSuite) request(method, path, traceparent string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if traceparent != "" {
		req.Header.Set(middleware.TraceparentHeader, traceparent)
	}
	rec := httptest.NewRecorder()
	s.server.http.Handler.ServeHTTP(rec, req)
	return rec
}

func (s *ServerSuite) TestSamePathSupportsDifferentMethods() {
	s.Equal(http.StatusOK, s.request(http.MethodGet, "/items", "").Code)
	s.Equal(http.StatusCreated, s.request(http.MethodPost, "/items", "").Code)
}

func (s *ServerSuite) TestHandlerErrorBecomesResponse() {
	methods := []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}
	for _, method := range methods {
		s.Run(method, func() {
			rec := s.request(method, "/fail", "")

			s.Equal(http.StatusConflict, rec.Code)
			s.Contains(rec.Body.String(), `"detail":"conflict"`)
			s.Equal("yes", rec.Header().Get("X-Use"))
			s.Empty(rec.Header().Get("X-With"))
		})
	}
}

func (s *ServerSuite) TestWithAddsMiddlewareToRoute() {
	rec := s.request(http.MethodGet, "/fail/with", "")

	s.Equal(http.StatusConflict, rec.Code)
	s.Equal("yes", rec.Header().Get("X-With"))
}

func (s *ServerSuite) TestPanicBecomes500() {
	s.Equal(http.StatusInternalServerError, s.request(http.MethodGet, "/panic", "").Code)
}

func (s *ServerSuite) TestContinuesTraceFromRequest() {
	traceID := "4bf92f3577b34da6a3ce929d0e0e4736"

	rec := s.request(http.MethodGet, "/items", "00-"+traceID+"-00f067aa0ba902b7-01")

	s.Equal(traceID, rec.Body.String())
	s.Contains(rec.Header().Get(middleware.TraceResponseHeader), traceID)
}

func (s *ServerSuite) TestCreatesTraceWhenRequestHasNone() {
	rec := s.request(http.MethodGet, "/items", "")

	s.Len(rec.Body.String(), 32)
	s.NotEqual("00000000000000000000000000000000", rec.Body.String())
	s.Contains(rec.Header().Get(middleware.TraceResponseHeader), rec.Body.String())
}

func (s *ServerSuite) TestStartReturnsErrorWhenPortIsInUse() {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	s.Require().NoError(err)
	defer listener.Close()

	s.Error(NewServer(listener.Addr().String(), slog.New(slog.DiscardHandler)).Start())
}

func (s *ServerSuite) TestShutdownWaitsForRequestInProgress() {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	s.Require().NoError(err)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	serveErr := make(chan error, 1)
	go func() { serveErr <- s.server.serve(ctx, listener) }()
	requestErr := make(chan error, 1)
	go func() {
		res, err := http.Get("http://" + listener.Addr().String() + "/slow")
		if err == nil {
			_ = res.Body.Close()
		}
		requestErr <- err
	}()
	<-s.routes.started

	cancel() // equivale ao Ctrl+C

	select {
	case err := <-serveErr:
		s.Require().Fail("server did not wait for the request", "error: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	close(s.routes.release)
	s.NoError(<-requestErr)
	s.NoError(<-serveErr)
}

func TestServerSuite(t *testing.T) {
	suite.Run(t, new(ServerSuite))
}
