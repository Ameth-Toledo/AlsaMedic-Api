package request

// UpdateSaleRequest reemplaza los datos editables de la venta (se envían completos, como al crearla).
// Los abonos y las notas de crédito ya registrados se conservan.
type UpdateSaleRequest struct {
	ClientID  string               `json:"client_id" binding:"omitempty,uuid"`
	ProjectID *string              `json:"project_id" binding:"omitempty,uuid"`
	Date      string               `json:"date"`
	Notes     *string              `json:"notes"`
	Concepts  []SaleConceptRequest `json:"concepts" binding:"dive"`
}
