// Package worker guarda no context.Context o nome lógico do worker que está
// executando uma tarefa (ex.: "worker-1"), para identificá-lo nos logs.
//
// Go não tem nome de thread/goroutine: o nome é atribuído por quem cria o worker,
// e o logger o lê com Name e o inclui automaticamente em cada linha.
package worker

import "context"

// ctxKey é um tipo privado: impede colisão com chaves de outros pacotes no contexto.
type ctxKey struct{}

// WithName devolve um novo contexto contendo o nome do worker.
func WithName(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, ctxKey{}, name)
}

// Name devolve o nome do worker do contexto, se houver um não vazio.
func Name(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	name, ok := ctx.Value(ctxKey{}).(string)
	return name, ok && name != ""
}
