// Package correlation guarda o correlation id no context.Context, para que todos os
// logs de uma mesma requisição/execução possam ser agrupados.
//
// Quem recebe a requisição (ex.: middleware HTTP) grava o id com WithID; o logger
// lê com ID e o inclui automaticamente em cada linha.
package correlation

import "context"

// ctxKey é um tipo privado: impede colisão com chaves de outros pacotes no contexto.
type ctxKey struct{}

// WithID devolve um novo contexto contendo o correlation id.
func WithID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// ID devolve o correlation id do contexto, se houver um não vazio.
func ID(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	id, ok := ctx.Value(ctxKey{}).(string)
	return id, ok && id != ""
}
