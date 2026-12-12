package entities

import "time"

const (
	TypeIncome  = "Ingreso"
	TypeExpense = "Egreso"
)

type Transaction struct {
	ID          string
	Number      int
	Folio       string
	Date        time.Time
	Type        string
	Amount      float64
	Category    string
	Concept     string
	Automatic   bool
	ProjectID   *string
	ProjectName *string
	SaleFolio   *string
	// SalePaymentID es el abono de venta que originó el cobro; vacío en los demás movimientos.
	SalePaymentID *string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type Category struct {
	Type     string
	Name     string
	IsSystem bool
}

// Filters acota el listado; los campos vacíos no filtran.
type Filters struct {
	Type      string
	Category  string
	ProjectID *string
	DateFrom  *time.Time
	DateTo    *time.Time
}
