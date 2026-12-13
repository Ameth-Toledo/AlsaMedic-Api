package usecases

import "errors"

var (
	ErrInvalidCredentials = errors.New("credenciales inválidas")
	// Se responde 400 y no 401: el frontend cierra la sesión ante cualquier 401.
	ErrWrongCurrentPassword = errors.New("la contraseña actual no es correcta")
	ErrSamePassword         = errors.New("la nueva contraseña debe ser distinta a la actual")
)
