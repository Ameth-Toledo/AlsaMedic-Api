package response

type OverviewResponse struct {
	Banks              float64 `json:"banks"`
	Receivables        float64 `json:"receivables"`
	Payables           float64 `json:"payables"`
	Credits            float64 `json:"credits"`
	Inventory          float64 `json:"inventory"`
	InvestedHistorical float64 `json:"invested_historical"`
	ClientsCount       int     `json:"clients_count"`
	SuppliersCount     int     `json:"suppliers_count"`
	ProjectedAvailable float64 `json:"projected_available"`
	Patrimony          float64 `json:"patrimony"`
	Utilities          float64 `json:"utilities"`
}

type MonthResponse struct {
	Key      string  `json:"key"`
	Month    string  `json:"month"`
	Income   float64 `json:"income"`
	Expenses float64 `json:"expenses"`
}

type RevenueMixResponse struct {
	Category string  `json:"category"`
	Value    float64 `json:"value"`
}

type AccountReceivableResponse struct {
	ClientID string  `json:"client_id"`
	Client   string  `json:"client"`
	Balance  float64 `json:"balance"`
}

type RecentSaleResponse struct {
	Folio   string  `json:"folio"`
	Client  string  `json:"client"`
	Total   float64 `json:"total"`
	Balance float64 `json:"balance"`
	Status  string  `json:"status"`
}

type LowStockResponse struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Stock   float64 `json:"stock"`
	Minimum float64 `json:"minimum"`
}

type DashboardResponse struct {
	Overview           OverviewResponse            `json:"overview"`
	MonthlyFlow        []MonthResponse             `json:"monthly_flow"`
	RevenueMix         []RevenueMixResponse        `json:"revenue_mix"`
	AccountsReceivable []AccountReceivableResponse `json:"accounts_receivable"`
	RecentSales        []RecentSaleResponse        `json:"recent_sales"`
	LowStock           []LowStockResponse          `json:"low_stock"`
}
