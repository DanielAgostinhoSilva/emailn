// Package router registra as rotas e trata os erros que elas devolvem.
package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// HandlerFunc é um handler que devolve o erro em vez de escrever a resposta de erro.
// Devolva erro somente antes de começar a escrever a resposta.
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

// Router registra rotas cujos erros são tratados pelo servidor.
type Router struct {
	chi chi.Router
}

func (r Router) Get(path string, h HandlerFunc)    { r.chi.Get(path, handle(h)) }
func (r Router) Post(path string, h HandlerFunc)   { r.chi.Post(path, handle(h)) }
func (r Router) Put(path string, h HandlerFunc)    { r.chi.Put(path, handle(h)) }
func (r Router) Patch(path string, h HandlerFunc)  { r.chi.Patch(path, handle(h)) }
func (r Router) Delete(path string, h HandlerFunc) { r.chi.Delete(path, handle(h)) }

// Use adiciona middlewares. Chame dentro de Route e antes de registrar as rotas.
func (r Router) Use(middlewares ...func(http.Handler) http.Handler) {
	r.chi.Use(middlewares...)
}

// With devolve um router com middlewares extras, ex.: r.With(auth).Post(...).
func (r Router) With(middlewares ...func(http.Handler) http.Handler) Router {
	return Router{chi: r.chi.With(middlewares...)}
}

// Route agrupa rotas com o mesmo prefixo.
func (r Router) Route(path string, register func(r Router)) {
	r.chi.Route(path, func(sub chi.Router) { register(Router{chi: sub}) })
}

// New cria um Router sobre o router do chi.
func New(r chi.Router) Router {
	return Router{chi: r}
}

// handle é o único lugar que trata os erros das rotas.
func handle(h HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			WriteError(w, err)
		}
	}
}
