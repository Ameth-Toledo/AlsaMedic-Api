package request

type CreateTransactionRequest struct {
	Type      string  `json:"type"`
	Amount    float64 `json:"amount"`
	Date      string  `json:"date"`
	Category  string  `json:"category"`
	Concept   *string `json:"concept"`
	ProjectID *string `json:"project_id" binding:"omitempty,uuid"`
}
