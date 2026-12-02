package web

import (
	"context"
	"emailn/internal/commons/correlation"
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
)

type fakeRoutes struct {
	started chan struct{}
	release chan struct{}
}

func (f *fakeRoutes) RegisterRoutes(r router.Router) {
	r.Get("/items", func(w http.ResponseWriter, r *http.Request) error {
		id, _ := correlation.ID(r.Context())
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

func (s *ServerSuite) SetupTest() {
	s.routes = &fakeRoutes{started: make(chan struct{}), release: make(chan struct{})}
	s.server = NewServer("127.0.0.1:0", slog.New(slog.DiscardHandler), s.routes)
}

func (s *ServerSuite) request(method, path, id string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if id != "" {
		req.Header.Set(middleware.CorrelationIDHeader, id)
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

func (s *ServerSuite) TestKeepsValidCorrelationID() {
	rec := s.request(http.MethodGet, "/items", "abc-123")

	s.Equal("abc-123", rec.Header().Get(middleware.CorrelationIDHeader))
	s.Equal("abc-123", rec.Body.String())
}

func (s *ServerSuite) TestReplacesMissingOrUnsafeCorrelationID() {
	for _, id := range []string{"", "abc\nfake log", "has space"} {
		rec := s.request(http.MethodGet, "/items", id)

		s.NotEmpty(rec.Body.String())
		s.NotEqual(id, rec.Body.String())
		s.Equal(rec.Body.String(), rec.Header().Get(middleware.CorrelationIDHeader))
	}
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
