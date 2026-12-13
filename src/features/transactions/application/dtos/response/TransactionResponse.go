package response

import "time"

type TransactionResponse struct {
	ID        string  `json:"id"`
	Number    int     `json:"number"`
	Folio     string  `json:"folio"`
	Date      string  `json:"date"`
	Type      string  `json:"type"`
	Amount    float64 `json:"amount"`
	Category  string  `json:"category"`
	Concept   string  `json:"concept"`
	Automatic bool    `json:"automatic"`
	ProjectID *string `json:"project_id,omitempty"`
	Project   *string `json:"project,omitempty"`
	SaleFolio *string `json:"sale_folio,omitempty"`
	// SalePaymentID permite editar el abono desde el libro (PUT /sales/{folio}/payments/{id}).
	SalePaymentID *string   `json:"sale_payment_id,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type CategoryResponse struct {
	Type   string `json:"type"`
	Name   string `json:"name"`
	System bool   `json:"system"`
}
