package entities

import "time"

const (
	MovementEntry = "Entrada"
	MovementExit  = "Salida"
)

type Movement struct {
	ID        string
	Number    int
	ProductID string
	Date      time.Time
	Type      string
	Quantity  float64
	Note      *string
	SaleFolio *string
	CreatedAt time.Time
}
