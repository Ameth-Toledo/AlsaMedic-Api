package entities

import "math"

const (
	TypeIncome  = "Ingreso"
	TypeExpense = "Egreso"
)

func RoundMoney(value float64) float64 {
	return math.Round(value*100) / 100
}

// RoundHalfUp redondea .5 hacia arriba, como Math.round del frontend (distinto de math.Round con negativos).
func RoundHalfUp(value float64) float64 {
	return math.Floor(value + 0.5)
}

// CategoryTotal es lo movido en una categoría del libro.
type CategoryTotal struct {
	Type     string
	Category string
	Amount   float64
}

type MonthTotal struct {
	Key     string
	Income  float64
	Expense float64
}

// ProjectFigures son las cifras de un proyecto: facturado, cobrado y lo que costó el inventario que salió para él.
type ProjectFigures struct {
	ID        string
	Number    int
	Name      string
	Kind      string
	Billed    float64
	Collected float64
	Expenses  float64
}

// NetMargin es la utilidad sobre los ingresos, en porcentaje con un decimal.
func NetMargin(income float64, profit float64) float64 {
	if income <= 0 {
		return 0
	}

	return RoundHalfUp(profit/income*1000) / 10
}

// FlowAxisTicks son las marcas del eje de la gráfica: 0, la mitad y el tope, en miles.
func FlowAxisTicks(maximum float64) []float64 {
	top := math.Max(1000, math.Ceil(maximum/1000)*1000)
	middle := math.Max(1000, RoundHalfUp(top/2/1000)*1000)

	if middle >= top {
		return []float64{0, top}
	}

	return []float64{0, middle, top}
}
