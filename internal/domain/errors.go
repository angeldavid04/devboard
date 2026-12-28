package domain

import "errors"

var (
	// ErrNotFound reusable
	ErrNotFound = errors.New("recurso no encontrado")
	// ErrAlreadyExists reusable
	ErrAlreadyExists = errors.New("el recurso ya existe")
	// ErrUnauthorized reusable
	ErrUnauthorized = errors.New("no autorizado")
	// ErrForbiden reusable
	ErrForbiden = errors.New("acceso prohibido")
	// ErrInvalidInput reusable
	ErrInvalidInput = errors.New("datos de entrada inválidos")
	// ErrInternal reusable
	ErrInternal = errors.New("error interno")
)
