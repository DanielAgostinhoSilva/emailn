package routes

import (
	"emailn/internal/infra/web/router"
	"net/http"
)

// HelloRoutes é um exemplo. Remova quando houver handlers da aplicação.
type HelloRoutes struct{}

func (HelloRoutes) RegisterRoutes(r router.Router) {
	r.Get("/", func(w http.ResponseWriter, _ *http.Request) error {
		_, _ = w.Write([]byte("Hello, world!"))
		return nil
	})
}
