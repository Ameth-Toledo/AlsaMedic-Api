package entities

import "time"

const (
	TypeIncome  = "Ingreso"
	TypeExpense = "Egreso"
)

// ProtectedCategories son las categorías que otros módulos usan por nombre
// (cobros de venta y pagos a proveedor): no se pueden quitar de la lista.
var ProtectedCategories = map[string]map[string]bool{
	TypeIncome:  {"Cobro de venta": true},
	TypeExpense: {"Pago a proveedor": true},
}

// Settings es la configuración del negocio, una sola para toda la aplicación.
// Las categorías son las manuales; las del sistema (créditos) no se editan.
type Settings struct {
	BusinessName      string
	Slogan            string
	Phone             string
	RFC               string
	Address           string
	Currency          string
	Theme             string
	IncomeCategories  []string
	ExpenseCategories []string
	UpdatedAt         time.Time
}
