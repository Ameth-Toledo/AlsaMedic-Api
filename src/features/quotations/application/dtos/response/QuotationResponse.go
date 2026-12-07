package response

import "time"

type QuotationLineResponse struct {
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
	ProductID   *string `json:"product_id,omitempty"`
}

type QuotationResponse struct {
	ID           string                  `json:"id"`
	Folio        string                  `json:"folio"`
	Date         string                  `json:"date"`
	ClientID     *string                 `json:"client_id,omitempty"`
	ClientName   string                  `json:"client_name"`
	ValidityDays int                     `json:"validity_days"`
	IvaRate      float64                 `json:"iva_rate"`
	Status       string                  `json:"status"`
	Notes        *string                 `json:"notes,omitempty"`
	SaleFolio    *string                 `json:"sale_folio,omitempty"`
	Lines        []QuotationLineResponse `json:"lines"`
	Subtotal     float64                 `json:"subtotal"`
	Iva          float64                 `json:"iva"`
	Total        float64                 `json:"total"`
	CreatedAt    time.Time               `json:"created_at"`
	UpdatedAt    time.Time               `json:"updated_at"`
}
