package request

type CreateSaleRequest struct {
	ClientID  string               `json:"client_id" binding:"omitempty,uuid"`
	ProjectID *string              `json:"project_id" binding:"omitempty,uuid"`
	Date      string               `json:"date"`
	Notes     *string              `json:"notes"`
	Concepts  []SaleConceptRequest `json:"concepts" binding:"dive"`
}
