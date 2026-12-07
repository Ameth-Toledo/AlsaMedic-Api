package entities

import (
	"math"
	"time"
)

const (
	// TaxRate es el IVA que se aplica a una compra cuando el proveedor lo incluye.
	TaxRate = 0.16

	MethodTransfer = "Transferencia"
	MethodCash     = "Efectivo"
	MethodCard     = "Tarjeta"
	MethodCheck    = "Cheque"
)

func RoundMoney(value float64) float64 {
	return math.Round(value*100) / 100
}

// PurchaseItem es un artículo de la compra. Solo los que traen ProductID se guardan
// y suman existencias; el resto únicamente forma parte del concepto de la compra.
type PurchaseItem struct {
	ProductID   *string
	ProductName *string
	Concept     string
	Quantity    float64
	UnitCost    float64
}

type Purchase struct {
	ID           string
	SupplierID   string
	SupplierName string
	Date         time.Time
	Concept      string
	Subtotal     float64
	Shipping     float64
	Tax          float64
	IvaWithheld  float64
	IsrWithheld  float64
	Items        []PurchaseItem
	CreatedAt    time.Time
}

func (p *Purchase) Total() float64 {
	return RoundMoney(p.Subtotal + p.Shipping + p.Tax - p.IvaWithheld - p.IsrWithheld)
}

type SupplierPayment struct {
	ID               string
	SupplierID       string
	SupplierName     string
	Date             time.Time
	Amount           float64
	Method           string
	Reference        *string
	TransactionID    string
	TransactionFolio string
	CreatedAt        time.Time
}

// Ledger es el estado de cuenta de un proveedor: lo comprado, lo pagado y el saldo.
type Ledger struct {
	SupplierID   string
	SupplierName string
	Purchases    []Purchase
	Payments     []SupplierPayment
}

func (l *Ledger) Invested() float64 {
	total := 0.0
	for i := range l.Purchases {
		total += l.Purchases[i].Total()
	}
	return RoundMoney(total)
}

func (l *Ledger) Paid() float64 {
	total := 0.0
	for _, payment := range l.Payments {
		total += payment.Amount
	}
	return RoundMoney(total)
}

func (l *Ledger) Balance() float64 {
	return RoundMoney(l.Invested() - l.Paid())
}
