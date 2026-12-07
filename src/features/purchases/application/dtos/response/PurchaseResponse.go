package response

import "time"

type PurchaseItemResponse struct {
	ProductID *string `json:"product_id,omitempty"`
	Product   *string `json:"product,omitempty"`
	Concept   string  `json:"concept"`
	Quantity  float64 `json:"quantity"`
}

type PurchaseResponse struct {
	ID         string                 `json:"id"`
	SupplierID string                 `json:"supplier_id"`
	Supplier   string                 `json:"supplier"`
	Date       string                 `json:"date"`
	Concept    string                 `json:"concept"`
	Subtotal   float64                `json:"subtotal"`
	Shipping   float64                `json:"shipping"`
	Tax        float64                `json:"tax"`
	Total      float64                `json:"total"`
	Items      []PurchaseItemResponse `json:"items"`
	CreatedAt  time.Time              `json:"created_at"`
}

type PaymentResponse struct {
	ID            string    `json:"id"`
	SupplierID    string    `json:"supplier_id"`
	Supplier      string    `json:"supplier"`
	Date          string    `json:"date"`
	Amount        float64   `json:"amount"`
	Method        string    `json:"method"`
	Reference     *string   `json:"reference,omitempty"`
	TransactionID string    `json:"transaction_id"`
	ExpenseFolio  string    `json:"expense_folio"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreatePurchaseResponse struct {
	Purchase PurchaseResponse `json:"purchase"`
	Payment  *PaymentResponse `json:"payment,omitempty"`
}

type LedgerResponse struct {
	SupplierID string             `json:"supplier_id"`
	Supplier   string             `json:"supplier"`
	Invested   float64            `json:"invested"`
	Paid       float64            `json:"paid"`
	Balance    float64            `json:"balance"`
	Purchases  []PurchaseResponse `json:"purchases"`
	Payments   []PaymentResponse  `json:"payments"`
}
