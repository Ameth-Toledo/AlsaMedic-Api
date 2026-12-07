package usecases

import "errors"

var (
	ErrInvalidDate         = errors.New("elige una fecha válida con el formato AAAA-MM-DD")
	ErrItemsRequired       = errors.New("agrega al menos un artículo")
	ErrItemConcept         = errors.New("escribe el artículo o concepto")
	ErrItemQuantity        = errors.New("la cantidad debe ser mayor a 0")
	ErrItemQuantityInteger = errors.New("la cantidad de un producto de inventario debe ser un número entero")
	ErrItemCost            = errors.New("escribe un costo de 0 o más")
	ErrInvalidShipping     = errors.New("el envío debe ser 0 o más")
	ErrTotalZero           = errors.New("el total debe ser mayor a 0")
	ErrInvalidMethod       = errors.New("el método de pago debe ser Transferencia, Efectivo, Tarjeta o Cheque")
	ErrInvalidAmount       = errors.New("el monto del pago debe ser mayor a 0")
)
