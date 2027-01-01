package domain

import "errors"

var (
	// ErrNotFound indicates that the requested resource does not exist.
	ErrNotFound = errors.New("recurso no encontrado")
	// ErrAlreadyExists indicates that the resource already exists.
	ErrAlreadyExists = errors.New("el recurso ya existe")
	// ErrUnauthorized indicates that authentication is required.
	ErrUnauthorized = errors.New("no autorizado")
	// ErrForbiden indicates that access is forbidden.
	ErrForbiden = errors.New("acceso prohibido")
	// ErrInvalidInput indicates that the provided input is invalid.
	ErrInvalidInput = errors.New("datos de entrada inválidos")
	// ErrInternal indicates an internal server error.
	ErrInternal = errors.New("error interno")
)
