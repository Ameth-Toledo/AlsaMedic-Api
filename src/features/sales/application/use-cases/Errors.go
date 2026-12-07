package usecases

import "errors"

var (
	ErrClientRequired       = errors.New("selecciona un cliente")
	ErrInvalidDate          = errors.New("la fecha es obligatoria y debe usar el formato AAAA-MM-DD")
	ErrConceptsRequired     = errors.New("agrega al menos un concepto")
	ErrConceptDescription   = errors.New("escribe una descripción en cada concepto")
	ErrConceptType          = errors.New("el tipo de concepto debe ser Producto o Servicio")
	ErrConceptQuantity      = errors.New("la cantidad de cada concepto debe ser mayor a 0")
	ErrConceptPrice         = errors.New("el precio de cada concepto debe ser mayor o igual a 0")
	ErrInvalidPaymentAmount = errors.New("el monto del abono debe ser mayor a 0")
	ErrInvalidPaymentMethod = errors.New("el método de pago no es válido")
	ErrInvalidCreditAmount  = errors.New("el monto de la nota de crédito debe ser mayor a 0")
	ErrInvalidCreditReason  = errors.New("el motivo debe ser Descuento, Devolución o Ajuste")
)
