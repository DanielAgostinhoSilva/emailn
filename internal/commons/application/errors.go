package application

import (
	"emailn/internal/commons/domain"
	"errors"
)

// ErrInfrastructure é a categoria de falhas técnicas das dependências externas
// (repositório, fila, serviço de e-mail...). Verifique com
// errors.Is(err, application.ErrInfrastructure).
var ErrInfrastructure = errors.New("infrastructure error")

type infrastructureError struct {
	err error
}

func (e *infrastructureError) Error() string { return e.err.Error() }

// Unwrap mantém o erro original acessível via errors.Is/errors.As.
func (e *infrastructureError) Unwrap() error { return e.err }

// Is faz o erro pertencer à categoria ErrInfrastructure sem alterar a mensagem.
func (e *infrastructureError) Is(target error) bool { return target == ErrInfrastructure }

// NewInfrastructureError marca err como falha de infraestrutura.
// Erros de domínio (ex.: um futuro "campanha não encontrada" vindo do repositório)
// são devolvidos sem alteração, e nil continua nil.
func NewInfrastructureError(err error) error {
	if err == nil || errors.Is(err, domain.ErrDomain) {
		return err
	}
	return &infrastructureError{err: err}
}
