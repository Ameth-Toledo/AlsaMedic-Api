package request

type QuotationLineRequest struct {
	Description string   `json:"description"`
	Quantity    float64  `json:"quantity"`
	UnitPrice   *float64 `json:"unit_price"`
	ProductID   *string  `json:"product_id" binding:"omitempty,uuid"`
}
