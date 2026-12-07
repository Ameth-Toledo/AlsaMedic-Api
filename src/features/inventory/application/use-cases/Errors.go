package usecases

import "errors"

var (
	ErrNameRequired       = errors.New("escribe el nombre del producto")
	ErrInvalidStock       = errors.New("escribe una existencia válida")
	ErrInvalidMinimum     = errors.New("escribe un stock mínimo válido")
	ErrInvalidCost        = errors.New("escribe un costo válido")
	ErrInvalidPrice       = errors.New("escribe un precio válido")
	ErrInvalidDate        = errors.New("la fecha debe usar el formato AAAA-MM-DD")
	ErrInvalidMovement    = errors.New("el tipo de movimiento debe ser Entrada o Salida")
	ErrInvalidQuantity    = errors.New("escribe una cantidad mayor a cero")
	ErrQuantityNotInteger = errors.New("la cantidad debe ser un número entero")
)
