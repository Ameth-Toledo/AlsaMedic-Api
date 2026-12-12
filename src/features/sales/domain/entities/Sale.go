package entities

import (
	"math"
	"time"
)

const (
	ConceptProduct = "Producto"
	ConceptService = "Servicio"

	StatusPending = "Pendiente"
	StatusPartial = "Parcial"
	StatusPaid    = "Pagada"
)

type Concept struct {
	Description string
	Type        string
	Quantity    float64
	UnitPrice   float64
	ProductID   *string
}

type Payment struct {
	ID        string
	SaleID    string
	Date      time.Time
	Amount    float64
	Method    string
	Reference *string
	Note      *string
	// ProjectID y ProjectName son los del ingreso que el abono generó en el libro.
	ProjectID   *string
	ProjectName *string
	CreatedAt   time.Time
}

type CreditNote struct {
	ID        string
	SaleID    string
	Date      time.Time
	Amount    float64
	Reason    string
	Note      *string
	CreatedAt time.Time
}

type Sale struct {
	ID             string
	Folio          string
	Date           time.Time
	ClientID       string
	ClientName     string
	ProjectID      *string
	ProjectName    *string
	QuotationID    *string
	QuotationFolio *string
	Notes          *string
	Concepts       []Concept
	Payments       []Payment
	CreditNotes    []CreditNote
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// IncomeMovement es el ingreso que el libro registra automáticamente por cada abono.
type IncomeMovement struct {
	ID      string
	Number  int
	Code    string
	Date    time.Time
	Amount  float64
	Concept string
}

// QuotationSource es lo que una venta necesita saber de la cotización que la origina.
type QuotationSource struct {
	ID         string
	Folio      string
	Status     string
	ClientID   *string
	ClientName string
	IvaRate    float64
	Notes      *string
	Lines      []Concept
}

func RoundMoney(value float64) float64 { return math.Round(value*100) / 100 }

// Total es Σ cantidad × precio de los conceptos.
func (s *Sale) Total() float64 {
	total := 0.0
	for _, concept := range s.Concepts {
		total += concept.Quantity * concept.UnitPrice
	}
	return RoundMoney(total)
}

// Paid es la suma de los abonos.
func (s *Sale) Paid() float64 {
	paid := 0.0
	for _, payment := range s.Payments {
		paid += payment.Amount
	}
	return RoundMoney(paid)
}

// Credited es la suma de las notas de crédito.
func (s *Sale) Credited() float64 {
	credited := 0.0
	for _, note := range s.CreditNotes {
		credited += note.Amount
	}
	return RoundMoney(credited)
}

// Balance es lo que falta por cobrar: total − abonos − notas de crédito, nunca negativo.
func (s *Sale) Balance() float64 {
	return RoundMoney(math.Max(0, s.Total()-s.Paid()-s.Credited()))
}

// Status es Pagada sin saldo; Pendiente sin abonos ni notas de crédito; Parcial en otro caso.
func (s *Sale) Status() string {
	switch {
	case s.Balance() == 0:
		return StatusPaid
	case s.Paid() <= 0 && s.Credited() <= 0:
		return StatusPending
	default:
		return StatusPartial
	}
}
