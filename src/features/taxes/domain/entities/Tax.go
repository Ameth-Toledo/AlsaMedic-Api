package entities

import (
	"math"
	"time"
)

const (
	PeriodHistoric = "historic"
	PeriodMonth    = "month"
	PeriodYear     = "year"
)

func RoundMoney(value float64) float64 {
	return math.Round(value*100) / 100
}

// Purchase es una compra con impuestos: IVA acreditable o retenciones.
type Purchase struct {
	ID           string
	Date         time.Time
	SupplierName string
	Concept      string
	Subtotal     float64
	Shipping     float64
	Iva          float64
	IvaWithheld  float64
	IsrWithheld  float64
	Total        float64
}

type Totals struct {
	Subtotal      float64
	Shipping      float64
	Iva           float64
	IvaWithheld   float64
	IsrWithheld   float64
	TotalWithheld float64
	Total         float64
}

func SumTotals(purchases []Purchase) Totals {
	var subtotal, shipping, iva, ivaWithheld, isrWithheld, total float64

	for _, purchase := range purchases {
		subtotal += purchase.Subtotal
		shipping += purchase.Shipping
		iva += purchase.Iva
		ivaWithheld += purchase.IvaWithheld
		isrWithheld += purchase.IsrWithheld
		total += purchase.Total
	}

	return Totals{
		Subtotal:      RoundMoney(subtotal),
		Shipping:      RoundMoney(shipping),
		Iva:           RoundMoney(iva),
		IvaWithheld:   RoundMoney(ivaWithheld),
		IsrWithheld:   RoundMoney(isrWithheld),
		TotalWithheld: RoundMoney(ivaWithheld + isrWithheld),
		Total:         RoundMoney(total),
	}
}
