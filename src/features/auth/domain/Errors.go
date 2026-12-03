package domain

import "errors"

var (
	ErrUserNotFound          = errors.New("usuario no encontrado")
	ErrEmailAlreadyExists    = errors.New("el email ya está registrado")
	ErrPersonaAlreadyHasUser = errors.New("la persona ya tiene un usuario")
)
