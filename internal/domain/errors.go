package domain

import "errors"

var (
	ErrNotFound     = errors.New("recurso no encontrado")
	ErrAlredyExists = errors.New("el recurso ya existe")
	ErrUnauthorized = errors.New("no authorizado")
	ErrForbidden    = errors.New("acceso prohibido")
	ErrInvalidInput = errors.New("datos de entrada invalidos")
	ErrInternal     = errors.New("error interno")
)
