package request

type RegisterMovementRequest struct {
	Type     string  `json:"type"`
	Quantity float64 `json:"quantity"`
	Date     string  `json:"date"`
	Note     *string `json:"note"`
}
