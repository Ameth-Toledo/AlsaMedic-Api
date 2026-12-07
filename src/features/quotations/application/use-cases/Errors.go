package usecases

import "errors"

var (
	ErrClientNameRequired = errors.New("escribe el nombre del cliente")
	ErrInvalidDate        = errors.New("la fecha es obligatoria y debe usar el formato AAAA-MM-DD")
	ErrInvalidValidity    = errors.New("la vigencia debe ser un número entero mayor a 0")
	ErrInvalidIVA         = errors.New("el IVA debe estar entre 0 y 100")
	ErrLinesRequired      = errors.New("agrega al menos un producto")
	ErrLineDescription    = errors.New("escribe una descripción en cada concepto")
	ErrLineQuantity       = errors.New("la cantidad de cada concepto debe ser mayor a 0")
	ErrLinePrice          = errors.New("el precio de cada concepto debe ser mayor o igual a 0")
	ErrInvalidStatus      = errors.New("el estado de la cotización no es válido")
	ErrConvertFromSales   = errors.New("la conversión en venta se realiza desde Ventas")
)
