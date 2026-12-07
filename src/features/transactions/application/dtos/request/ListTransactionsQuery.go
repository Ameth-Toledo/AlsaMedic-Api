package request

// ListTransactionsQuery son los filtros opcionales del listado (?type=&category=&project_id=&date_from=&date_to=).
type ListTransactionsQuery struct {
	Type      string `form:"type"`
	Category  string `form:"category"`
	ProjectID string `form:"project_id" binding:"omitempty,uuid"`
	DateFrom  string `form:"date_from"`
	DateTo    string `form:"date_to"`
}
