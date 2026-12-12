package request

// UpdatePaymentRequest reemplaza los datos del abono. Sin project_id el ingreso queda sin proyecto.
type UpdatePaymentRequest struct {
	Amount    float64 `json:"amount"`
	Date      string  `json:"date"`
	Method    string  `json:"method"`
	Reference *string `json:"reference"`
	Note      *string `json:"note"`
	ProjectID *string `json:"project_id" binding:"omitempty,uuid"`
}
