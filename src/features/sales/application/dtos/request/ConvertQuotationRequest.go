package request

type ConvertQuotationRequest struct {
	QuotationID string `json:"quotation_id" binding:"required,uuid"`
	// Date es la fecha (AAAA-MM-DD) de la venta; si no viene se usa la del servidor.
	Date *string `json:"date"`
}
