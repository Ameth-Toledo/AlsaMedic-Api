package request

type SaleConceptRequest struct {
	Description string   `json:"description"`
	Type        string   `json:"type"`
	Quantity    float64  `json:"quantity"`
	UnitPrice   *float64 `json:"unit_price"`
	ProductID   *string  `json:"product_id" binding:"omitempty,uuid"`
}
