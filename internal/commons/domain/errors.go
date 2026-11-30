package domain

import "errors"

// Categorias de erro de domínio. Verifique sempre com errors.Is, que funciona mesmo
// depois de o erro ser encadeado com fmt.Errorf("...: %w", err) nas camadas de cima.
//
// Hierarquia (equivalente a herança de exceptions):
//
//	ErrDomain
//	├── ErrValidation  → dado inválido ou invariante violada   (HTTP 400)
//	├── ErrNotFound    → recurso não existe                    (HTTP 404)
//	└── ErrConflict    → estado atual impede a operação        (HTTP 409)
var (
	ErrDomain     = errors.New("domain error")
	ErrValidation = errors.New("validation error")
	ErrNotFound   = errors.New("not found")
	ErrConflict   = errors.New("conflict")
)

type domainError struct {
	kind    error
	message string
}

func (e *domainError) Error() string { return e.message }

// Is faz o erro pertencer à sua categoria específica e também a ErrDomain,
// sem alterar a mensagem.
func (e *domainError) Is(target error) bool {
	return target == ErrDomain || target == e.kind
}

// NewValidationError cria um erro para dado inválido ou invariante violada.
// Ex.: "name cannot be shorter than 3 characters".
func NewValidationError(message string) error {
	return &domainError{kind: ErrValidation, message: message}
}

// NewNotFoundError cria um erro para recurso inexistente.
// Ex.: "campaign not found".
func NewNotFoundError(message string) error {
	return &domainError{kind: ErrNotFound, message: message}
}

// NewConflictError cria um erro para operação incompatível com o estado atual.
// Ex.: "campaign already sent".
func NewConflictError(message string) error {
	return &domainError{kind: ErrConflict, message: message}
}
