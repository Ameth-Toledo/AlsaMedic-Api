package request

type CreateQuotationRequest struct {
	Date         string                 `json:"date"`
	ClientID     *string                `json:"client_id" binding:"omitempty,uuid"`
	ClientName   string                 `json:"client_name"`
	ValidityDays *int                   `json:"validity_days"`
	IvaRate      *float64               `json:"iva_rate"`
	Status       string                 `json:"status"`
	Notes        *string                `json:"notes"`
	Lines        []QuotationLineRequest `json:"lines" binding:"dive"`
}
