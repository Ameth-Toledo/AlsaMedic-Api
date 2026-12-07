package usecases

import "errors"

var (
	ErrNameRequired      = errors.New("escribe el nombre del proyecto")
	ErrInvalidKind       = errors.New("elige una clasificación válida: Productos o Servicios")
	ErrInvalidStatus     = errors.New("el estado debe ser Activo, Pausado, Completado o Cancelado")
	ErrInvalidIncomeGoal = errors.New("la meta debe ser un número igual o mayor a 0")
	ErrInvalidDate       = errors.New("las fechas deben usar el formato AAAA-MM-DD")
	ErrTargetBeforeStart = errors.New("la fecha objetivo debe ser igual o posterior al inicio")
)
