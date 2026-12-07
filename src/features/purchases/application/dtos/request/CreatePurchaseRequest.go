package request

type PurchaseItemRequest struct {
	ProductID *string  `json:"product_id" binding:"omitempty,uuid"`
	Concept   string   `json:"concept"`
	Quantity  float64  `json:"quantity"`
	UnitCost  *float64 `json:"unit_cost"`
}

type CreatePurchaseRequest struct {
	SupplierID  string                `json:"supplier_id" binding:"required,uuid"`
	Date        string                `json:"date"`
	Items       []PurchaseItemRequest `json:"items" binding:"required,min=1,dive"`
	Shipping    *float64              `json:"shipping"`
	IncludesTax bool                  `json:"includes_tax"`
	PayNow      bool                  `json:"pay_now"`
	Method      string                `json:"method"`
	Reference   *string               `json:"reference"`
}
