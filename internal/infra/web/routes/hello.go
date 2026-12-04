package routes

import (
	"emailn/internal/infra/web/router"
	"net/http"

	"github.com/go-chi/render"
)

// HelloRoutes é um exemplo. Remova quando houver handlers da aplicação.
type HelloRoutes struct{}

func (HelloRoutes) RegisterRoutes(r router.Router) {
	r.Get("/", func(w http.ResponseWriter, r *http.Request) error {
		obs := map[string]string{"message": "Hello, world!"}
		render.JSON(w, r, obs)
		return nil
	})
}
