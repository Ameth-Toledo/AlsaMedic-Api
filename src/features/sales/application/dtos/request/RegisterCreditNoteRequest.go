package request

type RegisterCreditNoteRequest struct {
	Amount float64 `json:"amount"`
	Date   string  `json:"date"`
	Reason string  `json:"reason"`
	Note   *string `json:"note"`
}
