package usecases

import "errors"

var (
	ErrMissingFields   = errors.New("envía todos los campos de la configuración")
	ErrFieldTooLong    = errors.New("un campo excede la longitud máxima permitida")
	ErrInvalidCurrency = errors.New("la moneda debe ser MXN, USD o EUR")
	ErrInvalidTheme    = errors.New("el tema debe ser dark o light")
	ErrCategoryEmpty   = errors.New("una categoría está vacía")
	ErrCategoryLong    = errors.New("el nombre de una categoría no puede pasar de 60 caracteres")
	ErrTooManyCategory = errors.New("máximo 50 categorías por tipo")
)
