package response

type IncomeStatementResponse struct {
	Income        float64 `json:"income"`
	Expenses      float64 `json:"expenses"`
	Profit        float64 `json:"profit"`
	Margin        float64 `json:"margin"`
	MovementCount int     `json:"movement_count"`
}

type FinancialPositionResponse struct {
	Receivables float64 `json:"receivables"`
	Payables    float64 `json:"payables"`
	Inventory   float64 `json:"inventory"`
	Net         float64 `json:"net"`
}

type FlowPointResponse struct {
	Key      string  `json:"key"`
	Month    string  `json:"month"`
	Income   float64 `json:"income"`
	Expenses float64 `json:"expenses"`
}

type CategoryResponse struct {
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
}

type ProjectResponse struct {
	ProjectID string  `json:"project_id"`
	Number    int     `json:"number"`
	Name      string  `json:"name"`
	Kind      string  `json:"kind"`
	Billed    float64 `json:"billed"`
	Collected float64 `json:"collected"`
	Expenses  float64 `json:"expenses"`
	Profit    float64 `json:"profit"`
}

type ReportsResponse struct {
	BusinessName       string                    `json:"business_name"`
	IncomeStatement    IncomeStatementResponse   `json:"income_statement"`
	FinancialPosition  FinancialPositionResponse `json:"financial_position"`
	MonthlyFlow        []FlowPointResponse       `json:"monthly_flow"`
	FlowTicks          []float64                 `json:"flow_ticks"`
	IncomeCategories   []CategoryResponse        `json:"income_categories"`
	ExpenseCategories  []CategoryResponse        `json:"expense_categories"`
	ProjectPerformance []ProjectResponse         `json:"project_performance"`
}
