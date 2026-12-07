package request

type RegisterCreditPaymentRequest struct {
	Amount float64 `json:"amount"`
	Date   string  `json:"date"`
	Method string  `json:"method"`
	Note   *string `json:"note"`
}
