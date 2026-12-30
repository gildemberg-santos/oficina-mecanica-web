package domain

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound           = errors.New("Recurso não encontrado")
	ErrValidation         = errors.New("Dados inválidos")
	ErrConflict           = errors.New("Conflito")
	ErrUnauthorized       = errors.New("Não autenticado")
	ErrForbidden          = errors.New("Sem permissão")
	ErrFeatureOff         = errors.New("Esta funcionalidade está desligada para esta empresa")
	ErrCashRegisterClosed = errors.New("Não há caixa aberto. Abra o caixa antes de continuar.")
	ErrCashRegisterOpen   = errors.New("Já existe um caixa aberto.")
)

// Error é um erro de negócio com mensagem própria para o usuário.
type Error struct {
	Kind    error
	Message string
}

func (e *Error) Error() string { return e.Message }
func (e *Error) Unwrap() error { return e.Kind }

// Invalid cria um erro de validação.
func Invalid(format string, args ...any) error {
	return &Error{Kind: ErrValidation, Message: fmt.Sprintf(format, args...)}
}

// Conflict cria um erro de conflito.
func Conflict(format string, args ...any) error {
	return &Error{Kind: ErrConflict, Message: fmt.Sprintf(format, args...)}
}
