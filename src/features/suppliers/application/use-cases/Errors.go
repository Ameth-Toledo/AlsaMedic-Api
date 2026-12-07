package usecases

import "errors"

var (
	ErrNameRequired = errors.New("escribe el nombre o razón social")
	ErrInvalidEmail = errors.New("escribe un correo válido")
	ErrInvalidRFC   = errors.New("el RFC no tiene un formato válido")
)
