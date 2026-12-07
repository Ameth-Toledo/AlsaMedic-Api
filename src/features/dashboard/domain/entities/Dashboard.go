package entities

import "math"

const (
	SaleStatusPending = "Pendiente"
	SaleStatusPaid    = "Pagado"
)

func RoundMoney(value float64) float64 {
	return math.Round(value*100) / 100
}

type MonthTotal struct {
	Key     string
	Income  float64
	Expense float64
}

// Position son las cifras base del balance, tal como están hoy en los demás módulos.
type Position struct {
	Banks              float64 // ingresos − egresos del libro
	Receivables        float64 // lo que deben los clientes
	Payables           float64 // lo que se debe a proveedores
	Credits            float64 // capital pendiente de créditos
	Inventory          float64 // existencias × costo
	InvestedHistorical float64 // total de compras a proveedores
	ClientsCount       int
	SuppliersCount     int
}

// Overview agrega lo que se deriva de la posición.
type Overview struct {
	Position
	ProjectedAvailable float64
	Patrimony          float64
	Utilities          float64
}

// BuildOverview deriva el disponible proyectado (bancos + por cobrar − por pagar − créditos),
// el patrimonio (disponible + inventario) y las utilidades (patrimonio − invertido).
func BuildOverview(position Position) Overview {
	projected := RoundMoney(position.Banks + position.Receivables - position.Payables - position.Credits)
	patrimony := RoundMoney(projected + position.Inventory)

	return Overview{
		Position:           position,
		ProjectedAvailable: projected,
		Patrimony:          patrimony,
		Utilities:          RoundMoney(patrimony - position.InvestedHistorical),
	}
}

type AccountReceivable struct {
	ClientID string
	Client   string
	Balance  float64
}

type RecentSale struct {
	Folio   string
	Client  string
	Total   float64
	Balance float64
}

func (s RecentSale) Status() string {
	if s.Balance > 0 {
		return SaleStatusPending
	}
	return SaleStatusPaid
}

type LowStockItem struct {
	ID      string
	Name    string
	Stock   float64
	Minimum float64
}

// RevenueMix reparte lo vendido entre productos y servicios, en porcentaje.
type RevenueMix struct {
	Products float64
	Services float64
}

// BuildRevenueMix convierte los importes en porcentajes con un decimal que suman 100;
// sin ventas, ambos en cero.
func BuildRevenueMix(products float64, services float64) RevenueMix {
	total := products + services
	if total <= 0 {
		return RevenueMix{}
	}

	share := math.Round(products/total*1000) / 10

	return RevenueMix{Products: share, Services: math.Round((100-share)*10) / 10}
}
