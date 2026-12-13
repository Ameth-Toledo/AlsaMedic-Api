package request

type RegisterPaymentRequest struct {
	Amount    float64 `json:"amount"`
	Date      string  `json:"date"`
	Method    string  `json:"method"`
	Reference *string `json:"reference"`
	Note      *string `json:"note"`
	// ProjectID asigna el ingreso del abono a un proyecto; sin él se usa el de la venta.
	ProjectID *string `json:"project_id" binding:"omitempty,uuid"`
}
