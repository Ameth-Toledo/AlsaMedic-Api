package entities

import "time"

const (
	StatusDraft     = "Borrador"
	StatusSent      = "Enviada"
	StatusAccepted  = "Aceptada"
	StatusRejected  = "Rechazada"
	StatusConverted = "Convertida en venta"
)

type QuotationLine struct {
	Description string
	Quantity    float64
	UnitPrice   float64
	ProductID   *string
}

type Quotation struct {
	ID           string
	Folio        string
	Date         time.Time
	ClientID     *string
	ClientName   string
	ValidityDays int
	IvaRate      float64
	Status       string
	Notes        *string
	SaleFolio    *string
	Lines        []QuotationLine
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
