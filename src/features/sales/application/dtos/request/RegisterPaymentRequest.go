package request

type RegisterPaymentRequest struct {
	Amount    float64 `json:"amount"`
	Date      string  `json:"date"`
	Method    string  `json:"method"`
	Reference *string `json:"reference"`
	Note      *string `json:"note"`
}
