package application

import "context"

// UseCase recebe uma entrada e devolve uma saída.
type UseCase[I, O any] interface {
	Execute(ctx context.Context, input I) (O, error)
}

// NullaryUseCase não recebe entrada e devolve uma saída (ex.: listar todos).
type NullaryUseCase[O any] interface {
	Execute(ctx context.Context) (O, error)
}

// UnitUseCase recebe uma entrada e não devolve saída (ex.: deletar por id).
type UnitUseCase[I any] interface {
	Execute(ctx context.Context, input I) error
}

// NullaryUnitUseCase não recebe entrada nem devolve saída (ex.: rodar um job de envio pendente).
type NullaryUnitUseCase interface {
	Execute(ctx context.Context) error
}
