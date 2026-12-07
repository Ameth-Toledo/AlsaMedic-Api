package usecases

import "errors"

var (
	ErrInvalidType     = errors.New("el tipo debe ser Ingreso o Egreso")
	ErrInvalidAmount   = errors.New("el monto debe ser mayor a 0")
	ErrInvalidDate     = errors.New("elige una fecha válida con el formato AAAA-MM-DD")
	ErrCategoryNeeded  = errors.New("elige una categoría")
	ErrInvalidCategory = errors.New("la categoría no existe para ese tipo de movimiento")
	ErrSystemCategory  = errors.New("esa categoría solo la asigna el sistema")
)
