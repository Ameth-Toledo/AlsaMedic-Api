package response

import "time"

type SaleConceptResponse struct {
	Description string  `json:"description"`
	Type        string  `json:"type"`
	Quantity    float64 `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
	ProductID   *string `json:"product_id,omitempty"`
}

type PaymentResponse struct {
	ID        string  `json:"id"`
	Date      string  `json:"date"`
	Amount    float64 `json:"amount"`
	Method    string  `json:"method"`
	Reference *string `json:"reference,omitempty"`
	Note      *string `json:"note,omitempty"`
	ProjectID *string `json:"project_id,omitempty"`
	Project   *string `json:"project,omitempty"`
}

type CreditNoteResponse struct {
	ID     string  `json:"id"`
	Date   string  `json:"date"`
	Amount float64 `json:"amount"`
	Reason string  `json:"reason"`
	Note   *string `json:"note,omitempty"`
}

type SaleResponse struct {
	ID             string                `json:"id"`
	Folio          string                `json:"folio"`
	QuotationFolio *string               `json:"quotation_folio,omitempty"`
	Date           string                `json:"date"`
	ClientID       string                `json:"client_id"`
	Client         string                `json:"client"`
	ProjectID      *string               `json:"project_id,omitempty"`
	Project        *string               `json:"project,omitempty"`
	Notes          *string               `json:"notes,omitempty"`
	Concepts       []SaleConceptResponse `json:"concepts"`
	Payments       []PaymentResponse     `json:"payments"`
	CreditNotes    []CreditNoteResponse  `json:"credit_notes"`
	Total          float64               `json:"total"`
	Paid           float64               `json:"paid"`
	Credited       float64               `json:"credited"`
	Balance        float64               `json:"balance"`
	Status         string                `json:"status"`
	CreatedAt      time.Time             `json:"created_at"`
	UpdatedAt      time.Time             `json:"updated_at"`
}

// IncomeResponse es el ingreso que el abono generó en el libro.
type IncomeResponse struct {
	ID      string  `json:"id"`
	Number  int     `json:"number"`
	Folio   string  `json:"folio"`
	Date    string  `json:"date"`
	Amount  float64 `json:"amount"`
	Concept string  `json:"concept"`
}

type RegisterPaymentResponse struct {
	Sale   SaleResponse   `json:"sale"`
	Income IncomeResponse `json:"income"`
}

type RegisterCreditNoteResponse struct {
	Sale       SaleResponse       `json:"sale"`
	CreditNote CreditNoteResponse `json:"credit_note"`
}
