package entities

import (
	"math"
	"time"
)

const (
	TypeIncome  = "Ingreso"
	TypeExpense = "Egreso"

	// Categorías del libro que Bancos resume por separado.
	CategoryCreditIncome  = "Crédito recibido"
	CategoryCreditPayment = "Pago de crédito"
)

func RoundMoney(value float64) float64 {
	return math.Round(value*100) / 100
}

type Movement struct {
	ID       string
	Number   int
	Folio    string
	Date     time.Time
	Type     string
	Amount   float64
	Category string
	Concept  string
}

// MonthTotal es lo ingresado y egresado en un mes (Key = AAAA-MM).
type MonthTotal struct {
	Key     string
	Income  float64
	Expense float64
}
