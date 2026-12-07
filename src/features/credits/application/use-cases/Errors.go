package usecases

import "errors"

var (
	ErrCreditorRequired = errors.New("escribe quién te presta")
	ErrInvalidMethod    = errors.New("selecciona cómo se calcula lo que debes: rate o fixed")
	ErrInvalidAmount    = errors.New("el monto recibido debe ser mayor a 0")
	ErrFixedTotal       = errors.New("escribe el total pactado a devolver")
	ErrFixedBelowAmount = errors.New("el total a devolver no puede ser menor al monto recibido")
	ErrInvalidRate      = errors.New("la tasa anual debe ser mayor o igual a 0")
	ErrInvalidTerm      = errors.New("el plazo debe ser un número entero de meses, de 1 a 600")
	ErrInvalidDate      = errors.New("elige una fecha válida con el formato AAAA-MM-DD")

	ErrInvalidPaymentAmount = errors.New("el monto del pago debe ser mayor a 0")
	ErrInvalidPaymentMethod = errors.New("el método de pago debe ser Transferencia, Efectivo, Tarjeta o Cheque")
)
